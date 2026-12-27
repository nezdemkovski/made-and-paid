package feature_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"app/models"
	"app/support/tax/reports"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
)

func TestGermanAccountingSeparatesMonthlyPostingsFromAnnualCash(t *testing.T) {
	c, a := ownerClient(t)
	downloads := c.WithHeader("X-Account-ID", itoa(a.ID))
	c.TravelTo(day(t, "2026-12-31"))
	buyer := germanCompany(t, c, a)
	if _, err := db.Exec(c.Context(), `insert into contacts (id,account_id,name,type,country,created_at,updated_at) overriding system value select 40001,account_id,'New customer',type,country,created_at,updated_at from contacts where id=?`, buyer.ID); err != nil {
		t.Fatal(err)
	}
	buyer.ID = 40001
	downloads.GetJSON("/reports/accounting/datev?year=2026&month=11&chart=SKR03&advisor=1000&client=1").AssertStatus(422).AssertJSONPath("code", "GERMAN_DATEV_SETTINGS")
	downloads.GetJSON("/reports/accounting/eur?year=2024").AssertStatus(422).AssertJSONPath("code", "GERMAN_ACCOUNTING_PERIOD")
	downloads.GetJSON("/reports/accounting/eur?year=2025").AssertStatus(422).AssertJSONPath("code", "GERMAN_ACCOUNTING_EMPTY")
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Beratung", "1", "180", "0")}})
	inv := issue(t, c, form)
	issue(t, c, form)
	onInvoice(t, c, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-12-31", "amount": "80"})
	onInvoice(t, c, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2027-01-03", "amount": "100"})
	expense := record(t, c, expenseForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Papier", "1", "17.01", "0")}, "tags": []string{"EUR-229"}}))
	onExpense(t, c, http.MethodPost, expense.ID, "/payments", map[string]any{"paid_on": "2026-11-07", "amount": "17.01"}, "PAYMENT_RECORDED")
	files := zipped(t, downloads.Get("/reports/accounting/eur?year=2026").AssertOK().Body)
	for _, want := range []string{"12;111;Kleinunternehmer;80,00", "52;229;Arbeitsmittel;17,01", "Vorläufiger Überschuss;62,99"} {
		if !strings.Contains(files["Anlage-EUER.csv"], want) {
			t.Fatalf("missing %s: %v", want, files)
		}
	}
	if !strings.Contains(files["Zahlungen.csv"], ";§ 11 EStG\r\n") || strings.Contains(files["Zahlungen.csv"], "2027") {
		t.Fatal(files)
	}
	page := "/expenses/" + itoa(expense.ID)
	attach(c, page+"/attachments", "original.pdf", pdf).AssertRedirect(page)
	file := attachmentsOf(c, page, "expense")[0]
	httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		if _, err := db.Table("files").WhereEq("id", file.ID).Update(c.Context(), db.Values{"name": "replacement.pdf"}); err != nil {
			t.Fatal(err)
		}
		return httpclienttest.Text("%PDF-1.7 fake")
	})).PreventStrayRequests()
	files = zipped(t, downloads.Get("/reports/accounting/datev?year=2026&month=11&chart=SKR03&advisor=1234&client=1").AssertOK().Body)
	if strings.Contains(files["reconciliation.json"], `"Review"`) || !strings.Contains(files["reconciliation.json"], "original.pdf") || strings.Contains(files["reconciliation.json"], "replacement.pdf") {
		t.Fatal(files["reconciliation.json"])
	}
	if !strings.Contains(files["EXTF_Buchungsstapel.csv"], ";70002;") || !strings.Contains(files["reconciliation.json"], `"sales_eur": "360,00"`) || files["invoices/"+itoa(inv.ID)+".pdf"] != "%PDF-1.7 fake" {
		t.Fatal(files)
	}
	if batch := files["EXTF_Buchungsstapel.csv"]; strings.Count(batch, ";10002;8192;;") != 2 {
		t.Fatalf("SKR03 expected two sales on 8192 with no tax key: %s", batch)
	}
	files = zipped(t, downloads.Get("/reports/accounting/datev?year=2026&month=11&chart=SKR04&advisor=1234&client=1").AssertOK().Body)
	if batch := files["EXTF_Buchungsstapel.csv"]; strings.Count(batch, ";10002;4184;;") != 2 {
		t.Fatalf("SKR04 expected two sales on 4184 with no tax key: %s", batch)
	}
}

