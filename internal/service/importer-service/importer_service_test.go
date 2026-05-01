package importer

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stylekart/inventory-system/pkg/models"
)

func writeTempCSV(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func newTestService() ImporterService {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	return NewImporterService(logger)
}

func TestLoadProducts_Valid(t *testing.T) {
	csv := "sk_code,name,category,fabric,color,size,mrp,selling_price,cost_price,status,description,hsn,weight\n" +
		"SK-001,Shirt,Topwear,Cotton,Blue,M,500,400,100,Active,Good shirt,1234,0.3\n"
	path := writeTempCSV(t, "products.csv", csv)

	svc := newTestService()
	products, err := svc.LoadProducts(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}
	p := products[0]
	if p.SKCode != "SK-001" {
		t.Errorf("SKCode = %q, want SK-001", p.SKCode)
	}
	if p.Name != "Shirt" {
		t.Errorf("Name = %q, want Shirt", p.Name)
	}
	if p.MRP != 500 {
		t.Errorf("MRP = %f, want 500", p.MRP)
	}
	if p.SellingPrice != 400 {
		t.Errorf("SellingPrice = %f, want 400", p.SellingPrice)
	}
	if p.CostPrice != 100 {
		t.Errorf("CostPrice = %f, want 100", p.CostPrice)
	}
	if p.Status != "Active" {
		t.Errorf("Status = %q, want Active", p.Status)
	}
}

func TestLoadProducts_MissingFile(t *testing.T) {
	svc := newTestService()
	_, err := svc.LoadProducts("/tmp/does_not_exist_12345.csv")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestLoadMappings_FullyMapped(t *testing.T) {
	csv := "sk_code,wh_code,myntra_code,ajio_code,last_updated\n" +
		"SK-001,WH-001,MYN-001,AJ-001,2025-01-01\n"
	path := writeTempCSV(t, "mappings.csv", csv)

	svc := newTestService()
	mappings, err := svc.LoadMappings(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mappings) != 1 {
		t.Fatalf("expected 1 mapping, got %d", len(mappings))
	}
	if mappings[0].Status != models.MappingStatusMapped {
		t.Errorf("Status = %q, want %q", mappings[0].Status, models.MappingStatusMapped)
	}
}

func TestLoadMappings_Partial(t *testing.T) {
	csv := "sk_code,wh_code,myntra_code,ajio_code,last_updated\n" +
		"SK-002,WH-002,,,2025-01-01\n"
	path := writeTempCSV(t, "mappings.csv", csv)

	svc := newTestService()
	mappings, err := svc.LoadMappings(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mappings[0].Status != models.MappingStatusPartial {
		t.Errorf("Status = %q, want %q", mappings[0].Status, models.MappingStatusPartial)
	}
}

func TestLoadMappings_Unmapped(t *testing.T) {
	csv := "sk_code,wh_code,myntra_code,ajio_code,last_updated\n" +
		"SK-003,,,,2025-01-01\n"
	path := writeTempCSV(t, "mappings.csv", csv)

	svc := newTestService()
	mappings, err := svc.LoadMappings(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mappings[0].Status != models.MappingStatusUnmapped {
		t.Errorf("Status = %q, want %q", mappings[0].Status, models.MappingStatusUnmapped)
	}
}

func TestLoadInventory_FallbackTotalListed(t *testing.T) {
	csv := "sk_code,warehouse_qty,shopify_qty,myntra_qty,ajio_qty,total_listed,notes,last_sync\n" +
		"SK-001,50,10,20,30,0,test note,2025-01-01\n"
	path := writeTempCSV(t, "inventory.csv", csv)

	svc := newTestService()
	snaps, err := svc.LoadInventory(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snaps[0].TotalListed != 60 {
		t.Errorf("TotalListed = %d, want 60 (10+20+30 fallback)", snaps[0].TotalListed)
	}
}

func TestLoadInventory_ExplicitTotalListed(t *testing.T) {
	csv := "sk_code,warehouse_qty,shopify_qty,myntra_qty,ajio_qty,total_listed,notes,last_sync\n" +
		"SK-001,50,10,20,30,99,,2025-01-01\n"
	path := writeTempCSV(t, "inventory.csv", csv)

	svc := newTestService()
	snaps, err := svc.LoadInventory(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snaps[0].TotalListed != 99 {
		t.Errorf("TotalListed = %d, want 99", snaps[0].TotalListed)
	}
}
