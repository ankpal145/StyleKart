package mapping

import (
	"context"
	"log/slog"
	"testing"

	mappingrepo "github.com/stylekart/inventory-system/internal/repo/mapping-repo"
	productrepo "github.com/stylekart/inventory-system/internal/repo/product-repo"
	"github.com/stylekart/inventory-system/pkg/models"
)

var testLogger = slog.Default()

func setupService(t *testing.T, products []models.Product, mappings []models.SKUMapping) MappingService {
	t.Helper()
	ctx := context.Background()
	pr := productrepo.NewMemProductRepo()
	mr := mappingrepo.NewMemMappingRepo()
	for _, p := range products {
		_ = pr.Upsert(ctx, p)
	}
	for _, m := range mappings {
		_ = mr.Upsert(ctx, m)
	}
	return NewMappingService(mr, pr, testLogger)
}

func TestCoverageAllMapped(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t,
		[]models.Product{{SKCode: "SK-001", Name: "A"}, {SKCode: "SK-002", Name: "B"}},
		[]models.SKUMapping{
			{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-001", AjioCode: "AJ-001"},
			{SKCode: "SK-002", WHCode: "WH-002", MyntraCode: "MYN-002", AjioCode: "AJ-002"},
		},
	)
	cov, err := svc.Coverage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cov.Mapped != 2 || cov.Partial != 0 || cov.Unmapped != 0 {
		t.Errorf("expected all mapped, got mapped=%d partial=%d unmapped=%d", cov.Mapped, cov.Partial, cov.Unmapped)
	}
}

func TestCoveragePartialAndUnmapped(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t,
		[]models.Product{{SKCode: "SK-001"}, {SKCode: "SK-002"}, {SKCode: "SK-003"}},
		[]models.SKUMapping{
			{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-001", AjioCode: "AJ-001"},
			{SKCode: "SK-002", WHCode: "WH-002", MyntraCode: "MYN-002"},
		},
	)
	cov, err := svc.Coverage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cov.Mapped != 1 {
		t.Errorf("expected mapped=1, got %d", cov.Mapped)
	}
	if cov.Partial != 1 {
		t.Errorf("expected partial=1, got %d", cov.Partial)
	}
	if cov.Unmapped != 1 {
		t.Errorf("expected unmapped=1, got %d", cov.Unmapped)
	}
}

func TestResolveByExternalMyntra(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t,
		[]models.Product{{SKCode: "SK-001"}},
		[]models.SKUMapping{{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-12345", AjioCode: "AJ-001"}},
	)
	m, err := svc.ResolveByExternal(ctx, models.ChannelMyntra, "MYN-12345")
	if err != nil {
		t.Fatal(err)
	}
	if m.SKCode != "SK-001" {
		t.Errorf("expected SK-001, got %s", m.SKCode)
	}
}

func TestResolveByExternalNotFound(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t, nil, nil)
	_, err := svc.ResolveByExternal(ctx, models.ChannelMyntra, "MYN-NONEXIST")
	if err == nil {
		t.Error("expected error for nonexistent code")
	}
}

func TestUnmappedSKUs(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t,
		[]models.Product{{SKCode: "SK-001"}, {SKCode: "SK-002"}, {SKCode: "SK-003"}},
		[]models.SKUMapping{{SKCode: "SK-001", WHCode: "WH-001"}},
	)
	unmapped, err := svc.UnmappedSKUs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(unmapped) != 2 {
		t.Errorf("expected 2 unmapped, got %d", len(unmapped))
	}
}

func TestCoverageGapsShowMissingChannels(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t,
		[]models.Product{{SKCode: "SK-001"}},
		[]models.SKUMapping{{SKCode: "SK-001", WHCode: "WH-001"}},
	)
	cov, err := svc.Coverage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cov.Gaps) != 1 || len(cov.Gaps[0].MissingChannel) != 2 {
		t.Errorf("expected 1 gap with 2 missing channels, got %+v", cov.Gaps)
	}
}

func TestResolve_Found(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t,
		[]models.Product{{SKCode: "SK-001"}},
		[]models.SKUMapping{{SKCode: "SK-001", WHCode: "WH-001"}},
	)
	m, err := svc.Resolve(ctx, "SK-001")
	if err != nil {
		t.Fatal(err)
	}
	if m.WHCode != "WH-001" {
		t.Errorf("expected WH-001, got %s", m.WHCode)
	}
}

func TestResolve_NotFound(t *testing.T) {
	ctx := context.Background()
	svc := setupService(t, nil, nil)
	_, err := svc.Resolve(ctx, "SK-NONEXIST")
	if err == nil {
		t.Error("expected error for nonexistent SK code")
	}
}
