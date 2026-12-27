package feature_test

import (
	"net/http"
	"testing"

	"app/database/factories"
	"app/models"
	"app/support/documents"
	"app/support/tax/country"
	"app/tests"
	"go.laravel.com/db"
)

func TestAccountingReportUsesTheDeclaredStartYearAcrossDashboardAndAnnualReport(t *testing.T) {
	c, a := ownerClient(t)
	downloads := c.WithHeader("X-Account-ID", itoa(a.ID))
	c.TravelTo(day(t, "2026-12-24"))
	paths := []string{"/reports/accounting", "/reports/accounting/vat", "/reports/accounting/eur?year=2026", "/reports/accounting/datev?year=2026&month=1&chart=SKR03&advisor=1234&client=1"}
	for _, path := range paths {
		downloads.GetJSON(path).AssertStatus(422)
	}
	buyer := germanCompany(t, c, a)
	for _, sections := range [][]models.Section{
		{models.SectionReports, models.SectionInvoices},
		{models.SectionReports, models.SectionExpenses},
		{models.SectionInvoices, models.SectionExpenses},
	} {
		user := c.Create(factories.User)
		c.Create(factories.Invitation.For(&a).State(factories.Member(user, models.RoleRead)).State(onlySections(sections...)))
		limited := c.ActingAs(&user).WithHeader("X-Account-ID", itoa(a.ID))
		for _, path := range paths {
			limited.Get(path).AssertForbidden().AssertHeaderMissing("Content-Disposition")
		}
	}
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "25001", "0")}}))
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": "25001"})
	dashboardPage(c, "").AssertProp("annualTurnover.status", "normal").AssertProp("annualTurnover.start_known", false)
	submit(t, c.From("/settings/reports"), http.MethodPut, "/settings/reports", map[string]any{"business_start_year": 2026}).AssertRedirect("/settings/reports")
	dashboardPage(c, "").AssertProp("annualTurnover.status", "exceeded").AssertProp("annualTurnover.crossing_id", i.ID)
	reportPage(c, "?year=2026").AssertProp("annualTurnover.current", "25001.00")
	c.Get("/reports/accounting").AssertOK().AssertInertia("Reports/Accounting").
		AssertProp("annualTurnover.limit", "25000.00").AssertProp("annualTurnover.current", "25001.00").
		AssertProp("annualTurnover.status", "exceeded").AssertPropMissing("vat.turnover")
	downloads.GetJSON("/reports/accounting/vat").AssertOK().
		AssertJSONPath("worksheet.balance", "0.00").AssertJSONMissingPath("worksheet.turnover")
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	c.Get("/reports/accounting").AssertOK().AssertInertia("Reports/Accounting").AssertProp("period.month", 12)
	downloads.GetJSON("/reports/accounting/vat?year=2026&month=10&months=3&cash=true").AssertOK().AssertJSONPath("period.cash", true).AssertJSONPath("period.months", 3)
	c.TravelTo(day(t, "2027-01-03"))
	c.Get("/reports/accounting").AssertOK().AssertInertia("Reports/Accounting").AssertProp("period.month", 12).AssertProp("period.year", 2026)
	downloads.GetJSON("/reports/accounting/vat?year=2026&month=11&months=3&cash=true").AssertStatus(400).AssertJSONPath("code", "GERMAN_ACCOUNTING_PERIOD")
}

