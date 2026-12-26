package feature_test

import (
	"net/http"
	"testing"
)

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
