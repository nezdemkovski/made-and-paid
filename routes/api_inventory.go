package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/archivedinventoryitems"
	"app/handlers/api/inventoryitems"
	"app/handlers/api/inventorymoves"
	"app/models"
)

func apiInventoryRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices}).Group(func(route *routing.Router) {
		route.Get("/inventory-items", inventoryitems.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.inventory-items.index")
		route.Post("/inventory-items", inventoryitems.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inventory-items.store")
		route.Get("/inventory-items/{inventory_item}", inventoryitems.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.inventory-items.show")
		route.Patch("/inventory-items/{inventory_item}", inventoryitems.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inventory-items.update")
		route.Delete("/inventory-items/{inventory_item}", inventoryitems.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inventory-items.destroy")
		route.Post("/inventory-items/{inventory_item}/archive", archivedinventoryitems.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.archived-inventory-items.store")
		route.Delete("/inventory-items/{inventory_item}/archive", archivedinventoryitems.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.archived-inventory-items.destroy")
		route.Post("/inventory-items/{inventory_item}/moves", inventorymoves.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inventory-moves.store")
		route.Get("/inventory-moves", inventorymoves.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.inventory-moves.index")
		route.Get("/inventory-moves/{inventory_move}", inventorymoves.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.inventory-moves.show")
		route.Patch("/inventory-moves/{inventory_move}", inventorymoves.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inventory-moves.update")
		route.Delete("/inventory-moves/{inventory_move}", inventorymoves.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.inventory-moves.destroy")
	})
}
