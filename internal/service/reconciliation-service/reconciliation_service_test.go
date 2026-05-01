package reconciliation

import (
	"context"
	"log/slog"
	"testing"
	"time"

	inventoryrepo "github.com/stylekart/inventory-system/internal/repo/inventory-repo"
	issuerepo "github.com/stylekart/inventory-system/internal/repo/issue-repo"
	mappingrepo "github.com/stylekart/inventory-system/internal/repo/mapping-repo"
	productrepo "github.com/stylekart/inventory-system/internal/repo/product-repo"
	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	validation "github.com/stylekart/inventory-system/internal/service/validation-service"
	"github.com/stylekart/inventory-system/pkg/models"
)

var (
	testLogger = slog.Default()
	testCfg    = ReconcilerConfig{StaleSyncThreshold: 7 * 24 * time.Hour, CriticalOversellQty: 50}
)

func setup(t *testing.T, products []models.Product, mappings []models.SKUMapping, snaps []models.InventorySnapshot) ReconciliationService {
	t.Helper()
	ctx := context.Background()
	pr := productrepo.NewMemProductRepo()
	mr := mappingrepo.NewMemMappingRepo()
	ir := inventoryrepo.NewMemInventoryRepo()
	isr := issuerepo.NewMemIssueRepo()
	for _, p := range products {
		_ = pr.Upsert(ctx, p)
	}
	for _, m := range mappings {
		_ = mr.Upsert(ctx, m)
	}
	for _, s := range snaps {
		_ = ir.Upsert(ctx, s)
	}
	mapSvc := mapping.NewMappingService(mr, pr, testLogger)
	valSvc := validation.NewValidationService()
	return NewReconciliationService(pr, mr, ir, isr, mapSvc, valSvc, testLogger, testCfg)
}

