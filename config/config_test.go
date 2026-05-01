package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
)

func resetViper() {
	viper.Reset()
	cfg = nil
}

func TestLoad_DefaultValues(t *testing.T) {
	resetViper()
	Load([]string{"cmd", "server"})

	if cfg == nil {
		t.Fatal("cfg should not be nil after Load")
	}
	if cfg.Port != 8080 {
		t.Errorf("expected port=8080, got %d", cfg.Port)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected log_level=info, got %s", cfg.LogLevel)
	}
	if cfg.DataDir != "testdata" {
		t.Errorf("expected data_dir=testdata, got %s", cfg.DataDir)
	}
	if cfg.StaleSyncDays != 7 {
		t.Errorf("expected stale_sync_days=7, got %d", cfg.StaleSyncDays)
	}
	if cfg.CriticalOversellQty != 50 {
		t.Errorf("expected critical_oversell_qty=50, got %d", cfg.CriticalOversellQty)
	}
}

func TestLoad_FromYAML(t *testing.T) {
	resetViper()
	dir := t.TempDir()
	content := `
name: "test-svc"
port: 9090
log_level: "debug"
data_dir: "/tmp/data"
stale_sync_days: 14
critical_oversell_qty: 100
read_timeout_ms: 3000
write_timeout_ms: 6000
idle_timeout_ms: 60000
shutdown_timeout_ms: 5000
`
	if err := os.WriteFile(filepath.Join(dir, "custom.yml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	viper.AddConfigPath(dir)
	Load([]string{"cmd", "server", "custom"})

	if cfg.Name != "test-svc" {
		t.Errorf("expected name=test-svc, got %s", cfg.Name)
	}
	if cfg.Port != 9090 {
		t.Errorf("expected port=9090, got %d", cfg.Port)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("expected debug, got %s", cfg.LogLevel)
	}
	if cfg.DataDir != "/tmp/data" {
		t.Errorf("expected /tmp/data, got %s", cfg.DataDir)
	}
	if cfg.StaleSyncDays != 14 {
		t.Errorf("expected 14, got %d", cfg.StaleSyncDays)
	}
	if cfg.ReadTimeoutMs != 3000 {
		t.Errorf("expected 3000, got %d", cfg.ReadTimeoutMs)
	}
}

func TestNewConfig_AppendsModule(t *testing.T) {
	resetViper()
	Load([]string{"cmd", "server"})
	c1 := NewConfig("server")
	if c1.Name != "stylekart-server" {
		t.Errorf("expected stylekart-server, got %s", c1.Name)
	}
	c2 := NewConfig("reconciler")
	if c2.Name != "stylekart-reconciler" {
		t.Errorf("expected stylekart-reconciler, got %s (global mutated?)", c2.Name)
	}
}

func TestNewConfig_EmptyModule(t *testing.T) {
	resetViper()
	Load([]string{"cmd", "server"})
	c := NewConfig("")
	if c.Name != "stylekart" {
		t.Errorf("expected stylekart, got %s", c.Name)
	}
}

func TestValidate_Valid(t *testing.T) {
	c := &Configuration{Port: 8080, DataDir: "testdata", StaleSyncDays: 7, CriticalOversellQty: 50}
	if err := c.Validate(); err != nil {
		t.Errorf("valid config should not error: %v", err)
	}
}

func TestValidate_InvalidPort(t *testing.T) {
	c := &Configuration{Port: 0, DataDir: "testdata", StaleSyncDays: 7, CriticalOversellQty: 50}
	if err := c.Validate(); err == nil {
		t.Error("expected error for port=0")
	}
}

func TestValidate_EmptyDataDir(t *testing.T) {
	c := &Configuration{Port: 8080, DataDir: "", StaleSyncDays: 7, CriticalOversellQty: 50}
	if err := c.Validate(); err == nil {
		t.Error("expected error for empty data_dir")
	}
}

func TestValidate_InvalidStaleDays(t *testing.T) {
	c := &Configuration{Port: 8080, DataDir: "x", StaleSyncDays: 0, CriticalOversellQty: 50}
	if err := c.Validate(); err == nil {
		t.Error("expected error for stale_sync_days=0")
	}
}

func TestValidate_InvalidOversell(t *testing.T) {
	c := &Configuration{Port: 8080, DataDir: "x", StaleSyncDays: 7, CriticalOversellQty: 0}
	if err := c.Validate(); err == nil {
		t.Error("expected error for critical_oversell_qty=0")
	}
}

func TestAddr(t *testing.T) {
	c := &Configuration{Port: 9090}
	if c.Addr() != ":9090" {
		t.Errorf("expected :9090, got %s", c.Addr())
	}
}

func TestReadTimeout(t *testing.T) {
	c := &Configuration{ReadTimeoutMs: 5000}
	if c.ReadTimeout() != 5*time.Second {
		t.Errorf("expected 5s, got %v", c.ReadTimeout())
	}
}

func TestWriteTimeout(t *testing.T) {
	c := &Configuration{WriteTimeoutMs: 10000}
	if c.WriteTimeout() != 10*time.Second {
		t.Errorf("expected 10s, got %v", c.WriteTimeout())
	}
}

func TestIdleTimeout(t *testing.T) {
	c := &Configuration{IdleTimeoutMs: 120000}
	if c.IdleTimeout() != 120*time.Second {
		t.Errorf("expected 120s, got %v", c.IdleTimeout())
	}
}

func TestShutdownTimeout(t *testing.T) {
	c := &Configuration{ShutdownTimeoutMs: 15000}
	if c.ShutdownTimeout() != 15*time.Second {
		t.Errorf("expected 15s, got %v", c.ShutdownTimeout())
	}
}

func TestStaleSyncThreshold(t *testing.T) {
	c := &Configuration{StaleSyncDays: 7}
	if c.StaleSyncThreshold() != 7*24*time.Hour {
		t.Errorf("expected 7 days, got %v", c.StaleSyncThreshold())
	}
}
