package feature_test

import (
	"net/http"
	"testing"
)

func TestISDOCKeepsTheSuppliersTaxWhenTheBuyerCannotDeductVAT(t *testing.T) {
	c, _ := ownerClient(t)
	supplier := asseco(t, c)
	for _, tc := range []struct{ mode, price string }{{"without_vat", "100"}, {"from_total_with_vat", "121"}} {
		e := recorded(t, c, expenseForm(supplier.ID, map[string]any{"vat_price_mode": tc.mode, "lines": []any{line("Parts", "1", tc.price, "21")}})).AssertProp("expense.total", "121.00").AssertProp("expense.vat_total", "21.00").Prop[expenseView]("expense")
		data := c.Get("/expenses/" + itoa(e.ID) + "/isdoc").AssertOK().Body
		assertContains(t, string(data), "<TaxAmount>21.00</TaxAmount>", "<PayableAmount>121.00</PayableAmount>")
	}
}

func TestPeppolUsesTheSameAccountingVATAsTheCzechInvoice(t *testing.T) {
	c, _ := ownerClient(t)
	saveCompany(t, c, map[string]any{"identities": ico("87654326"), "vat_no": "CZ87654326", "street": "Dlouhá 12", "city": "Praha", "zip": "110 00"})
	withBankAccount(c)
	buyer := asseco(t, c)
	for _, tc := range []struct{ mode, price, vat string }{{"without_vat", "0.02", "0.11"}, {"from_total_with_vat", "1", "4.34"}} {
		inv := issued(t, c, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "vat_price_mode": tc.mode, "lines": []any{line("Parts", "1", tc.price, "21")}})).AssertProp("invoice.vat_total_local", tc.vat).Prop[invoiceView]("invoice")
		path := "/invoices/" + itoa(inv.ID) + "/exports/"
		assertContains(t, string(c.Get(path+"isdoc").AssertOK().Body), "<TaxAmount>"+tc.vat+"</TaxAmount>")
		assertContains(t, string(c.Get(path+"peppol-ubl").AssertOK().Body), `<cbc:TaxAmount currencyID="CZK">`+tc.vat+"</cbc:TaxAmount>")
	}
}

func TestChangedInvoiceTaxPointRequiresAFreshForeignQuote(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	d := s.create(t, map[string]any{"currency": "EUR", "exchange_rate": "24.170", "issued_on": "2026-01-02", "taxable_fulfillment_due": "2026-01-02", "draft": true, "lines": []any{line("Work", "1", "100", "21")}})
	path := s.on(d.ID, "")
	change := map[string]any{"issued_on": "2026-01-12", "taxable_fulfillment_due": "2026-01-12"}
	assertAPIError(s.api.PatchJSON(path, change), http.StatusBadRequest, "DOCUMENT_EXCHANGE_RATE_REQUIRED")
	s.api.Get(path).AssertOK().AssertJSONPath("exchange_rate", "24.170000").AssertJSONPath("taxable_fulfillment_due", "2026-01-02")
	change["exchange_rate"] = "24.285"
	s.api.PatchJSON(path, change).AssertOK().AssertJSONPath("vat_rows.0.base_local", "2428.50").AssertJSONPath("vat_rows.0.vat_local", "509.99")
}

func TestCzechDomesticReverseChargeRequiresTheBuyersVATNumber(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	invoice := invoiceForm(s.buyer.ID, map[string]any{"lines": []any{line("Construction", "1", "100", "21")}})
	s.api.PostJSON(s.path("/invoices"), invoice).AssertCreated().AssertJSONPath("total", "121.00")
	invoice["transferred_tax_liability"] = true
	assertAPIError(s.api.PostJSON(s.path("/invoices"), invoice), http.StatusBadRequest, "CONTACT_VAT_ID_INVALID")
	s.guest.AssertDatabaseCount("invoices", 1)
	invoice["contact_id"] = asseco(t, s.web).ID
	s.api.PostJSON(s.path("/invoices"), invoice).AssertCreated().AssertJSONPath("total", "100.00").AssertJSONPath("transferred_tax_liability", true)
}

