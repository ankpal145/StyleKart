package inventoryrepo

import (
	"context"
	"errors"
	"testing"

	"github.com/stylekart/inventory-system/internal/constants"
	"github.com/stylekart/inventory-system/pkg/models"
)

func TestUpsertAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemInventoryRepo()

	snap := models.InventorySnapshot{
		SKCode:       "SK-001",
		WarehouseQty: 50,
		TotalListed:  30,
		Notes:        "initial stock",
	}
	if err := repo.Upsert(ctx, snap); err != nil {
		t.Fatalf("Upsert failed: %v", err)
	}

	got, err := repo.Get(ctx, "SK-001")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.SKCode != snap.SKCode {
		t.Errorf("SKCode = %q, want %q", got.SKCode, snap.SKCode)
	}
	if got.WarehouseQty != snap.WarehouseQty {
		t.Errorf("WarehouseQty = %d, want %d", got.WarehouseQty, snap.WarehouseQty)
	}
	if got.TotalListed != snap.TotalListed {
		t.Errorf("TotalListed = %d, want %d", got.TotalListed, snap.TotalListed)
	}
	if got.Notes != snap.Notes {
		t.Errorf("Notes = %q, want %q", got.Notes, snap.Notes)
	}
}

func TestGet_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewMemInventoryRepo()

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
	repo := NewMemInventoryRepo()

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
	repo := NewMemInventoryRepo()

	for _, code := range []string{"SK-001", "SK-002", "SK-003"} {
		if err := repo.Upsert(ctx, models.InventorySnapshot{SKCode: code, WarehouseQty: 10}); err != nil {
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
	repo := NewMemInventoryRepo()

	for _, code := range []string{"SK-001", "SK-002"} {
		if err := repo.Upsert(ctx, models.InventorySnapshot{SKCode: code}); err != nil {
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
	repo := NewMemInventoryRepo()

	if err := repo.Upsert(ctx, models.InventorySnapshot{SKCode: "SK-001", WarehouseQty: 100}); err != nil {
		t.Fatalf("first Upsert failed: %v", err)
	}
	if err := repo.Upsert(ctx, models.InventorySnapshot{SKCode: "SK-001", WarehouseQty: 200}); err != nil {
		t.Fatalf("second Upsert failed: %v", err)
	}

	got, err := repo.Get(ctx, "SK-001")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.WarehouseQty != 200 {
		t.Errorf("WarehouseQty = %d, want 200", got.WarehouseQty)
	}
}
