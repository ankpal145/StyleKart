package mapping

import (
	"context"
	"errors"
	"log/slog"

	"github.com/stylekart/inventory-system/internal/constants"
	mappingrepo "github.com/stylekart/inventory-system/internal/repo/mapping-repo"
	productrepo "github.com/stylekart/inventory-system/internal/repo/product-repo"
	"github.com/stylekart/inventory-system/pkg/models"
)

type mappingServiceImpl struct {
	mappings mappingrepo.MappingRepo
	products productrepo.ProductRepo
	logger   *slog.Logger
}

func NewMappingService(mappings mappingrepo.MappingRepo, products productrepo.ProductRepo, logger *slog.Logger) MappingService {
	return &mappingServiceImpl{mappings: mappings, products: products, logger: logger.With("service", "mapping")}
}

func (s *mappingServiceImpl) Resolve(ctx context.Context, skCode string) (models.SKUMapping, error) {
	return s.mappings.Get(ctx, skCode)
}

func (s *mappingServiceImpl) ResolveByExternal(ctx context.Context, channel models.Channel, externalCode string) (models.SKUMapping, error) {
	return s.mappings.GetByExternalCode(ctx, channel, externalCode)
}

func (s *mappingServiceImpl) Coverage(ctx context.Context) (models.MappingCoverage, error) {
	allProducts, err := s.products.All(ctx)
	if err != nil {
		return models.MappingCoverage{}, err
	}
	allMappings, err := s.mappings.All(ctx)
	if err != nil {
		return models.MappingCoverage{}, err
	}

	lookup := make(map[string]models.SKUMapping, len(allMappings))
	for _, m := range allMappings {
		lookup[m.SKCode] = m
	}

	cov := models.MappingCoverage{Total: len(allProducts)}
	for _, p := range allProducts {
		m, exists := lookup[p.SKCode]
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
		if len(missing) == 0 {
			cov.Mapped++
		} else {
			cov.Partial++
			cov.Gaps = append(cov.Gaps, models.MappingGap{SKCode: p.SKCode, MissingChannel: missing})
		}
	}

	s.logger.Debug("coverage computed", "total", cov.Total, "mapped", cov.Mapped, "partial", cov.Partial, "unmapped", cov.Unmapped)
	return cov, nil
}

func (s *mappingServiceImpl) UnmappedSKUs(ctx context.Context) ([]string, error) {
	allProducts, err := s.products.All(ctx)
	if err != nil {
		return nil, err
	}
	var unmapped []string
	for _, p := range allProducts {
		_, err := s.mappings.Get(ctx, p.SKCode)
		if errors.Is(err, constants.ErrNotFound) {
			unmapped = append(unmapped, p.SKCode)
		} else if err != nil {
			return nil, err
		}
	}
	return unmapped, nil
}
