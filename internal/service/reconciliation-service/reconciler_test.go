package reconciliation

import (
	"testing"
	"time"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"

	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
)

func setupReconciler(t *testing.T, products []models.Product, mappings []models.SKUMapping, snapshots []models.InventorySnapshot) *Reconciler {
	t.Helper()
	pr := repo.NewMemProductRepo()
	mr := repo.NewMemMappingRepo()
	ir := repo.NewMemInventoryRepo()
	isr := repo.NewMemIssueRepo()

	for _, p := range products {
		pr.Upsert(p)
	}
	for _, m := range mappings {
		mr.Upsert(m)
	}
	for _, s := range snapshots {
		ir.Upsert(s)
	}

	mapper := mapping.NewService(mr, pr)
	return NewReconciler(pr, mr, ir, isr, mapper)
}

func containsIssueType(issues []models.ReconciliationIssue, t models.IssueType) bool {
	for _, i := range issues {
		if i.Type == t {
			return true
		}
	}
	return false
}

func countIssueType(issues []models.ReconciliationIssue, t models.IssueType) int {
	n := 0
	for _, i := range issues {
		if i.Type == t {
			n++
		}
	}
	return n
}

func issuesForSKU(issues []models.ReconciliationIssue, sku string) []models.ReconciliationIssue {
	var out []models.ReconciliationIssue
	for _, i := range issues {
		if i.SKCode == sku {
			out = append(out, i)
		}
	}
	return out
}

func TestOversellRiskDetection(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-TUN-018", Name: "Green Cotton Tunic", Status: "Active"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-TUN-018", WHCode: "WH-TUN-018", MyntraCode: "MYN-70018", AjioCode: "AJ-TUN-018", Status: models.MappingStatusMapped},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-TUN-018",
			WarehouseQty: 42,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 56, LastSync: now},
				{Channel: models.ChannelMyntra, Quantity: 45, LastSync: now},
				{Channel: models.ChannelAjio, Quantity: 41, LastSync: now},
			},
			TotalListed:  142,
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	report := rec.Run()

	skuIssues := issuesForSKU(report.Issues, "SK-TUN-018")
	if !containsIssueType(skuIssues, models.IssueOversellRisk) {
		t.Fatalf("expected OVERSELL_RISK for SK-TUN-018, got issues: %+v", skuIssues)
	}

	for _, iss := range skuIssues {
		if iss.Type == models.IssueOversellRisk {
			if iss.Delta != 100 {
				t.Errorf("expected delta=100, got %d", iss.Delta)
			}
			if iss.Severity != models.SeverityCritical {
				t.Errorf("expected critical severity for 100-unit oversell, got %s", iss.Severity)
			}
		}
	}

	if report.Summary.TotalOversellUnits != 100 {
		t.Errorf("expected 100 total oversell units, got %d", report.Summary.TotalOversellUnits)
	}
}

func TestOOSButListedDetection(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-DUP-005", Name: "Ivory Chiffon Dupatta", Status: "Active"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-DUP-005", WHCode: "WH-DUP-005", MyntraCode: "MYN-40015", AjioCode: "AJ-DUP-8805", Status: models.MappingStatusMapped},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-DUP-005",
			WarehouseQty: 0,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 3, LastSync: now},
				{Channel: models.ChannelMyntra, Quantity: 5, LastSync: now},
				{Channel: models.ChannelAjio, Quantity: 2, LastSync: now},
			},
			TotalListed:  10,
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	report := rec.Run()

	skuIssues := issuesForSKU(report.Issues, "SK-DUP-005")
	oosCount := countIssueType(skuIssues, models.IssueListedWhileOOS)
	if oosCount != 3 {
		t.Fatalf("expected 3 LISTED_WHILE_OOS issues (one per channel), got %d", oosCount)
	}

	for _, iss := range skuIssues {
		if iss.Type == models.IssueListedWhileOOS && iss.Severity != models.SeverityCritical {
			t.Errorf("LISTED_WHILE_OOS should be critical, got %s", iss.Severity)
		}
	}
}

func TestTotalListedMismatch(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-CRO-013", Name: "Red Crop Top", Status: "Active"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-CRO-013", WHCode: "WH-CRO-013", MyntraCode: "MYN-92013", AjioCode: "AJ-CRO-9613", Status: models.MappingStatusMapped},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-CRO-013",
			WarehouseQty: 40,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 29, LastSync: now},
				{Channel: models.ChannelMyntra, Quantity: 34, LastSync: now},
				{Channel: models.ChannelAjio, Quantity: 29, LastSync: now},
			},
			TotalListed:  96,
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	report := rec.Run()

	skuIssues := issuesForSKU(report.Issues, "SK-CRO-013")
	if !containsIssueType(skuIssues, models.IssueTotalListedMismatch) {
		t.Fatal("expected TOTAL_LISTED_MISMATCH for SK-CRO-013")
	}

	for _, iss := range skuIssues {
		if iss.Type == models.IssueTotalListedMismatch {
			if iss.Expected != 92 || iss.Actual != 96 {
				t.Errorf("expected mismatch 92 vs 96, got expected=%d actual=%d", iss.Expected, iss.Actual)
			}
		}
	}
}

