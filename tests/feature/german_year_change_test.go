package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

	"app/models"
)

type exportYear struct {
	Year int  `json:"year"`
	Form bool `json:"form"`
}

func TestGermanVATWorksheetOpensOnJanuary2027AndKeepsDecember2026(t *testing.T) {
	c, a := ownerClient(t)
	downloads := c.WithHeader("X-Account-ID", itoa(a.ID))
	c.TravelTo(day(t, "2026-12-31"))
	buyer := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-31", "currency": "EUR", "lines": []any{line("Dezember", "1", "100.55", "19")}}))
	page := c.Get("/reports/accounting").AssertOK().AssertProp("period.year", 2026).AssertProp("period.month", 12)
	if years := page.Prop[[]int]("vatYears"); !slices.Equal(years, []int{2026}) {
		t.Fatal(years)
	}
	downloads.GetJSON("/reports/accounting/vat?year=2027&month=1").AssertStatus(400).
		AssertJSONPath("code", "GERMAN_ACCOUNTING_PERIOD").AssertHeaderMissing("Content-Disposition")

	c.TravelTo(day(t, "2027-01-01"))
	page = c.Get("/reports/accounting").AssertOK().AssertProp("period.year", 2027).AssertProp("period.month", 1).AssertProp("vat.balance", "0.00")
	if years := page.Prop[[]int]("vatYears"); !slices.Equal(years, []int{2027, 2026}) {
		t.Fatal(years)
	}
	if exports := page.Prop[[]exportYear]("exportYears"); !slices.Equal(exports, []exportYear{{2027, false}, {2026, true}, {2025, true}}) {
		t.Fatal(exports)
	}
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2027-01-01", "currency": "EUR", "lines": []any{line("Design", "1", "250.99", "19"), line("Buch", "1", "40.80", "7")}}))
	record(t, c, expenseForm(buyer.ID, map[string]any{"issued_on": "2027-01-01", "received_on": "2027-01-01", "currency": "EUR", "lines": []any{line("Monitor", "1", "100", "19")}}))

	c.TravelTo(day(t, "2027-01-05"))
	downloads.GetJSON("/reports/accounting/vat").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="UStVA-ZM-2027-01-1m-draft.json"`).
		AssertJSONPath("period.year", 2027).AssertJSONPath("period.month", 1).
		AssertJSONPath("worksheet.lines.0.box", "81").AssertJSONPath("worksheet.lines.0.base", "250").AssertJSONPath("worksheet.lines.0.tax", "47.50").
		AssertJSONPath("worksheet.lines.1.box", "86").AssertJSONPath("worksheet.lines.1.base", "40").AssertJSONPath("worksheet.lines.1.tax", "2.80").
		AssertJSONPath("worksheet.lines.2.box", "66").AssertJSONPath("worksheet.lines.2.tax", "19.00").
		AssertJSONPath("worksheet.balance", "31.30")
	c.Get("/reports/accounting?year=2026&month=12").AssertOK().AssertProp("period.year", 2026).AssertProp("vat.balance", "19.00")
	downloads.GetJSON("/reports/accounting/vat?year=2026&month=12").AssertOK().
		AssertJSONPath("worksheet.lines.0.box", "81").AssertJSONPath("worksheet.lines.0.base", "100").AssertJSONPath("worksheet.lines.0.tax", "19.00").
		AssertJSONPath("worksheet.balance", "19.00")

	c.TravelTo(day(t, "2028-01-03"))
	c.Get("/reports/accounting").AssertOK().AssertProp("period.year", 2027).AssertProp("period.month", 12)
	downloads.GetJSON("/reports/accounting/vat?year=2028&month=1").AssertStatus(400).
		AssertJSONPath("code", "GERMAN_ACCOUNTING_PERIOD").AssertJSONPath("message", "Select a supported reporting period.").AssertHeaderMissing("Content-Disposition")
	for _, path := range []string{"/reports/accounting/eur?year=2028", "/reports/accounting/datev?year=2028&month=1&chart=SKR03&advisor=1234&client=1"} {
		downloads.GetJSON(path).AssertStatus(422).
			AssertJSONPath("code", "GERMAN_ACCOUNTING_PERIOD").AssertJSONPath("message", "Select a supported reporting period.").AssertHeaderMissing("Content-Disposition")
	}
}

func TestGermanSmallBusinessLimitUsesDecember2026ReceiptsInJanuary2027(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-30"))
	buyer := germanCompany(t, c, a)
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-30", "currency": "EUR", "lines": []any{line("Projekt", "1", "25000.01", "0")}}))
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-12-30", "amount": "25000"})

	c.TravelTo(day(t, "2027-01-01"))
	c.Get("/reports/accounting").AssertOK().AssertProp("annualTurnover.year", 2027).
		AssertProp("annualTurnover.previous", "25000.00").AssertProp("annualTurnover.current", "0.00").
		AssertProp("annualTurnover.limit", "100000.00").AssertProp("annualTurnover.status", "normal")
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-12-31", "amount": "0.01"})
	next := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2027-01-01", "currency": "EUR", "lines": []any{line("Januar", "1", "1000", "0")}}))
	onInvoice(t, c, http.MethodPost, next.ID, "/payments", map[string]any{"paid_on": "2027-01-01", "amount": "1000"})
	for _, page := range []*webtest.Response{c.Get("/reports/accounting").AssertOK(), dashboardPage(c, "")} {
		page.AssertProp("annualTurnover.year", 2027).AssertProp("annualTurnover.previous", "25000.01").
			AssertProp("annualTurnover.current", "1000.00").AssertProp("annualTurnover.status", "ineligible")
	}
	reportPage(c, "?year=2026").AssertProp("annualTurnover.year", 2026).AssertProp("annualTurnover.current", "25000.01").AssertProp("annualTurnover.status", "normal")
}

func TestGermanAccountingDownloadsFor2027LeaveUnpublishedFormLinesOpen(t *testing.T) {
	c, a := ownerClient(t)
	downloads := c.WithHeader("X-Account-ID", itoa(a.ID))
	c.TravelTo(day(t, "2026-12-31"))
	buyer := germanCompany(t, c, a)
	december := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-31", "currency": "EUR", "lines": []any{line("Dezember", "1", "80", "0")}}))
	onInvoice(t, c, http.MethodPost, december.ID, "/payments", map[string]any{"paid_on": "2026-12-31", "amount": "80"})

	c.TravelTo(day(t, "2027-01-04"))
	january := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2027-01-04", "currency": "EUR", "lines": []any{line("Januar", "1", "120", "0")}}))
	onInvoice(t, c, http.MethodPost, january.ID, "/payments", map[string]any{"paid_on": "2027-01-04", "amount": "120"})
	paper := record(t, c, expenseForm(buyer.ID, map[string]any{"issued_on": "2027-01-04", "currency": "EUR", "lines": []any{line("Papier", "1", "17.01", "0")}, "tags": []string{"EUR-229"}}))
	onExpense(t, c, http.MethodPost, paper.ID, "/payments", map[string]any{"paid_on": "2027-01-04", "amount": "17.01"}, "PAYMENT_RECORDED")

	sheet := zipped(t, downloads.Get("/reports/accounting/eur?year=2027").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="Anlage-EUER-2027.zip"`).Body)["Anlage-EUER.csv"]
	for _, want := range []string{
		"2027;;;Anlage EÜR 2027 noch nicht veröffentlicht: Zeilen offen, Kennzahlen nach Anlage EÜR 2026 prüfen;\r\n",
		"\r\n2027;;111;Kleinunternehmer;120,00\r\n",
		"\r\n2027;;229;Arbeitsmittel;17,01\r\n",
		"Vorläufiger Überschuss;102,99\r\n",
	} {
		if !strings.Contains(sheet, want) {
			t.Fatalf("missing %q in %s", want, sheet)
		}
	}
	previous := zipped(t, downloads.Get("/reports/accounting/eur?year=2026").AssertOK().Body)["Anlage-EUER.csv"]
	if !strings.Contains(previous, "\r\n2026;12;111;Kleinunternehmer;80,00\r\n") || strings.Contains(previous, "veröffentlicht") {
		t.Fatal(previous)
	}

	httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake")).PreventStrayRequests()
	files := zipped(t, downloads.Get("/reports/accounting/datev?year=2027&month=1&chart=SKR04&advisor=1234&client=1").AssertOK().Body)
	batch := files["EXTF_Buchungsstapel.csv"]
	if !strings.Contains(batch, ";20270101;4;20270101;20270131;") || strings.Count(batch, ";4184;;0401;") != 1 || !strings.Contains(files["reconciliation.json"], `"sales_eur": "120,00"`) {
		t.Fatal(files)
	}
}
