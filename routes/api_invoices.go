package routes

import (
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
		route.Post("/invoices/{invoice}/lock", lockedinvoices.Store).Name("api.locked-invoices.store")
		route.Delete("/invoices/{invoice}/lock", lockedinvoices.Destroy).Name("api.locked-invoices.destroy")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices}).Group(func(route *routing.Router) {
		route.Get("/invoices", invoices.Index).Name("api.invoices.index")
		route.Get("/invoices/create", invoices.Create).Name("api.invoices.create")
		route.Limits(documentLimits).Post("/invoices", invoices.Store).Name("api.invoices.store")
		route.Get("/invoices/{invoice}", invoices.Show).Name("api.invoices.show")
		route.Get("/invoices/{invoice}/attachments/{file}", invoiceattachments.Show).Name("api.invoice-attachments.show")
		route.Limits(documentLimits).Patch("/invoices/{invoice}", invoices.Update).Name("api.invoices.update")
		route.Delete("/invoices/{invoice}", invoices.Destroy).Name("api.invoices.destroy")
		route.Post("/invoices/{invoice}/payments", invoicepayments.Store).Name("api.invoice-payments.store")
		route.Post("/invoices/{invoice}/payments/{payment}/tax-document", paymenttaxdocuments.Store).Name("api.payment-tax-documents.store")
		route.Delete("/invoices/{invoice}/payments/{payment}", invoicepayments.Destroy).Name("api.invoice-payments.destroy")
		route.Post("/invoices/{invoice}/paid", paidinvoices.Store).Name("api.paid-invoices.store")
		route.Delete("/invoices/{invoice}/paid", paidinvoices.Destroy).Name("api.paid-invoices.destroy")
		route.Post("/invoices/{invoice}/sent", sentinvoices.Store).Name("api.sent-invoices.store")
		route.Post("/invoices/{invoice}/emails", invoiceemails.Store).Name("api.invoice-emails.store")
		route.Post("/invoices/{invoice}/cancellation", cancelledinvoices.Store).Name("api.cancelled-invoices.store")
		route.Delete("/invoices/{invoice}/cancellation", cancelledinvoices.Destroy).Name("api.cancelled-invoices.destroy")
		route.Post("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Store).Name("api.uncollectible-invoices.store")
		route.Delete("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Destroy).Name("api.uncollectible-invoices.destroy")
		route.Post("/invoices/{invoice}/duplicates", invoiceduplicates.Store).Name("api.invoice-duplicates.store")
		route.Get("/invoices/{invoice}/pdf", invoicepdfs.Show).Name("api.invoice-pdfs.show")

		route.Get("/estimates", estimates.Index).Name("api.estimates.index")
		route.Get("/estimates/create", estimates.Create).Name("api.estimates.create")
		route.Limits(documentLimits).Post("/estimates", estimates.Store).Name("api.estimates.store")
		route.Get("/estimates/{estimate}", estimates.Show).Name("api.estimates.show")
		route.Get("/estimates/{estimate}/attachments/{file}", estimateattachments.Show).Name("api.estimate-attachments.show")
		route.Limits(documentLimits).Patch("/estimates/{estimate}", estimates.Update).Name("api.estimates.update")
		route.Delete("/estimates/{estimate}", estimates.Destroy).Name("api.estimates.destroy")
		route.Post("/estimates/{estimate}/sent", sentestimates.Store).Name("api.sent-estimates.store")
		route.Post("/estimates/{estimate}/emails", estimateemails.Store).Name("api.estimate-emails.store")
		route.Post("/estimates/{estimate}/order", orderedestimates.Store).Name("api.ordered-estimates.store")
		route.Delete("/estimates/{estimate}/order", orderedestimates.Destroy).Name("api.ordered-estimates.destroy")
		route.Post("/estimates/{estimate}/rejection", rejectedestimates.Store).Name("api.rejected-estimates.store")
		route.Delete("/estimates/{estimate}/rejection", rejectedestimates.Destroy).Name("api.rejected-estimates.destroy")
		route.Get("/estimates/{estimate}/pdf", estimatepdfs.Show).Name("api.estimate-pdfs.show")
	})
}
