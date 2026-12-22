package feature_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"
)

func TestANoteEditLeavesARoundedForeignCurrencyVatDocumentUnchanged(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	for _, kind := range []string{"invoices", "expenses", "estimates"} {
		t.Run(kind, func(t *testing.T) {
			issued := "2024-02-29"
			form := map[string]any{
				"contact_id": s.buyer.ID, "issued_on": issued, "currency": "EUR", "exchange_rate": "25.0371",
				"vat_price_mode": "from_total_with_vat", "round_total": true,
				"lines": []any{line("Design", "1.25", "199.995", "21"), line("Print", "3", "10.54", "12"), line("Shipping", "1", "40", "0")},
			}
			if kind == "expenses" {
				form["received_on"] = issued
			}
			path := s.path("/" + kind)
			path += "/" + itoa(idOfJSON(s.api.PostJSON(path, form).AssertCreated()))

			before := s.api.Get(path).AssertOK().AssertJSONPath("currency", "EUR").AssertJSONPath("issued_on", issued).
				AssertJSONPath("vat_price_mode", "from_total_with_vat").AssertJSONPath("round_total", true).JSON[map[string]any]()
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
		})
	}
}

func TestCreatingAndChangingADocumentRejectTheSameFields(t *testing.T) {
	long := strings.Repeat("x", 256)
	s := newInvoicesAPI(t)
	for _, tc := range []struct {
		path, table, kept string
		form              map[string]any
		invalid           map[string]any
	}{
		{"/invoices", "invoices", "custom_id", invoiceForm(s.buyer.ID, nil), map[string]any{
			"custom_id": long, "reverse_charge_code": "x", "number": long, "payment_reference": "abc", "due": 400,
			"payment_method": "bogus", "currency": "XXX", "language": "xx", "iban_visibility": "bogus", "theme": "bogus",
			"vat_price_mode": "bogus", "proforma_followup": "bogus", "order_number": long, "document_type": "bogus",
		}},
		{"/estimates", "estimates", "custom_id", estimateForm(s.buyer.ID, map[string]any{"expires_on": "2026-12-02"}), map[string]any{
			"custom_id": long, "document_type": "bogus", "number": long, "currency": "XXX", "language": "xx",
			"vat_price_mode": "bogus", "order_number": long,
		}},
		{"/expenses", "expenses", "custom_id", expenseForm(s.buyer.ID, nil), map[string]any{
			"custom_id": long, "reverse_charge_code": "x", "vat_deduction_percent": 101, "number": long,
			"original_number": long, "iban": "bad", "swift_bic": "bad", "payment_reference": "abc", "document_type": "bogus",
			"payment_method": "bogus", "currency": "XXX", "vat_price_mode": "bogus",
		}},
		{"/generators", "generators", "name", recurringForm(s.buyer.ID, nil), map[string]any{
			"name": long, "document_type": "bogus", "payment_method": "bogus", "due": 400, "currency": "XXX",
			"language": "xx", "iban_visibility": "bogus", "order_number": long, "theme": "bogus", "vat_price_mode": "bogus",
			"reverse_charge_code": "x", "period_unit": "bogus", "period_count": 0,
		}},
		{"/expense-generators", "expense_generators", "name", expenseGeneratorForm(s.buyer.ID, nil), map[string]any{
			"name": long, "document_type": "bogus", "original_number": long, "iban": "bad", "swift_bic": "bad",
			"payment_reference": "abc", "period_count": 0, "period_unit": "bogus", "due": 1000, "payment_method": "bogus",
			"currency": "XXX", "reverse_charge_code": "x", "vat_deduction_percent": 101, "vat_price_mode": "bogus",
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			created := maps.Clone(tc.form)
			maps.Copy(created, tc.invalid)
			want := slices.Sorted(maps.Keys(tc.invalid))
			errorsOf := func(res *webtest.Response) map[string]any {
				t.Helper()
				errs := res.AssertUnprocessable().JSON[struct {
					Errors map[string]any `json:"errors"`
				}]().Errors
				if got := slices.Sorted(maps.Keys(errs)); !slices.Equal(got, want) {
					t.Fatalf("rejected fields %v, want %v", got, want)
				}
				return errs
			}
			onCreate := errorsOf(s.api.PostJSON(s.path(tc.path), created))
			s.guest.AssertDatabaseMissing(tc.table, db.Values{"account_id": s.account.ID})
			id := idOfJSON(s.api.PostJSON(s.path(tc.path), tc.form).AssertCreated())
			onChange := errorsOf(s.api.PatchJSON(s.path(tc.path+"/"+itoa(id)), tc.invalid))
			s.guest.AssertDatabaseMissing(tc.table, db.Values{"id": id, tc.kept: tc.invalid[tc.kept]})
			if !reflect.DeepEqual(onCreate, onChange) {
				t.Errorf("create rejected with %v, change with %v", onCreate, onChange)
			}
		})
	}
}
