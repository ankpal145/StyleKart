package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"
)

type MappingService interface {
	Resolve(ctx context.Context, skCode string) (models.SKUMapping, error)
	ResolveByExternal(ctx context.Context, channel models.Channel, externalCode string) (models.SKUMapping, error)
	Coverage(ctx context.Context) (models.MappingCoverage, error)
	UnmappedSKUs(ctx context.Context) ([]string, error)
}

type mappingServiceImpl struct {
	mappings repo.MappingRepo
	products repo.ProductRepo
	logger   *slog.Logger
}

func NewMappingService(mappings repo.MappingRepo, products repo.ProductRepo, logger *slog.Logger) MappingService {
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

		switch m.Status {
		case models.MappingStatusMapped:
			cov.Mapped++
		case models.MappingStatusPartial:
			cov.Partial++
			cov.Gaps = append(cov.Gaps, models.MappingGap{SKCode: p.SKCode, MissingChannel: missing})
		case models.MappingStatusUnmapped:
			cov.Unmapped++
			if len(missing) > 0 {
				cov.Gaps = append(cov.Gaps, models.MappingGap{SKCode: p.SKCode, MissingChannel: missing})
			}
		default:
			cov.Partial++
			if len(missing) > 0 {
				cov.Gaps = append(cov.Gaps, models.MappingGap{SKCode: p.SKCode, MissingChannel: missing})
			}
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
		if errors.Is(err, repo.ErrNotFound) {
			unmapped = append(unmapped, p.SKCode)
		} else if err != nil {
			return nil, err
		}
	}
	return unmapped, nil
}