func TestUnmappedSKUDetection(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-NEW-001", Name: "Brand New Product", Status: "Active"},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-NEW-001",
			WarehouseQty: 20,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 10, LastSync: now},
			},
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, nil, snapshots)
	report := rec.Run()

	if !containsIssueType(report.Issues, models.IssueUnmappedSKU) {
		t.Fatal("expected UNMAPPED_SKU issue for unmapped product")
	}
	if report.Summary.UnmappedCount != 1 {
		t.Errorf("expected unmapped count=1, got %d", report.Summary.UnmappedCount)
	}
}

func TestStaleSyncDetection(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-OLD-001", Name: "Stale Product", Status: "Active"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-OLD-001", WHCode: "WH-OLD-001", MyntraCode: "MYN-OLD", AjioCode: "AJ-OLD", Status: models.MappingStatusMapped},
	}
	staleTime := time.Now().Add(-10 * 24 * time.Hour)
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-OLD-001",
			WarehouseQty: 10,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 5, LastSync: staleTime},
				{Channel: models.ChannelMyntra, Quantity: 3, LastSync: staleTime},
				{Channel: models.ChannelAjio, Quantity: 2, LastSync: staleTime},
			},
			TotalListed:  10,
			SnapshotTime: staleTime,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	report := rec.Run()

	staleCount := countIssueType(report.Issues, models.IssueStaleSync)
	if staleCount != 3 {
		t.Errorf("expected 3 stale sync issues, got %d", staleCount)
	}
}

func TestHealthyInventoryNoIssues(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-OK-001", Name: "Healthy Product", Status: "Active", CostPrice: 100, MRP: 500, SellingPrice: 400, Description: "Good product", HSN: "1234"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-OK-001", WHCode: "WH-OK-001", MyntraCode: "MYN-OK", AjioCode: "AJ-OK", Status: models.MappingStatusMapped},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-OK-001",
			WarehouseQty: 50,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 20, LastSync: now},
				{Channel: models.ChannelMyntra, Quantity: 15, LastSync: now},
				{Channel: models.ChannelAjio, Quantity: 10, LastSync: now},
			},
			TotalListed:  45,
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	report := rec.Run()

	reconIssues := issuesForSKU(report.Issues, "SK-OK-001")
	if len(reconIssues) != 0 {
		t.Errorf("expected no reconciliation issues for healthy product, got %d: %+v", len(reconIssues), reconIssues)
	}

	if len(report.ValidationIssues) != 0 {
		t.Errorf("expected no validation issues, got %d", len(report.ValidationIssues))
	}
}

func TestDiscontinuedButListedIncludesStatusNote(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-DISC-001", Name: "Discontinued Item", Status: "Discontinued"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-DISC-001", WHCode: "WH-DISC-001", MyntraCode: "MYN-DISC", AjioCode: "AJ-DISC", Status: models.MappingStatusMapped},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-DISC-001",
			WarehouseQty: 0,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelMyntra, Quantity: 5, LastSync: now},
			},
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	report := rec.Run()

	for _, iss := range report.Issues {
		if iss.Type == models.IssueListedWhileOOS && iss.SKCode == "SK-DISC-001" {
			if iss.Description == "" {
				t.Error("OOS+Discontinued issue should have a description")
			}
			return
		}
	}
	t.Fatal("expected LISTED_WHILE_OOS for discontinued+OOS product")
}

func TestUnifiedViewContainsOversellRisk(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-VIEW-001", Name: "View Test", Status: "Active"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-VIEW-001", WHCode: "WH-V-001", MyntraCode: "MYN-V", AjioCode: "AJ-V", Status: models.MappingStatusMapped},
	}
	now := time.Now()
	snapshots := []models.InventorySnapshot{
		{
			SKCode:       "SK-VIEW-001",
			WarehouseQty: 10,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 15, LastSync: now},
				{Channel: models.ChannelMyntra, Quantity: 10, LastSync: now},
				{Channel: models.ChannelAjio, Quantity: 5, LastSync: now},
			},
			TotalListed:  30,
			SnapshotTime: now,
		},
	}

	rec := setupReconciler(t, products, mappings, snapshots)
	rec.Run()

	views := rec.BuildUnifiedView()
	if len(views) != 1 {
		t.Fatalf("expected 1 view, got %d", len(views))
	}

	v := views[0]
	if v.OverSellRisk != 20 {
		t.Errorf("expected oversell_risk=20, got %d", v.OverSellRisk)
	}
	if v.TotalListed != 30 {
		t.Errorf("expected total_listed=30, got %d", v.TotalListed)
	}
}
