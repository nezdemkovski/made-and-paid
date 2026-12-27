package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/archivedinventoryitems"
	"app/handlers/api/inventoryitems"
	"app/handlers/api/inventorymoves"
	"app/models"
)

func apiInventoryRoutes(read, write *routing.Router) {
	section := accountaccess.Can{Section: models.SectionInvoices}
	read, write = read.Middleware(section), write.Middleware(section)

	read.Resource("inventory-items", routing.Resource{Index: inventoryitems.Index, Show: inventoryitems.Show})
	write.Resource("inventory-items", routing.Resource{Store: inventoryitems.Store, Update: inventoryitems.Update, Destroy: inventoryitems.Destroy})
	write.Post("/inventory-items/{inventory_item}/archive", archivedinventoryitems.Store).Name("archived-inventory-items.store")
	write.Delete("/inventory-items/{inventory_item}/archive", archivedinventoryitems.Destroy).Name("archived-inventory-items.destroy")

	write.Post("/inventory-items/{inventory_item}/moves", inventorymoves.Store).Name("inventory-moves.store")
	read.Resource("inventory-moves", routing.Resource{Index: inventorymoves.Index, Show: inventorymoves.Show})
	write.Resource("inventory-moves", routing.Resource{Update: inventorymoves.Update, Destroy: inventorymoves.Destroy})
}
