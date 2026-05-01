package reconciler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/stylekart/inventory-system/config"
	reconcilerproc "github.com/stylekart/inventory-system/internal/reconciler"
	alerter "github.com/stylekart/inventory-system/internal/service/alerter-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
)

func Start(cfg *config.Configuration, log *logger.Logger, jsonOut bool) error {
	proc := reconcilerproc.NewProcessor(log,
		reconciliation.ReconcilerConfig{
			StaleSyncThreshold:  cfg.StaleSyncThreshold(),
			CriticalOversellQty: cfg.CriticalOversellQty,
		},
		alerter.Config{
			WebhookURL:  cfg.AlertWebhookURL,
			MinSeverity: models.IssueSeverity(cfg.AlertMinSeverity),
		},
	)

	if cfg.ReconcilerInterval() > 0 {
		return runScheduled(cfg, log, proc, jsonOut)
	}
	return runOnce(cfg, log, proc, jsonOut)
}

func runOnce(cfg *config.Configuration, log *logger.Logger, proc *reconcilerproc.Processor, jsonOut bool) error {
	ctx := context.Background()
	if err := proc.LoadData(ctx, cfg.DataDir); err != nil {
		return err
	}

	report, err := proc.Run(ctx)
	if err != nil {
		return err
	}

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	printReport(&report)
	return nil
}

func runScheduled(cfg *config.Configuration, log *logger.Logger, proc *reconcilerproc.Processor, jsonOut bool) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-quit
		log.Info("scheduler shutdown signal received", "signal", sig.String())
		cancel()
	}()

	if err := proc.LoadData(ctx, cfg.DataDir); err != nil {
		return fmt.Errorf("initial data load: %w", err)
	}

	interval := cfg.ReconcilerInterval()
	log.Info("scheduler started", "interval", interval.String())

	if err := executeRun(ctx, log, proc, jsonOut); err != nil {
		log.Error("initial run failed", "error", err.Error())
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("scheduler stopped cleanly")
			return nil
		case <-ticker.C:
			if err := executeRun(ctx, log, proc, jsonOut); err != nil {
				log.Error("scheduled run failed (continuing)", "error", err.Error())
			}
		}
	}
}

func executeRun(ctx context.Context, log *logger.Logger, proc *reconcilerproc.Processor, jsonOut bool) error {
	start := time.Now()
	report, err := proc.Run(ctx)
	if err != nil {
		return err
	}
	log.Info("scheduled reconciliation complete",
		"run_id", report.RunID,
		"total_skus", report.TotalSKUs,
		"issues", len(report.Issues),
		"oversell_units", report.Summary.TotalOversellUnits,
		"duration_ms", time.Since(start).Milliseconds(),
	)
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}
	return nil
}

func printReport(r *models.ReconciliationReport) {
	fmt.Println("=" + strings.Repeat("=", 79))
	fmt.Printf("  STYLEKART INVENTORY RECONCILIATION REPORT\n")
	fmt.Printf("  Run ID: %s | Time: %s\n", r.RunID, r.RunAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("  Total SKUs analysed: %d\n", r.TotalSKUs)
	fmt.Println("=" + strings.Repeat("=", 79))

	fmt.Println()
	fmt.Println("  SUMMARY")
	fmt.Println("  " + strings.Repeat("-", 40))
	fmt.Printf("  Oversell risks:        %d  (%d units at risk)\n", r.Summary.OversellCount, r.Summary.TotalOversellUnits)
	fmt.Printf("  OOS but still listed:  %d\n", r.Summary.OOSListedCount)
	fmt.Printf("  Unmapped SKUs:         %d\n", r.Summary.UnmappedCount)
	fmt.Printf("  Stale syncs (>7d):     %d\n", r.Summary.StaleCount)
	fmt.Printf("  Total mismatches:      %d\n", r.Summary.MismatchCount)

	if len(r.Issues) > 0 {
		fmt.Println()
		fmt.Println("  RECONCILIATION ISSUES")
		fmt.Println("  " + strings.Repeat("-", 40))
		tw := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
		fmt.Fprintf(tw, "  ID\tSKU\tTYPE\tSEVERITY\tCHANNEL\tDESCRIPTION\n")
		fmt.Fprintf(tw, "  --\t---\t----\t--------\t-------\t-----------\n")
		for _, iss := range r.Issues {
			ch := string(iss.Channel)
			if ch == "" {
				ch = "-"
			}
			desc := iss.Description
			if len(desc) > 60 {
				desc = desc[:57] + "..."
			}
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\t%s\n", iss.ID, iss.SKCode, iss.Type, iss.Severity, ch, desc)
		}
		tw.Flush()
	}

	if len(r.ValidationIssues) > 0 {
		fmt.Println()
		fmt.Println("  DATA QUALITY ISSUES")
		fmt.Println("  " + strings.Repeat("-", 40))
		tw := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
		fmt.Fprintf(tw, "  SKU\tFIELD\tRULE\tDESCRIPTION\n")
		fmt.Fprintf(tw, "  ---\t-----\t----\t-----------\n")
		for _, v := range r.ValidationIssues {
			desc := v.Description
			if len(desc) > 70 {
				desc = desc[:67] + "..."
			}
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", v.SKCode, v.Field, v.Rule, desc)
		}
		tw.Flush()
	}
	fmt.Println()
	fmt.Println("=" + strings.Repeat("=", 79))
}
