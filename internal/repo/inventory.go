package repo

import (
	"context"
	"sync"

	"github.com/stylekart/inventory-system/pkg/models"
)

type InventoryRepo interface {
	Upsert(ctx context.Context, s models.InventorySnapshot) error
	Get(ctx context.Context, skCode string) (models.InventorySnapshot, error)
	All(ctx context.Context) ([]models.InventorySnapshot, error)
	Count(ctx context.Context) (int, error)
}

type memInventoryRepo struct {
	mu    sync.RWMutex
	items map[string]models.InventorySnapshot
}

func NewMemInventoryRepo() InventoryRepo {
	return &memInventoryRepo{items: make(map[string]models.InventorySnapshot)}
}

func (r *memInventoryRepo) Upsert(_ context.Context, s models.InventorySnapshot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[s.SKCode] = s
	return nil
}

func (r *memInventoryRepo) Get(_ context.Context, skCode string) (models.InventorySnapshot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.items[skCode]
	if !ok {
		return models.InventorySnapshot{}, ErrNotFound
	}
	return s, nil
}

func (r *memInventoryRepo) All(_ context.Context) ([]models.InventorySnapshot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.InventorySnapshot, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, s)
	}
	return out, nil
}

func (r *memInventoryRepo) Count(_ context.Context) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items), nil
}
