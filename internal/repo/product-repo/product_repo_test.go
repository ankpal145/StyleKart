package productrepo

import (
	"context"
	"errors"
	"testing"

	"github.com/stylekart/inventory-system/internal/constants"
	"github.com/stylekart/inventory-system/pkg/models"
)

func TestUpsertAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemProductRepo()

	p := models.Product{
		SKCode:   "SK-001",
		Name:     "Blue Kurta",
		Category: "Ethnic",
		Color:    "Blue",
		Size:     "M",
		MRP:      999.0,
	}
	if err := repo.Upsert(ctx, p); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	got, err := repo.Get(ctx, "SK-001")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.SKCode != p.SKCode {
		t.Errorf("SKCode = %q, want %q", got.SKCode, p.SKCode)
	}
	if got.Name != p.Name {
		t.Errorf("Name = %q, want %q", got.Name, p.Name)
	}
	if got.Category != p.Category {
		t.Errorf("Category = %q, want %q", got.Category, p.Category)
	}
	if got.Color != p.Color {
		t.Errorf("Color = %q, want %q", got.Color, p.Color)
	}
	if got.Size != p.Size {
		t.Errorf("Size = %q, want %q", got.Size, p.Size)
	}
	if got.MRP != p.MRP {
		t.Errorf("MRP = %f, want %f", got.MRP, p.MRP)
	}
}

func TestGet_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewMemProductRepo()

	_, err := repo.Get(ctx, "NONEXISTENT")
	if err == nil {
		t.Fatal("expected error for non-existent key, got nil")
	}
	if !errors.Is(err, constants.ErrNotFound) {
		t.Errorf("err = %v, want %v", err, constants.ErrNotFound)
	}
}

func TestAll_Empty(t *testing.T) {
	ctx := context.Background()
	repo := NewMemProductRepo()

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
	repo := NewMemProductRepo()

	for _, code := range []string{"SK-001", "SK-002", "SK-003"} {
		if err := repo.Upsert(ctx, models.Product{SKCode: code, Name: "Item " + code}); err != nil {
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
	repo := NewMemProductRepo()

	for _, code := range []string{"SK-001", "SK-002"} {
		if err := repo.Upsert(ctx, models.Product{SKCode: code}); err != nil {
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

func TestUpsert_Overwrite(t *testing.T) {
	ctx := context.Background()
	repo := NewMemProductRepo()

	if err := repo.Upsert(ctx, models.Product{SKCode: "SK-001", Name: "Original"}); err != nil {
		t.Fatalf("first Upsert failed: %v", err)
	}
	if err := repo.Upsert(ctx, models.Product{SKCode: "SK-001", Name: "Updated"}); err != nil {
		t.Fatalf("second Upsert failed: %v", err)
	}

	got, err := repo.Get(ctx, "SK-001")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Name != "Updated" {
		t.Errorf("Name = %q, want %q", got.Name, "Updated")
	}
}