func hasIssueType(issues []models.ReconciliationIssue, t models.IssueType) bool {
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

func skuIssues(issues []models.ReconciliationIssue, sku string) []models.ReconciliationIssue {
	var out []models.ReconciliationIssue
	for _, i := range issues {
		if i.SKCode == sku {
			out = append(out, i)
		}
	}
	return out
}

func TestOversellRiskDetection(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-TUN-018", Name: "Green Cotton Tunic", Status: "Active"}},
		[]models.SKUMapping{{SKCode: "SK-TUN-018", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-TUN-018", WarehouseQty: 42, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 56, LastSync: now},
			{Channel: models.ChannelMyntra, Quantity: 45, LastSync: now},
			{Channel: models.ChannelAjio, Quantity: 41, LastSync: now},
		}, TotalListed: 142, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	si := skuIssues(r.Issues, "SK-TUN-018")
	if !hasIssueType(si, models.IssueOversellRisk) {
		t.Fatal("expected OVERSELL_RISK")
	}
	for _, iss := range si {
		if iss.Type == models.IssueOversellRisk {
			if iss.Delta != 100 || iss.Severity != models.SeverityCritical {
				t.Errorf("delta=%d severity=%s", iss.Delta, iss.Severity)
			}
		}
	}
}

func TestOOSButListedDetection(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-DUP-005", Name: "Ivory Dupatta", Status: "Active"}},
		[]models.SKUMapping{{SKCode: "SK-DUP-005", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-DUP-005", WarehouseQty: 0, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 3, LastSync: now},
			{Channel: models.ChannelMyntra, Quantity: 5, LastSync: now},
			{Channel: models.ChannelAjio, Quantity: 2, LastSync: now},
		}, TotalListed: 10, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if countIssueType(skuIssues(r.Issues, "SK-DUP-005"), models.IssueListedWhileOOS) != 3 {
		t.Fatal("expected 3 LISTED_WHILE_OOS")
	}
}

func TestTotalListedMismatch(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-CRO-013", Name: "Crop Top", Status: "Active"}},
		[]models.SKUMapping{{SKCode: "SK-CRO-013", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-CRO-013", WarehouseQty: 40, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 29, LastSync: now},
			{Channel: models.ChannelMyntra, Quantity: 34, LastSync: now},
			{Channel: models.ChannelAjio, Quantity: 29, LastSync: now},
		}, TotalListed: 96, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hasIssueType(skuIssues(r.Issues, "SK-CRO-013"), models.IssueTotalListedMismatch) {
		t.Fatal("expected TOTAL_LISTED_MISMATCH")
	}
}

func TestUnmappedSKUDetection(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-NEW-001", Name: "New", Status: "Active"}},
		nil,
		[]models.InventorySnapshot{{SKCode: "SK-NEW-001", WarehouseQty: 20, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 10, LastSync: now},
		}, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hasIssueType(r.Issues, models.IssueUnmappedSKU) {
		t.Fatal("expected UNMAPPED_SKU")
	}
}

func TestStaleSyncDetection(t *testing.T) {
	ctx := context.Background()
	stale := time.Now().Add(-10 * 24 * time.Hour)
	svc := setup(t,
		[]models.Product{{SKCode: "SK-OLD", Name: "Stale", Status: "Active"}},
		[]models.SKUMapping{{SKCode: "SK-OLD", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-OLD", WarehouseQty: 10, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 5, LastSync: stale},
			{Channel: models.ChannelMyntra, Quantity: 3, LastSync: stale},
			{Channel: models.ChannelAjio, Quantity: 2, LastSync: stale},
		}, TotalListed: 10, SnapshotTime: stale}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if countIssueType(r.Issues, models.IssueStaleSync) != 3 {
		t.Error("expected 3 stale sync issues")
	}
}

func TestHealthyInventoryNoIssues(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-OK", Name: "OK", Status: "Active", CostPrice: 100, MRP: 500, SellingPrice: 400, Description: "Good", HSN: "1234"}},
		[]models.SKUMapping{{SKCode: "SK-OK", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-OK", WarehouseQty: 50, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 20, LastSync: now},
			{Channel: models.ChannelMyntra, Quantity: 15, LastSync: now},
			{Channel: models.ChannelAjio, Quantity: 10, LastSync: now},
		}, TotalListed: 45, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(skuIssues(r.Issues, "SK-OK")) != 0 || len(r.ValidationIssues) != 0 {
		t.Error("expected no issues for healthy product")
	}
}

func TestDiscontinuedButListed(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-DISC", Name: "Disc", Status: "Discontinued"}},
		[]models.SKUMapping{{SKCode: "SK-DISC", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-DISC", WarehouseQty: 0, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelMyntra, Quantity: 5, LastSync: now},
		}, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hasIssueType(r.Issues, models.IssueListedWhileOOS) {
		t.Fatal("expected LISTED_WHILE_OOS for discontinued+OOS")
	}
}

func TestUnifiedViewOversellRisk(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-V", Name: "View", Status: "Active"}},
		[]models.SKUMapping{{SKCode: "SK-V", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-V", WarehouseQty: 10, ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 15, LastSync: now},
			{Channel: models.ChannelMyntra, Quantity: 10, LastSync: now},
			{Channel: models.ChannelAjio, Quantity: 5, LastSync: now},
		}, TotalListed: 30, SnapshotTime: now}},
	)
	if _, err := svc.Run(ctx); err != nil {
		t.Fatal(err)
	}
	views, err := svc.BuildUnifiedView(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 1 || views[0].OverSellRisk != 20 {
		t.Errorf("expected 1 view with oversell_risk=20, got %+v", views)
	}
}

func TestOrphanInventoryFlagsUnmapped(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	// Inventory exists for a SKU that has no product master entry
	svc := setup(t, nil, nil,
		[]models.InventorySnapshot{{SKCode: "SK-ORPHAN", WarehouseQty: 10,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: 5, LastSync: now},
			}, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, iss := range r.Issues {
		if iss.SKCode == "SK-ORPHAN" && iss.Type == models.IssueUnmappedSKU {
			found = true
		}
	}
	if !found {
		t.Error("expected UNMAPPED_SKU for orphan inventory row")
	}
}

func TestChannelDataMissing(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	svc := setup(t,
		[]models.Product{{SKCode: "SK-NEG", Name: "Negative Qty", Status: "Active"}},
		[]models.SKUMapping{{SKCode: "SK-NEG", WHCode: "WH", MyntraCode: "MYN", AjioCode: "AJ"}},
		[]models.InventorySnapshot{{SKCode: "SK-NEG", WarehouseQty: 10,
			ChannelStocks: []models.ChannelStock{
				{Channel: models.ChannelShopify, Quantity: -1, LastSync: now},
				{Channel: models.ChannelMyntra, Quantity: 5, LastSync: now},
			}, SnapshotTime: now}},
	)
	r, err := svc.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hasIssueType(r.Issues, models.IssueChannelDataMissing) {
		t.Error("expected CHANNEL_DATA_MISSING for negative quantity")
	}
}

func TestDaysToThreshold(t *testing.T) {
	d := DaysToThreshold(7)
	if d != 7*24*time.Hour {
		t.Errorf("expected 168h, got %v", d)
	}
}

func TestReconcilerConfig_StaleSyncDays(t *testing.T) {
	cfg := ReconcilerConfig{StaleSyncThreshold: 14 * 24 * time.Hour}
	if cfg.StaleSyncDays() != 14 {
		t.Errorf("expected 14, got %d", cfg.StaleSyncDays())
	}
}
