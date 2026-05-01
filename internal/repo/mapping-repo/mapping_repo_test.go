package mappingrepo

import (
	"context"
	"errors"
	"testing"

	"github.com/stylekart/inventory-system/internal/constants"
	"github.com/stylekart/inventory-system/pkg/models"
)

func TestUpsertAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	m := models.SKUMapping{
		SKCode:     "SK-001",
		WHCode:     "WH-001",
		MyntraCode: "MYN-001",
		AjioCode:   "AJ-001",
		Status:     models.MappingStatusMapped,
	}
	if err := repo.Upsert(ctx, m); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	got, err := repo.Get(ctx, "SK-001")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.SKCode != m.SKCode {
		t.Errorf("SKCode = %q, want %q", got.SKCode, m.SKCode)
	}
	if got.WHCode != m.WHCode {
		t.Errorf("WHCode = %q, want %q", got.WHCode, m.WHCode)
	}
	if got.MyntraCode != m.MyntraCode {
		t.Errorf("MyntraCode = %q, want %q", got.MyntraCode, m.MyntraCode)
	}
	if got.AjioCode != m.AjioCode {
		t.Errorf("AjioCode = %q, want %q", got.AjioCode, m.AjioCode)
	}
}

func TestGet_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	_, err := repo.Get(ctx, "NONEXISTENT")
	if err == nil {
		t.Fatal("expected error for non-existent key, got nil")
	}
	if !errors.Is(err, constants.ErrNotFound) {
		t.Errorf("err = %v, want %v", err, constants.ErrNotFound)
	}
}

func TestGetByExternalCode_Myntra(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	m := models.SKUMapping{SKCode: "SK-010", MyntraCode: "MYN-123"}
	if err := repo.Upsert(ctx, m); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	got, err := repo.GetByExternalCode(ctx, models.ChannelMyntra, "MYN-123")
	if err != nil {
		t.Fatalf("GetByExternalCode failed: %v", err)
	}
	if got.SKCode != "SK-010" {
		t.Errorf("SKCode = %q, want %q", got.SKCode, "SK-010")
	}
}

func TestGetByExternalCode_Ajio(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	m := models.SKUMapping{SKCode: "SK-020", AjioCode: "AJ-456"}
	if err := repo.Upsert(ctx, m); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	got, err := repo.GetByExternalCode(ctx, models.ChannelAjio, "AJ-456")
	if err != nil {
		t.Fatalf("GetByExternalCode failed: %v", err)
	}
	if got.SKCode != "SK-020" {
		t.Errorf("SKCode = %q, want %q", got.SKCode, "SK-020")
	}
}

func TestGetByExternalCode_Shopify(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	m := models.SKUMapping{SKCode: "SK-030", WHCode: "WH-789"}
	if err := repo.Upsert(ctx, m); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	got, err := repo.GetByExternalCode(ctx, models.ChannelShopify, "WH-789")
	if err != nil {
		t.Fatalf("GetByExternalCode failed: %v", err)
	}
	if got.SKCode != "SK-030" {
		t.Errorf("SKCode = %q, want %q", got.SKCode, "SK-030")
	}
}

func TestGetByExternalCode_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	_, err := repo.GetByExternalCode(ctx, models.ChannelMyntra, "DOES-NOT-EXIST")
	if err == nil {
		t.Fatal("expected error for non-existent external code, got nil")
	}
	if !errors.Is(err, constants.ErrNotFound) {
		t.Errorf("err = %v, want %v", err, constants.ErrNotFound)
	}
}

func TestAll_Empty(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All failed: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("len(All) = %d, want 0", len(all))
	}
}

func TestAll_Populated(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	for _, code := range []string{"SK-001", "SK-002", "SK-003"} {
		if err := repo.Upsert(ctx, models.SKUMapping{SKCode: code}); err != nil {
			t.Fatalf("Upsert %s failed: %v", code, err)
		}
	}

	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All failed: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("len(All) = %d, want 3", len(all))
	}
}

func TestCount(t *testing.T) {
	ctx := context.Background()
	repo := NewMemMappingRepo()

	for _, code := range []string{"SK-001", "SK-002"} {
		if err := repo.Upsert(ctx, models.SKUMapping{SKCode: code}); err != nil {
			t.Fatalf("Upsert %s failed: %v", code, err)
		}
	}

	n, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if n != 2 {
		t.Errorf("Count = %d, want 2", n)
	}
}
