package feature_test

import (
	"testing"

	"app/support/statements"
)

func TestDebitCannotPayInvoice(t *testing.T) {
	for _, amt := range []string{"−1 000,00 Kč", "(1000.00)"} {
		t.Run(amt, func(t *testing.T) {
			c, _ := ownerClient(t)
			a := newBankAccount(c, "CZK")
			becomeVatPayer(t, c)
			b := asseco(t, c)
			i := issue(t, c, invoiceForm(b.ID, map[string]any{"lines": []any{line("X", "1", "1000", "0")}}))
			csv := "Datum;Částka;VS\n2026-12-01;" + amt + ";" + *i.PaymentReference + "\n"
			r := imported(t, c, a.ID, "a.csv", csv, columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2"))
			v := invoicePage(c, i.ID).Prop[map[string]any]("invoice")
			if r.Paired != 0 || v["paid_amount"] != "0.00" {
				t.Errorf("%s matched %d invoices, paid %v", amt, r.Paired, v["paid_amount"])
			}
		})
	}
}

func TestIncomingCannotSettleRefund(t *testing.T) {
	amt := "+0,99"
	c, _ := ownerClient(t)
	a := newBankAccount(c, "CZK")
	becomeVatPayer(t, c)
	b := asseco(t, c)
	i := issue(t, c, invoiceForm(b.ID, map[string]any{"lines": []any{line("X", "1", "1000", "0")}}))

	onInvoice(t, c, "POST", i.ID, "/paid", nil)
	i = issue(t, c, invoiceForm(b.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": i.ID, "note": "Refund", "lines": []any{line("X", "1", "-1", "0")}}))
	onLedger(t, c, "PATCH", a.ID, "", map[string]any{"payment_adjustment": true}, "LEDGER_ACCOUNT_SAVED")
	csv := "Datum;Částka;VS\n2026-12-01;" + amt + ";" + *i.PaymentReference + "\n"
	r := imported(t, c, a.ID, "a.csv", csv, columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2"))
	v := invoicePage(c, i.ID).Prop[map[string]any]("invoice")
	if r.Paired != 0 || v["paid_amount"] != "0.00" {
		t.Errorf("matched %d refunds, paid %v, remaining %v", r.Paired, v["paid_amount"], v["remaining"])
	}
	movements := unpairedOf(c, "incoming")
	if len(movements) != 1 {
		t.Fatalf("expected one unpaired transfer, got %+v", movements)
	}
	path := "/bank/movements/" + itoa(movements[0].ID)
	assertFlashedError(submit(t, c.From(path), "POST", path+"/pairing", map[string]any{"invoice_id": i.ID}), "PAIR_DIRECTION")
	invoicePage(c, i.ID).AssertProp("invoice.paid_amount", "0.00")

}

func TestImportIdentityIgnoresPresentation(t *testing.T) {
	c, _ := ownerClient(t)
	a := newBankAccount(c, "CZK")
	for _, s := range []string{"01.12.2026;100;000123", "2026-12-01;100;123"} {
		r := imported(t, c, a.ID, "a.csv", "Date;Amount;VS\n"+s, columns("date_column", "0", "amount_column", "1", "payment_reference_column", "2"))
		if balance := ledgerOf(c, a.ID).Account.Balance; balance != "100.00" {
			t.Fatalf("imported %d, balance %s", r.Imported, balance)
		}
	}
}

func TestSplitColumnsPreserveSigns(t *testing.T) {
	c, _ := ownerClient(t)
	a := newBankAccount(c, "CZK")
	csv := "Date;Debit Amount;Credit Amount\n2026-12-01;70;\n2026-12-02;;100"
	h, _, _ := statements.ParseCSV(csv)
	s := statements.SuggestColumns(h)
	mapping := columns("date_column", "0", "debit_column", "1", "credit_column", "2")
	if s.Amount != nil {
		mapping.Set("amount_column", itoa(int64(*s.Amount)))
	}
	r := imported(t, c, a.ID, "a.csv", csv, mapping)
	if balance := ledgerOf(c, a.ID).Account.Balance; r.Imported != 2 || balance != "30.00" {
		t.Fatalf("imported %d, balance %s", r.Imported, balance)
	}
}
