package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/support/tax/countries/de/vatreport"
)

func TestGermanReceiptsCrossLimitOnceAndExcludeAssetSales(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	buyer := germanCompany(t, c, a)
	for _, x := range []struct {
		amount, status, current, paidOn string
		asset                           bool
	}{
		{"90000", "warning", "90000.00", "2026-11-06", false},
		{"20000", "warning", "90000.00", "2026-11-07", true},
		{"10001", "exceeded", "100001.00", "2026-11-07", false},
	} {
		fields := map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", x.amount, "0")}}
		if x.asset {
			fields["vat_turnover_class"] = "domestic_excluded"
		}
		i := issue(t, c, invoiceForm(buyer.ID, fields))
		onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": x.paidOn, "amount": x.amount})
		r, err := actions.GermanTurnover(c.Context(), a.ID, 2026, false)
		if err != nil || string(r.Status) != x.status || r.Current != x.current || r.Status == vatreport.Exceeded && r.CrossingID != i.ID {
			t.Fatalf("%+v %v", r, err)
		}
	}
	c.TravelTo(day(t, "2026-11-05"))
	dashboardPage(c, "").AssertProp("annualTurnover.current", "0.00").AssertProp("annualTurnover.status", "normal")
	c.TravelTo(day(t, "2026-11-07"))
	dashboardPage(c, "").AssertProp("annualTurnover.current", "100001.00").AssertProp("annualTurnover.status", "exceeded")
}

func TestGermanReceiptsOnDifferentInvoicesOnTheSameDayHaveNoCrossingLink(t *testing.T) {
	c, a := ownerClient(t)
	buyer := germanCompany(t, c, a)
	const path = "/settings/reports"
	submit(t, c.From(path), http.MethodPut, path, map[string]any{"business_start_year": 2026}).AssertRedirect(path)
	sale := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "15000", "0")}})
	first := issue(t, c, sale)
	second := issue(t, c, sale)
	for _, id := range []int64{second.ID, first.ID} {
		onInvoice(t, c, http.MethodPost, id, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": "15000"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
	}
	for _, page := range []*webtest.Response{dashboardPage(c, ""), reportPage(c, "?year=2026")} {
		page.AssertProp("annualTurnover.start_known", true).AssertProp("annualTurnover.limit", "25000.00").
			AssertProp("annualTurnover.current", "30000.00").AssertProp("annualTurnover.status", "exceeded").
			AssertProp("annualTurnover.crossing_id", 0)
	}
}

func TestGermanReceiptsWithSameDayRefundNeverAttributeALaterInvoice(t *testing.T) {
	for _, amounts := range [][2]string{{"-2000", "24000"}, {"24000", "-2000"}} {
		t.Run(amounts[0]+" first", func(t *testing.T) {
			c, a := ownerClient(t)
			buyer := germanCompany(t, c, a)
			const path = "/settings/reports"
			submit(t, c.From(path), http.MethodPut, path, map[string]any{"business_start_year": 2026}).AssertRedirect(path)
			pay := func(amount, date string) {
				i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", amount, "0")}}))
				onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": date, "amount": amount}).AssertFlash("toast.code", "PAYMENT_RECORDED")
			}
			check := func(total string, status vatreport.Status, above bool) {
				for _, page := range []*webtest.Response{dashboardPage(c, ""), reportPage(c, "?year=2026")} {
					page.AssertProp("annualTurnover.current", total).AssertProp("annualTurnover.status", string(status)).
						AssertProp("annualTurnover.above_limit", above).AssertProp("annualTurnover.crossing_id", 0)
				}
			}
			pay("2000", "2026-11-05")
			for _, amount := range amounts {
				pay(amount, "2026-11-06")
			}
			check("24000.00", vatreport.ReviewOrder, false)
			pay("2000", "2026-11-07")
			check("26000.00", vatreport.Exceeded, true)
		})
	}
}

func TestGermanVATUsesCashOrSupplyForSalesAndReceiptForPartialInput(t *testing.T) {
	c, a := ownerClient(t)
	buyer := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{line("Design", "1", "100", "19")}}))
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-12-01", "amount": "59.50"})
	record(t, c, expenseForm(buyer.ID, map[string]any{"currency": "EUR", "received_on": "2026-12-02", "vat_deduction_percent": 50, "lines": []any{line("Equipment", "1", "100", "19")}}))
	for _, x := range []struct {
		month   int
		cash    bool
		balance string
	}{{11, false, "19.00"}, {11, true, "0.00"}, {12, true, "0.00"}, {12, false, "-9.50"}} {
		r, err := actions.GermanVAT(c.Context(), a.ID, 2026, x.month, 1, x.cash)
		if err != nil || r.Balance != x.balance || x.month == 12 && x.cash && len(r.Sources) != 2 {
			t.Fatalf("%+v: %+v %v", x, r, err)
		}
	}
}

