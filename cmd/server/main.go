package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/stylekart/inventory-system/config"
	httphandler "github.com/stylekart/inventory-system/internal/handler/http-handler"
	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/internal/router"

	importer "github.com/stylekart/inventory-system/internal/service/importer-service"
	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
)

func main() {
	cfg := config.Load()

	deps, err := bootstrap(cfg.DataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bootstrap error: %v\n", err)
		os.Exit(1)
	}

	report := deps.Reconciler.Run()
	log.Printf("initial reconciliation: %d SKUs, %d issues, %d validation issues",
		report.TotalSKUs, len(report.Issues), len(report.ValidationIssues))

	mux := router.NewRouter(deps)

	log.Printf("StyleKart Inventory API listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, mux); err != nil {
		log.Fatal(err)
	}
}

func bootstrap(dataDir string) (*httphandler.Deps, error) {
	productRepo := repo.NewMemProductRepo()
	mappingRepo := repo.NewMemMappingRepo()
	inventoryRepo := repo.NewMemInventoryRepo()
	returnRepo := repo.NewMemReturnRepo()
	issueRepo := repo.NewMemIssueRepo()

	products, err := importer.LoadProducts(dataDir + "/product_master.csv")
	if err != nil {
		return nil, fmt.Errorf("load products: %w", err)
	}
	for _, p := range products {
		productRepo.Upsert(p)
	}
	log.Printf("loaded %d products", len(products))

	mappings, err := importer.LoadMappings(dataDir + "/sku_mapping.csv")
	if err != nil {
		return nil, fmt.Errorf("load mappings: %w", err)
	}
	for _, m := range mappings {
		mappingRepo.Upsert(m)
	}
	log.Printf("loaded %d mappings", len(mappings))

	snapshots, err := importer.LoadInventory(dataDir + "/inventory_live.csv")
	if err != nil {
		return nil, fmt.Errorf("load inventory: %w", err)
	}
	for _, s := range snapshots {
		inventoryRepo.Upsert(s)
	}
	log.Printf("loaded %d inventory snapshots", len(snapshots))

	returns, err := importer.LoadReturns(dataDir + "/returns_feb.csv")
	if err != nil {
		log.Printf("warning: could not load returns: %v", err)
	} else {
		for _, r := range returns {
			returnRepo.Add(r)
		}
		log.Printf("loaded %d return records", len(returns))
	}

	mapper := mapping.NewService(mappingRepo, productRepo)
	reconciler := reconciliation.NewReconciler(productRepo, mappingRepo, inventoryRepo, issueRepo, mapper)

	return &httphandler.Deps{
		Products:   productRepo,
		Mappings:   mappingRepo,
		Inventory:  inventoryRepo,
		Returns:    returnRepo,
		Issues:     issueRepo,
		Mapper:     mapper,
		Reconciler: reconciler,
	}, nil
}
