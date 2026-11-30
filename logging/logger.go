package logging

import (
	"io"
	"log/slog"
	"os"
)

type Logger = slog.Logger

type Config struct {
	Env     string
	Service string
	Version string
	Output  io.Writer
}

func New(cfg Config) *Logger {
	env := cfg.Env
	if env == "" {
		env = "development"
	}

	output := cfg.Output
	if output == nil {
		output = os.Stdout
	}

	var handler slog.Handler
	if env == "development" {
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelDebug,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey && len(groups) == 0 {
					a.Value = slog.StringValue(a.Value.Time().Format("15:04:05.000"))
				}
				return a
			},
		})
	} else {
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{
			AddSource: false,
			Level:     slog.LevelInfo,
		})
	}

	return slog.New(handler).With(
		slog.String("service", cfg.Service),
		slog.String("version", cfg.Version),
	)
}