func TestGermanZMSeparatesGoodsAndServicesForOneVATID(t *testing.T) {
	c, a := ownerClient(t)
	germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	buyer := addContact(t, c, map[string]any{"country": "AT", "name": "Kunde", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	good := line("Lamp", "1", "101.55", "0")
	good["vat_treatment"] = models.VatIntraCommunity
	export := line("Spare", "1", "12", "0")
	export["vat_treatment"] = models.VatExport
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{good, export}}))
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "lines": []any{good}}))
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "transferred_tax_liability": true, "lines": []any{line("Consulting", "1", "120", "0")}}))
	r, err := actions.GermanVAT(c.Context(), a.ID, 2026, 10, 3, true)
	if err != nil || len(r.ZM) != 2 || r.ZM[0].VATID != "ATU12345675" || r.ZM[0].Kind != "L" || r.ZM[0].Base != "203" || r.ZM[1].Kind != "S" || r.ZM[1].Base != "120" || len(r.Sources) != 4 || r.Sources[1].Position != 2 || r.Sources[1].Box != vatreport.Export {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGermanEUAcquisitionsAndServicesAccountForOutputAndPartialInput(t *testing.T) {
	c, a := ownerClient(t)
	germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	supplier := addContact(t, c, map[string]any{"country": "AT", "name": "Lieferant", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	for _, kind := range []models.EUPurchase{models.EUGoods, models.EUService} {
		form := expenseForm(supplier.ID, map[string]any{"currency": "EUR", "transferred_tax_liability": true, "eu_purchase": kind, "vat_deduction_percent": 50, "lines": []any{line("Purchase", "1", "100", "19")}})
		record(t, c, form)
		form["transferred_tax_liability"] = false
		assertFlashedError(submit(t, c.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertInvalid("eu_purchase"), "EU_PURCHASE_INVALID")
	}
	c.AssertDatabaseCount("expenses", 2)
	r, err := actions.GermanVAT(c.Context(), a.ID, 2026, 11, 1, false)
	if err != nil || len(r.Lines) != 4 || r.Lines[1].Box != "46" || r.Lines[1].TaxBox != "47" || r.Lines[1].Tax != "19.00" || r.Balance != "19.00" || len(r.ZM) != 0 || len(r.Issues) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGermanCashReportUsesAllSameDayReceiptsOnOldInvoices(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	buyer := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2024-12-19", "currency": "EUR", "lines": []any{line("Design", "1", "100", "19")}}))
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2024-12-26", "amount": "59.50"})
	for _, amount := range []string{"23.80", "35.70"} {
		onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-02-12", "amount": amount})
	}
	r, err := actions.GermanVAT(c.Context(), a.ID, 2026, 2, 1, true)
	if err != nil || len(r.Sources) != 2 || r.Sources[0].ID != i.ID || r.Sources[0].Base != "20.00" || r.Sources[1].Base != "30.00" || r.Balance != "9.50" {
		t.Fatalf("old invoice receipts: %+v %v", r, err)
	}
}

func TestGermanCashSalesUseReceiptMonthAndEUServiceAdvancesUsePaymentDate(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	withBundesbank(c)
	buyer := germanCompany(t, c, a)
	_, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer})
	if err != nil {
		t.Fatal(err)
	}
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-01-15", "taxable_fulfillment_due": "2026-01-15", "currency": "USD", "lines": []any{line("Design", "1", "1173.80", "19")}}))
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-02-12", "amount": "1396.82", "local_amount": "1181.34", "account_amount": "1181.34"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
	supplier := addContact(t, c, map[string]any{"country": "AT", "name": "Lieferant", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	e := record(t, c, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-01-01", "taxable_fulfillment_due": "2026-03-01", "currency": "EUR", "transferred_tax_liability": true, "eu_purchase": models.EUService, "vat_deduction_percent": 0, "lines": []any{line("Purchase", "1", "100", "19")}}))
	onExpense(t, c, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-01-10", "amount": "100"}, "PAYMENT_RECORDED")

	for _, tc := range []struct {
		month   int
		balance string
	}{{1, "19.00"}, {2, "188.48"}, {3, "0.00"}} {
		report, err := actions.GermanVAT(c.Context(), a.ID, 2026, tc.month, 1, true)
		if err != nil || report.Balance != tc.balance || len(report.Issues) > 0 {
			t.Errorf("month %d: %+v %v", tc.month, report, err)
		}
	}

	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_mode": models.VatModeNonPayer}); err != nil {
		t.Fatal(err)
	}
	c.WithHeader("X-Account-ID", itoa(a.ID)).GetJSON("/reports/accounting/vat?month=2").AssertOK().AssertJSONPath("worksheet.issues.0", "review_status")
}

func TestGermanForeignEUServiceConvertsOnlyTheBalanceAtSupply(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	withBundesbank(c)
	germanCompany(t, c, a)
	_, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer})
	if err != nil {
		t.Fatal(err)
	}
	supplier := addContact(t, c, map[string]any{"country": "AT", "name": "Lieferant", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})
	e := record(t, c, expenseForm(supplier.ID, map[string]any{
		"issued_on": "2026-02-05", "taxable_fulfillment_due": "2026-02-05", "currency": "USD",
		"transferred_tax_liability": true, "eu_purchase": models.EUService, "vat_deduction_percent": 0,
		"lines": []any{line("Design", "1", "82.76", "19")},
	}))
	onExpense(t, c, http.MethodPost, e.ID, "/payments", map[string]any{
		"paid_on": "2026-01-08", "amount": "41.38", "local_amount": "35", "account_amount": "35",
	}, "PAYMENT_RECORDED")

	for _, want := range []struct {
		month     int
		base, tax string
	}{{1, "35.25", "6.70"}, {2, "35.00", "6.65"}} {
		r, err := actions.GermanVAT(c.Context(), a.ID, 2026, want.month, 1, false)
		if err != nil || len(r.Issues) != 0 || len(r.Sources) != 1 || r.Sources[0].Base != want.base || r.Balance != want.tax {
			t.Errorf("month %d: %+v %v", want.month, r, err)
		}
	}
}

func TestGermanPrepaidServiceAppearsInZMAtSupply(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	germanCompany(t, c, a)
	_, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer})
	if err != nil {
		t.Fatal(err)
	}
	buyer := addContact(t, c, map[string]any{"country": "AT", "name": "Kunde", "vat_no": "ATU12345675", "city": "Wien", "street": "Ring 2", "zip": "1010"})

	form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-11-02", "currency": "EUR", "transferred_tax_liability": true, "lines": []any{line("Consulting", "1", "120", "0")}, "document_type": "proforma", "proforma_followup": "none"})
	p := issue(t, c, form)
	onInvoice(t, c, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "120"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-06", "currency": "EUR", "transferred_tax_liability": true, "lines": []any{line("Consulting", "1", "120", "0")}, "proforma_id": p.ID}))
	r, err := actions.GermanVAT(c.Context(), a.ID, 2026, 12, 1, true)
	if err != nil || len(r.ZM) != 1 || r.ZM[0].Base != "120" || r.ZM[0].Kind != vatreport.B2BService || len(r.Lines) != 1 || r.Lines[0].Box != vatreport.Service || r.Lines[0].Base != "120" {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestGermanLinkedAdvanceConvertsOnlyTheBalanceAtSupply(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	withBundesbank(c)
	buyer := germanCompany(t, c, a)
	_, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer})
	if err != nil {
		t.Fatal(err)
	}
	p := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-01-05", "currency": "USD", "document_type": "proforma", "proforma_followup": "tax_document", "lines": []any{line("Design", "1", "1173.80", "19")}}))
	onInvoice(t, c, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2026-01-08", "amount": "1396.82", "local_amount": "1190", "account_amount": "1190"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
	if len(related(t, c, p.ID, "tax_document")) != 1 {
		t.Fatal("missing advance tax document")
	}
	issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-02-05", "taxable_fulfillment_due": "2026-02-05", "currency": "USD", "proforma_id": p.ID, "lines": []any{line("Design", "1", "2347.60", "19")}}))
	for m, want := range []string{"190.00", "188.48"} {
		r, err := actions.GermanVAT(c.Context(), a.ID, 2026, m+1, 1, false)
		if err != nil || len(r.Issues) > 0 || r.Balance != want {
			t.Fatalf("%+v %v", r, err)
		}
	}
}

func TestGermanIssuedDocumentsKeepVATFieldsAcrossAChangeOfPayerStatus(t *testing.T) {
	c, a := ownerClient(t)
	buyer := germanCompany(t, c, a)
	sale := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "vat_turnover_class": "domestic_excluded", "lines": []any{line("Asset", "1", "100", "0")}})
	i := issue(t, c, sale)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	expense := expenseForm(buyer.ID, map[string]any{"currency": "EUR", "received_on": "2026-12-02", "vat_deduction_percent": 50, "lines": []any{line("Equipment", "1", "100", "19")}})
	e := record(t, c, expense)
	sale["note"] = "Updated sale"
	onInvoice(t, c, http.MethodPut, i.ID, "", sale).AssertValid()
	c.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "note": "Updated sale", "vat_turnover_class": "domestic_excluded"})
	companyIn(t, c, a, "DE")
	expense["description"] = "Updated expense"
	path := "/expenses/" + itoa(e.ID)
	lookUpOnForm(c, path+"/edit", "preview", expense).AssertProp("preview.total", "119.00")
	c.Get("/expenses/create?duplicate_of=" + itoa(e.ID)).AssertOK().AssertPropMissing("values.vat_deduction_percent")
	submit(t, c, http.MethodPut, path, expense).AssertRedirect(path).AssertValid()
	c.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "description": "Updated expense", "vat_payer": true, "vat_deduction_percent": 50})
}

