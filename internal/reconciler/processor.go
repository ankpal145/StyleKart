package reconciler

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/internal/service"
	alerter "github.com/stylekart/inventory-system/internal/service/alerter-service"
	importer "github.com/stylekart/inventory-system/internal/service/importer-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
)

type Processor struct {
	repos    *repo.Repos
	services *service.Services
	importer importer.ImporterService
	logger   *logger.Logger
}

func NewProcessor(log *logger.Logger, reconCfg reconciliation.ReconcilerConfig, alertCfg alerter.Config) *Processor {
	repos := repo.NewMemRepos()
	services := service.NewServices(repos, log, reconCfg, alertCfg)
	return &Processor{
		repos: repos, services: services,
		importer: services.Importer, logger: log.With("component", "reconciler"),
	}
}

func (p *Processor) LoadData(ctx context.Context, dataDir string) error {
	products, err := p.importer.LoadProducts(filepath.Join(dataDir, "product_master.csv"))
	if err != nil {
		return fmt.Errorf("load products: %w", err)
	}
	for _, prod := range products {
		if err := p.repos.Product.Upsert(ctx, prod); err != nil {
			return err
		}
	}

	mappings, err := p.importer.LoadMappings(filepath.Join(dataDir, "sku_mapping.csv"))
	if err != nil {
		return fmt.Errorf("load mappings: %w", err)
	}
	for _, m := range mappings {
		if err := p.repos.Mapping.Upsert(ctx, m); err != nil {
			return err
		}
	}

	snapshots, err := p.importer.LoadInventory(filepath.Join(dataDir, "inventory_live.csv"))
	if err != nil {
		return fmt.Errorf("load inventory: %w", err)
	}
	for _, s := range snapshots {
		if err := p.repos.Inventory.Upsert(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

func (p *Processor) Run(ctx context.Context) (models.ReconciliationReport, error) {
	report, err := p.services.Reconciliation.Run(ctx)
	if err != nil {
		return report, err
	}
	if alertErr := p.services.Alerter.SendCritical(ctx, report); alertErr != nil {
		p.logger.WarnWithCtx(ctx, "alert delivery failed (non-fatal)", "error", alertErr.Error())
	}
	return report, nil
}

func (p *Processor) Repos() *repo.Repos { return p.repos }

func (p *Processor) Services() *service.Services { return p.services }
