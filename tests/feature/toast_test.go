package feature_test

import (
	"net/http"
	"testing"
)

func TestEveryToastCarriesAnIDOfItsOwn(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)

	issue := func() string {
		return submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"next_step": "new_invoice"})).
			AssertFlash("toast.code", "INVOICE_ISSUED").Flash[string]("toast.id")
	}
	first, second := issue(), issue()
	if first == "" || first == second {
		t.Errorf("toast ids %q and %q, want two different ones", first, second)
	}
}