func TestGermanDraftDropsAnUnavailableDeductionBeforeEditing(t *testing.T) {
	c, a := ownerClient(t)
	supplier := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	form := expenseForm(supplier.ID, map[string]any{"currency": "EUR", "received_on": "2026-12-02", "draft": true, "vat_deduction_percent": 50, "lines": []any{line("Equipment", "1", "100", "19")}})
	draft := record(t, c, form)
	path := "/expenses/" + itoa(draft.ID)
	c.Get(path+"/edit").AssertOK().AssertProp("values.vat_deduction_percent", 50)
	companyIn(t, c, a, "DE")
	c.Get(path + "/edit").AssertOK().AssertPropMissing("values.vat_deduction_percent")
	c.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "draft": true, "vat_deduction_percent": 50})
	api := mcpClient(t, c, a)
	mcpConfirmed(t, api, c, "update_expense", map[string]any{"expense_id": draft.ID, "original_number": "DE-2"}).AssertJSONPath("result.structuredContent.id", draft.ID)
	c.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "draft": true, "original_number": "DE-2", "vat_deduction_percent": nil})
	delete(form, "vat_deduction_percent")
	form["draft"] = false
	submit(t, c, http.MethodPut, path, form).AssertRedirect(path).AssertValid()
	c.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "draft": false, "vat_payer": false, "vat_deduction_percent": nil})
}

