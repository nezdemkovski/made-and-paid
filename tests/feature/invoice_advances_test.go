package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

type detailView struct {
	ID      int64 `json:"id"`
	Related []struct {
		ID           int64   `json:"id"`
		Number       *string `json:"number"`
		DocumentType string  `json:"document_type"`
	} `json:"related"`
	Payments []struct {
		TaxDocumentID *int64 `json:"tax_document_id"`
	} `json:"payments"`
}

type unsettledDoc struct {
	ID int64 `json:"id"`
}

func related(t *testing.T, client *laraveltest.Client, id int64, docType string) []int64 {
	t.Helper()
	d := invoicePage(client, id).Prop[detailView]("invoice")
	var ids []int64
	for _, r := range d.Related {
		if r.DocumentType == docType {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

func proforma(t *testing.T, client *laraveltest.Client, buyer contact, followup string, lines []any) invoiceView {
	t.Helper()
	return issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "proforma", "proforma_followup": followup, "issued_on": "2024-10-10", "lines": lines}))
}

var proformaLines = []any{line("Vývoj e-shopu", "1", "10000", "21"), line("Školení", "1", "2000", "12")}

func TestAPaidProformaIssuesThePaidFinalInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "final_invoice_paid", []any{line("Záloha na vývoj", "1", "5000", "0")})
	invoicePage(client, p.ID).AssertProp("invoice.number", "1-2024-0001").AssertProp("invoice.proforma_followup", "final_invoice_paid")

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-12", "amount": "1000"}).AssertProp("invoice.status", "open")
	if finals := related(t, client, p.ID, "invoice"); len(finals) != 0 {
		t.Fatalf("a partial payment issued %v", finals)
	}
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "4000"}).AssertProp("invoice.status", "paid")

	finals := related(t, client, p.ID, "invoice")
	if len(finals) != 1 {
		t.Fatalf("final invoices: %v", finals)
	}
	invoicePage(client, finals[0]).
		AssertProp("invoice.status", "paid").AssertProp("invoice.issued_on", "2024-10-15").AssertProp("invoice.due_on", "2024-10-15").
		AssertProp("invoice.proforma_id", p.ID).AssertProp("invoice.payment_reference", "120240001").
		AssertProp("invoice.total", "5000.00").AssertProp("invoice.advances.0.total", "5000.00").AssertProp("invoice.advances_total", "5000.00").
		AssertProp("invoice.payable", "0.00").AssertProp("invoice.remaining", "0.00")
	invoiceList(client, "").AssertProp("invoices.total", 1).AssertProp("invoices.data.0.id", finals[0]).AssertProp("invoices.data.0.proforma_followup", nil)
	invoicePage(client, p.ID).AssertProp("invoice.settled_by_id", nil)
	page := client.From("/invoices/" + itoa(p.ID))
	assertFlashedError(submit(t, page, http.MethodDelete, "/invoices/"+itoa(p.ID), nil), "PROFORMA_HAS_DOCUMENTS")
	assertFlashedError(submit(t, page, http.MethodDelete, "/invoices/"+itoa(p.ID)+"/paid", nil), "PROFORMA_HAS_DOCUMENTS")
}

