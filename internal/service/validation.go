package service

import (
	"fmt"
	"strings"

	"github.com/stylekart/inventory-system/pkg/models"
)

type ValidationService interface {
	ValidateProduct(p models.Product) []models.ValidationIssue
	ValidateProducts(products []models.Product) []models.ValidationIssue
	NormalizeStatus(raw string) string
}

type validationServiceImpl struct{}

func NewValidationService() ValidationService {
	return &validationServiceImpl{}
}

func (s *validationServiceImpl) NormalizeStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "active":
		return "Active"
	case "discontinued":
		return "Discontinued"
	default:
		return raw
	}
}

func (s *validationServiceImpl) ValidateProduct(p models.Product) []models.ValidationIssue {
	var issues []models.ValidationIssue
	add := func(field, rule, desc string) {
		issues = append(issues, models.ValidationIssue{
			SKCode: p.SKCode, Field: field, Rule: rule, Description: desc,
		})
	}

	if p.SKCode == "" {
		add("sk_code", "required", "SKU code is empty")
	}
	if p.CostPrice == 0 {
		add("cost_price", "missing_cost", fmt.Sprintf("Cost price missing for %s — margin calculation impossible", p.SKCode))
	}
	if p.SellingPrice > p.MRP && p.MRP > 0 {
		add("selling_price", "price_above_mrp",
			fmt.Sprintf("Selling price %.0f exceeds MRP %.0f for %s — marketplace rejection risk", p.SellingPrice, p.MRP, p.SKCode))
	}

	normalized := s.NormalizeStatus(p.Status)
	if normalized != p.Status {
		add("status", "status_case_mismatch", fmt.Sprintf("Status '%s' should be '%s'", p.Status, normalized))
	}
	if normalized != "Active" && normalized != "Discontinued" {
		add("status", "unknown_status", fmt.Sprintf("Unrecognised status value '%s'", p.Status))
	}
	if p.Description == "" {
		add("description", "missing_description", "Empty description — higher return risk ('doesn't match description')")
	}
	if p.HSN == "" {
		add("hsn", "missing_hsn", "Missing HSN code — GST compliance risk")
	}
	if p.Name == "" {
		add("name", "missing_name", "Product name is empty")
	}

	return issues
}

func (s *validationServiceImpl) ValidateProducts(products []models.Product) []models.ValidationIssue {
	var all []models.ValidationIssue
	for i := range products {
		all = append(all, s.ValidateProduct(products[i])...)
	}

	type sig struct{ name, fabric, color string }
	seen := make(map[sig][]string)
	for _, p := range products {
		if p.Name == "" {
			continue
		}
		k := sig{strings.ToLower(p.Name), strings.ToLower(p.Fabric), strings.ToLower(p.Color)}
		seen[k] = append(seen[k], p.SKCode)
	}
	for k, codes := range seen {
		if len(codes) > 1 {
			all = append(all, models.ValidationIssue{
				SKCode:      strings.Join(codes, ","),
				Field:       "name+fabric+color",
				Rule:        "suspected_duplicate",
				Description: fmt.Sprintf("Possible duplicate products: %v (%s %s %s)", codes, k.name, k.fabric, k.color),
			})
		}
	}
	return all
}
