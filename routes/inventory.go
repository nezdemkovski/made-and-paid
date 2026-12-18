package routes

import (
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/archivedinventoryitems"
	"app/handlers/inventory"
	"app/handlers/inventorybatches"
	"app/handlers/inventoryexports"
	"app/handlers/inventoryimports"
	"app/handlers/inventoryitems"
	"app/handlers/inventorymoves"
	"app/handlers/inventorystocktakes"
	"app/handlers/pricelist"
	"app/models"
)

func inventoryRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices}).Group(func(route *routing.Router) {
		route.Resource("inventory-items", routing.Resource{
			Index:   inventoryitems.Index,
			Create:  inventoryitems.Create,
			Store:   inventoryitems.Store,
			Show:    inventoryitems.Show,
			Edit:    inventoryitems.Edit,
			Update:  inventoryitems.Update,
			Destroy: inventoryitems.Destroy,
		})
		route.Post("/inventory-items/{inventory_item}/archive", archivedinventoryitems.Store).Name("archived-inventory-items.store")
		route.Delete("/inventory-items/{inventory_item}/archive", archivedinventoryitems.Destroy).Name("archived-inventory-items.destroy")
		route.Prefix("/inventory-items/{inventory_item}").Name("inventory-").Resource("moves", routing.Resource{
			Create: inventorymoves.Create,
			Store:  inventorymoves.Store,
		})
		route.Resource("inventory-moves", routing.Resource{
			Index:   inventorymoves.Index,
			Edit:    inventorymoves.Edit,
			Update:  inventorymoves.Update,
			Destroy: inventorymoves.Destroy,
		})
		route.Resource("inventory-batches", routing.Resource{
			Create: inventorybatches.Create,
			Store:  inventorybatches.Store,
		})
		route.Delete("/price-list", pricelist.Destroy).Name("price-list.destroy")
		route.Delete("/inventory", inventory.Destroy).Name("inventory.destroy")
		route.Get("/inventory-export", inventoryexports.Show).Name("inventory-exports.show")
		route.Get("/inventory-stocktake", inventorystocktakes.Show).Name("inventory-stocktakes.show")
		route.Get("/inventory-imports/create", inventoryimports.Create).Name("inventory-imports.create")
		route.Post("/inventory-imports", inventoryimports.Store).Name("inventory-imports.store")
	})
}
