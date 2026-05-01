package mappingrepo

import (
	"context"
	"github.com/stylekart/inventory-system/pkg/models"
)

type MappingRepo interface {
	Upsert(ctx context.Context, m models.SKUMapping) error
	Get(ctx context.Context, skCode string) (models.SKUMapping, error)
	GetByExternalCode(ctx context.Context, channel models.Channel, code string) (models.SKUMapping, error)
	All(ctx context.Context) ([]models.SKUMapping, error)
	Count(ctx context.Context) (int, error)
}
