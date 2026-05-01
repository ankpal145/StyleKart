package mapping

import (
	"testing"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"
)

func setupService(t *testing.T, products []models.Product, mappings []models.SKUMapping) *Service {
	t.Helper()
	pr := repo.NewMemProductRepo()
	mr := repo.NewMemMappingRepo()
	for _, p := range products {
		pr.Upsert(p)
	}
	for _, m := range mappings {
		mr.Upsert(m)
	}
	return NewService(mr, pr)
}

func TestCoverageAllMapped(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-001", Name: "Product A"},
		{SKCode: "SK-002", Name: "Product B"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-001", AjioCode: "AJ-001", Status: models.MappingStatusMapped},
		{SKCode: "SK-002", WHCode: "WH-002", MyntraCode: "MYN-002", AjioCode: "AJ-002", Status: models.MappingStatusMapped},
	}

	svc := setupService(t, products, mappings)
	cov := svc.Coverage()

	if cov.Total != 2 {
		t.Errorf("expected total=2, got %d", cov.Total)
	}
	if cov.Mapped != 2 {
		t.Errorf("expected mapped=2, got %d", cov.Mapped)
	}
	if cov.Partial != 0 || cov.Unmapped != 0 {
		t.Errorf("expected no partial/unmapped, got partial=%d unmapped=%d", cov.Partial, cov.Unmapped)
	}
	if len(cov.Gaps) != 0 {
		t.Errorf("expected no gaps, got %d", len(cov.Gaps))
	}
}

func TestCoveragePartialAndUnmapped(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-001", Name: "Fully Mapped"},
		{SKCode: "SK-002", Name: "Partial - no Ajio"},
		{SKCode: "SK-003", Name: "No Mapping Entry"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-001", AjioCode: "AJ-001", Status: models.MappingStatusMapped},
		{SKCode: "SK-002", WHCode: "WH-002", MyntraCode: "MYN-002", AjioCode: "", Status: models.MappingStatusPartial},
	}

	svc := setupService(t, products, mappings)
	cov := svc.Coverage()

	if cov.Total != 3 {
		t.Errorf("expected total=3, got %d", cov.Total)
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
	if len(cov.Gaps) != 2 {
		t.Fatalf("expected 2 gaps, got %d", len(cov.Gaps))
	}
}

func TestResolveByExternalMyntra(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-001"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "MYN-12345", AjioCode: "AJ-001"},
	}

	svc := setupService(t, products, mappings)

	m, ok := svc.ResolveByExternal(models.ChannelMyntra, "MYN-12345")
	if !ok {
		t.Fatal("expected to resolve MYN-12345 to SK-001")
	}
	if m.SKCode != "SK-001" {
		t.Errorf("expected SK-001, got %s", m.SKCode)
	}
}

func TestResolveByExternalNotFound(t *testing.T) {
	svc := setupService(t, nil, nil)

	_, ok := svc.ResolveByExternal(models.ChannelMyntra, "MYN-NONEXIST")
	if ok {
		t.Error("expected not found for nonexistent external code")
	}
}

func TestUnmappedSKUs(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-001"},
		{SKCode: "SK-002"},
		{SKCode: "SK-003"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-001", WHCode: "WH-001"},
	}

	svc := setupService(t, products, mappings)
	unmapped := svc.UnmappedSKUs()

	if len(unmapped) != 2 {
		t.Errorf("expected 2 unmapped SKUs, got %d: %v", len(unmapped), unmapped)
	}
}

func TestCoverageGapsShowMissingChannels(t *testing.T) {
	products := []models.Product{
		{SKCode: "SK-001"},
	}
	mappings := []models.SKUMapping{
		{SKCode: "SK-001", WHCode: "WH-001", MyntraCode: "", AjioCode: ""},
	}

	svc := setupService(t, products, mappings)
	cov := svc.Coverage()

	if len(cov.Gaps) != 1 {
		t.Fatalf("expected 1 gap, got %d", len(cov.Gaps))
	}

	gap := cov.Gaps[0]
	if gap.SKCode != "SK-001" {
		t.Errorf("expected gap for SK-001, got %s", gap.SKCode)
	}
	if len(gap.MissingChannel) != 2 {
		t.Errorf("expected 2 missing channels, got %d: %v", len(gap.MissingChannel), gap.MissingChannel)
	}
}