func TestGermanAccountingFlagsOnlyExplicitTurnoverExclusions(t *testing.T) {
	for _, year := range []string{"2025", "2026"} {
		t.Run(year, func(t *testing.T) {
			c, a := ownerClient(t)
			c.TravelTo(day(t, year+"-12-31"))
			buyer := germanCompany(t, c, a)
			downloads := c.WithHeader("X-Account-ID", itoa(a.ID))
			form := invoiceForm(buyer.ID, map[string]any{
				"issued_on": year + "-11-02", "currency": "EUR", "lines": []any{line("Design", "1", "100", "0")},
				"vat_turnover_class": reports.TurnoverExcluded,
			})
			inv := issue(t, c, form)
			onInvoice(t, c, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": year + "-12-31", "amount": "100"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
			delete(form, "vat_turnover_class")
			form["lines"] = []any{line("Design", "1", "20", "0")}
			other := issue(t, c, form)
			if _, err := db.Table("invoices").WhereEq("id", other.ID).Update(c.Context(), db.Values{"vat_turnover_class": reports.TurnoverOutside}); err != nil {
				t.Fatal(err)
			}
			onInvoice(t, c, http.MethodPost, other.ID, "/payments", map[string]any{"paid_on": year + "-11-07", "amount": "20"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
			files := zipped(t, downloads.Get("/reports/accounting/eur?year="+year).AssertOK().Body)
			if sheet := files["Anlage-EUER.csv"]; !strings.Contains(sheet, "12;111;Kleinunternehmer;120,00") || !strings.Contains(sheet, "Vorläufiger Überschuss;120,00") {
				t.Error(sheet)
			}
			if ledger := files["Zahlungen.csv"]; !strings.Contains(ledger, ";111;100,00;0,00;100,00;§ 11 EStG, Als vom Gesamtumsatz nach § 19 UStG ausgenommen markiert. Kennzahl 119 prüfen\r\n") ||
				!strings.Contains(ledger, ";111;20,00;0,00;20,00;\r\n") {
				t.Error(ledger)
			}
			httpclienttest.New(c).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 fake")).PreventStrayRequests()
			files = zipped(t, downloads.Get("/reports/accounting/datev?year="+year+"&month=11&chart=SKR03&advisor=1234&client=1").AssertOK().Body)
			var manifest struct {
				Sales     string `json:"sales_eur"`
				Documents []struct{ Document, Review string }
			}
			if err := json.Unmarshal([]byte(files["reconciliation.json"]), &manifest); err != nil {
				t.Fatal(err)
			}
			if manifest.Sales != "120,00" || len(manifest.Documents) != 2 ||
				manifest.Documents[0].Document != "invoices/"+itoa(inv.ID) ||
				manifest.Documents[0].Review != "Als vom Gesamtumsatz nach § 19 UStG ausgenommen markiert. Erlöskonto prüfen" || manifest.Documents[1].Review != "" {
				t.Error(files["reconciliation.json"])
			}
			if batch := files["EXTF_Buchungsstapel.csv"]; strings.Count(batch, ";8192;;") != 2 {
				t.Error(batch)
			}
		})
	}
}

func TestGermanReceiptsExcludeOnlyDeclaredRefunds(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-10"))
	buyer := germanCompany(t, c, a)
	for _, x := range []struct {
		amount   string
		excluded bool
	}{{"300", false}, {"-30", false}, {"-50", true}} {
		fields := map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", x.amount, "0")}}
		if x.excluded {
			fields["vat_turnover_class"] = "domestic_excluded"
		}
		inv := issue(t, c, invoiceForm(buyer.ID, fields))
		onInvoice(t, c, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": x.amount}).AssertFlash("toast.code", "PAYMENT_RECORDED")
	}
	dashboardPage(c, "").AssertProp("annualTurnover.current", "270.00")
}

func TestGermanCashExportStopsAtAnOverpaymentIncludingEarlierYears(t *testing.T) {
	for _, tc := range []struct{ first, last string }{{"0", "238"}, {"60", "59.01"}, {"60", "59"}} {
		t.Run(tc.first+"+"+tc.last, func(t *testing.T) {
			c, a := ownerClient(t)
			buyer := germanCompany(t, c, a)
			if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
				t.Fatal(err)
			}
			i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2025-12-01", "currency": "EUR", "lines": []any{line("Design", "1", "100", "19")}}))
			if tc.first != "0" {
				onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2025-12-31", "amount": tc.first}).AssertFlash("toast.code", "PAYMENT_RECORDED")
			}
			onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-01-03", "amount": tc.last}).AssertFlash("toast.code", "PAYMENT_RECORDED")
			export := c.WithHeader("X-Account-ID", itoa(a.ID)).GetJSON("/reports/accounting/eur?year=2026")
			if tc.last == "59" {
				files := zipped(t, export.AssertOK().Body)
				if !strings.Contains(files["Anlage-EUER.csv"], "140;Vereinnahmte Umsatzsteuer;9,42") || !strings.Contains(files["Zahlungen.csv"], ";49,58;9,42;59,00;") {
					t.Fatal(files)
				}
				return
			}
			export.AssertStatus(422).AssertJSONPath("code", "GERMAN_ACCOUNTING_REVIEW").AssertJSONPath("kind", "invoice").AssertJSONPath("id", i.ID).AssertHeaderMissing("Content-Disposition")
		})
	}
}

func TestGermanCashRatesWhenVATIsZero(t *testing.T) {
	c, a := ownerClient(t)
	buyer := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	paid := func(amount string, lines ...any) int64 {
		t.Helper()
		i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": lines}))
		onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-11-07", "amount": amount}).AssertFlash("toast.code", "PAYMENT_RECORDED")
		return i.ID
	}
	paid("1200", line("Books", "1", "1900", "7"), line("Credit", "1", "-700", "19"))
	paid("0.02", line("Sample", "1", "0.02", "19"))
	paid("10", line("Exempt", "1", "10", "0"))
	client := c.WithHeader("X-Account-ID", itoa(a.ID))
	const path = "/reports/accounting/eur?year=2026"
	files := zipped(t, client.Get(path).AssertOK().Body)
	for _, want := range []string{";112;1200,00;0,00;1200,00;", ";112;0,02;0,00;0,02;", ";103;10,00;0,00;10,00;"} {
		if !strings.Contains(files["Zahlungen.csv"], want) {
			t.Error(files["Zahlungen.csv"])
		}
	}
	if !strings.Contains(files["Anlage-EUER.csv"], "15;112;Steuerpflichtige Erlöse;1200,02") {
		t.Error(files["Anlage-EUER.csv"])
	}
	id := paid("10.02", line("Exempt", "1", "10", "0"), line("Sample", "1", "0.02", "19"))
	client.GetJSON(path).AssertStatus(422).AssertJSONPath("code", "GERMAN_ACCOUNTING_REVIEW").AssertJSONPath("kind", "invoice").AssertJSONPath("id", id).AssertHeaderMissing("Content-Disposition")
}
