package repo

import (
	inventoryrepo "github.com/stylekart/inventory-system/internal/repo/inventory-repo"
	issuerepo "github.com/stylekart/inventory-system/internal/repo/issue-repo"
	mappingrepo "github.com/stylekart/inventory-system/internal/repo/mapping-repo"
	productrepo "github.com/stylekart/inventory-system/internal/repo/product-repo"
)

type Repos struct {
	Product   productrepo.ProductRepo
	Mapping   mappingrepo.MappingRepo
	Inventory inventoryrepo.InventoryRepo
	Issue     issuerepo.IssueRepo
}

func NewMemRepos() *Repos {
	return &Repos{
		Product:   productrepo.NewMemProductRepo(),
		Mapping:   mappingrepo.NewMemMappingRepo(),
		Inventory: inventoryrepo.NewMemInventoryRepo(),
		Issue:     issuerepo.NewMemIssueRepo(),
	}
}
