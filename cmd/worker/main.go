package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"

	importer "github.com/stylekart/inventory-system/internal/service/importer-service"
	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
)

func main() {
	dataDir := flag.String("data", "testdata", "Directory containing CSV data files")
	jsonOut := flag.Bool("json", false, "Output report as JSON instead of human-readable table")
	flag.Parse()

	report, err := runReconciliation(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			log.Fatal(err)
		}
		return
	}

	printReport(report)
}

func runReconciliation(dataDir string) (*models.ReconciliationReport, error) {
	productRepo := repo.NewMemProductRepo()
	mappingRepo := repo.NewMemMappingRepo()
	inventoryRepo := repo.NewMemInventoryRepo()
	issueRepo := repo.NewMemIssueRepo()

	products, err := importer.LoadProducts(dataDir + "/product_master.csv")
	if err != nil {
		return nil, fmt.Errorf("load products: %w", err)
	}
	for _, p := range products {
		productRepo.Upsert(p)
	}

	mappings, err := importer.LoadMappings(dataDir + "/sku_mapping.csv")
	if err != nil {
		return nil, fmt.Errorf("load mappings: %w", err)
	}
	for _, m := range mappings {
		mappingRepo.Upsert(m)
	}

	snapshots, err := importer.LoadInventory(dataDir + "/inventory_live.csv")
	if err != nil {
		return nil, fmt.Errorf("load inventory: %w", err)
	}
	for _, s := range snapshots {
		inventoryRepo.Upsert(s)
	}

	mapper := mapping.NewService(mappingRepo, productRepo)
	reconciler := reconciliation.NewReconciler(productRepo, mappingRepo, inventoryRepo, issueRepo, mapper)

	report := reconciler.Run()
	return &report, nil
}

func printReport(r *models.ReconciliationReport) {
	fmt.Println("=" + strings.Repeat("=", 79))
	fmt.Printf("  STYLEKART INVENTORY RECONCILIATION REPORT\n")
	fmt.Printf("  Run ID: %s | Time: %s\n", r.RunID, r.RunAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("  Total SKUs analysed: %d\n", r.TotalSKUs)
	fmt.Println("=" + strings.Repeat("=", 79))

	fmt.Println()
	fmt.Println("  SUMMARY")
	fmt.Println("  " + strings.Repeat("-", 40))
	fmt.Printf("  Oversell risks:        %d  (%d units at risk)\n", r.Summary.OversellCount, r.Summary.TotalOversellUnits)
	fmt.Printf("  OOS but still listed:  %d\n", r.Summary.OOSListedCount)
	fmt.Printf("  Unmapped SKUs:         %d\n", r.Summary.UnmappedCount)
	fmt.Printf("  Stale syncs (>7d):     %d\n", r.Summary.StaleCount)
	fmt.Printf("  Total mismatches:      %d\n", r.Summary.MismatchCount)

	if len(r.Issues) > 0 {
		fmt.Println()
		fmt.Println("  RECONCILIATION ISSUES")
		fmt.Println("  " + strings.Repeat("-", 40))
		tw := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
		fmt.Fprintf(tw, "  ID\tSKU\tTYPE\tSEVERITY\tCHANNEL\tDESCRIPTION\n")
		fmt.Fprintf(tw, "  --\t---\t----\t--------\t-------\t-----------\n")
		for _, iss := range r.Issues {
			ch := string(iss.Channel)
			if ch == "" {
				ch = "-"
			}
			desc := iss.Description
			if len(desc) > 60 {
				desc = desc[:57] + "..."
			}
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\t%s\n",
				iss.ID, iss.SKCode, iss.Type, iss.Severity, ch, desc)
		}
		tw.Flush()
	}

	if len(r.ValidationIssues) > 0 {
		fmt.Println()
		fmt.Println("  DATA QUALITY ISSUES")
		fmt.Println("  " + strings.Repeat("-", 40))
		tw := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
		fmt.Fprintf(tw, "  SKU\tFIELD\tRULE\tDESCRIPTION\n")
		fmt.Fprintf(tw, "  ---\t-----\t----\t-----------\n")
		for _, v := range r.ValidationIssues {
			desc := v.Description
			if len(desc) > 70 {
				desc = desc[:67] + "..."
			}
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", v.SKCode, v.Field, v.Rule, desc)
		}
		tw.Flush()
	}

	fmt.Println()
	fmt.Println("=" + strings.Repeat("=", 79))
}
