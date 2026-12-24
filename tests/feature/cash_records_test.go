package feature_test

import (
	"net/http"
	"testing"
)

func TestPartialCashExpenseMatchesTheRecordedMovement(t *testing.T) {
	client, _ := ownerClient(t)
	cash := cashRegister(t, client)
	expense := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"lines": []any{line("Paper", "1", "120", "0")}}))
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "40", "bank_account_id": cash.ID}, "PAYMENT_RECORDED")
	ledger := ledgerOf(client, cash.ID)
	if len(ledger.Movements) != 1 || ledger.Movements[0].Amount != "-40.00" {
		t.Fatalf("unexpected cash ledger: %+v", ledger)
	}
	page := expensePage(client, expense.ID).ReloadOnly("cashVoucher")
	amount, on := page.Prop[string]("cashVoucher.amount"), page.Prop[string]("cashVoucher.date")
	if amount != "40.00" || on != "2026-11-05" {
		t.Errorf("cash voucher %s on %s, want 40.00 on 2026-11-05", amount, on)
	}
}

func TestUnpaidInvoiceCannotEvidenceCashReceived(t *testing.T) {
	client, _ := ownerClient(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"lines": []any{line("Work", "1", "500", "0")}}))
	page := invoicePage(client, inv.ID).ReloadOnly("cashReceipt")
	page.AssertProp("cashReceipt", nil)
}

func TestDefaultSecondTurnoverThreshold(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	sell(t, client, asseco(t, client).ID, "2026-03-02", "2536100", nil)
	page := reportPage(client, "")
	page.AssertProp("report.turnover.amount", "2536100.00").AssertProp("report.turnover.limit", "2000000.00")
	if got := page.Prop[string]("report.turnover.hard_limit"); got != "2536500.00" {
		t.Errorf("second default %s, want 2536500.00", got)
	}
}

func TestTaxableAdvanceDoesNotConsumeTheWholeProformaVAT(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	p := proforma(t, client, asseco(t, client), "final_invoice_paid", []any{line("Specified taxable work", "1", "200", "21")})
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-12-15", "amount": "121"})
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2025-01-05", "amount": "121"})
	for _, year := range []string{"2024", "2025"} {
		filter := "?year=" + year + "&basis=paid&vat="
		vat := reportPage(client, filter+"vat_only").Prop[string]("report.totals.income")
		net := reportPage(client, filter+"without_vat").Prop[string]("report.totals.income")
		if net != "100.00" || vat != "21.00" {
			t.Errorf("%s net %s VAT %s, want 100.00 and 21.00", year, net, vat)
		}
	}
}

func TestCashReceiptSelectsOnlyTheRequestedInvoicesCashMovement(t *testing.T) {
	client, _ := ownerClient(t)
	cash := cashRegister(t, client)
	contact := asseco(t, client)
	inv := issue(t, client, invoiceForm(contact.ID, nil))
	first := onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "25", "bank_account_id": cash.ID}).Prop[int64]("invoice.payments.0.id")
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-04", "amount": "30", "bank_account_id": cash.ID})
	invoicePage(client, inv.ID).ReloadOnly("cashReceipt").AssertProp("cashReceipt.amount", "30.00")
	query := "?cash_payment_id=" + itoa(first)
	client.Get("/invoices/"+itoa(inv.ID)+query).ReloadOnly("cashReceipt").AssertProp("cashReceipt.amount", "25.00").AssertProp("cashReceipt.date", "2026-11-02")
	other := issue(t, client, invoiceForm(contact.ID, nil))
	client.Get("/invoices/"+itoa(other.ID)+query).ReloadOnly("cashReceipt").AssertProp("cashReceipt", nil)
}

func TestReportForeignAdvanceCapsReceiptsInOriginalCurrency(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	p := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"currency": "EUR", "exchange_rate": "25", "document_type": "proforma", "proforma_followup": "none", "issued_on": "2025-12-01", "lines": []any{line("Consulting", "1", "200", "21")}}))
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2025-12-02", "amount": "121", "local_amount": "3146"})
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2026-01-03", "amount": "121", "local_amount": "3267"})
	reportPage(client, "?year=2026&basis=paid&vat=vat_only").AssertProp("report.totals.income", "567.00")
	reportPage(client, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.income", "2700.00")
}

func TestReportUnspecifiedAdvanceKeepsCashAndBlocksTaxDocument(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	p := s.create(t, map[string]any{"document_type": "proforma", "proforma_followup": "none", "lines": []any{line("Future work", "1", "200", "21")}})
	path := s.on(p.ID, "/payments")
	input := map[string]any{"paid_on": "2026-10-15", "amount": "121", "unspecified_advance": true}
	s.api.PostJSON(path, input).AssertCreated()
	page := invoicePage(s.web, p.ID)
	id := page.Prop[int64]("invoice.payments.0.id")
	reportPage(s.web, "?year=2026&basis=paid&vat=vat_only").AssertProp("report.totals.income", "0.00")
	reportPage(s.web, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.income", "121.00")
	page.AssertProp("invoice.payments.0.unspecified_advance", true).AssertProp("invoice.payments.0.can_issue_tax_document", false)
	assertAPIError(s.api.PostJSON(path+"/"+itoa(id)+"/tax-document", nil), http.StatusBadRequest, "INVOICE_STATE_UNCHANGED")
	input["proforma_followup"] = "tax_document"
	assertAPIError(s.api.PostJSON(path, input), http.StatusBadRequest, "UNSPECIFIED_ADVANCE_INVALID")
	s.guest.AssertDatabaseCount("invoices", 1)
	s.guest.AssertDatabaseCount("invoice_payments", 1)
	input["unspecified_advance"] = false
	s.api.PostJSON(path, input).AssertCreated()
	reportPage(s.web, "?year=2026&basis=paid&vat=vat_only").AssertProp("report.totals.income", "21.00")
	reportPage(s.web, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.income", "221.00")
}
