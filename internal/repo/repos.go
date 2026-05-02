package repo

type Repos struct {
	Product   ProductRepo
	Mapping   MappingRepo
	Inventory InventoryRepo
	Issue     IssueRepo
	Return    ReturnRepo
}

func NewMemRepos() *Repos {
	return &Repos{
		Product:   NewMemProductRepo(),
		Mapping:   NewMemMappingRepo(),
		Inventory: NewMemInventoryRepo(),
		Issue:     NewMemIssueRepo(),
		Return:    NewMemReturnRepo(),
	}
}