func TestAProformaPaidInTwoPaymentsGetsATaxDocumentForEachAndTheFinalInvoiceDeductsThem(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "tax_document", proformaLines)
	invoicePage(client, p.ID).AssertProp("invoice.total", "14340.00")

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "6050", "mark_as_paid": false})
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-25", "amount": "8290", "mark_as_paid": true}).AssertProp("invoice.status", "paid")

	docs := related(t, client, p.ID, "tax_document")
	if len(docs) != 2 {
		t.Fatalf("tax documents: %v", docs)
	}
	invoicePage(client, docs[0]).
		AssertProp("invoice.number", "DDP2026-0001").AssertProp("invoice.status", "paid").
		AssertProp("invoice.issued_on", "2026-11-05").AssertProp("invoice.paid_on", "2024-10-15").AssertProp("invoice.taxable_fulfillment_due", "2024-10-15").
		AssertProp("invoice.total", "6050.00").
		AssertProp("invoice.vat_rows.0.base", "4218.97").AssertProp("invoice.vat_rows.0.vat", "885.98").
		AssertProp("invoice.vat_rows.1.base", "843.79").AssertProp("invoice.vat_rows.1.vat", "101.26").
		AssertProp("invoice.lines.0.name", "Daňový doklad k přijaté platbě ze dne 15. 10. 2024 s VS 120240001 pro zálohovou fakturu č. 1-2024-0001.")
	invoicePage(client, docs[1]).AssertProp("invoice.number", "DDP2026-0002").
		AssertProp("invoice.vat_rows.0.base", "5781.03").AssertProp("invoice.vat_rows.0.vat", "1214.02").
		AssertProp("invoice.vat_rows.1.base", "1156.21").AssertProp("invoice.vat_rows.1.vat", "138.74")
	d := invoicePage(client, p.ID).Prop[detailView]("invoice")
	if d.Payments[0].TaxDocumentID == nil || *d.Payments[0].TaxDocumentID != docs[0] {
		t.Fatalf("the first payment's tax document: %v", d.Payments[0].TaxDocumentID)
	}

	client.Get("/invoices/create?proforma_id="+itoa(p.ID)).AssertOK().AssertProp("values.proforma_id", p.ID).AssertProp("values.proforma_number", "1-2024-0001").
		AssertProp("values.document_type", "invoice").AssertProp("values.payment_reference", "120240001")
	lookUpOnForm(client, "/invoices/create", "preview", invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": proformaLines})).
		AssertProp("preview.advances_total", "14340.00").AssertProp("preview.payable", "0.00")
	final := issue(t, client, invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": proformaLines}))
	invoicePage(client, final.ID).AssertProp("invoice.number", "2024-0001").
		AssertProp("invoice.advances_total", "14340.00").AssertProp("invoice.payable", "0.00").
		AssertProp("invoice.vat_rows_after_advances.0.rate", "21").AssertProp("invoice.vat_rows_after_advances.0.base", "0.00").AssertProp("invoice.vat_rows_after_advances.0.vat", "0.00").
		AssertProp("invoice.vat_rows_after_advances.1.base", "0.00").AssertProp("invoice.vat_rows_after_advances.1.vat", "0.00")
	invoicePage(client, docs[0]).AssertProp("invoice.settled_by_id", final.ID)
	depositXML := client.Get("/invoices/" + itoa(docs[0]) + "/exports/isdoc").AssertOK()
	assertContains(t, string(depositXML.Body), "<NonTaxedDeposits>", "<PaidDepositsAmount>6050.00</PaidDepositsAmount>", "<PayableAmount>0.00</PayableAmount>")
	settlementXML := client.Get("/invoices/" + itoa(final.ID) + "/exports/isdoc").AssertOK()
	assertContains(t, string(settlementXML.Body), "<TaxedDeposits>", "<AlreadyClaimedTaxExclusiveAmount>12000.00</AlreadyClaimedTaxExclusiveAmount>",
		"<AlreadyClaimedTaxInclusiveAmount>14340.00</AlreadyClaimedTaxInclusiveAmount>", "<PaidDepositsAmount>0.00</PaidDepositsAmount>", "<PayableAmount>0.00</PayableAmount>")
	assertFlashedError(submit(t, client.From("/invoices/"+itoa(docs[0])), http.MethodDelete, "/invoices/"+itoa(docs[0]), nil), "TAX_DOCUMENT_SETTLED")
}

func TestRoundingAFinalInvoiceRoundsTheAmountDueAfterTheTaxDocument(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	lines := []any{line("Vývoj e-shopu", "1", "1000.40", "21")}
	p := proforma(t, client, buyer, "tax_document", lines)
	invoicePage(client, p.ID).AssertProp("invoice.total", "1210.48")
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "605.30", "mark_as_paid": false})

	form := invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": lines, "round_total": true})
	lookUpOnForm(client, "/invoices/create", "preview", form).
		AssertProp("preview.advances_total", "605.30").AssertProp("preview.rounding", "-0.18").AssertProp("preview.payable", "605.00")
	final := issue(t, client, form)
	invoicePage(client, final.ID).AssertProp("invoice.vat_total", "210.08").AssertProp("invoice.rounding", "-0.18").
		AssertProp("invoice.total", "1210.30").AssertProp("invoice.payable", "605.00")
	isdoc := client.Get("/invoices/" + itoa(final.ID) + "/exports/isdoc").AssertOK()
	assertContains(t, string(isdoc.Body), "<PayableRoundingAmount>-0.18</PayableRoundingAmount>", "<PayableAmount>605.00</PayableAmount>")
}

