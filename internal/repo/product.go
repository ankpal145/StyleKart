package repo

import (
	"context"
	"sync"

	"github.com/stylekart/inventory-system/pkg/models"
)

type ProductRepo interface {
	Upsert(ctx context.Context, p models.Product) error
	Get(ctx context.Context, skCode string) (models.Product, error)
	All(ctx context.Context) ([]models.Product, error)
	Count(ctx context.Context) (int, error)
}

type memProductRepo struct {
	mu    sync.RWMutex
	items map[string]models.Product
}

func NewMemProductRepo() ProductRepo {
	return &memProductRepo{items: make(map[string]models.Product)}
}

func (r *memProductRepo) Upsert(_ context.Context, p models.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[p.SKCode] = p
	return nil
}

func (r *memProductRepo) Get(_ context.Context, skCode string) (models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.items[skCode]
	if !ok {
		return models.Product{}, ErrNotFound
	}
	return p, nil
}

func (r *memProductRepo) All(_ context.Context) ([]models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Product, 0, len(r.items))
	for _, p := range r.items {
		out = append(out, p)
	}
	return out, nil
}

func (r *memProductRepo) Count(_ context.Context) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items), nil
}
