package mapping

import (
	"context"

	"github.com/stylekart/inventory-system/pkg/models"
)

type MappingService interface {
	Resolve(ctx context.Context, skCode string) (models.SKUMapping, error)
	ResolveByExternal(ctx context.Context, channel models.Channel, externalCode string) (models.SKUMapping, error)
	Coverage(ctx context.Context) (models.MappingCoverage, error)
	UnmappedSKUs(ctx context.Context) ([]string, error)
}
