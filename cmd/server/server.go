package server

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/stylekart/inventory-system/config"
	"github.com/stylekart/inventory-system/internal/api"
	"github.com/stylekart/inventory-system/internal/app"
	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/internal/service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
)

func Start(cfg *config.Configuration, log *logger.Logger) error {
	proc := app.NewProcessor(log,
		service.ReconcilerConfig{
			StaleSyncThreshold:  cfg.StaleSyncThreshold(),
			CriticalOversellQty: cfg.CriticalOversellQty,
		},
		service.AlertConfig{
			WebhookURL:  cfg.AlertWebhookURL,
			MinSeverity: models.IssueSeverity(cfg.AlertMinSeverity),
		},
	)

	if err := proc.LoadData(context.Background(), cfg.DataDir); err != nil {
		return err
	}

	report, err := proc.Run(context.Background())
	if err != nil {
		return err
	}
	log.Info("initial reconciliation complete",
		"total_skus", report.TotalSKUs, "issues", len(report.Issues),
		"validation_issues", len(report.ValidationIssues))

	return serve(cfg, log, proc.Services(), proc.Repos().Issue)
}

func serve(cfg *config.Configuration, log *logger.Logger, services *service.Services, issues repo.IssueRepo) error {
	handler := api.NewMux(services, issues, log)

	srv := &http.Server{
		Addr: cfg.Addr(), Handler: handler,
		ReadTimeout: cfg.ReadTimeout(), WriteTimeout: cfg.WriteTimeout(), IdleTimeout: cfg.IdleTimeout(),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("server starting", "addr", cfg.Addr())
		errCh <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout())
	defer cancel()
	log.Info("draining connections", "timeout", cfg.ShutdownTimeout())
	return srv.Shutdown(ctx)
}
