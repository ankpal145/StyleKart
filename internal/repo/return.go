package repo

import (
	"context"
	"sync"

	"github.com/stylekart/inventory-system/pkg/models"
)

type ReturnRepo interface {
	SetAll(ctx context.Context, rows []models.ChannelReturn) error
	All(ctx context.Context) ([]models.ChannelReturn, error)
}

type memReturnRepo struct {
	mu    sync.RWMutex
	items []models.ChannelReturn
}

func NewMemReturnRepo() ReturnRepo {
	return &memReturnRepo{}
}

func (r *memReturnRepo) SetAll(_ context.Context, rows []models.ChannelReturn) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append([]models.ChannelReturn(nil), rows...)
	return nil
}

func (r *memReturnRepo) All(_ context.Context) ([]models.ChannelReturn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.ChannelReturn, len(r.items))
	copy(out, r.items)
	return out, nil
}
