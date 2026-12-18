package feature_test

import "testing"

func TestReverseChargeReceipts(t *testing.T) {
	for _, rate := range []string{"0", "12", "21"} {
		for _, currency := range []string{"CZK", "EUR"} {
			t.Run(currency+"/"+rate, func(t *testing.T) {
				c, _ := ownerClient(t)
				c.TravelTo(day(t, "2026-11-20"))
				becomeVatPayer(t, c)
				supplier := addContact(t, c, map[string]any{"country": "DE", "name": "Cloud", "vat_no": "DE136695976"})
				price, exchange, first, second := "1000", "1", "400", "600"
				if currency == "EUR" {
					price, exchange, first, second = "40", "25", "16", "24"
				}
				e := record(t, c, expenseForm(supplier.ID, map[string]any{"currency": currency, "exchange_rate": exchange, "transferred_tax_liability": true, "lines": []any{line("Service", "1", price, rate)}}))
				for _, payment := range []struct{ amount, local string }{{first, "400"}, {second, "600"}} {
					p := map[string]any{"paid_on": "2026-11-05", "amount": payment.amount}
					if currency == "EUR" {
						p["local_amount"] = payment.local
					}
					onExpense(t, c, "POST", e.ID, "/payments", p, "PAYMENT_RECORDED")
				}
				if got := reportRows(c, "?year=2026&basis=paid&vat=vat_only")["total"].Expenses; got != "0.00" {
					t.Errorf("paid VAT %s, want zero", got)
				}
				for _, basis := range []string{"issued", "taxable", "paid", "cashflow"} {
					got := reportRows(c, "?year=2026&basis="+basis+"&vat=without_vat")["total"].Expenses
					if got != "1000.00" {
						t.Errorf("%s expense %s CZK, want 1000.00 after paying the exact net amount", basis, got)
					}
				}
			})
		}
	}
}
