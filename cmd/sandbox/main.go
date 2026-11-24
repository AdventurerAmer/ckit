package main

import (
	"fmt"
	"log/slog"
	"math"
	"os"

	"github.com/AdventurerAmer/ckit/config"
)

type Config struct {
	AppEnv string
	Port   int
}

func main() {
	kv := config.NewEnvKV()
	cfg := &Config{
		AppEnv: kv.OneOf("APP_ENV", "development", "production"),
		Port:   kv.IntRange("PORT", 1024, math.MaxInt16),
	}
	if err := kv.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %+v\n", err)
		os.Exit(1)
	}
	slog.Info("loaded config", "data", cfg)
}
 