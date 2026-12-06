package rest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"image/jpeg"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"eyetracking/internal/pkg/config"
	"eyetracking/internal/pkg/facetracker"
	"eyetracking/internal/pkg/metrics"

	"github.com/gorilla/mux"
)

type Rest struct {
	logger    *slog.Logger
	metrics   *metrics.Metrics
	server    *http.Server
	tracker   *facetracker.Tracker
	detection config.DetectionOptions
	auth      config.AuthOptions
	ui        config.UIOptions
	active    chan struct{}
	latestMu  sync.RWMutex
	latest    *latestFrame
}

type latestFrame struct {
	sequence  uint64
	updatedAt time.Time
	jpeg      []byte
	detection DetectResponse
}

const deviceFrameSource = "esp32-cam"

var uiDirectory = filepath.Join("src", "internal", "pkg", "rest", "ui")

func New(options config.Options, tracker *facetracker.Tracker, logger *slog.Logger, appMetrics *metrics.Metrics) *Rest {
	router := mux.NewRouter()
	restServer := &Rest{
		logger:    logger,
		metrics:   appMetrics,
		tracker:   tracker,
		detection: options.Detection,
		auth:      options.Auth,
		ui:        options.UI,
		active:    make(chan struct{}, 1),
		server: &http.Server{
			Addr:         fmt.Sprintf(":%d", options.Server.Port),
			Handler:      router,
			ReadTimeout:  time.Duration(options.Server.ReadTimeoutSeconds) * time.Second,
			WriteTimeout: time.Duration(options.Server.WriteTimeoutSeconds) * time.Second,
			IdleTimeout:  time.Duration(options.Server.IdleTimeoutSeconds) * time.Second,
		},
	}

	router.HandleFunc("/healthz", restServer.handleHealth).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/detect", restServer.handleDetect).Methods(http.MethodPost)
	router.HandleFunc("/api/v1/latest", restServer.handleLatest).Methods(http.MethodGet)
	router.HandleFunc("/", restServer.handleIndex).Methods(http.MethodGet)
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(uiDirectory, "static")))))
	return restServer
}

func (rest *Rest) Address() string {
	return rest.server.Addr
}

func (rest *Rest) Start() error {
	err := rest.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (rest *Rest) Shutdown(ctx context.Context) error {
	return rest.server.Shutdown(ctx)
}

func (rest *Rest) handleHealth(response http.ResponseWriter, _ *http.Request) {
	rest.metrics.Request()
	sendJSON(response, http.StatusOK, HealthResponse{
		Status:  "ok",
		Metrics: rest.metrics.Snapshot(),
	})
}

func (rest *Rest) handleDetect(response http.ResponseWriter, request *http.Request) {
	rest.metrics.Request()
	if !rest.authorized(request.Header.Get("X-API-Key")) {
		rest.sendError(response, http.StatusUnauthorized, "unauthorized", "invalid or missing API key")
		return
	}
	contentType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || contentType != "image/jpeg" {
		rest.sendError(response, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be image/jpeg")
		return
	}
	if request.ContentLength > rest.detection.MaximumJPEGBytes {
		rest.sendError(response, http.StatusRequestEntityTooLarge, "image_too_large", "JPEG exceeds the configured size limit")
		return
	}

	// Do not queue old frames while the current frame is being processed.
	select {
	case rest.active <- struct{}{}:
		defer func() { <-rest.active }()
	default:
		rest.sendError(response, http.StatusServiceUnavailable, "busy", "detector is processing another frame")
		return
	}

	started := time.Now()
	request.Body = http.MaxBytesReader(response, request.Body, rest.detection.MaximumJPEGBytes)
	data, err := io.ReadAll(request.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			rest.sendError(response, http.StatusRequestEntityTooLarge, "image_too_large", "JPEG exceeds the configured size limit")
		} else {
			rest.sendError(response, http.StatusBadRequest, "invalid_body", "cannot read JPEG body")
		}
		return
	}
	if len(data) == 0 {
		rest.sendError(response, http.StatusBadRequest, "invalid_jpeg", "JPEG body is empty")
		return
	}

	// Read dimensions before allocating the decoded image.
	metadata, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		rest.sendError(response, http.StatusBadRequest, "invalid_jpeg", "JPEG body is corrupted")
		return
	}
	width, height := metadata.Width, metadata.Height
	if width < 1 || height < 1 || width > rest.detection.MaximumImageWidth || height > rest.detection.MaximumImageHeight {
		rest.sendError(response, http.StatusRequestEntityTooLarge, "image_dimensions_exceeded", "JPEG dimensions exceed the configured limit")
		return
	}
	// Validate the full compressed image before passing it to OpenCV.
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		rest.sendError(response, http.StatusBadRequest, "invalid_jpeg", "JPEG body is corrupted")
		return
	}

	ctx, cancel := context.WithTimeout(request.Context(), time.Duration(rest.detection.ProcessingTimeoutMillis)*time.Millisecond)
	defer cancel()
	result, err := rest.tracker.Detect(ctx, data)
	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			rest.sendError(response, http.StatusGatewayTimeout, "processing_timeout", "face detection timed out")
		}
		return
	}
	if err != nil {
		rest.logger.Error("face detection failed", "error", err)
		rest.sendError(response, http.StatusInternalServerError, "detection_failed", "face detection failed")
		return
	}
	if result.Image.Width != width || result.Image.Height != height {
		rest.logger.Error("detector returned unexpected image dimensions", "width", result.Image.Width, "height", result.Image.Height)
		rest.sendError(response, http.StatusInternalServerError, "detection_failed", "face detection failed")
		return
	}
	detection := detectResponse(result, rest.detection.ReturnToCenterWhenNoFace, time.Since(started).Milliseconds())
	if request.Header.Get("X-Frame-Source") == deviceFrameSource {
		rest.latestMu.Lock()
		sequence := uint64(1)
		if rest.latest != nil {
			sequence = rest.latest.sequence + 1
		}
		rest.latest = &latestFrame{
			sequence:  sequence,
			updatedAt: time.Now().UTC(),
			jpeg:      data,
			detection: detection,
		}
		rest.latestMu.Unlock()
	}
	sendJSON(response, http.StatusOK, detection)
}

