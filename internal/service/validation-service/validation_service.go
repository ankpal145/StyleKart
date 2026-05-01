package validation

import "github.com/stylekart/inventory-system/pkg/models"

type ValidationService interface {
	ValidateProduct(p models.Product) []models.ValidationIssue
	ValidateProducts(products []models.Product) []models.ValidationIssue
	NormalizeStatus(raw string) string
}
