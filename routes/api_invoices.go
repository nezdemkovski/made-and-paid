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

func apiInvoiceRoutes(read, write *routing.Router) {
	accountant := write.Middleware(accountaccess.Can{Section: models.SectionInvoices, AccountantWrites: true})
	accountant.Post("/invoices/{invoice}/lock", lockedinvoices.Store).Name("locked-invoices.store")
	accountant.Delete("/invoices/{invoice}/lock", lockedinvoices.Destroy).Name("locked-invoices.destroy")

	section := accountaccess.Can{Section: models.SectionInvoices}
	read, write = read.Middleware(section), write.Middleware(section)

	read.Resource("invoices", routing.Resource{Index: invoices.Index, Create: invoices.Create, Show: invoices.Show})
	write.Limits(documentLimits).Resource("invoices", routing.Resource{Store: invoices.Store, Update: invoices.Update, Destroy: invoices.Destroy})
	read.Get("/invoices/{invoice}/attachments/{file}", invoiceattachments.Show).Name("invoice-attachments.show")
	read.Get("/invoices/{invoice}/pdf", invoicepdfs.Show).Name("invoice-pdfs.show")
	write.Prefix("/invoices/{invoice}").Name("invoice-").Resource("payments", routing.Resource{Store: invoicepayments.Store, Destroy: invoicepayments.Destroy})
	write.Post("/invoices/{invoice}/payments/{payment}/tax-document", paymenttaxdocuments.Store).Name("payment-tax-documents.store")
	write.Post("/invoices/{invoice}/paid", paidinvoices.Store).Name("paid-invoices.store")
	write.Delete("/invoices/{invoice}/paid", paidinvoices.Destroy).Name("paid-invoices.destroy")
	write.Post("/invoices/{invoice}/sent", sentinvoices.Store).Name("sent-invoices.store")
	write.Post("/invoices/{invoice}/emails", invoiceemails.Store).Name("invoice-emails.store")
	write.Post("/invoices/{invoice}/cancellation", cancelledinvoices.Store).Name("cancelled-invoices.store")
	write.Delete("/invoices/{invoice}/cancellation", cancelledinvoices.Destroy).Name("cancelled-invoices.destroy")
	write.Post("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Store).Name("uncollectible-invoices.store")
	write.Delete("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Destroy).Name("uncollectible-invoices.destroy")
	write.Post("/invoices/{invoice}/duplicates", invoiceduplicates.Store).Name("invoice-duplicates.store")

	read.Resource("estimates", routing.Resource{Index: estimates.Index, Create: estimates.Create, Show: estimates.Show})
	write.Limits(documentLimits).Resource("estimates", routing.Resource{Store: estimates.Store, Update: estimates.Update, Destroy: estimates.Destroy})
	read.Get("/estimates/{estimate}/attachments/{file}", estimateattachments.Show).Name("estimate-attachments.show")
	read.Get("/estimates/{estimate}/pdf", estimatepdfs.Show).Name("estimate-pdfs.show")
	write.Post("/estimates/{estimate}/sent", sentestimates.Store).Name("sent-estimates.store")
	write.Post("/estimates/{estimate}/emails", estimateemails.Store).Name("estimate-emails.store")
	write.Post("/estimates/{estimate}/order", orderedestimates.Store).Name("ordered-estimates.store")
	write.Delete("/estimates/{estimate}/order", orderedestimates.Destroy).Name("ordered-estimates.destroy")
	write.Post("/estimates/{estimate}/rejection", rejectedestimates.Store).Name("rejected-estimates.store")
	write.Delete("/estimates/{estimate}/rejection", rejectedestimates.Destroy).Name("rejected-estimates.destroy")
}