func TestGermanDraftDropsTurnoverExclusionAfterVATRegistration(t *testing.T) {
	s := newInvoicesAPI(t)
	c, a := s.web, s.account
	buyer := germanCompany(t, c, a)
	form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "draft": true, "vat_turnover_class": "domestic_excluded", "lines": []any{line("Asset", "1", "100", "0")}})
	edit := issue(t, c, form)
	partial := issue(t, c, form)
	final := issue(t, c, form)
	path := "/invoices/" + itoa(edit.ID)
	c.Get(path+"/edit").AssertOK().AssertProp("values.vat_turnover_class", "domestic_excluded")
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	c.Get(path + "/edit").AssertOK().AssertPropMissing("values.vat_turnover_class")
	c.AssertDatabaseHas("invoices", db.Values{"id": edit.ID, "vat_turnover_class": "domestic_excluded"})
	form["note"] = "Edited"
	submit(t, c, http.MethodPut, path, form).AssertValid().AssertRedirect(path)
	c.AssertDatabaseHas("invoices", db.Values{"id": edit.ID, "draft": true, "note": "Edited", "vat_turnover_class": nil})
	s.api.PatchJSON(s.on(partial.ID, ""), map[string]any{"note": "Updated"}).AssertOK()
	c.AssertDatabaseHas("invoices", db.Values{"id": partial.ID, "draft": true, "note": "Updated", "vat_turnover_class": nil})
	s.api.PatchJSON(s.on(final.ID, ""), map[string]any{"draft": false}).AssertOK()
	c.AssertDatabaseHas("invoices", db.Values{"id": final.ID, "draft": false, "vat_turnover_class": nil})
	assertAPIError(s.api.PatchJSON(s.on(partial.ID, ""), map[string]any{"vat_turnover_class": "domestic_excluded"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
	c.AssertDatabaseHas("invoices", db.Values{"id": partial.ID, "vat_turnover_class": nil})
}
