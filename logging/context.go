package logging

import "context"

type loggerCtxKey struct{}

func With(parent context.Context, logger *Logger) context.Context {
	return context.WithValue(parent, loggerCtxKey{}, logger)
}

func FromContext(ctx context.Context) *Logger {
	logger, _ := ctx.Value(loggerCtxKey{}).(*Logger)
	return logger
}
