package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/AdventurerAmer/ckit/config"
	"github.com/AdventurerAmer/ckit/logging"
)

var version = "dev"

func main() {
	env := config.NewEnvKV()

	cfg := struct {
		AppEnv string
		Port   int
	}{
		AppEnv: env.OneOf("APP_ENV", "development", "production"),
		Port:   env.Int("PORT"),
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

	srv := http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Port),
	}

	logger.Info("starting http server", "port", cfg.Port)
	defer logger.Info("server http shutdown", "port", cfg.Port)

	if err := srv.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
