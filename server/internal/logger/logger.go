package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
)

type Config struct {
	Service string
	Env     string
	Level   slog.Level
	Output  io.Writer
}

type ctxKeyType int

const loggerKey ctxKeyType = iota

func New(cfg Config) *slog.Logger {
	out := cfg.Output //log 출력 방법
	if out == nil {
		out = os.Stdout //콘솔 출력
	}

	opt := &slog.HandlerOptions{Level: cfg.Level}
	var h slog.Handler
	if cfg.Env == "prod" {
		h = slog.NewJSONHandler(out, opt)
	} else {
		h = slog.NewTextHandler(out, opt)
	}

	l := slog.New(h).With("service", cfg.Service, "env", cfg.Env)
	slog.SetDefault(l)
	return l
}

func WithContext(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, log)
}

func FromContext(ctx context.Context) *slog.Logger {
	if v, ok := ctx.Value(loggerKey).(*slog.Logger); ok {
		return v
	}
	return slog.Default()
}

func Debug(ctx context.Context, msg string, args ...any) { FromContext(ctx).Debug(msg, args...) }
func Info(ctx context.Context, msg string, args ...any)  { FromContext(ctx).Info(msg, args...) }
func Warn(ctx context.Context, msg string, args ...any)  { FromContext(ctx).Warn(msg, args...) }
func Error(ctx context.Context, msg string, err error, args ...any) {
	log := FromContext(ctx)
	if err == nil {
		log.Error(msg, args...)
		return
	}

	finalArgs := append([]any{"error", err}, args...)
	log.Error(msg, finalArgs...)
}
