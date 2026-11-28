package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"eyetracking/internal/pkg/config"
	"eyetracking/internal/pkg/metrics"

	"github.com/gorilla/mux"
)

type Rest struct {
	logger  *slog.Logger
	metrics *metrics.Metrics
	server  *http.Server
}

func New(options config.ServerOptions, logger *slog.Logger, appMetrics *metrics.Metrics) *Rest {
	router := mux.NewRouter()
	restServer := &Rest{
		logger:  logger,
		metrics: appMetrics,
		server: &http.Server{
			Addr:         fmt.Sprintf(":%d", options.Port),
			Handler:      router,
			ReadTimeout:  time.Duration(options.ReadTimeoutSeconds) * time.Second,
			WriteTimeout: time.Duration(options.WriteTimeoutSeconds) * time.Second,
			IdleTimeout:  time.Duration(options.IdleTimeoutSeconds) * time.Second,
		},
	}

	router.HandleFunc("/healthz", restServer.handleHealth).Methods(http.MethodGet)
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

func sendJSON(response http.ResponseWriter, status int, body any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	if err := json.NewEncoder(response).Encode(body); err != nil {
		slog.Error("cannot encode JSON response", "error", err)
	}
}
