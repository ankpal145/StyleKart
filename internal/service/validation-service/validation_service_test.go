package validation

import (
	"testing"

	"github.com/stylekart/inventory-system/pkg/models"
)

func hasRule(issues []models.ValidationIssue, rule string) bool {
	for _, iss := range issues {
		if iss.Rule == rule {
			return true
		}
	}
	return false
}

func cleanProduct() models.Product {
	return models.Product{
		SKCode:       "SK-001",
		CostPrice:    100,
		MRP:          500,
		SellingPrice: 400,
		Status:       "Active",
		Description:  "Good",
		HSN:          "1234",
		Name:         "Test",
	}
}

func TestNormalizeStatus_Active(t *testing.T) {
	svc := NewValidationService()
	if got := svc.NormalizeStatus("Active"); got != "Active" {
		t.Fatalf("expected Active, got %s", got)
	}
}

func TestNormalizeStatus_Discontinued(t *testing.T) {
	svc := NewValidationService()
	if got := svc.NormalizeStatus("Discontinued"); got != "Discontinued" {
		t.Fatalf("expected Discontinued, got %s", got)
	}
}

func TestNormalizeStatus_CaseMismatch(t *testing.T) {
	svc := NewValidationService()
	cases := map[string]string{
		"active":       "Active",
		"ACTIVE":       "Active",
		"discontinued": "Discontinued",
	}
	for input, want := range cases {
		if got := svc.NormalizeStatus(input); got != want {
			t.Errorf("NormalizeStatus(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeStatus_Unknown(t *testing.T) {
	svc := NewValidationService()
	if got := svc.NormalizeStatus("foo"); got != "foo" {
		t.Fatalf("expected foo, got %s", got)
	}
}

func TestValidateProduct_Clean(t *testing.T) {
	svc := NewValidationService()
	issues := svc.ValidateProduct(cleanProduct())
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues, got %d: %v", len(issues), issues)
	}
}

func TestValidateProduct_MissingCost(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.CostPrice = 0
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "missing_cost") {
		t.Fatal("expected missing_cost issue")
	}
}

func TestValidateProduct_PriceAboveMRP(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.SellingPrice = 600
	p.MRP = 500
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "price_above_mrp") {
		t.Fatal("expected price_above_mrp issue")
	}
}

func TestValidateProduct_StatusMismatch(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.Status = "active"
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "status_case_mismatch") {
		t.Fatal("expected status_case_mismatch issue")
	}
}

func TestValidateProduct_MissingDescription(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.Description = ""
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "missing_description") {
		t.Fatal("expected missing_description issue")
	}
}

func TestValidateProduct_MissingHSN(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.HSN = ""
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "missing_hsn") {
		t.Fatal("expected missing_hsn issue")
	}
}

func TestValidateProduct_MissingName(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.Name = ""
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "missing_name") {
		t.Fatal("expected missing_name issue")
	}
}

func TestValidateProduct_EmptySKU(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.SKCode = ""
	issues := svc.ValidateProduct(p)
	if !hasRule(issues, "required") {
		t.Fatal("expected required issue")
	}
}

func TestValidateProduct_PriceAboveMRP_ZeroMRP(t *testing.T) {
	svc := NewValidationService()
	p := cleanProduct()
	p.MRP = 0
	p.SellingPrice = 100
	issues := svc.ValidateProduct(p)
	if hasRule(issues, "price_above_mrp") {
		t.Fatal("should not flag price_above_mrp when MRP is 0")
	}
}

func TestValidateProducts_DetectsDuplicates(t *testing.T) {
	svc := NewValidationService()
	p1 := cleanProduct()
	p1.SKCode = "SK-001"
	p1.Name = "Shirt"
	p1.Fabric = "Cotton"
	p1.Color = "Blue"

	p2 := cleanProduct()
	p2.SKCode = "SK-002"
	p2.Name = "Shirt"
	p2.Fabric = "Cotton"
	p2.Color = "Blue"

	issues := svc.ValidateProducts([]models.Product{p1, p2})
	if !hasRule(issues, "suspected_duplicate") {
		t.Fatal("expected suspected_duplicate issue")
	}
}

func TestValidateProducts_NoDuplicates(t *testing.T) {
	svc := NewValidationService()
	p1 := cleanProduct()
	p1.SKCode = "SK-001"
	p1.Name = "Shirt"
	p1.Fabric = "Cotton"
	p1.Color = "Blue"

	p2 := cleanProduct()
	p2.SKCode = "SK-002"
	p2.Name = "Trouser"
	p2.Fabric = "Denim"
	p2.Color = "Black"

	issues := svc.ValidateProducts([]models.Product{p1, p2})
	if hasRule(issues, "suspected_duplicate") {
		t.Fatal("should not flag suspected_duplicate for different products")
	}
}
