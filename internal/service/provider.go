package service

import (
	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/logger"

	alerter "github.com/stylekart/inventory-system/internal/service/alerter-service"
	importer "github.com/stylekart/inventory-system/internal/service/importer-service"
	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
	validation "github.com/stylekart/inventory-system/internal/service/validation-service"
)

type Services struct {
	Importer       importer.ImporterService
	Mapping        mapping.MappingService
	Reconciliation reconciliation.ReconciliationService
	Validation     validation.ValidationService
	Alerter        alerter.AlerterService
}

func NewServices(repos *repo.Repos, log *logger.Logger, reconCfg reconciliation.ReconcilerConfig, alertCfg alerter.Config) *Services {
	validationSvc := validation.NewValidationService()
	mappingSvc := mapping.NewMappingService(repos.Mapping, repos.Product, log.GetLogger())
	reconciliationSvc := reconciliation.NewReconciliationService(
		repos.Product, repos.Mapping, repos.Inventory, repos.Issue,
		mappingSvc, validationSvc, log.GetLogger(), reconCfg,
	)
	importerSvc := importer.NewImporterService(log.GetLogger())
	alerterSvc := alerter.NewWebhookAlerter(alertCfg, log)

	return &Services{
		Importer:       importerSvc,
		Mapping:        mappingSvc,
		Reconciliation: reconciliationSvc,
		Validation:     validationSvc,
		Alerter:        alerterSvc,
	}
}