func TestAProformaWithRatesOfOppositeSignsIsPaidWithoutAnAutomaticTaxDocument(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	lines := []any{line("Služba", "1", "1000", "21"), line("Odpočet", "1", "-1210", "0"), line("Kniha", "1", "100", "12")}
	p := proforma(t, client, buyer, "tax_document", lines)
	invoicePage(client, p.ID).AssertProp("invoice.total", "112.00")

	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "56", "mark_as_paid": false}).
		AssertProp("invoice.status", "open").AssertProp("invoice.payments.0.tax_document_id", nil).AssertProp("invoice.payments.0.can_issue_tax_document", false)
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-25", "amount": "1000", "mark_as_paid": true}).
		AssertProp("invoice.status", "paid").AssertProp("invoice.paid_amount", "1056.00").AssertProp("invoice.payments.1.tax_document_id", nil)
	if docs := related(t, client, p.ID, "tax_document"); len(docs) != 0 {
		t.Fatalf("tax documents: %v", docs)
	}

	payment := invoicePage(client, p.ID).Prop[int64]("invoice.payments.0.id")
	page := client.From("/invoices/" + itoa(p.ID))
	assertFlashedError(submit(t, page, http.MethodPost, "/invoices/"+itoa(p.ID)+"/payments/"+itoa(payment)+"/tax-document", nil), "TAX_DOCUMENT_MIXED_RATES")
	invoicePage(client, p.ID).AssertProp("invoice.payments.0.tax_document_id", nil)
	if docs := related(t, client, p.ID, "tax_document"); len(docs) != 0 {
		t.Fatalf("tax documents after the refused issue: %v", docs)
	}
}

func TestASettlementCannotApplyAnotherBuyersAdvance(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	other := apiContact(s.apiOwner, "Other buyer")
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none"})
	path := s.on(p.ID, "/payments")
	paid := s.api.PostJSON(path, map[string]any{"paid_on": "2026-11-03", "amount": "121"}).AssertCreated().JSON[paymentsView]()
	doc := s.api.PostJSON(path+"/"+itoa(paid.Payments[0].ID)+"/tax-document", nil).AssertCreated().JSON[invoiceView]()
	ids := []int64{doc.ID}
	for _, source := range []map[string]any{{"tax_document_ids": ids}, {"proforma_id": p.ID}} {
		assertAPIError(s.api.PostJSON(s.path("/invoices"), invoiceForm(other.ID, source)), http.StatusBadRequest, "SETTLEMENT_CONTACT")
	}
	draft := s.create(t, map[string]any{"draft": true, "tax_document_ids": ids})
	assertAPIError(s.api.PatchJSON(s.on(draft.ID, ""), map[string]any{"contact_id": other.ID, "draft": false}), http.StatusBadRequest, "SETTLEMENT_CONTACT")
	s.api.Get(s.on(doc.ID, "")).AssertOK().AssertJSONPath("settled_by_id", nil)
	s.api.PatchJSON(s.on(draft.ID, ""), map[string]any{"draft": false}).AssertOK().AssertJSONPath("advances_total", "121.00")
	assertAPIError(s.api.PatchJSON(s.on(draft.ID, ""), map[string]any{"contact_id": other.ID}), http.StatusBadRequest, "SETTLEMENT_CONTACT")
	s.api.Get(s.on(draft.ID, "")).AssertOK().AssertJSONPath("contact_id", float64(s.buyer.ID))
	s.api.Get(s.on(doc.ID, "")).AssertOK().AssertJSONPath("settled_by_id", float64(draft.ID))
}

