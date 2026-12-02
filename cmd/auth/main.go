package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AdventurerAmer/ckit/config"
	"github.com/AdventurerAmer/ckit/db/postgres"
	"github.com/AdventurerAmer/ckit/logging"
)

var version = "dev"

func main() {
	env := config.NewEnvKV()

	cfg := struct {
		AppEnv      string
		Port        int
		PostgresDSN string
	}{
		AppEnv:      env.OneOf("APP_ENV", "development", "production"),
		Port:        env.Int("PORT"),
		PostgresDSN: env.String("POSTGRES_DSN"),
	}

	if err := env.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "config failed: %+v\n", err)
		os.Exit(1)
	}

	logger := logging.New(logging.Config{
		Env:     cfg.AppEnv,
		Service: "auth",
		Version: version,
	})

	pool, err := postgres.NewPool(context.Background(), cfg.PostgresDSN, 15)
	if err != nil {
		logger.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	_ = pool

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(append([]byte(`{"status": "ok"}`), '\n'))
	})

	srv := &http.Server{
		Handler:      mux,
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		IdleTimeout:  60 * time.Second,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		logger.Info("starting http server", "port", cfg.Port)
		defer logger.Info("server http was shutdown", "port", cfg.Port)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	sigCtx, cancelSig := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancelSig()

	<-sigCtx.Done()

	logger.Info("graceful shutdown started")
	defer logger.Info("graceful shutdown ended")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}
