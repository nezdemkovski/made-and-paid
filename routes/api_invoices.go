package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/api/cancelledinvoices"
	"app/handlers/api/estimateattachments"
	"app/handlers/api/estimateemails"
	"app/handlers/api/estimatepdfs"
	"app/handlers/api/estimates"
	"app/handlers/api/invoiceattachments"
	"app/handlers/api/invoiceduplicates"
	"app/handlers/api/invoiceemails"
	"app/handlers/api/invoicepayments"
	"app/handlers/api/invoicepdfs"
	"app/handlers/api/invoices"
	"app/handlers/api/lockedinvoices"
	"app/handlers/api/orderedestimates"
	"app/handlers/api/paidinvoices"
	"app/handlers/api/paymenttaxdocuments"
	"app/handlers/api/rejectedestimates"
	"app/handlers/api/sentestimates"
	"app/handlers/api/sentinvoices"
	"app/handlers/api/uncollectibleinvoices"
	"app/models"
)

func apiInvoiceRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices, AccountantWrites: true}).Group(func(route *routing.Router) {
		route.Post("/invoices/{invoice}/lock", lockedinvoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.locked-invoices.store")
		route.Delete("/invoices/{invoice}/lock", lockedinvoices.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.locked-invoices.destroy")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices}).Group(func(route *routing.Router) {
		route.Get("/invoices", invoices.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.invoices.index")
		route.Get("/invoices/create", invoices.Create).Middleware(auth.RequireScopes(models.APIRead)).Name("api.invoices.create")
		route.Limits(documentLimits).Post("/invoices", invoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoices.store")
		route.Get("/invoices/{invoice}", invoices.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.invoices.show")
		route.Get("/invoices/{invoice}/attachments/{file}", invoiceattachments.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.invoice-attachments.show")
		route.Limits(documentLimits).Patch("/invoices/{invoice}", invoices.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoices.update")
		route.Delete("/invoices/{invoice}", invoices.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoices.destroy")
		route.Post("/invoices/{invoice}/payments", invoicepayments.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoice-payments.store")
		route.Post("/invoices/{invoice}/payments/{payment}/tax-document", paymenttaxdocuments.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.payment-tax-documents.store")
		route.Delete("/invoices/{invoice}/payments/{payment}", invoicepayments.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoice-payments.destroy")
		route.Post("/invoices/{invoice}/paid", paidinvoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.paid-invoices.store")
		route.Delete("/invoices/{invoice}/paid", paidinvoices.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.paid-invoices.destroy")
		route.Post("/invoices/{invoice}/sent", sentinvoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.sent-invoices.store")
		route.Post("/invoices/{invoice}/emails", invoiceemails.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoice-emails.store")
		route.Post("/invoices/{invoice}/cancellation", cancelledinvoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.cancelled-invoices.store")
		route.Delete("/invoices/{invoice}/cancellation", cancelledinvoices.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.cancelled-invoices.destroy")
		route.Post("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.uncollectible-invoices.store")
		route.Delete("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.uncollectible-invoices.destroy")
		route.Post("/invoices/{invoice}/duplicates", invoiceduplicates.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.invoice-duplicates.store")
		route.Get("/invoices/{invoice}/pdf", invoicepdfs.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.invoice-pdfs.show")

		route.Get("/estimates", estimates.Index).Middleware(auth.RequireScopes(models.APIRead)).Name("api.estimates.index")
		route.Get("/estimates/create", estimates.Create).Middleware(auth.RequireScopes(models.APIRead)).Name("api.estimates.create")
		route.Limits(documentLimits).Post("/estimates", estimates.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.estimates.store")
		route.Get("/estimates/{estimate}", estimates.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.estimates.show")
		route.Get("/estimates/{estimate}/attachments/{file}", estimateattachments.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.estimate-attachments.show")
		route.Limits(documentLimits).Patch("/estimates/{estimate}", estimates.Update).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.estimates.update")
		route.Delete("/estimates/{estimate}", estimates.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.estimates.destroy")
		route.Post("/estimates/{estimate}/sent", sentestimates.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.sent-estimates.store")
		route.Post("/estimates/{estimate}/emails", estimateemails.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.estimate-emails.store")
		route.Post("/estimates/{estimate}/order", orderedestimates.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.ordered-estimates.store")
		route.Delete("/estimates/{estimate}/order", orderedestimates.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.ordered-estimates.destroy")
		route.Post("/estimates/{estimate}/rejection", rejectedestimates.Store).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.rejected-estimates.store")
		route.Delete("/estimates/{estimate}/rejection", rejectedestimates.Destroy).Middleware(auth.RequireScopes(models.APIWrite)).Name("api.rejected-estimates.destroy")
		route.Get("/estimates/{estimate}/pdf", estimatepdfs.Show).Middleware(auth.RequireScopes(models.APIRead)).Name("api.estimate-pdfs.show")
	})
}
