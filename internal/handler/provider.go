package handler

import (
	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/internal/service"
	"github.com/stylekart/inventory-system/pkg/logger"

	httphandler "github.com/stylekart/inventory-system/internal/handler/http-handler"
)

type Handlers struct {
	HTTP httphandler.HTTPHandler
}

func NewHandlers(services *service.Services, repos *repo.Repos, log *logger.Logger) *Handlers {
	return &Handlers{
		HTTP: httphandler.NewHTTPHandler(log, repos.Issue, services.Reconciliation, services.Mapping),
	}
}
