package issuerepo

import (
	"context"
	"testing"

	"github.com/stylekart/inventory-system/pkg/models"
)

func TestAddAndAll(t *testing.T) {
	ctx := context.Background()
	repo := NewMemIssueRepo()

	issues := []models.ReconciliationIssue{
		{ID: "I-1", SKCode: "SK-001", Type: models.IssueOversellRisk, Severity: models.SeverityCritical},
		{ID: "I-2", SKCode: "SK-002", Type: models.IssueStaleSync, Severity: models.SeverityLow},
		{ID: "I-3", SKCode: "SK-003", Type: models.IssueUnmappedSKU, Severity: models.SeverityMedium},
	}
	for _, iss := range issues {
		if err := repo.Add(ctx, iss); err != nil {
			t.Fatalf("Add %s failed: %v", iss.ID, err)
		}
	}

	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All failed: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("len(All) = %d, want 3", len(all))
	}
}

func TestClear(t *testing.T) {
	ctx := context.Background()
	repo := NewMemIssueRepo()

	for _, iss := range []models.ReconciliationIssue{
		{ID: "I-1", Type: models.IssueOversellRisk},
		{ID: "I-2", Type: models.IssueStaleSync},
	} {
		if err := repo.Add(ctx, iss); err != nil {
			t.Fatalf("Add %s failed: %v", iss.ID, err)
		}
	}

	if err := repo.Clear(ctx); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}

	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All after Clear failed: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("len(All) after Clear = %d, want 0", len(all))
	}
}

func TestByType(t *testing.T) {
	ctx := context.Background()
	repo := NewMemIssueRepo()

	issues := []models.ReconciliationIssue{
		{ID: "I-1", Type: models.IssueOversellRisk, Severity: models.SeverityCritical},
		{ID: "I-2", Type: models.IssueStaleSync, Severity: models.SeverityLow},
		{ID: "I-3", Type: models.IssueOversellRisk, Severity: models.SeverityHigh},
		{ID: "I-4", Type: models.IssueUnmappedSKU, Severity: models.SeverityMedium},
	}
	for _, iss := range issues {
		if err := repo.Add(ctx, iss); err != nil {
			t.Fatalf("Add %s failed: %v", iss.ID, err)
		}
	}

	got, err := repo.ByType(ctx, models.IssueOversellRisk)
	if err != nil {
		t.Fatalf("ByType failed: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("len(ByType OversellRisk) = %d, want 2", len(got))
	}
	for _, iss := range got {
		if iss.Type != models.IssueOversellRisk {
			t.Errorf("unexpected Type %q in results", iss.Type)
		}
	}

	got2, err := repo.ByType(ctx, models.IssueStaleSync)
	if err != nil {
		t.Fatalf("ByType StaleSync failed: %v", err)
	}
	if len(got2) != 1 {
		t.Errorf("len(ByType StaleSync) = %d, want 1", len(got2))
	}
}

func TestBySeverity(t *testing.T) {
	ctx := context.Background()
	repo := NewMemIssueRepo()

	issues := []models.ReconciliationIssue{
		{ID: "I-1", Type: models.IssueOversellRisk, Severity: models.SeverityCritical},
		{ID: "I-2", Type: models.IssueStaleSync, Severity: models.SeverityLow},
		{ID: "I-3", Type: models.IssueOversellRisk, Severity: models.SeverityCritical},
		{ID: "I-4", Type: models.IssueUnmappedSKU, Severity: models.SeverityLow},
	}
	for _, iss := range issues {
		if err := repo.Add(ctx, iss); err != nil {
			t.Fatalf("Add %s failed: %v", iss.ID, err)
		}
	}

	crit, err := repo.BySeverity(ctx, models.SeverityCritical)
	if err != nil {
		t.Fatalf("BySeverity Critical failed: %v", err)
	}
	if len(crit) != 2 {
		t.Errorf("len(BySeverity Critical) = %d, want 2", len(crit))
	}
	for _, iss := range crit {
		if iss.Severity != models.SeverityCritical {
			t.Errorf("unexpected Severity %q in critical results", iss.Severity)
		}
	}

	low, err := repo.BySeverity(ctx, models.SeverityLow)
	if err != nil {
		t.Fatalf("BySeverity Low failed: %v", err)
	}
	if len(low) != 2 {
		t.Errorf("len(BySeverity Low) = %d, want 2", len(low))
	}
}

func TestAll_Empty(t *testing.T) {
	ctx := context.Background()
	repo := NewMemIssueRepo()

	all, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("All failed: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("len(All) = %d, want 0", len(all))
	}
}

func TestCount(t *testing.T) {
	ctx := context.Background()
	repo := NewMemIssueRepo()

	for _, iss := range []models.ReconciliationIssue{
		{ID: "I-1"},
		{ID: "I-2"},
		{ID: "I-3"},
	} {
		if err := repo.Add(ctx, iss); err != nil {
			t.Fatalf("Add %s failed: %v", iss.ID, err)
		}
	}

	n, err := repo.Count(ctx)
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}
	if n != 3 {
		t.Errorf("Count = %d, want 3", n)
	}
}
