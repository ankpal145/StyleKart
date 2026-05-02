package repo

import (
	"context"
	"sync"

	"github.com/stylekart/inventory-system/pkg/models"
)

type IssueRepo interface {
	Clear(ctx context.Context) error
	Add(ctx context.Context, issue models.ReconciliationIssue) error
	All(ctx context.Context) ([]models.ReconciliationIssue, error)
	ByType(ctx context.Context, t models.IssueType) ([]models.ReconciliationIssue, error)
	BySeverity(ctx context.Context, s models.IssueSeverity) ([]models.ReconciliationIssue, error)
	Count(ctx context.Context) (int, error)
}

type memIssueRepo struct {
	mu    sync.RWMutex
	items []models.ReconciliationIssue
}

func NewMemIssueRepo() IssueRepo {
	return &memIssueRepo{}
}

func (r *memIssueRepo) Clear(_ context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = nil
	return nil
}

func (r *memIssueRepo) Add(_ context.Context, issue models.ReconciliationIssue) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, issue)
	return nil
}

func (r *memIssueRepo) All(_ context.Context) ([]models.ReconciliationIssue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cp := make([]models.ReconciliationIssue, len(r.items))
	copy(cp, r.items)
	return cp, nil
}

func (r *memIssueRepo) ByType(_ context.Context, t models.IssueType) ([]models.ReconciliationIssue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []models.ReconciliationIssue
	for _, i := range r.items {
		if i.Type == t {
			out = append(out, i)
		}
	}
	return out, nil
}

func (r *memIssueRepo) BySeverity(_ context.Context, s models.IssueSeverity) ([]models.ReconciliationIssue, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []models.ReconciliationIssue
	for _, i := range r.items {
		if i.Severity == s {
			out = append(out, i)
		}
	}
	return out, nil
}

func (r *memIssueRepo) Count(_ context.Context) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items), nil
}
