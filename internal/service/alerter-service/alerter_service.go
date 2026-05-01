package alerter

import (
	"context"

	"github.com/stylekart/inventory-system/pkg/models"
)

type AlerterService interface {
	SendCritical(ctx context.Context, report models.ReconciliationReport) error
}