func TestASettlementInvoiceDeductsChosenTaxDocumentsOnce(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "tax_document", proformaLines)
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "6050", "mark_as_paid": false})
	doc := related(t, client, p.ID, "tax_document")[0]
	unsettled := func() []unsettledDoc {
		return lookUpOnForm(client, "/invoices/create", "unsettledTaxDocuments", map[string]any{"contact_id": buyer.ID}).Prop[[]unsettledDoc]("unsettledTaxDocuments")
	}

	if docs := unsettled(); len(docs) != 1 || docs[0].ID != doc {
		t.Fatalf("unsettled: %+v", docs)
	}
	if docs := lookUpOnForm(stranger(client), "/invoices/create", "unsettledTaxDocuments", map[string]any{"contact_id": buyer.ID}).Prop[[]unsettledDoc]("unsettledTaxDocuments"); len(docs) != 0 {
		t.Fatalf("another account sees %+v", docs)
	}
	form := client.From("/invoices/create")
	submit(t, form, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "tax_document_ids": []int64{doc}})).
		AssertRedirectBackWithErrors("currency")
	client.AssertDatabaseCount("invoices", 2)
	settlement := issued(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2024-10-31", "lines": proformaLines, "tax_document_ids": []int64{doc}})).
		AssertProp("invoice.advances_total", "6050.00").AssertProp("invoice.payable", "8290.00").
		AssertProp("invoice.vat_rows_after_advances.0.base", "5781.03").AssertProp("invoice.vat_rows_after_advances.0.vat", "1214.02").Prop[invoiceView]("invoice")
	if docs := unsettled(); len(docs) != 0 {
		t.Fatalf("still unsettled: %+v", docs)
	}
	submit(t, form, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"tax_document_ids": []int64{doc}})).AssertRedirectBackWithErrors("tax_document_ids")
	client.AssertDatabaseCount("invoices", 3)

	final := issue(t, client, invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": proformaLines}))
	invoicePage(client, final.ID).AssertProp("invoice.advances_total", "0.00").AssertProp("invoice.payable", "14340.00").
		AssertPropCount("invoice.advances", 0)
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(final.ID), nil).AssertRedirect("/invoices")

	submit(t, client, http.MethodDelete, "/invoices/"+itoa(settlement.ID), nil).AssertRedirect("/invoices")
	if docs := unsettled(); len(docs) != 1 {
		t.Fatalf("unsettled after the trash: %+v", docs)
	}
	replacement := issue(t, client, invoiceForm(buyer.ID, map[string]any{"lines": proformaLines, "tax_document_ids": []int64{doc}}))
	assertFlashedError(submit(t, client.From("/trashed-invoices"), http.MethodPut, "/trashed-invoices/"+itoa(settlement.ID), nil), "INVOICE_STATE_UNCHANGED")
	client.Get("/trashed-invoices").AssertProp("invoices.total", 2)
	invoicePage(client, replacement.ID).AssertProp("invoice.advances_total", "6050.00")
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(replacement.ID), nil).AssertRedirect("/invoices")
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(doc), nil).AssertRedirect("/invoices")
	submit(t, form, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"tax_document_ids": []int64{doc}})).AssertRedirectBackWithErrors("tax_document_ids")
	client.AssertDatabaseCount("invoices", 5)
}

