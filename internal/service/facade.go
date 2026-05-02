package service

import (
	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/logger"
)

// Services aggregates the cohesive business layer for routing and jobs.
type Services struct {
	Mapping        MappingService
	Reconciliation ReconciliationService
	Alerter        Alerter
}

func NewServices(repos *repo.Repos, log *logger.Logger, reconCfg ReconcilerConfig, alertCfg AlertConfig) *Services {
	validationSvc := NewValidationService()
	mappingSvc := NewMappingService(repos.Mapping, repos.Product, log.GetLogger())
	reconciliationSvc := NewReconciliationService(
		repos.Product, repos.Mapping, repos.Inventory, repos.Issue, repos.Return,
		mappingSvc, validationSvc, log.GetLogger(), reconCfg,
	)
	alerterSvc := NewAlerter(alertCfg, log)

	return &Services{
		Mapping:        mappingSvc,
		Reconciliation: reconciliationSvc,
		Alerter:        alerterSvc,
	}
}
