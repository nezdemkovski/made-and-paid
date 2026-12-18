package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/models"
	amounts "app/support/money"
	"app/support/tax/decimal"
)

func TestMatchedIncomeAndExpensesReconcile(t *testing.T) {
	for _, fx := range []struct{ currency, rate, local string }{
		{"CZK", "1", "1.00"},
		{"EUR", "25.0371", "25.04"},
		{"USD", "22.4973", "22.50"},
	} {
		for _, rounded := range []bool{false, true} {
			for _, mode := range []string{"without_vat", "from_total_with_vat"} {
				t.Run(fmt.Sprintf("%s/%s/round=%t", fx.currency, mode, rounded), func(t *testing.T) {
					c, _ := ownerClient(t)
					c.TravelTo(day(t, "2026-01-03"))
					becomeVatPayer(t, c)
					party := asseco(t, c)
					values := map[string]any{
						"issued_on": "2025-12-29", "taxable_fulfillment_due": "2025-11-30",
						"currency": fx.currency, "exchange_rate": fx.rate, "vat_price_mode": mode, "round_total": rounded,
						"lines": []any{line("Design", "1", "100.05", "21"), line("Print", "3", "10.54", "12")},
					}
					invoice := issue(t, c, invoiceForm(party.ID, values))
					expense := record(t, c, expenseForm(party.ID, values))
					inv, err := model.Find[models.Invoice](c.Context(), invoice.ID)
					if err != nil {
						t.Fatal(err)
					}
					gross := amounts.MustAmount(inv.TotalLocal)
					vat := amounts.MustAmount(inv.VatTotalLocal)
					local := decimal.MustParse(fx.local)
					remaining := decimal.Sub(gross, local)
					pay := func(date, amount, converted string) {
						t.Helper()
						p := map[string]any{"paid_on": date, "amount": amount}
						if fx.currency != "CZK" {
							p["local_amount"] = converted
						}
						onInvoice(t, c, "POST", invoice.ID, "/payments", p).AssertFlash("toast.code", "PAYMENT_RECORDED")
						onExpense(t, c, "POST", expense.ID, "/payments", p, "PAYMENT_RECORDED")
					}
					pay("2026-01-02", decimal.Sub(amounts.MustAmount(inv.Total), decimal.MustParse("1.00")).String(), remaining.String())
					pay("2025-12-31", "1.00", local.String())
					check := func(basis, month string, total, tax decimal.Money) {
						t.Helper()
						for view, want := range map[string]decimal.Money{"without_vat": total.Minus(tax), "with_vat": total, "vat_only": tax} {
							rows := reportRows(c, "?year="+month[:4]+"&basis="+basis+"&vat="+view)
							for _, key := range []string{month, "total"} {
								got := rows[key]
								if got.Income != want.String() || got.Expenses != want.String() || got.Result != "0.00" {
									t.Errorf("%s %s %s %s: want both %s CZK, got %+v", basis, view, month, key, want.String(), got)
								}
							}
						}
					}
					check("issued", "2025-12", decimal.NewMoney(gross), decimal.NewMoney(vat))
					check("taxable", "2025-11", decimal.NewMoney(gross), decimal.NewMoney(vat))
					check("paid", "2025-12", decimal.NewMoney(local), decimal.NewMoney(local))
					check("paid", "2026-01", decimal.NewMoney(remaining), decimal.NewMoney(decimal.Sub(vat, local)))
				})
			}
		}
	}
}
