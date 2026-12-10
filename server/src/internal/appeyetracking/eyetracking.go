package appeyetracking

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"log/slog"
	"os"

	"eyetracking/internal/pkg/config"
	"eyetracking/internal/pkg/detector/yunet"
	"eyetracking/internal/pkg/facetracker"
	"eyetracking/internal/pkg/metrics"
	"eyetracking/internal/pkg/mylogger"
	"eyetracking/internal/pkg/rest"
)

// App owns the server components and their lifecycle.
type App struct {
	logger      *slog.Logger
	logFile     io.Closer
	faceTracker *facetracker.Tracker
	rest        *rest.Rest
}

func New(options config.Options) (*App, error) {
	logger, logFile, err := mylogger.New(options.Log.Level, os.Getenv("EYETRACKING_LOG_FILE"))
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	faceDetector, err := yunet.New(yunet.Options{
		ModelPath:           options.Detection.ModelPath,
		ConfidenceThreshold: options.Detection.ConfidenceThreshold,
		OpenCVThreads:       options.Detection.OpenCVThreads,
		InitialInputSize:    image.Pt(320, 240),
	})
	if err != nil {
		if logFile != nil {
			_ = logFile.Close()
		}
		return nil, fmt.Errorf("create YuNet detector: %w", err)
	}

	faceTracker, err := facetracker.New(faceDetector)
	if err != nil {
		_ = faceDetector.Close()
		if logFile != nil {
			_ = logFile.Close()
		}
		return nil, fmt.Errorf("create face tracker: %w", err)
	}

	appMetrics := metrics.New()
	restServer := rest.New(options, faceTracker, logger, appMetrics)

	return &App{
		logger:      logger,
		logFile:     logFile,
		faceTracker: faceTracker,
		rest:        restServer,
	}, nil
}

func (app *App) Start() error {
	app.logger.Info("starting EyeTracking server", "address", app.rest.Address())
	return app.rest.Start()
}

func (app *App) Shutdown(ctx context.Context) error {
	app.logger.Info("stopping EyeTracking server")
	err := errors.Join(
		app.rest.Shutdown(ctx),
		app.faceTracker.Close(),
	)
	if app.logFile != nil {
		err = errors.Join(err, app.logFile.Close())
	}
	return err
}

func (app *App) Logger() *slog.Logger {
	return app.logger
}