func TestAdvanceEarmarkedForOneRateCannotBeSpreadOverUnrelatedGoods(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "tax_document", "lines": proformaLines})
	input := map[string]any{"paid_on": "2026-10-15", "amount": "1120", "advance_vat_rate": "12"}
	s.api.PostJSON(s.on(p.ID, "/payments"), input).AssertCreated()
	docs := related(t, s.web, p.ID, "tax_document")
	if len(docs) != 1 {
		t.Fatalf("tax documents %v", docs)
	}
	s.api.Get(s.on(docs[0], "")).AssertOK().AssertJSONCount("vat_rows", 1).AssertJSONPath("vat_rows.0.base", "1000.00").AssertJSONPath("vat_rows.0.vat", "120.00")
	input["amount"] = "1120.01"
	assertAPIError(s.api.PostJSON(s.on(p.ID, "/payments"), input), http.StatusBadRequest, "ADVANCE_VAT_RATE_INVALID")
	s.guest.AssertDatabaseCount("invoices", 2)
	s.guest.AssertDatabaseCount("invoice_payments", 1)
	input["amount"] = "1120"
	input["advance_vat_rate"] = "10"
	assertAPIError(s.api.PostJSON(s.on(p.ID, "/payments"), input), http.StatusBadRequest, "ADVANCE_VAT_RATE_INVALID")
	s.guest.AssertDatabaseCount("invoices", 2)
	s.guest.AssertDatabaseCount("invoice_payments", 1)
	input["advance_vat_rate"] = "12"
	s.api.PostJSON(s.on(p.ID, "/payments"), input).AssertCreated()
	s.guest.AssertDatabaseCount("invoice_payments", 2)
	s.api.PostJSON(s.on(p.ID, "/payments"), map[string]any{"paid_on": "2026-10-18", "amount": "12100"}).AssertCreated()
	docs = related(t, s.web, p.ID, "tax_document")
	s.api.Get(s.on(docs[2], "")).AssertOK().AssertJSONCount("vat_rows", 1).AssertJSONPath("vat_rows.0.base", "10000.00").AssertJSONPath("vat_rows.0.vat", "2100.00")
}

func TestFinalInvoiceCanRecordDeliveryBeforePaymentAndRejectFutureSupply(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice_paid", "lines": []any{line("Parts", "1", "100", "21")}})
	input := map[string]any{"paid_on": "2026-10-15", "amount": "121", "supply_date": "2026-10-13"}
	s.api.PostJSON(s.on(p.ID, "/payments"), input).AssertCreated()
	docs := related(t, s.web, p.ID, "invoice")
	if len(docs) != 1 {
		t.Fatalf("final invoices %v", docs)
	}
	s.api.Get(s.on(docs[0], "")).AssertOK().AssertJSONPath("paid_on", "2026-10-15").AssertJSONPath("taxable_fulfillment_due", "2026-10-13")
	p = s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice_paid", "lines": []any{line("Parts", "1", "100", "21")}})
	input["supply_date"] = "2099-10-13"
	assertAPIError(s.api.PostJSON(s.on(p.ID, "/payments"), input), http.StatusBadRequest, "PROFORMA_SUPPLY_DATE_INVALID")
	s.guest.AssertDatabaseCount("invoices", 3)
	s.guest.AssertDatabaseCount("invoice_payments", 1)
	delete(input, "supply_date")
	s.api.PostJSON(s.on(p.ID, "/payments"), input).AssertCreated()
	final := related(t, s.web, p.ID, "invoice")[0]
	s.api.Get(s.on(final, "")).AssertOK().AssertJSONPath("issued_on", "2026-11-05").AssertJSONPath("taxable_fulfillment_due", "2026-10-15").AssertJSONPath("paid_on", "2026-10-15")
}

func TestPeppolCreditReturnsBothTaxAmountsWithTheOriginalSign(t *testing.T) {
	c, _ := ownerClient(t)
	saveCompany(t, c, map[string]any{"identities": ico("87654326"), "vat_no": "CZ87654326", "street": "Dlouhá 12", "city": "Praha", "zip": "110 00"})
	withBankAccount(c)
	buyer := asseco(t, c)
	body := map[string]any{"currency": "EUR", "exchange_rate": "25", "vat_price_mode": "from_total_with_vat", "lines": []any{line("Parts", "1", "1", "21")}}
	original := issue(t, c, invoiceForm(buyer.ID, body))
	body["document_type"] = "correction"
	body["corrected_invoice_id"] = original.ID
	body["note"] = "Returned parts"
	body["lines"] = []any{line("Parts", "-1", "1", "21")}
	fix := issue(t, c, invoiceForm(buyer.ID, body))
	data := c.Get("/invoices/" + itoa(fix.ID) + "/exports/peppol-ubl").AssertOK().Body
	assertContains(t, string(data), "<CreditNote", `<cbc:TaxAmount currencyID="CZK">4.34</cbc:TaxAmount>`, `<cbc:TaxAmount currencyID="EUR">0.17</cbc:TaxAmount>`, `<cbc:PayableAmount currencyID="EUR">1.00</cbc:PayableAmount>`)

	body["lines"] = []any{line("Parts", "1", "-1.10", "21")}
	body["round_total"] = true
	fix = issue(t, c, invoiceForm(buyer.ID, body))
	data = c.Get("/invoices/" + itoa(fix.ID) + "/exports/peppol-ubl").AssertOK().Body
	assertContains(t, string(data), "<CreditNote", `<cbc:CreditedQuantity unitCode="H87">1</cbc:CreditedQuantity>`, `<cbc:PriceAmount currencyID="EUR">0.9091</cbc:PriceAmount>`, `<cbc:PayableRoundingAmount currencyID="EUR">-0.10</cbc:PayableRoundingAmount>`, `<cbc:PayableAmount currencyID="EUR">1.00</cbc:PayableAmount>`)
}

