package issuerepo

import (
	"context"
	"github.com/stylekart/inventory-system/pkg/models"
)

type IssueRepo interface {
	Clear(ctx context.Context) error
	Add(ctx context.Context, issue models.ReconciliationIssue) error
	All(ctx context.Context) ([]models.ReconciliationIssue, error)
	ByType(ctx context.Context, t models.IssueType) ([]models.ReconciliationIssue, error)
	BySeverity(ctx context.Context, s models.IssueSeverity) ([]models.ReconciliationIssue, error)
	Count(ctx context.Context) (int, error)
}
