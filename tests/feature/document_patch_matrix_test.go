package feature_test

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDocumentNotePatch(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	for _, kind := range []string{"invoices", "expenses", "estimates"} {
		for _, money := range []struct{ currency, rate string }{{"CZK", "1"}, {"EUR", "25.0371"}, {"USD", "22.4973"}} {
			for _, mode := range []string{"without_vat", "from_total_with_vat"} {
				for _, rounded := range []bool{false, true} {
					for _, issued := range []string{"2024-02-29", "2026-10-31"} {
						name := fmt.Sprintf("%s/%s/%s/round=%t/%s", kind, money.currency, mode, rounded, issued)
						t.Run(name, func(t *testing.T) {
							checkDocumentNotePatch(t, s, kind, money.currency, money.rate, mode, rounded, issued)
						})
					}
				}
			}
		}
	}
}

func checkDocumentNotePatch(t *testing.T, s invoicesAPI, kind, currency, rate, mode string, rounded bool, issued string) {
	t.Helper()
	form := map[string]any{
		"contact_id": s.buyer.ID, "issued_on": issued,
		"currency": currency, "exchange_rate": rate,
		"vat_price_mode": mode, "round_total": rounded,
		"lines": []any{line("Design", "1.25", "199.995", "21"), line("Print", "3", "10.54", "12"), line("Shipping", "1", "40", "0")},
	}
	if kind == "expenses" {
		form["received_on"] = issued
	}
	path := s.path("/" + kind)
	id := invCreatedID(s.api.PostJSON(path, form).AssertCreated())
	path += "/" + itoa(id)

	before := s.api.Get(path).AssertOK().AssertJSONPath("currency", currency).AssertJSONPath("issued_on", issued).
		AssertJSONPath("vat_price_mode", mode).AssertJSONPath("round_total", rounded).JSON[map[string]any]()
	s.api.PatchJSON(path, map[string]any{"private_note": "Reviewed"}).AssertOK()
	after := s.api.Get(path).AssertOK().AssertJSONPath("private_note", "Reviewed").JSON[map[string]any]()

	for field, want := range before {
		if field == "private_note" || field == "updated_at" {
			continue
		}
		if got, ok := after[field]; !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("note edit changed %s from %v to %v", field, want, got)
		}
	}
}
