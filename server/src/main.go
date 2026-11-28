package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"eyetracking/internal/appeyetracking"
	"eyetracking/internal/pkg/config"
)

func main() {
	options, err := config.Load(config.PathFromEnvironment())
	if err != nil {
		log.Fatalf("cannot load configuration: %v", err)
	}

	app, err := appeyetracking.New(options)
	if err != nil {
		log.Fatalf("cannot initialize application: %v", err)
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- app.Start()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case sig := <-signals:
		app.Logger().Info("shutdown signal received", "signal", sig.String())
	case err := <-serverErrors:
		if err != nil {
			app.Logger().Error("server stopped unexpectedly", "error", err)
		}
	}

	shutdownTimeout := time.Duration(options.Server.ShutdownTimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := app.Shutdown(ctx); err != nil && !errors.Is(err, context.Canceled) {
		app.Logger().Error("graceful shutdown failed", "error", err)
	}
}
