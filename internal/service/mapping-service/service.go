package mapping

import (
	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"
)

// Service provides canonical SKU resolution and mapping analytics.
type Service struct {
	mappings repo.MappingRepo
	products repo.ProductRepo
}

func NewService(mappings repo.MappingRepo, products repo.ProductRepo) *Service {
	return &Service{mappings: mappings, products: products}
}

// Resolve returns the canonical SKU mapping for a given sk_code, if one exists.
func (s *Service) Resolve(skCode string) (models.SKUMapping, bool) {
	return s.mappings.Get(skCode)
}

// ResolveByExternal looks up the canonical SKU from a marketplace-specific code.
func (s *Service) ResolveByExternal(channel models.Channel, externalCode string) (models.SKUMapping, bool) {
	return s.mappings.GetByExternalCode(channel, externalCode)
}

// Coverage computes aggregate mapping completeness across the full catalog.
func (s *Service) Coverage() models.MappingCoverage {
	allProducts := s.products.All()
	allMappings := s.mappings.All()

	mappingLookup := make(map[string]models.SKUMapping, len(allMappings))
	for _, m := range allMappings {
		mappingLookup[m.SKCode] = m
	}

	cov := models.MappingCoverage{}
	cov.Total = len(allProducts)

	for _, p := range allProducts {
		m, exists := mappingLookup[p.SKCode]
		if !exists {
			cov.Unmapped++
			cov.Gaps = append(cov.Gaps, models.MappingGap{
				SKCode:         p.SKCode,
				MissingChannel: []models.Channel{models.ChannelShopify, models.ChannelMyntra, models.ChannelAjio},
			})
			continue
		}

		var missing []models.Channel
		if m.WHCode == "" {
			missing = append(missing, models.ChannelShopify)
		}
		if m.MyntraCode == "" {
			missing = append(missing, models.ChannelMyntra)
		}
		if m.AjioCode == "" {
			missing = append(missing, models.ChannelAjio)
		}

		switch len(missing) {
		case 0:
			cov.Mapped++
		default:
			cov.Partial++
			cov.Gaps = append(cov.Gaps, models.MappingGap{
				SKCode:         p.SKCode,
				MissingChannel: missing,
			})
		}
	}

	return cov
}

// UnmappedSKUs returns all product SK-codes that have no mapping entry at all.
func (s *Service) UnmappedSKUs() []string {
	allProducts := s.products.All()
	var unmapped []string
	for _, p := range allProducts {
		if _, ok := s.mappings.Get(p.SKCode); !ok {
			unmapped = append(unmapped, p.SKCode)
		}
	}
	return unmapped
}

// PartialSKUs returns all SK-codes whose mapping is incomplete.
func (s *Service) PartialSKUs() []string {
	var partial []string
	for _, m := range s.mappings.All() {
		if m.Status == models.MappingStatusPartial {
			partial = append(partial, m.SKCode)
		}
		if m.WHCode == "" || m.MyntraCode == "" || m.AjioCode == "" {
			if m.Status != models.MappingStatusPartial {
				partial = append(partial, m.SKCode)
			}
		}
	}
	return partial
}
