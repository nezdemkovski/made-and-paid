package routes

import (
	throttle "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/invitations"
	"app/handlers/ownershipconfirmations"
	"app/handlers/publicestimatefiles"
	"app/handlers/publicestimatehtml"
	"app/handlers/publicestimatepdfs"
	"app/handlers/publicestimates"
	"app/handlers/publicfeeds"
	"app/handlers/publicinvoiceexports"
	"app/handlers/publicinvoicefiles"
	"app/handlers/publicinvoicehtml"
	"app/handlers/publicinvoicepdfs"
	"app/handlers/publicinvoices"
	"app/handlers/publicinvoicespayds"
	"app/handlers/publicownershiptransfers"
)

const publicPerMinute = 60

func publicRoutes(route *routing.Router) {
	route.Middleware(throttle.ThrottlePerMinute(publicPerMinute).WithBucket("public-invoices")).Group(func(route *routing.Router) {
		route.Get("/public/invoices/{token}", publicinvoices.Show).Name("public-invoices.show")
		route.Get("/public/invoices/{token}/pdf", publicinvoicepdfs.Show).Name("public-invoice-pdfs.show")
		route.Get("/public/invoices/{token}/html", publicinvoicehtml.Show).Name("public-invoice-html.show")
		route.Get("/public/invoices/{token}/spayd", publicinvoicespayds.Show).Name("public-invoice-spayds.show")
		route.Get("/public/invoices/{token}/exports/{format}", publicinvoiceexports.Show).Name("public-invoice-exports.show")
		route.Get("/public/invoices/{token}/files/{file}", publicinvoicefiles.Show).Name("public-invoice-files.show")
		route.Get("/public/estimates/{token}", publicestimates.Show).Name("public-estimates.show")
		route.Get("/public/estimates/{token}/pdf", publicestimatepdfs.Show).Name("public-estimate-pdfs.show")
		route.Get("/public/estimates/{token}/html", publicestimatehtml.Show).Name("public-estimate-html.show")
		route.Get("/public/estimates/{token}/files/{file}", publicestimatefiles.Show).Name("public-estimate-files.show")
		route.Get("/public/feeds/{feed}", publicfeeds.Show).Name("public-feeds.show")
	})
	route.Middleware(throttle.ThrottlePerMinute(publicPerMinute).WithBucket("public-links")).Group(func(route *routing.Router) {
		route.Get("/invitations/{token}", invitations.Show).Name("invitations.show")
		route.Get("/public/ownership-transfers/{token}", publicownershiptransfers.Show).Name("public-ownership-transfers.show")
		route.Post("/public/ownership-transfers/{token}/confirmations", ownershipconfirmations.Store).Name("ownership-confirmations.store")
	})
}
