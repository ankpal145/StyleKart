package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
)

type AlertConfig struct {
	WebhookURL  string
	MinSeverity models.IssueSeverity
	HTTPTimeout time.Duration
}

type Alerter interface {
	SendCritical(ctx context.Context, report models.ReconciliationReport) error
}

type webhookPayload struct {
	RunID         string                       `json:"run_id"`
	RunAt         time.Time                    `json:"run_at"`
	AlertCount    int                          `json:"alert_count"`
	TotalSKUs     int                          `json:"total_skus"`
	OversellUnits int                          `json:"oversell_units"`
	Issues        []models.ReconciliationIssue `json:"issues"`
}

type webhookAlerter struct {
	cfg    AlertConfig
	client *http.Client
	logger *logger.Logger
}

func NewAlerter(cfg AlertConfig, log *logger.Logger) Alerter {
	if cfg.HTTPTimeout == 0 {
		cfg.HTTPTimeout = 10 * time.Second
	}
	return &webhookAlerter{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.HTTPTimeout},
		logger: log.With("service", "alerter"),
	}
}

func (a *webhookAlerter) SendCritical(ctx context.Context, report models.ReconciliationReport) error {
	if a.cfg.WebhookURL == "" {
		a.logger.Debug("alert webhook disabled, skipping")
		return nil
	}

	alertable := filterIssuesBySeverity(report.Issues, a.cfg.MinSeverity)
	if len(alertable) == 0 {
		a.logger.Info("no critical issues to alert", "min_severity", a.cfg.MinSeverity)
		return nil
	}

	payload := webhookPayload{
		RunID:         report.RunID,
		RunAt:         report.RunAt,
		AlertCount:    len(alertable),
		TotalSKUs:     report.TotalSKUs,
		OversellUnits: report.Summary.TotalOversellUnits,
		Issues:        alertable,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal alert payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build alert request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		a.logger.ErrorWithCtx(ctx, "webhook delivery failed",
			"url", a.cfg.WebhookURL, "alert_count", len(alertable), "error", err.Error())
		return fmt.Errorf("post webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		a.logger.ErrorWithCtx(ctx, "webhook returned non-success",
			"status", resp.StatusCode, "alert_count", len(alertable))
		return fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}

	a.logger.InfoWithCtx(ctx, "critical alerts sent",
		"alert_count", len(alertable),
		"oversell_units", report.Summary.TotalOversellUnits,
		"status", resp.StatusCode)
	return nil
}

func filterIssuesBySeverity(issues []models.ReconciliationIssue, minSev models.IssueSeverity) []models.ReconciliationIssue {
	threshold := severityRank(minSev)
	var out []models.ReconciliationIssue
	for _, iss := range issues {
		if severityRank(iss.Severity) >= threshold {
			out = append(out, iss)
		}
	}
	return out
}

func severityRank(s models.IssueSeverity) int {
	switch s {
	case models.SeverityCritical:
		return 4
	case models.SeverityHigh:
		return 3
	case models.SeverityMedium:
		return 2
	case models.SeverityLow:
		return 1
	default:
		return 0
	}
}
