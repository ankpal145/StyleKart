package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/internal/service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/models"
)

// Processor orchestrates CSV load into memory and reconciliation + alerts.
type Processor struct {
	repos    *repo.Repos
	services *service.Services
	importer service.Importer
	log      *logger.Logger
}

func NewProcessor(log *logger.Logger, reconCfg service.ReconcilerConfig, alertCfg service.AlertConfig) *Processor {
	repos := repo.NewMemRepos()
	services := service.NewServices(repos, log, reconCfg, alertCfg)
	return &Processor{
		repos:    repos,
		services: services,
		importer: service.NewImporter(log.GetLogger()),
		log:      log.With("component", "inventory-job"),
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

	returnsPath := filepath.Join(dataDir, "returns_feb.csv")
	if _, err := os.Stat(returnsPath); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("stat returns CSV: %w", err)
		}
	} else {
		retr, err := p.importer.LoadReturns(returnsPath)
		if err != nil {
			return fmt.Errorf("load returns: %w", err)
		}
		if err := p.repos.Return.SetAll(ctx, retr); err != nil {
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
		p.log.WarnWithCtx(ctx, "alert delivery failed (non-fatal)", "error", alertErr.Error())
	}
	return report, nil
}

func (p *Processor) Repos() *repo.Repos          { return p.repos }
func (p *Processor) Services() *service.Services { return p.services }
