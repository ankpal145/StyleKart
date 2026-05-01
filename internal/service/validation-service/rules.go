package validation

import (
	"fmt"
	"strings"

	"github.com/stylekart/inventory-system/pkg/models"
)

// NormalizeStatus canonicalises product status to "Active" or "Discontinued".
func NormalizeStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "active":
		return "Active"
	case "discontinued":
		return "Discontinued"
	default:
		return raw
	}
}

// ValidateProduct runs all quality checks on a single product and returns any issues found.
func ValidateProduct(p models.Product) []models.ValidationIssue {
	var issues []models.ValidationIssue
	add := func(field, rule, desc string) {
		issues = append(issues, models.ValidationIssue{
			SKCode:      p.SKCode,
			Field:       field,
			Rule:        rule,
			Description: desc,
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

	normalized := NormalizeStatus(p.Status)
	if normalized != p.Status {
		add("status", "status_case_mismatch",
			fmt.Sprintf("Status '%s' should be '%s'", p.Status, normalized))
	}
	if normalized != "Active" && normalized != "Discontinued" {
		add("status", "unknown_status",
			fmt.Sprintf("Unrecognised status value '%s'", p.Status))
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

// ValidateProducts runs validation across a full catalog and returns all issues.
func ValidateProducts(products []models.Product) []models.ValidationIssue {
	var all []models.ValidationIssue
	for i := range products {
		all = append(all, ValidateProduct(products[i])...)
	}

	type sig struct{ name, fabric, color string }
	seen := make(map[sig][]string)
	for _, p := range products {
		if p.Name == "" {
			continue
		}
		s := sig{strings.ToLower(p.Name), strings.ToLower(p.Fabric), strings.ToLower(p.Color)}
		seen[s] = append(seen[s], p.SKCode)
	}
	for s, codes := range seen {
		if len(codes) > 1 {
			all = append(all, models.ValidationIssue{
				SKCode:      strings.Join(codes, ","),
				Field:       "name+fabric+color",
				Rule:        "suspected_duplicate",
				Description: fmt.Sprintf("Possible duplicate products: %v (%s %s %s)", codes, s.name, s.fabric, s.color),
			})
		}
	}

	return all
}

// ValidateMapping checks a single SKU mapping for completeness issues.
func ValidateMapping(m models.SKUMapping) []models.ValidationIssue {
	var issues []models.ValidationIssue
	add := func(field, rule, desc string) {
		issues = append(issues, models.ValidationIssue{
			SKCode:      m.SKCode,
			Field:       field,
			Rule:        rule,
			Description: desc,
		})
	}

	if m.WHCode == "" {
		add("wh_code", "missing_warehouse_code", "No warehouse code — cannot link to physical inventory")
	}
	if m.MyntraCode == "" {
		add("myntra_code", "missing_myntra_code", "No Myntra code — cannot track Myntra inventory or returns")
	}
	if m.AjioCode == "" {
		add("ajio_code", "missing_ajio_code", "No Ajio code — cannot track Ajio inventory or returns")
	}

	return issues
}
