package alerter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stylekart/inventory-system/config"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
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

func sampleReport() models.ReconciliationReport {
	return models.ReconciliationReport{
		RunID:     "RUN-1",
		RunAt:     time.Now(),
		TotalSKUs: 3,
		Issues: []models.ReconciliationIssue{
			{ID: "ISS-1", SKCode: "SK-A", Type: models.IssueOversellRisk, Severity: models.SeverityCritical, Delta: 100},
			{ID: "ISS-2", SKCode: "SK-B", Type: models.IssueOversellRisk, Severity: models.SeverityHigh, Delta: 10},
			{ID: "ISS-3", SKCode: "SK-C", Type: models.IssueStaleSync, Severity: models.SeverityLow},
		},
		Summary: models.ReportSummary{TotalOversellUnits: 110},
	}
}

func TestSendCritical_DisabledWebhook(t *testing.T) {
	a := NewWebhookAlerter(Config{WebhookURL: "", MinSeverity: models.SeverityCritical}, testLogger(t))
	if err := a.SendCritical(context.Background(), sampleReport()); err != nil {
		t.Errorf("disabled webhook should be no-op, got: %v", err)
	}
}

func TestSendCritical_FiltersBelowThreshold(t *testing.T) {
	var received webhookPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	a := NewWebhookAlerter(Config{WebhookURL: srv.URL, MinSeverity: models.SeverityCritical}, testLogger(t))
	if err := a.SendCritical(context.Background(), sampleReport()); err != nil {
		t.Fatal(err)
	}

	if received.AlertCount != 1 {
		t.Errorf("expected only 1 critical issue, got %d", received.AlertCount)
	}
	if received.Issues[0].SKCode != "SK-A" {
		t.Errorf("expected SK-A, got %s", received.Issues[0].SKCode)
	}
}

func TestSendCritical_HighSeverityThreshold(t *testing.T) {
	var received webhookPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	a := NewWebhookAlerter(Config{WebhookURL: srv.URL, MinSeverity: models.SeverityHigh}, testLogger(t))
	if err := a.SendCritical(context.Background(), sampleReport()); err != nil {
		t.Fatal(err)
	}

	if received.AlertCount != 2 {
		t.Errorf("expected 2 issues at high+critical, got %d", received.AlertCount)
	}
}

func TestSendCritical_NoMatchingIssues(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	report := models.ReconciliationReport{
		Issues: []models.ReconciliationIssue{
			{ID: "ISS-1", Severity: models.SeverityLow},
		},
	}

	a := NewWebhookAlerter(Config{WebhookURL: srv.URL, MinSeverity: models.SeverityCritical}, testLogger(t))
	if err := a.SendCritical(context.Background(), report); err != nil {
		t.Fatal(err)
	}

	if called {
		t.Error("webhook should not be called when no issues match severity threshold")
	}
}

func TestSendCritical_WebhookErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	a := NewWebhookAlerter(Config{WebhookURL: srv.URL, MinSeverity: models.SeverityCritical}, testLogger(t))
	err := a.SendCritical(context.Background(), sampleReport())
	if err == nil {
		t.Error("expected error for 500 response")
	}
}

func TestSendCritical_NetworkError(t *testing.T) {
	a := NewWebhookAlerter(Config{
		WebhookURL: "http://127.0.0.1:1", MinSeverity: models.SeverityCritical, HTTPTimeout: 100 * time.Millisecond,
	}, testLogger(t))
	err := a.SendCritical(context.Background(), sampleReport())
	if err == nil {
		t.Error("expected error for unreachable webhook")
	}
}

func TestSeverityRank(t *testing.T) {
	cases := []struct {
		sev  models.IssueSeverity
		rank int
	}{
		{models.SeverityCritical, 4},
		{models.SeverityHigh, 3},
		{models.SeverityMedium, 2},
		{models.SeverityLow, 1},
		{models.IssueSeverity("unknown"), 0},
	}
	for _, c := range cases {
		if got := severityRank(c.sev); got != c.rank {
			t.Errorf("severity %s: expected rank %d, got %d", c.sev, c.rank, got)
		}
	}
}