func TestCzechInvoiceRejectsIncompatibleDeclaredExemptionsBeforeIssuance(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	german := addContact(t, s.web, map[string]any{"name": "German customer", "country": "DE", "vat_no": "DE123456788"})
	goods := line("Goods", "1", "100", "0")
	goods["vat_treatment"] = "intra-community"
	invoice := invoiceForm(german.ID, map[string]any{"lines": []any{goods}})
	s.api.PostJSON(s.path("/invoices"), invoice).AssertCreated().AssertJSONPath("total", "100.00")
	for _, patch := range []map[string]any{{"vat_treatment": "export"}, {"vat_rate": "21"}, {"outside_vat": true}} {
		for key, value := range patch {
			original := goods[key]
			goods[key] = value
			assertAPIError(s.api.PostJSON(s.path("/invoices"), invoice), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
			s.guest.AssertDatabaseCount("invoices", 1)
			goods[key] = original
		}
	}
	invoice["transferred_tax_liability"] = true
	assertAPIError(s.api.PostJSON(s.path("/invoices"), invoice), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("invoices", 1)
}

func TestAmbiguousHistoricalAdvancesCannotBeClaimedByGuessingTheirAllocation(t *testing.T) {
	for _, tc := range []struct{ name, received, supplied, rate, other, vat string }{
		{"2024 reduced rates", "2023-12-01", "2024-01-03", "15", "21", "27.00"},
		{"2027 catering drinks", "2026-12-01", "2027-01-03", "21", "12", "33.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newInvoicesAPI(t)
			becomeVatPayer(t, s.web)
			d := s.create(t, map[string]any{"issued_on": tc.received, "taxable_fulfillment_due": tc.received, "document_type": "tax_document", "lines": []any{line("Advance", "1", "100", tc.rate)}})
			s.guest.TravelTo(day(t, "2027-01-10"))
			f := invoiceForm(s.buyer.ID, map[string]any{"issued_on": tc.supplied, "taxable_fulfillment_due": tc.supplied, "tax_document_ids": []int64{d.ID}, "lines": []any{line("A", "1", "100", "12"), line("B", "1", "100", tc.other)}})
			assertAPIError(s.api.PostJSON(s.path("/invoices"), f), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
			s.guest.AssertDatabaseCount("invoices", 1)
			s.api.Get(s.on(d.ID, "")).AssertOK().AssertJSONPath("settled_by_id", nil)
			f["lines"] = []any{line("A", "2", "100", "12")}
			s.api.PostJSON(s.path("/invoices"), f).AssertCreated().AssertJSONPath("payable", "112.00").AssertJSONPath("vat_total", tc.vat)
		})
	}
}

func TestA2027DrinksInvoiceRefusesAdvancesTheSplitCannotPlace(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	advance := func(on string, lines ...any) int64 {
		return s.create(t, map[string]any{"issued_on": on, "taxable_fulfillment_due": on, "document_type": "tax_document", "lines": lines}).ID
	}
	drinks, food := advance("2026-11-02", line("Drinks", "1", "100", "21")), advance("2026-11-03", line("Food", "1", "100", "12"))
	lateDrinks := advance("2026-11-04", line("Drinks", "1", "100", "21"))
	mixed := advance("2026-12-01", line("Drinks", "1", "100", "21"), line("Food", "1", "100", "12"))
	s.guest.TravelTo(day(t, "2027-01-10"))
	banquet := func(ids ...int64) map[string]any {
		return invoiceForm(s.buyer.ID, map[string]any{"issued_on": "2027-01-03", "taxable_fulfillment_due": "2027-01-03", "tax_document_ids": ids, "lines": []any{line("Banquet", "4", "100", "12")}})
	}
	for _, ids := range [][]int64{{mixed}, {food, lateDrinks}} {
		assertAPIError(s.api.PostJSON(s.path("/invoices"), banquet(ids...)), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
		s.guest.AssertDatabaseCount("invoices", 4)
		for _, id := range ids {
			s.api.Get(s.on(id, "")).AssertOK().AssertJSONPath("settled_by_id", nil)
		}
	}
	s.api.PostJSON(s.path("/invoices"), banquet(drinks, food)).AssertCreated().AssertJSONPath("vat_total", "57.00").AssertJSONPath("payable", "224.00")
}

func TestA2026AdvanceSettlesTheStandardRateLinesOfA2027Invoice(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	advance := func(lines ...any) int64 {
		return s.create(t, map[string]any{"issued_on": "2026-12-01", "taxable_fulfillment_due": "2026-12-01", "document_type": "tax_document", "lines": lines}).ID
	}
	service, both := advance(line("Service", "1", "100", "21")), advance(line("Service", "1", "50", "21"), line("Book", "1", "20", "12"))
	s.guest.TravelTo(day(t, "2027-01-10"))
	invoice := func(id int64, service string) map[string]any {
		return invoiceForm(s.buyer.ID, map[string]any{"issued_on": "2027-01-03", "taxable_fulfillment_due": "2027-01-03", "tax_document_ids": []int64{id}, "lines": []any{line("Service", "1", service, "21"), line("Book", "1", "100", "12")}})
	}
	assertAPIError(s.api.PostJSON(s.path("/invoices"), invoice(service, "99.99")), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("invoices", 2)
	s.api.PostJSON(s.path("/invoices"), invoice(service, "100")).AssertCreated().AssertJSONPath("vat_total", "33.00").AssertJSONPath("payable", "112.00")
	s.api.PostJSON(s.path("/invoices"), invoice(both, "100")).AssertCreated().AssertJSONPath("vat_total", "33.00").AssertJSONPath("payable", "150.10")
}

func TestRefundRequiresUnambiguousExchangeRateOrder(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	ids := []int64{}
	for _, rate := range []string{"24", "25"} {
		d := s.create(t, map[string]any{"currency": "EUR", "exchange_rate": rate, "issued_on": "2026-10-12", "taxable_fulfillment_due": "2026-10-10", "document_type": "tax_document", "lines": []any{line("Advance", "1", "100", "21")}})
		ids = append(ids, d.ID)
	}
	f := invoiceForm(s.buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "26", "issued_on": "2026-10-17", "tax_document_ids": ids, "lines": []any{line("A", "1", "150", "21")}})
	assertAPIError(s.api.PostJSON(s.path("/invoices"), f), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	s.guest.AssertDatabaseCount("invoices", 2)
	for _, id := range ids {
		s.api.Get(s.on(id, "")).AssertOK().AssertJSONPath("settled_by_id", nil)
	}
	f["lines"] = []any{line("A", "1", "250", "21")}
	s.api.PostJSON(s.path("/invoices"), f).AssertCreated().AssertJSONPath("payable", "60.50")
}

func TestTinyAdvanceCannotCreateANegativeTaxDocumentLine(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "FR")
	saveCompany(t, s.web, map[string]any{"country": "FR", "vat_no": "FR40303265045", "street": "Example 1", "city": "Paris", "zip": "75001"})
	buyer := addContact(t, s.web, map[string]any{"country": "FR", "name": "Customer"})
	p := s.create(t, map[string]any{"contact_id": buyer.ID, "currency": "EUR", "document_type": "proforma", "proforma_followup": "tax_document", "lines": []any{
		line("A", "1", "100", "20"), line("B", "1", "100", "10"), line("C", "1", "100", "5.5"), line("D", "1", "1", "0"),
	}})
	for i, amount := range []string{"0.02", "0.02", "336.46"} {
		s.api.PostJSON(s.on(p.ID, "/payments"), map[string]any{"paid_on": "2026-10-15", "amount": amount}).AssertCreated()
		docs := related(t, s.web, p.ID, "tax_document")
		if len(docs) != i+1 {
			t.Fatalf("tax documents %v", docs)
		}
		doc := s.api.Get(s.on(docs[i], "")).AssertOK().AssertJSONPath("total", amount)
		if i < 2 {
			doc.AssertJSONPath("vat_rows.0.total", "0.01").AssertJSONPath("vat_rows.1.total", "0.01").AssertJSONPath("vat_rows.2.total", "0.00").AssertJSONPath("vat_rows.3.total", "0.00")
		} else {
			doc.AssertJSONPath("vat_rows.0.total", "119.98").AssertJSONPath("vat_rows.1.total", "109.98").AssertJSONPath("vat_rows.2.total", "105.50").AssertJSONPath("vat_rows.3.total", "1.00")
		}
	}
}
