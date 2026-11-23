package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/AdventurerAmer/ckit/config"
)

func main() {
	cfg := config.NewEnvKV()
	appEnv := cfg.String("APP_ENV")
	if err := cfg.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %+v", err)
		os.Exit(1)
	}
	slog.Info("loaded config", "APP_ENV", appEnv)
}
