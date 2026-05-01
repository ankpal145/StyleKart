package importer

import "github.com/stylekart/inventory-system/pkg/models"

type ImporterService interface {
	LoadProducts(path string) ([]models.Product, error)
	LoadMappings(path string) ([]models.SKUMapping, error)
	LoadInventory(path string) ([]models.InventorySnapshot, error)
}
