package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/stylekart/inventory-system/config"
	"github.com/stylekart/inventory-system/pkg/middleware"
)

type Logger struct {
	inner *slog.Logger
}

func SetupLogger(cfg *config.Configuration) (*Logger, error) {
	return SetupLoggerWithWriter(cfg, os.Stdout)
}

func SetupLoggerWithWriter(cfg *config.Configuration, w io.Writer) (*Logger, error) {
	lvl, err := parseLevel(cfg.LogLevel)
	if err != nil {
		return nil, err
	}
	return newLogger(w, lvl, cfg.Name), nil
}

func newLogger(w io.Writer, lvl slog.Level, serviceName string) *Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl})
	inner := slog.New(h)
	if serviceName != "" {
		inner = inner.With("service_name", serviceName)
	}
	return &Logger{inner: inner}
}

func parseLevel(raw string) (slog.Level, error) {
	switch raw {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unknown log level: %q (valid: debug, info, warn, error)", raw)
	}
}

func (l *Logger) GetLogger() *slog.Logger {
	return l.inner
}

func (l *Logger) With(args ...any) *Logger {
	return &Logger{inner: l.inner.With(args...)}
}

func (l *Logger) InfoWithCtx(ctx context.Context, msg string, args ...any) {
	l.withCtx(ctx).Info(msg, args...)
}

func (l *Logger) WarnWithCtx(ctx context.Context, msg string, args ...any) {
	l.withCtx(ctx).Warn(msg, args...)
}

func (l *Logger) ErrorWithCtx(ctx context.Context, msg string, args ...any) {
	l.withCtx(ctx).Error(msg, args...)
}

func (l *Logger) DebugWithCtx(ctx context.Context, msg string, args ...any) {
	l.withCtx(ctx).Debug(msg, args...)
}

func (l *Logger) Info(msg string, args ...any)  { l.inner.Info(msg, args...) }
func (l *Logger) Warn(msg string, args ...any)  { l.inner.Warn(msg, args...) }
func (l *Logger) Error(msg string, args ...any) { l.inner.Error(msg, args...) }
func (l *Logger) Debug(msg string, args ...any) { l.inner.Debug(msg, args...) }

func (l *Logger) Get(ctx context.Context) *slog.Logger {
	return l.withCtx(ctx)
}

func (l *Logger) withCtx(ctx context.Context) *slog.Logger {
	defer func() {
		if r := recover(); r != nil {
			l.inner.Error("recovered in logger context extraction", "panic", fmt.Sprintf("%v", r))
		}
	}()

	enriched := l.inner

	if requestID := middleware.RequestIDFromContext(ctx); requestID != "" {
		enriched = enriched.With("request_id", requestID)
	}

	return enriched
}

type ctxKey struct{}

func WithContext(ctx context.Context, l *Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func FromContext(ctx context.Context) *Logger {
	if l, ok := ctx.Value(ctxKey{}).(*Logger); ok {
		return l
	}
	return &Logger{inner: slog.Default()}
}