func TestACorrectionLowersAVatInvoiceWithAReasonAndASummary(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	original := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2024-10-07", "lines": []any{
		line("Služba A", "3", "1000", "21"), line("Služba B", "2", "250.555", "12"), line("Kniha", "1", "99.9", "0"), line("Sleva", "1", "-100", "21"),
	}}))

	client.Get("/invoices/create?correction_of="+itoa(original.ID)).AssertOK().AssertProp("values.document_type", "correction").
		AssertProp("values.corrected_invoice_id", original.ID).AssertProp("values.corrected_number", "2024-0001").
		AssertProp("values.lines.0.quantity", "-3").AssertProp("values.note", nil)
	lines := []any{line("Sleva za Službu A", "1", "-1000", "21"), line("Oprava Služby B", "1", "-50.111", "12")}
	correction := invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "issued_on": "2024-10-20", "lines": lines})
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", correction).AssertRedirectBackWithErrors("note")
	correction["note"] = "Sleva po reklamaci"
	lookUpOnForm(client, "/invoices/create", "preview", correction).
		AssertProp("preview.total", "-1266.12").AssertProp("preview.correction_summary.after.total", "2904.02")

	fix := issued(t, client, correction).
		AssertProp("invoice.number", "2024-0002").AssertProp("invoice.payment_reference", "20240001").
		AssertProp("invoice.total", "-1266.12").AssertProp("invoice.vat_rows.0.vat", "-210.00").AssertProp("invoice.vat_rows.1.vat", "-6.01").
		AssertProp("invoice.correction_summary.original.total", "4170.14").
		AssertProp("invoice.correction_summary.correction.base", "-1050.11").
		AssertProp("invoice.correction_summary.after.base", "2450.90").AssertProp("invoice.correction_summary.after.vat", "453.12").
		AssertProp("invoice.correction_summary.after.total", "2904.02").Prop[invoiceView]("invoice")

	issued(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "issued_on": "2024-10-22", "note": "Další sleva", "lines": []any{line("Sleva", "1", "-100", "21")}})).
		AssertProp("invoice.correction_summary.after.total", "2783.02")
	invoicePage(client, fix.ID).AssertProp("invoice.correction_summary.after.total", "2904.02")
	lookUpOnForm(client, "/invoices/"+itoa(fix.ID)+"/edit", "preview", correction).AssertProp("preview.correction_summary.after.total", "2904.02")
	invoicePage(client, original.ID).AssertProp("invoice.actions.cancel", false).AssertProp("invoice.actions.delete", false).AssertProp("invoice.actions.correct", true)
	page := client.From("/invoices/" + itoa(original.ID))
	assertFlashedError(submit(t, page, http.MethodDelete, "/invoices/"+itoa(original.ID), nil), "INVOICE_HAS_CORRECTION")
	assertFlashedError(submit(t, page, http.MethodPost, "/invoices/"+itoa(original.ID)+"/cancellation", nil), "INVOICE_STATE_UNCHANGED")
	if ids := related(t, client, original.ID, "correction"); len(ids) != 2 || ids[0] != fix.ID {
		t.Fatalf("corrections: %v", ids)
	}
}

func TestOnlyAVatPayerCorrectsAnIssuedInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	original := issue(t, client, invoiceForm(buyer.ID, nil))
	correction := invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "note": "Oprava"})

	form := client.From("/invoices/create")
	assertFlashedError(submit(t, form, http.MethodPost, "/invoices", correction), "CORRECTION_VAT_PAYER_ONLY")
	becomeVatPayer(t, client)
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	correction["corrected_invoice_id"] = draft.ID
	submit(t, form, http.MethodPost, "/invoices", correction).AssertRedirectBackWithErrors("corrected_invoice_id")
	client.AssertDatabaseCount("invoices", 2)
}

func TestAnEnglishFinalInvoiceDeductsTheAdvanceInEnglish(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	p := issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice_paid", "language": "en", "lines": []any{line("Záloha na projekt", "1", "5000", "0")}}))
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "5000"})

	html := htmlOf(client, related(t, client, p.ID, "invoice")[0])
	assertContains(t, html, "Záloha na projekt", "Advances paid", "Proforma invoice 1-2026-0001", "Total to be paid")
	assertLacks(t, html, "Zaplacené zálohy", "Celkem k úhradě")
}