func TestGermanSmallBusinessOwesEUServiceTaxWithoutInputCredit(t *testing.T) {
	c, a := ownerClient(t)
	downloads := c.WithHeader("X-Account-ID", itoa(a.ID))
	c.TravelTo(day(t, "2026-12-24"))
	germanCompany(t, c, a)
	supplier := addContact(t, c, map[string]any{"country": "AT", "name": "Lieferant", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	form := expenseForm(supplier.ID, map[string]any{"currency": "EUR", "transferred_tax_liability": true, "eu_purchase": models.EUService, "lines": []any{line("Software", "1", "100", "19")}})
	record(t, c, form)
	c.Get("/reports/accounting?month=11&cash=true").AssertOK().AssertInertia("Reports/Accounting").AssertProp("payer", false).AssertProp("period.cash", false).AssertProp("vat.balance", "19.00")
	downloads.GetJSON("/reports/accounting/vat?month=11&cash=true").AssertOK().AssertJSONPath("period.cash", false).AssertJSONPath("worksheet.lines.0.box", "46").AssertJSONPath("worksheet.lines.0.tax", "19.00").AssertJSONPath("worksheet.balance", "19.00")
	form["vat_deduction_percent"] = 100
	submit(t, c.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertRedirectBackWithErrors("vat_deduction_percent")
	c.AssertDatabaseCount("expenses", 1)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	downloads.GetJSON("/reports/accounting/vat?month=11").AssertOK().AssertJSONPath("worksheet.balance", "19.00")
}

func TestGermanDownloadsRejectMissingOrStaleCompanyWithoutAnAttachment(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	first := memberOf(c, user, models.RoleOwner, "Berlin")
	second := memberOf(c, user, models.RoleOwner, "Hamburg")
	c = c.ActingAs(&user)
	c.TravelTo(day(t, "2026-12-24"))
	companyIn(t, c, first, "DE")
	companyIn(t, c, second, "DE")
	c.PasswordConfirmed()
	submit(t, c.From("/dashboard"), http.MethodPut, "/settings/current-account", map[string]any{"account_id": second.ID}).AssertRedirect("/dashboard")
	c.WithHeader("X-Account-ID", itoa(second.ID)).GetJSON("/reports/accounting/vat?month=11").AssertOK()
	for _, path := range []string{"/reports/accounting/vat?month=11", "/reports/accounting/eur?year=2026", "/reports/accounting/datev?year=2026&month=11&chart=SKR03&advisor=1234&client=1"} {
		for _, expected := range []string{itoa(first.ID), ""} {
			c.WithHeader("X-Account-ID", expected).GetJSON(path).AssertStatus(http.StatusConflict).AssertJSONPath("code", "ACCOUNT_CHANGED").AssertHeaderMissing("Content-Disposition")
		}
	}
}

type reportModule struct {
	code   string
	report country.AccountingReport
}

func (m reportModule) Code() string           { return m.code }
func (reportModule) Profile() country.Profile { return country.Profile{} }
func (m reportModule) AccountingReports() []country.AccountingReport {
	return []country.AccountingReport{m.report}
}

func useReportModule(t *testing.T, module reportModule) {
	t.Helper()
	original := documents.Registry
	registry := country.NewRegistry()
	registry.Register(module)
	documents.Registry = func() *country.Registry { return registry }
	t.Cleanup(func() { documents.Registry = original })
}

func TestVATWorksheetAloneGrantsNoOtherAccountingOperations(t *testing.T) {
	useReportModule(t, reportModule{"DE", country.GermanVATWorksheet})
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "DE")

	s.web.Get("/reports/accounting").AssertOK().AssertProp("account.capabilities.accountingReports", []country.AccountingReport{country.GermanVATWorksheet}).
		AssertProp("account.capabilities.euPurchaseClassification", false).AssertProp("account.capabilities.turnoverExclusion", false).
		AssertProp("vat.balance", "0.00").AssertPropMissing("annualTurnover")
	downloads := s.web.WithHeader("X-Account-ID", itoa(s.account.ID))
	downloads.GetJSON("/reports/accounting/vat").AssertOK().AssertJSONPath("worksheet.balance", "0.00")
	for _, path := range []string{"/reports/accounting/eur?year=2026", "/reports/accounting/datev?year=2026&month=1&chart=SKR03&advisor=1234&client=1"} {
		downloads.GetJSON(path).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("code", "COUNTRY_UNSUPPORTED").AssertHeaderMissing("Content-Disposition")
	}
	dashboardPage(s.web, "").AssertPropMissing("annualTurnover")
	reportPage(s.web, "?year=2026").AssertProp("annualTurnover", nil)
	s.web.Get("/settings/reports").AssertOK().AssertPropMissing("settings.business_start_year")
	assertFlashedError(submit(t, s.web.From("/settings/reports"), http.MethodPatch, "/settings/reports", map[string]any{"business_start_year": 2026}), "COUNTRY_UNSUPPORTED")
	s.guest.AssertDatabaseHas("report_settings", db.Values{"account_id": s.account.ID, "business_start_year": nil})

	invoice := s.create(t, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "100", "0")}})
	assertAPIError(s.api.PatchJSON(s.on(invoice.ID, ""), map[string]any{"vat_turnover_class": "domestic_excluded"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "vat_turnover_class": nil})
	expense := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, map[string]any{"currency": "EUR"}))
	assertAPIError(s.api.PatchJSON(s.path("/expenses/"+itoa(expense.ID)), map[string]any{"eu_purchase": models.EUService}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
	s.guest.AssertDatabaseHas("expenses", db.Values{"id": expense.ID, "eu_purchase": models.EUUnclassified})
}

func TestUnknownReportCannotOpenGermanAccounting(t *testing.T) {
	useReportModule(t, reportModule{"AT", "at-local"})
	client, account := ownerClient(t)
	companyIn(t, client, account, "AT")
	client.Get("/settings/reports").AssertOK().AssertPropMissing("settings.business_start_year").AssertProp("account.capabilities.accountingReports", []any{})
	assertFlashedError(submit(t, client.From("/settings/reports"), http.MethodPut, "/settings/reports", map[string]any{"business_start_year": 2026}), "COUNTRY_UNSUPPORTED")
	client.AssertDatabaseHas("report_settings", db.Values{"account_id": account.ID, "business_start_year": nil})
	dashboardPage(client, "").AssertPropMissing("annualTurnover")
	for _, path := range []string{"/reports/accounting", "/reports/accounting/vat", "/reports/accounting/eur", "/reports/accounting/datev"} {
		client.WithHeader("X-Account-ID", itoa(account.ID)).GetJSON(path).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("code", "COUNTRY_UNSUPPORTED").AssertHeaderMissing("Content-Disposition")
	}
}
