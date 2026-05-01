package httphandler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stylekart/inventory-system/config"
	inventoryrepo "github.com/stylekart/inventory-system/internal/repo/inventory-repo"
	issuerepo "github.com/stylekart/inventory-system/internal/repo/issue-repo"
	mappingrepo "github.com/stylekart/inventory-system/internal/repo/mapping-repo"
	productrepo "github.com/stylekart/inventory-system/internal/repo/product-repo"
	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
	validation "github.com/stylekart/inventory-system/internal/service/validation-service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
)

func testLogger(t *testing.T) *logger.Logger {
	t.Helper()
	cfg := &config.Configuration{LogLevel: "error", Name: "test"}
	log, err := logger.SetupLoggerWithWriter(cfg, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func setupTestHandler(t *testing.T) HTTPHandler {
	t.Helper()
	ctx := context.Background()
	now := time.Now()

	pr := productrepo.NewMemProductRepo()
	mr := mappingrepo.NewMemMappingRepo()
	ir := inventoryrepo.NewMemInventoryRepo()
	isr := issuerepo.NewMemIssueRepo()

	_ = pr.Upsert(ctx, models.Product{SKCode: "SK-001", Name: "Test Product", Status: "Active",
		CostPrice: 100, MRP: 500, SellingPrice: 400, Description: "Good", HSN: "1234", Category: "Kurta Set"})
	_ = mr.Upsert(ctx, models.SKUMapping{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-001", AjioCode: "AJ-001"})
	_ = ir.Upsert(ctx, models.InventorySnapshot{
		SKCode: "SK-001", WarehouseQty: 50,
		ChannelStocks: []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: 20, LastSync: now},
			{Channel: models.ChannelMyntra, Quantity: 15, LastSync: now},
			{Channel: models.ChannelAjio, Quantity: 10, LastSync: now},
		},
		TotalListed: 45, SnapshotTime: now,
	})

	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	mapSvc := mapping.NewMappingService(mr, pr, log)
	valSvc := validation.NewValidationService()
	reconSvc := reconciliation.NewReconciliationService(pr, mr, ir, isr, mapSvc, valSvc, log,
		reconciliation.ReconcilerConfig{StaleSyncThreshold: 7 * 24 * time.Hour, CriticalOversellQty: 50})
	_, _ = reconSvc.Run(ctx)

	return NewHTTPHandler(testLogger(t), isr, reconSvc, mapSvc)
}

func TestHealth_ReturnsOK(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	h.Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]string
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if body["status"] != "ok" {
		t.Errorf("expected ok, got %s", body["status"])
	}
}

func TestListInventory_All(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/inventory", nil)
	rec := httptest.NewRecorder()
	h.ListInventory(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]json.RawMessage
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if string(body["count"]) != "1" {
		t.Errorf("expected count=1, got %s", body["count"])
	}
}

func TestListInventory_FilterBySKU(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/inventory?sku=SK-001", nil)
	rec := httptest.NewRecorder()
	h.ListInventory(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]json.RawMessage
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if string(body["count"]) != "1" {
		t.Errorf("expected count=1, got %s", body["count"])
	}
}

func TestListInventory_FilterBySKU_NoMatch(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/inventory?sku=SK-NONEXIST", nil)
	rec := httptest.NewRecorder()
	h.ListInventory(rec, req)

	var body map[string]json.RawMessage
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if string(body["count"]) != "0" {
		t.Errorf("expected count=0, got %s", body["count"])
	}
}

func TestListIssues_All(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/reconciliation/issues", nil)
	rec := httptest.NewRecorder()
	h.ListIssues(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListIssues_FilterByType(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/reconciliation/issues?type=STALE_SYNC", nil)
	rec := httptest.NewRecorder()
	h.ListIssues(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestListIssues_FilterBySeverity(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/reconciliation/issues?severity=low", nil)
	rec := httptest.NewRecorder()
	h.ListIssues(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestMappingCoverage_ReturnsJSON(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("GET", "/v1/mappings/coverage", nil)
	rec := httptest.NewRecorder()
	h.MappingCoverage(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body models.MappingCoverage
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Total != 1 {
		t.Errorf("expected total=1, got %d", body.Total)
	}
}

func TestRunReconciliation_ReturnsReport(t *testing.T) {
	h := setupTestHandler(t)
	req := httptest.NewRequest("POST", "/v1/reconciliation/run", nil)
	rec := httptest.NewRecorder()
	h.RunReconciliation(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body models.ReconciliationReport
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.TotalSKUs != 1 {
		t.Errorf("expected 1 SKU, got %d", body.TotalSKUs)
	}
}