func TestSettledTaxDocumentKeepsTheDeductedVAT(t *testing.T) {
	for _, change := range []string{"cancel", "retax"} {
		t.Run(change, func(t *testing.T) {
			s := newInvoicesAPI(t)
			c := s.web
			becomeVatPayer(t, c)
			b := asseco(t, c)
			p := proforma(t, c, b, "tax_document", []any{line("Deposit", "1", "100", "21")})
			onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "121"})
			d := related(t, c, p.ID, "tax_document")[0]
			i := issue(t, c, invoiceForm(b.ID, map[string]any{"tax_document_ids": []int64{d}, "issued_on": "2024-10-31", "lines": []any{line("Work", "1", "200", "21")}}))
			onInvoice(t, c, "POST", i.ID, "/payments", map[string]any{"paid_on": "2024-11-02", "amount": "121"})
			checkFiling := func() {
				t.Helper()
				reportPage(c, "?year=2024&basis=paid&vat=vat_only").AssertProp("report.totals.income", "42.00").AssertProp("report.rows.9.income", "21.00").AssertProp("report.rows.10.income", "21.00")
				periods := vatPeriods(c, "2024")
				if got := periods["11m"].OutputVat; got != "0.00" {
					t.Errorf("November VAT: %s", got)
				}
				if got := periods["10m"].OutputVat; got != "42.00" {
					t.Errorf("October VAT on the deposit and settlement: %s, want 42.00", got)
				}
			}
			checkFiling()
			events := eventNames(loggedEvents(c, ""))
			if change == "cancel" {
				assertAPIError(s.api.PostJSON(s.on(d, "/cancellation"), nil), 400, "INVOICE_STATE_UNCHANGED")
			} else {
				assertAPIError(s.api.PatchJSON(s.on(d, ""), map[string]any{"lines": []any{line("Deposit", "1", "121", "0")}}), 400, "TAX_DOCUMENT_SETTLED")
			}
			checkFiling()
			assertEvents(t, loggedEvents(c, ""), events...)
			s.api.Get(s.on(d, "")).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("vat_total", "21.00")
		})
	}
}

func TestTheVatOnlyReportBooksTheAdvanceInTheMonthOfItsTaxDocument(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2024-04-20"))
	becomeVatPayer(t, c)
	b := asseco(t, c)
	p := issue(t, c, invoiceForm(b.ID, map[string]any{
		"document_type": "proforma", "proforma_followup": "tax_document", "issued_on": "2024-03-10",
		"lines": []any{line("Deposit", "1", "100", "21")},
	}))
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-03-15", "amount": "121"})
	d := related(t, c, p.ID, "tax_document")[0]
	issue(t, c, invoiceForm(b.ID, map[string]any{"tax_document_ids": []int64{d}, "issued_on": "2024-04-10", "lines": []any{line("Work", "1", "200", "21")}}))
	periods := vatPeriods(c, "2024")
	if periods["3m"].OutputVat != "21.00" || periods["4m"].OutputVat != "21.00" {
		t.Fatalf("VAT statement March %s, April %s", periods["3m"].OutputVat, periods["4m"].OutputVat)
	}
	for _, basis := range []string{"issued", "taxable"} {
		march, april := "0.00", "42.00"
		if basis == "taxable" {
			march, april = "21.00", "21.00"
		}
		reportPage(c, "?year=2024&basis="+basis+"&vat=vat_only").AssertProp("report.rows.2.income", march).
			AssertProp("report.rows.3.income", april).AssertProp("report.totals.income", "42.00")
		reportPage(c, "?year=2024&basis="+basis+"&vat=with_vat").AssertProp("report.rows.2.income", "0.00").
			AssertProp("report.rows.3.income", "242.00").AssertProp("report.totals.income", "242.00")
	}
}

func TestPaidAdvanceKeepsItsTaxDocumentAndReducesTheFinalBalance(t *testing.T) {
	s := newInvoicesAPI(t)
	c := s.web
	becomeVatPayer(t, c)
	b := asseco(t, c)
	p := proforma(t, c, b, "tax_document", []any{line("Deposit", "1", "100", "21")})
	onInvoice(t, c, "POST", p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "121"})
	d := related(t, c, p.ID, "tax_document")[0]
	assertAPIError(s.api.PostJSON(s.on(d, "/cancellation"), nil), 400, "INVOICE_STATE_UNCHANGED")
	invoicePage(c, d).AssertProp("invoice.actions.cancel", false).AssertProp("invoice.status", "paid")
	if got := vatPeriods(c, "2024")["10m"].OutputVat; got != "21.00" {
		t.Errorf("advance changed October VAT to %s", got)
	}
	form := invoiceForm(b.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": []any{line("Work", "1", "200", "21")}})
	if _, err := db.Table("invoices").WhereEq("id", d).Update(c.Context(), db.Values{"status": "cancelled"}); err != nil {
		t.Fatal(err)
	}
	assertAPIError(s.api.PostJSON(s.path("/invoices"), form), 400, "ADVANCE_TAX_DOCUMENT_CANCELLED")
	c.AssertDatabaseCount("invoices", 2)
	s.api.DeleteJSON(s.on(d, "/cancellation")).AssertOK()
	s.api.PostJSON(s.path("/invoices"), form).AssertCreated().AssertJSONPath("advances_total", "121.00").AssertJSONPath("vat_rows_after_advances.0.vat", "21.00").AssertJSONPath("payable", "121.00")
}

