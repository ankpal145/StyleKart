package reconciler

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stylekart/inventory-system/config"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"

	alerter "github.com/stylekart/inventory-system/internal/service/alerter-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
)

func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	cfg := &config.Configuration{LogLevel: "error", Name: "test"}
	log, err := logger.SetupLoggerWithWriter(cfg, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func newTestProcessor(t *testing.T) *Processor {
	t.Helper()
	return NewProcessor(testLogger(t),
		reconciliation.ReconcilerConfig{StaleSyncThreshold: 7 * 24 * time.Hour, CriticalOversellQty: 50},
		alerter.Config{WebhookURL: "", MinSeverity: models.SeverityCritical},
	)
}

func TestLoadData_Valid(t *testing.T) {
	proc := newTestProcessor(t)
	if err := proc.LoadData(context.Background(), "../../testdata"); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestLoadData_MissingDir(t *testing.T) {
	proc := newTestProcessor(t)
	if err := proc.LoadData(context.Background(), "/nonexistent/path"); err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestRun_ProducesReport(t *testing.T) {
	proc := newTestProcessor(t)
	if err := proc.LoadData(context.Background(), "../../testdata"); err != nil {
		t.Fatal(err)
	}

	report, err := proc.Run(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if report.TotalSKUs != 21 {
		t.Errorf("expected 21 SKUs, got %d", report.TotalSKUs)
	}
	if len(report.Issues) == 0 {
		t.Error("expected issues")
	}
}

func TestRepos_NotNil(t *testing.T) {
	if newTestProcessor(t).Repos() == nil {
		t.Error("Repos should not be nil")
	}
}

func TestServices_NotNil(t *testing.T) {
	if newTestProcessor(t).Services() == nil {
		t.Error("Services should not be nil")
	}
}
