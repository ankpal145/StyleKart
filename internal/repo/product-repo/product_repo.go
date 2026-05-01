package productrepo

import (
	"context"
	"github.com/stylekart/inventory-system/pkg/models"
)

type ProductRepo interface {
	Upsert(ctx context.Context, p models.Product) error
	Get(ctx context.Context, skCode string) (models.Product, error)
	All(ctx context.Context) ([]models.Product, error)
	Count(ctx context.Context) (int, error)
}
