package reconciliation

import (
	"context"
	"time"

	"github.com/stylekart/inventory-system/pkg/models"
)

type ReconciliationService interface {
	Run(ctx context.Context) (models.ReconciliationReport, error)
	BuildUnifiedView(ctx context.Context) ([]models.UnifiedInventoryView, error)
}

type ReconcilerConfig struct {
	StaleSyncThreshold  time.Duration
	CriticalOversellQty int
}

func (cfg ReconcilerConfig) StaleSyncDays() int {
	return int(cfg.StaleSyncThreshold.Hours() / 24)
}

func DaysToThreshold(days int) time.Duration {
	return time.Duration(days) * 24 * time.Hour
}
