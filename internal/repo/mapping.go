package repo

import (
	"context"
	"sync"

	"github.com/stylekart/inventory-system/pkg/models"
)

type MappingRepo interface {
	Upsert(ctx context.Context, m models.SKUMapping) error
	Get(ctx context.Context, skCode string) (models.SKUMapping, error)
	GetByExternalCode(ctx context.Context, channel models.Channel, code string) (models.SKUMapping, error)
	All(ctx context.Context) ([]models.SKUMapping, error)
	Count(ctx context.Context) (int, error)
}

type memMappingRepo struct {
	mu    sync.RWMutex
	items map[string]models.SKUMapping
}

func NewMemMappingRepo() MappingRepo {
	return &memMappingRepo{items: make(map[string]models.SKUMapping)}
}

func (r *memMappingRepo) Upsert(_ context.Context, m models.SKUMapping) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[m.SKCode] = m
	return nil
}

func (r *memMappingRepo) Get(_ context.Context, skCode string) (models.SKUMapping, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.items[skCode]
	if !ok {
		return models.SKUMapping{}, ErrNotFound
	}
	return m, nil
}

func (r *memMappingRepo) GetByExternalCode(_ context.Context, channel models.Channel, code string) (models.SKUMapping, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, m := range r.items {
		switch channel {
		case models.ChannelMyntra:
			if m.MyntraCode == code {
				return m, nil
			}
		case models.ChannelAjio:
			if m.AjioCode == code {
				return m, nil
			}
		case models.ChannelShopify:
			if m.WHCode == code {
				return m, nil
			}
		}
	}
	return models.SKUMapping{}, ErrNotFound
}

func (r *memMappingRepo) All(_ context.Context) ([]models.SKUMapping, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.SKUMapping, 0, len(r.items))
	for _, m := range r.items {
		out = append(out, m)
	}
	return out, nil
}

func (r *memMappingRepo) Count(_ context.Context) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items), nil
}
