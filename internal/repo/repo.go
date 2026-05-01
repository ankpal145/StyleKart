package repo

import (
	"sync"

	"github.com/stylekart/inventory-system/pkg/models"
)

// ProductRepo stores and retrieves products.
type ProductRepo interface {
	Upsert(p models.Product)
	Get(skCode string) (models.Product, bool)
	All() []models.Product
	Count() int
}

// MappingRepo stores and retrieves SKU mappings.
type MappingRepo interface {
	Upsert(m models.SKUMapping)
	Get(skCode string) (models.SKUMapping, bool)
	GetByExternalCode(channel models.Channel, code string) (models.SKUMapping, bool)
	All() []models.SKUMapping
	Count() int
}

// InventoryRepo stores and retrieves inventory snapshots.
type InventoryRepo interface {
	Upsert(s models.InventorySnapshot)
	Get(skCode string) (models.InventorySnapshot, bool)
	All() []models.InventorySnapshot
	Count() int
}

// ReturnRepo stores and retrieves return records.
type ReturnRepo interface {
	Add(r models.ReturnRecord)
	GetBySKU(skCode string) []models.ReturnRecord
	All() []models.ReturnRecord
	Count() int
}

// IssueRepo stores and retrieves reconciliation issues.
type IssueRepo interface {
	Clear()
	Add(issue models.ReconciliationIssue)
	All() []models.ReconciliationIssue
	ByType(t models.IssueType) []models.ReconciliationIssue
	BySeverity(s models.IssueSeverity) []models.ReconciliationIssue
	Count() int
}

// --- In-memory implementations ---

type MemProductRepo struct {
	mu    sync.RWMutex
	items map[string]models.Product
}

func NewMemProductRepo() *MemProductRepo {
	return &MemProductRepo{items: make(map[string]models.Product)}
}

func (r *MemProductRepo) Upsert(p models.Product) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[p.SKCode] = p
}

func (r *MemProductRepo) Get(skCode string) (models.Product, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.items[skCode]
	return p, ok
}

func (r *MemProductRepo) All() []models.Product {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.Product, 0, len(r.items))
	for _, p := range r.items {
		out = append(out, p)
	}
	return out
}

func (r *MemProductRepo) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}

type MemMappingRepo struct {
	mu    sync.RWMutex
	items map[string]models.SKUMapping
}

func NewMemMappingRepo() *MemMappingRepo {
	return &MemMappingRepo{items: make(map[string]models.SKUMapping)}
}

func (r *MemMappingRepo) Upsert(m models.SKUMapping) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[m.SKCode] = m
}

func (r *MemMappingRepo) Get(skCode string) (models.SKUMapping, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.items[skCode]
	return m, ok
}

func (r *MemMappingRepo) GetByExternalCode(channel models.Channel, code string) (models.SKUMapping, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, m := range r.items {
		switch channel {
		case models.ChannelMyntra:
			if m.MyntraCode == code {
				return m, true
			}
		case models.ChannelAjio:
			if m.AjioCode == code {
				return m, true
			}
		case models.ChannelShopify:
			if m.WHCode == code {
				return m, true
			}
		}
	}
	return models.SKUMapping{}, false
}

func (r *MemMappingRepo) All() []models.SKUMapping {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.SKUMapping, 0, len(r.items))
	for _, m := range r.items {
		out = append(out, m)
	}
	return out
}

func (r *MemMappingRepo) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}

type MemInventoryRepo struct {
	mu    sync.RWMutex
	items map[string]models.InventorySnapshot
}

func NewMemInventoryRepo() *MemInventoryRepo {
	return &MemInventoryRepo{items: make(map[string]models.InventorySnapshot)}
}

func (r *MemInventoryRepo) Upsert(s models.InventorySnapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[s.SKCode] = s
}

func (r *MemInventoryRepo) Get(skCode string) (models.InventorySnapshot, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.items[skCode]
	return s, ok
}

func (r *MemInventoryRepo) All() []models.InventorySnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.InventorySnapshot, 0, len(r.items))
	for _, s := range r.items {
		out = append(out, s)
	}
	return out
}

func (r *MemInventoryRepo) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}

type MemReturnRepo struct {
	mu    sync.RWMutex
	items []models.ReturnRecord
}

func NewMemReturnRepo() *MemReturnRepo {
	return &MemReturnRepo{}
}

func (r *MemReturnRepo) Add(rec models.ReturnRecord) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, rec)
}

func (r *MemReturnRepo) GetBySKU(skCode string) []models.ReturnRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []models.ReturnRecord
	for _, rec := range r.items {
		if rec.SKCode == skCode {
			out = append(out, rec)
		}
	}
	return out
}

func (r *MemReturnRepo) All() []models.ReturnRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cp := make([]models.ReturnRecord, len(r.items))
	copy(cp, r.items)
	return cp
}

func (r *MemReturnRepo) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}

type MemIssueRepo struct {
	mu    sync.RWMutex
	items []models.ReconciliationIssue
}

func NewMemIssueRepo() *MemIssueRepo {
	return &MemIssueRepo{}
}

func (r *MemIssueRepo) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = nil
}

func (r *MemIssueRepo) Add(issue models.ReconciliationIssue) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, issue)
}

func (r *MemIssueRepo) All() []models.ReconciliationIssue {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cp := make([]models.ReconciliationIssue, len(r.items))
	copy(cp, r.items)
	return cp
}

func (r *MemIssueRepo) ByType(t models.IssueType) []models.ReconciliationIssue {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []models.ReconciliationIssue
	for _, i := range r.items {
		if i.Type == t {
			out = append(out, i)
		}
	}
	return out
}

func (r *MemIssueRepo) BySeverity(s models.IssueSeverity) []models.ReconciliationIssue {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []models.ReconciliationIssue
	for _, i := range r.items {
		if i.Severity == s {
			out = append(out, i)
		}
	}
	return out
}

func (r *MemIssueRepo) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}
