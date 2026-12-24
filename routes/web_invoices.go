package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/handlers/bulkinvoices"
	"app/handlers/cancelledinvoices"
	"app/handlers/estimateattachments"
	"app/handlers/estimatedrafts"
	"app/handlers/estimateemails"
	"app/handlers/estimatehtml"
	"app/handlers/estimatepdfs"
	"app/handlers/estimates"
	"app/handlers/estimatetags"
	"app/handlers/generatorduplicates"
	"app/handlers/generatorinvoices"
	"app/handlers/generators"
	"app/handlers/invoiceattachments"
	"app/handlers/invoicebundles"
	"app/handlers/invoicedrafts"
	"app/handlers/invoiceduplicates"
	"app/handlers/invoiceemails"
	"app/handlers/invoiceexports"
	"app/handlers/invoicehtml"
	"app/handlers/invoicepayments"
	"app/handlers/invoicepdfs"
	"app/handlers/invoices"
	"app/handlers/invoicetags"
	"app/handlers/lockedinvoices"
	"app/handlers/orderedestimates"
	"app/handlers/paidinvoices"
	"app/handlers/pausedgenerators"
	"app/handlers/paymenttaxdocuments"
	"app/handlers/recurringinvoices"
	"app/handlers/rejectedestimates"
	"app/handlers/scheduledemaildeliveries"
	"app/handlers/scheduledemails"
	"app/handlers/sentestimates"
	"app/handlers/sentinvoices"
	"app/handlers/trashedestimates"
	"app/handlers/trashedinvoices"
	"app/handlers/uncollectibleinvoices"
	"app/models"
)

func invoiceBulkRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices, AccountantWrites: true}).Group(func(route *routing.Router) {
		route.Post("/bulk-invoices", bulkinvoices.Store).Name("bulk-invoices.store")
		route.Post("/invoices/{invoice}/lock", lockedinvoices.Store).Name("locked-invoices.store")
		route.Delete("/invoices/{invoice}/lock", lockedinvoices.Destroy).Name("locked-invoices.destroy")
	})
}

func invoiceRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices, ReadOnly: true}).Group(func(route *routing.Router) {
		route.Limits(documentLimits).Post("/invoices/create", invoices.Create).Name("invoices.create-preview")
		route.Limits(documentLimits).Post("/invoices/{invoice}/edit", invoices.Edit).Name("invoices.edit-preview")
		route.Limits(documentLimits).Post("/estimates/create", estimates.Create).Name("estimates.create-preview")
		route.Limits(documentLimits).Post("/estimates/{estimate}/edit", estimates.Edit).Name("estimates.edit-preview")
		route.Limits(documentLimits).Post("/generators/create", generators.Create).Name("generators.create-preview")
		route.Limits(documentLimits).Post("/generators/{generator}/edit", generators.Edit).Name("generators.edit-preview")
		route.Post("/invoice-bundles", invoicebundles.Store).Name("invoice-bundles.store")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionInvoices}).Group(func(route *routing.Router) {
		route.Limits(documentLimits).Resource("invoices", routing.Resource{
			Index:   invoices.Index,
			Create:  invoices.Create,
			Store:   invoices.Store,
			Show:    invoices.Show,
			Edit:    invoices.Edit,
			Update:  invoices.Update,
			Destroy: invoices.Destroy,
		})

		route.Prefix("/invoices/{invoice}").Name("invoice-").Resource("payments", routing.Resource{
			Store:   invoicepayments.Store,
			Destroy: invoicepayments.Destroy,
		})
		route.Post("/invoices/{invoice}/payments/{payment}/tax-document", paymenttaxdocuments.Store).Name("payment-tax-documents.store")
		route.Post("/invoices/{invoice}/paid", paidinvoices.Store).Name("paid-invoices.store")
		route.Delete("/invoices/{invoice}/paid", paidinvoices.Destroy).Name("paid-invoices.destroy")
		route.Post("/invoices/{invoice}/sent", sentinvoices.Store).Name("sent-invoices.store")
		route.Post("/invoices/{invoice}/ozg-re", invoiceemails.StoreOZGRe).Name("invoice-ozg-re.store")
		route.Post("/invoices/{invoice}/emails", invoiceemails.Store).Name("invoice-emails.store")
		route.Post("/invoices/{invoice}/cancellation", cancelledinvoices.Store).Name("cancelled-invoices.store")
		route.Delete("/invoices/{invoice}/cancellation", cancelledinvoices.Destroy).Name("cancelled-invoices.destroy")
		route.Post("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Store).Name("uncollectible-invoices.store")
		route.Delete("/invoices/{invoice}/uncollectible", uncollectibleinvoices.Destroy).Name("uncollectible-invoices.destroy")
		route.Post("/invoices/{invoice}/duplicates", invoiceduplicates.Store).Name("invoice-duplicates.store")
		route.Get("/invoices/{invoice}/pdf", invoicepdfs.Show).Name("invoice-pdfs.show")
		route.Get("/invoices/{invoice}/html", invoicehtml.Show).Name("invoice-html.show")
		route.Get("/invoices/{invoice}/exports/{format}", invoiceexports.Show).Name("invoice-exports.show")
		route.Post("/invoices/{invoice}/attachments", invoiceattachments.Store).Limits(web.Limits{Uploads: uploadLimit}).Name("invoice-attachments.store")
		route.Delete("/invoices/{invoice}/attachments/{file}", invoiceattachments.Destroy).Name("invoice-attachments.destroy")
		route.Put("/invoices/{invoice}/tags", invoicetags.Update).Name("invoice-tags.update")

		route.Resource("trashed-invoices", routing.Resource{
			Index:     trashedinvoices.Index,
			Update:    trashedinvoices.Update,
			Destroy:   trashedinvoices.Destroy,
			Parameter: "invoice",
		})

		route.Limits(documentLimits).Resource("estimates", routing.Resource{
			Index:   estimates.Index,
			Create:  estimates.Create,
			Store:   estimates.Store,
			Show:    estimates.Show,
			Edit:    estimates.Edit,
			Update:  estimates.Update,
			Destroy: estimates.Destroy,
		})
		route.Post("/estimates/{estimate}/sent", sentestimates.Store).Name("sent-estimates.store")
		route.Post("/estimates/{estimate}/emails", estimateemails.Store).Name("estimate-emails.store")
		route.Post("/estimates/{estimate}/order", orderedestimates.Store).Name("ordered-estimates.store")
		route.Delete("/estimates/{estimate}/order", orderedestimates.Destroy).Name("ordered-estimates.destroy")
		route.Post("/estimates/{estimate}/rejection", rejectedestimates.Store).Name("rejected-estimates.store")
		route.Delete("/estimates/{estimate}/rejection", rejectedestimates.Destroy).Name("rejected-estimates.destroy")
		route.Get("/estimates/{estimate}/pdf", estimatepdfs.Show).Name("estimate-pdfs.show")
		route.Get("/estimates/{estimate}/html", estimatehtml.Show).Name("estimate-html.show")
		route.Post("/estimates/{estimate}/attachments", estimateattachments.Store).Limits(web.Limits{Uploads: uploadLimit}).Name("estimate-attachments.store")
		route.Delete("/estimates/{estimate}/attachments/{file}", estimateattachments.Destroy).Name("estimate-attachments.destroy")
		route.Put("/estimates/{estimate}/tags", estimatetags.Update).Name("estimate-tags.update")
		route.Resource("trashed-estimates", routing.Resource{
			Index:     trashedestimates.Index,
			Update:    trashedestimates.Update,
			Destroy:   trashedestimates.Destroy,
			Parameter: "estimate",
		})

		route.Get("/drafts/invoices", invoicedrafts.Index).Name("invoice-drafts.index")
		route.Put("/drafts/invoices/{invoice}", invoicedrafts.Update).Name("invoice-drafts.update")
		route.Delete("/drafts/invoices/{invoice}", invoicedrafts.Destroy).Name("invoice-drafts.destroy")
		route.Get("/drafts/estimates", estimatedrafts.Index).Name("estimate-drafts.index")
		route.Put("/drafts/estimates/{estimate}", estimatedrafts.Update).Name("estimate-drafts.update")
		route.Delete("/drafts/estimates/{estimate}", estimatedrafts.Destroy).Name("estimate-drafts.destroy")

		route.Limits(documentLimits).Resource("generators", routing.Resource{
			Index:   generators.Index,
			Create:  generators.Create,
			Store:   generators.Store,
			Show:    generators.Show,
			Edit:    generators.Edit,
			Update:  generators.Update,
			Destroy: generators.Destroy,
		})
		route.Post("/generators/{generator}/duplicates", generatorduplicates.Store).Name("generator-duplicates.store")
		route.Post("/generators/{generator}/pause", pausedgenerators.Store).Name("paused-generators.store")
		route.Delete("/generators/{generator}/pause", pausedgenerators.Destroy).Name("paused-generators.destroy")
		route.Post("/generators/{generator}/invoices", generatorinvoices.Store).Name("generator-invoices.store")
		route.Delete("/recurring-invoices", recurringinvoices.Destroy).Name("recurring-invoices.destroy")

		route.Get("/invoice-bundles", invoicebundles.Index).Name("invoice-bundles.index")
		route.Get("/invoice-bundles/{export}", invoicebundles.Show).Name("invoice-bundles.show")

		route.Get("/scheduled-emails", scheduledemails.Index).Name("scheduled-emails.index")
		route.Delete("/scheduled-emails/{email}", scheduledemails.Destroy).Name("scheduled-emails.destroy")
		route.Post("/scheduled-emails/{email}/delivery", scheduledemaildeliveries.Store).Name("scheduled-email-deliveries.store")
	})
}
