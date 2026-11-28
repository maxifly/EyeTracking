package appeyetracking

import (
	"context"
	"fmt"
	"log/slog"

	"eyetracking/internal/pkg/config"
	"eyetracking/internal/pkg/metrics"
	"eyetracking/internal/pkg/mylogger"
	"eyetracking/internal/pkg/rest"
)

// App owns the server components and their lifecycle.
type App struct {
	logger *slog.Logger
	rest   *rest.Rest
}

func New(options config.Options) (*App, error) {
	logger, err := mylogger.New(options.Log.Level)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	appMetrics := metrics.New()
	restServer := rest.New(options.Server, logger, appMetrics)

	return &App{
		logger: logger,
		rest:   restServer,
	}, nil
}

func (app *App) Start() error {
	app.logger.Info("starting EyeTracking server", "address", app.rest.Address())
	return app.rest.Start()
}

func (app *App) Shutdown(ctx context.Context) error {
	app.logger.Info("stopping EyeTracking server")
	return app.rest.Shutdown(ctx)
}

func (app *App) Logger() *slog.Logger {
	return app.logger
}