func (rest *Rest) handleLatest(response http.ResponseWriter, request *http.Request) {
	rest.metrics.Request()
	response.Header().Set("Cache-Control", "no-store")
	if !rest.authorized(request.Header.Get("X-API-Key")) {
		rest.sendError(response, http.StatusUnauthorized, "unauthorized", "invalid or missing API key")
		return
	}
	rest.latestMu.RLock()
	latest := rest.latest
	rest.latestMu.RUnlock()
	if latest == nil {
		sendJSON(response, http.StatusNotFound, ErrorResponse{Error: ErrorAttributes{
			Code:    "no_frame",
			Message: "no frame has been received from the controller",
		}})
		return
	}
	etag := fmt.Sprintf("\"%d-%d\"", latest.updatedAt.UnixNano(), latest.sequence)
	response.Header().Set("ETag", etag)
	if request.Header.Get("If-None-Match") == etag {
		response.WriteHeader(http.StatusNotModified)
		return
	}
	sendJSON(response, http.StatusOK, LatestFrameResponse{
		Sequence:   latest.sequence,
		UpdatedAt:  latest.updatedAt,
		JPEGBase64: base64.StdEncoding.EncodeToString(latest.jpeg),
		Detection:  latest.detection,
	})
}

func (rest *Rest) handleIndex(response http.ResponseWriter, _ *http.Request) {
	rest.metrics.Request()
	response.Header().Set("Cache-Control", "no-store")
	page, err := template.ParseFiles(filepath.Join(uiDirectory, "html", "base.html"), filepath.Join(uiDirectory, "html", "index.html"))
	if err != nil {
		rest.logger.Error("cannot load web interface", "error", err)
		rest.sendError(response, http.StatusInternalServerError, "ui_unavailable", "web interface is unavailable")
		return
	}
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.ExecuteTemplate(response, "base", struct{ CenterSquareRatio float64 }{rest.ui.CenterSquareRatio}); err != nil {
		rest.logger.Error("cannot render web interface", "error", err)
	}
}

func (rest *Rest) authorized(key string) bool {
	if !rest.auth.Enabled {
		return true
	}
	provided := sha256.Sum256([]byte(key))
	match := 0
	for _, candidate := range rest.auth.APIKeys {
		expected := sha256.Sum256([]byte(candidate))
		match |= subtle.ConstantTimeCompare(provided[:], expected[:])
	}
	return key != "" && match == 1
}

func (rest *Rest) sendError(response http.ResponseWriter, status int, code, message string) {
	rest.metrics.Error()
	sendJSON(response, status, ErrorResponse{Error: ErrorAttributes{Code: code, Message: message}})
}

func sendJSON(response http.ResponseWriter, status int, body any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	if err := json.NewEncoder(response).Encode(body); err != nil {
		slog.Error("cannot encode JSON response", "error", err)
	}
}
