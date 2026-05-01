package inventoryrepo

import (
	"context"
	"github.com/stylekart/inventory-system/pkg/models"
)

type InventoryRepo interface {
	Upsert(ctx context.Context, s models.InventorySnapshot) error
	Get(ctx context.Context, skCode string) (models.InventorySnapshot, error)
	All(ctx context.Context) ([]models.InventorySnapshot, error)
	Count(ctx context.Context) (int, error)
}