func TestIssuingATaxDocumentFromAnExistingPaymentOpensTheNewDocument(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	withBankAccount(client)
	buyer := asseco(t, client)
	advance := proforma(t, client, buyer, "none", proformaLines)
	payment := onInvoice(t, client, http.MethodPost, advance.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "1210"}).
		AssertProp("invoice.payments.0.can_issue_tax_document", true).Prop[int64]("invoice.payments.0.id")
	path := "/payments/" + itoa(payment) + "/tax-document"
	other := proforma(t, client, buyer, "none", proformaLines)
	submit(t, client, http.MethodPost, "/invoices/"+itoa(other.ID)+path, nil).AssertNotFound()
	result := submit(t, client, http.MethodPost, "/invoices/"+itoa(advance.ID)+path, nil).
		AssertFlash("toast.code", "INVOICE_CREATED").AssertInertia("Invoices/Show").
		AssertProp("invoice.document_type", "tax_document").AssertProp("invoice.taxable_fulfillment_due", "2024-10-15").AssertProp("invoice.total", "1210.00")
	id := result.Prop[int64]("invoice.id")
	result.AssertRedirect("/invoices/" + itoa(id))
	invoicePage(client, advance.ID).AssertProp("invoice.payments.0.tax_document_id", id).AssertProp("invoice.payments.0.can_issue_tax_document", false)
}

func TestPaidFinalInvoiceKeepsTheSupplyDateSeparateFromPaymentAndIssue(t *testing.T) {
	for _, tc := range []struct{ country, currency, buyer, rate, local string }{
		{"DE", "EUR", "DE", "", "100.00"}, {"US", "USD", "CZ", "", "100.00"}, {"US", "EUR", "CZ", "1.10", "110.00"},
	} {
		t.Run(tc.country+"-"+tc.currency, func(t *testing.T) {
			s := newInvoicesAPI(t)
			companyIn(t, s.web, s.account, tc.country)
			buyer := addContact(t, s.web, map[string]any{"name": "Buyer", "country": tc.buyer})
			form := map[string]any{
				"document_type": "proforma", "proforma_followup": "final_invoice_paid", "contact_id": buyer.ID,
				"currency": tc.currency, "lines": []any{line("Work", "1", "100", "0")},
			}
			if tc.rate != "" {
				form["exchange_rate"] = tc.rate
			}
			p := s.create(t, form)
			invoicePage(s.web, p.ID).AssertProp("invoice.proforma_payment_fields.final_invoice_paid.supply_date", true)
			input := map[string]any{"paid_on": "2026-11-04", "amount": "100", "supply_date": "2026-11-05"}
			if tc.rate != "" {
				input["local_amount"] = tc.local
			}
			assertAPIError(s.api.PostJSON(s.on(p.ID, "/payments"), input), http.StatusBadRequest, "PROFORMA_SUPPLY_DATE_INVALID").AssertJSONCount("errors.supply_date", 1)
			s.guest.AssertDatabaseCount("invoices", 1)
			s.guest.AssertDatabaseCount("invoice_payments", 0)
			input["supply_date"] = "2026-11-03"
			s.api.PostJSON(s.on(p.ID, "/payments"), input).AssertCreated()
			finals := related(t, s.web, p.ID, "invoice")
			if len(finals) != 1 {
				t.Fatalf("final invoices: %v", finals)
			}
			final := s.api.Get(s.on(finals[0], "")).AssertOK().AssertJSONPath("issued_on", "2026-11-05").
				AssertJSONPath("taxable_fulfillment_due", "2026-11-03").AssertJSONPath("paid_on", "2026-11-04").AssertJSONPath("total", "100.00").AssertJSONPath("total_local", tc.local)
			if tc.rate != "" {
				final.AssertJSONPath("exchange_rate", "1.100000")
			}
		})
	}
}
