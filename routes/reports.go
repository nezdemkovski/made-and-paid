package routes

import (
	"net/http"

	"go.laravel.com/routing"

	"app/accountaccess"
	"app/handlers/accountingreports"
	"app/handlers/exports"
	"app/handlers/goals"
	"app/handlers/rankings"
	"app/handlers/reportperiods"
	"app/handlers/reports"
	"app/handlers/reportsettings"
	"app/handlers/reportsheets"
	"app/handlers/tagreports"
	"app/handlers/taxadvances"
	"app/handlers/taxdeductions"
	"app/handlers/taxes"
	"app/handlers/taxsettings"
	"app/handlers/vatfilingprofile"
	"app/handlers/vatfilings"
	"app/handlers/vatstatements"
	"app/handlers/vatthresholds"
	"app/models"
	"app/support/tax/country"
)

func reportRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionReports}).Group(func(route *routing.Router) {
		route.Middleware(accountaccess.AccountingReports, accountaccess.Can{Section: models.SectionInvoices}, accountaccess.Can{Section: models.SectionExpenses}).Group(func(route *routing.Router) {
			route.Get("/reports/accounting", accountingreports.Index).Name("accounting.index")
			route.Get("/reports/accounting/vat", accountingreports.VAT).Middleware(accountaccess.AccountingReport(country.GermanVATWorksheet), accountaccess.PinnedAccount{}).Name("accounting.vat")
			route.Get("/reports/accounting/datev", accountingreports.DATEV).Middleware(accountaccess.AccountingReport(country.DATEV), accountaccess.PinnedAccount{}).Name("accounting.datev")
			route.Get("/reports/accounting/eur", accountingreports.EUR).Middleware(accountaccess.AccountingReport(country.GermanCashLedger), accountaccess.PinnedAccount{}).Name("accounting.eur")
		})
		route.Get("/reports", reports.Index).Name("reports.index")
		route.Get("/reports/period", reportperiods.Show).Name("report-periods.show")
		route.Get("/reports/sheet", reportsheets.Show).Name("report-sheets.show")
		route.Get("/reports/rankings", rankings.Index).Name("rankings.index")
		route.Get("/reports/rankings/{kind}", rankings.Show).Name("rankings.show")
		route.Get("/reports/goals", goals.Index).Name("goals.index")
		route.Put("/reports/goals/{year}", goals.Update).Name("goals.update")
		route.Get("/settings/reports", reportsettings.Show).Name("report-settings.show")
		route.Match([]string{http.MethodPut, http.MethodPatch}, "/settings/reports", reportsettings.Update).Name("report-settings.update")
		route.Get("/reports/vat-threshold", vatthresholds.Show).Middleware(accountaccess.VATThreshold).Name("vat-thresholds.show")
		route.Put("/reports/vat-threshold", vatthresholds.Update).Middleware(accountaccess.VATThreshold).Name("vat-thresholds.update")
		route.Get("/reports/tags", tagreports.Show).Name("tag-reports.show")

		route.Get("/vat-statements", vatstatements.Index).Middleware(accountaccess.VATFilings).Name("vat-statements.index")
		route.Get("/vat-statements/{year}/{kind}", vatfilings.Show).Middleware(accountaccess.VATFilings).Name("vat-filings.show")
	})
	route.Prefix("/settings").Middleware(accountaccess.Can{Section: models.SectionReports, AccountantWrites: true}, accountaccess.IncomeTax).Group(func(route *routing.Router) {
		route.Get("/taxes", taxes.Index).Name("taxes.index")
		route.Get("/taxes/profile", taxsettings.Show).Name("tax-settings.show")
		route.Match([]string{http.MethodPut, http.MethodPatch}, "/taxes/profile", taxsettings.Update).Name("tax-settings.update")
		route.Put("/taxes/{year}/advances", taxadvances.Update).Name("tax-advances.update")
		route.Put("/taxes/{year}/deductions", taxdeductions.Update).Name("tax-deductions.update")
	})
	route.Middleware(accountaccess.Can{Section: models.SectionSettings}, accountaccess.VATFilings).Group(func(route *routing.Router) {
		route.Prefix("/settings").Singleton("vat-filing-profile", routing.Singleton{
			Show:   vatfilingprofile.Show,
			Update: vatfilingprofile.Update,
		})
	})
}

func exportRoutes(route *routing.Router) {
	route.Middleware(accountaccess.Can{Section: models.SectionReports, AccountantWrites: true}).Group(func(route *routing.Router) {
		route.Put("/vat-statements/{year}/traveller-refunds", vatstatements.UpdateTravellerRefunds).Middleware(accountaccess.VATFilings).Name("vat-statements.traveller-refunds")
		route.Put("/vat-statements/{year}/settlement", vatstatements.UpdateVATSettlement).Middleware(accountaccess.VATFilings).Name("vat-statements.settlement")
		route.Put("/vat-statements/{year}/supplement", vatstatements.UpdateVATSupplement).Middleware(accountaccess.VATFilings).Name("vat-statements.supplement")
		route.Resource("exports", routing.Resource{
			Index:  exports.Index,
			Create: exports.Create,
			Store:  exports.Store,
			Show:   exports.Show,
		})
	})
}
