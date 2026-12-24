// Command local serves the same handler with net/http, for development and tests against
// the API's Compose database: JWT_SECRET and DATABASE_URL from the environment, LISTEN_ADDR
// (default :8090).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Os-Fiapudos/automotive-workshop-lambda-auth/internal/app"
)

func main() {
	logger := app.NewLogger(os.Stdout)
	slog.SetDefault(logger)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	handler, err := app.Build(ctx, os.LookupEnv, nil, logger)
	cancel()
	if err != nil {
		logger.Error("startup failed", "error", err.Error())
		os.Exit(1)
	}

	address := os.Getenv("LISTEN_ADDR")
	if address == "" {
		address = ":8090"
	}
	server := &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second}
	logger.Info("listening", "address", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped", "error", err.Error())
		os.Exit(1)
	}
}
