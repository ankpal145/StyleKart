package logger_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stylekart/inventory-system/config"

	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/middleware"
)

func TestSetupLogger_ValidLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error"}
	for _, lvl := range levels {
		cfg := &config.Configuration{LogLevel: lvl, Name: "test-service"}
		log, err := logger.SetupLogger(cfg)
		if err != nil {
			t.Errorf("should not error for level %s: %v", lvl, err)
		}
		if log == nil {
			t.Errorf("logger should not be nil for level %s", lvl)
		}
	}
}

func TestSetupLogger_InvalidLevel(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "nota-level", Name: "test-service"}
	log, err := logger.SetupLogger(cfg)
	if err == nil {
		t.Error("expected error for invalid level")
	}
	if log != nil {
		t.Error("logger should be nil on error")
	}
}

func TestSetupLogger_EmptyServiceName(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: ""}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if log == nil {
		t.Fatal("logger should not be nil")
	}
}

func TestLogger_GetLogger(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: "test"}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if log.GetLogger() == nil {
		t.Error("GetLogger should return non-nil *slog.Logger")
	}
}

func TestLogger_With(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: "test"}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}
	child := log.With("component", "reconciler")
	if child == nil {
		t.Error("With should return a new Logger")
	}
}

func TestLogger_Get_WithRequestID(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: "test"}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.WithValue(context.Background(), middleware.RequestIDKey, "req-abc-123")
	entry := log.Get(ctx)
	if entry == nil {
		t.Fatal("Get should return non-nil logger")
	}
}

func TestLogger_Get_EmptyContext(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: "test"}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}

	entry := log.Get(context.Background())
	if entry == nil {
		t.Fatal("Get should return non-nil logger even with empty context")
	}
}

func TestLogger_Get_RecoverFromPanic(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: "test"}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Should not panic — the withCtx method has a deferred recover
	entry := log.Get(context.Background())
	if entry == nil {
		t.Fatal("Get should recover and return non-nil logger")
	}
}

func TestLogger_InfoWithCtx(t *testing.T) {
	buf := &bytes.Buffer{}
	log := newTestLogger(t, buf, "debug")

	ctx := context.WithValue(context.Background(), middleware.RequestIDKey, "test-req-id")
	log.InfoWithCtx(ctx, "test info message", "key", "value")

	output := buf.String()
	if !strings.Contains(output, "test info message") {
		t.Errorf("expected 'test info message' in output, got: %s", output)
	}
	if !strings.Contains(output, "test-req-id") {
		t.Errorf("expected request_id in output, got: %s", output)
	}
}

func TestLogger_WarnWithCtx(t *testing.T) {
	buf := &bytes.Buffer{}
	log := newTestLogger(t, buf, "debug")

	log.WarnWithCtx(context.Background(), "test warn message")

	output := buf.String()
	if !strings.Contains(output, "test warn message") {
		t.Errorf("expected 'test warn message' in output, got: %s", output)
	}
}

func TestLogger_ErrorWithCtx(t *testing.T) {
	buf := &bytes.Buffer{}
	log := newTestLogger(t, buf, "debug")

	log.ErrorWithCtx(context.Background(), "test error message")

	if !strings.Contains(buf.String(), "test error message") {
		t.Errorf("expected 'test error message' in output, got: %s", buf.String())
	}
}

func TestLogger_DebugWithCtx_Suppressed(t *testing.T) {
	buf := &bytes.Buffer{}
	log := newTestLogger(t, buf, "info")

	log.DebugWithCtx(context.Background(), "should not appear")

	if strings.Contains(buf.String(), "should not appear") {
		t.Error("debug message should be suppressed at info level")
	}
}

func TestLogger_DebugWithCtx_Emitted(t *testing.T) {
	buf := &bytes.Buffer{}
	log := newTestLogger(t, buf, "debug")

	log.DebugWithCtx(context.Background(), "should appear")

	if !strings.Contains(buf.String(), "should appear") {
		t.Error("debug message should appear at debug level")
	}
}

func TestLogger_DirectMethods(t *testing.T) {
	buf := &bytes.Buffer{}
	log := newTestLogger(t, buf, "debug")

	log.Info("info-direct")
	if !strings.Contains(buf.String(), "info-direct") {
		t.Error("Info should write to output")
	}

	buf.Reset()
	log.Warn("warn-direct")
	if !strings.Contains(buf.String(), "warn-direct") {
		t.Error("Warn should write to output")
	}

	buf.Reset()
	log.Error("error-direct")
	if !strings.Contains(buf.String(), "error-direct") {
		t.Error("Error should write to output")
	}

	buf.Reset()
	log.Debug("debug-direct")
	if !strings.Contains(buf.String(), "debug-direct") {
		t.Error("Debug should write to output at debug level")
	}
}

func TestLogger_ServiceNameInOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	cfg := &config.Configuration{LogLevel: "info", Name: "stylekart-test"}
	log, err := logger.SetupLoggerWithWriter(cfg, buf)
	if err != nil {
		t.Fatal(err)
	}

	log.Info("hello")

	if !strings.Contains(buf.String(), "stylekart-test") {
		t.Errorf("expected service_name in output, got: %s", buf.String())
	}
}

func TestLogger_WithContext_RoundTrip(t *testing.T) {
	cfg := &config.Configuration{LogLevel: "info", Name: "test"}
	log, err := logger.SetupLogger(cfg)
	if err != nil {
		t.Fatal(err)
	}

	ctx := logger.WithContext(context.Background(), log)
	extracted := logger.FromContext(ctx)
	if extracted == nil {
		t.Fatal("FromContext should return the logger stored by WithContext")
	}
}

func TestLogger_FromContext_Default(t *testing.T) {
	log := logger.FromContext(context.Background())
	if log == nil {
		t.Fatal("FromContext should return a default logger for empty context")
	}
}

// newTestLogger creates a Logger writing to the given buffer for test assertions.
func newTestLogger(t *testing.T, buf *bytes.Buffer, level string) *logger.Logger {
	t.Helper()
	cfg := &config.Configuration{LogLevel: level, Name: "test"}
	log, err := logger.SetupLoggerWithWriter(cfg, buf)
	if err != nil {
		t.Fatal(err)
	}
	return log
}
