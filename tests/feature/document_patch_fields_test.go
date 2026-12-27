package feature_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
)

func storedRow(t *testing.T, client *laraveltest.Client, table string, id int64) map[string]any {
	t.Helper()
	text, err := db.SelectOne[string](client.Context(), "select to_jsonb(t)::text from "+table+" t where id = ?", id)
	if err != nil {
		t.Fatal(err)
	}
	var row map[string]any
	if err := json.Unmarshal([]byte(text), &row); err != nil {
		t.Fatal(err)
	}
	return row
}

func changedColumns(before, after map[string]any) map[string]any {
	changed := map[string]any{}
	for column, value := range after {
		if column != "updated_at" && column != "edit_version" && !reflect.DeepEqual(before[column], value) {
			changed[column] = value
		}
	}
	return changed
}

type patchTarget struct {
	name, path, table string
	form              map[string]any
}

func (s invoicesAPI) patchTargets(t *testing.T) []patchTarget {
	t.Helper()
	dealer := s.guest.Create(factories.Contact.For(&s.account), func(c *models.Contact) { c.Name, c.VatNo = "Auto Praha", new("CZ87654326") })
	german := s.guest.Create(factories.Contact.For(&s.account), func(c *models.Contact) { c.Name, c.Country = "Berlin Software", "DE" })
	bank := addBankAccount(t, s.web, map[string]any{"name": "Euro", "currency": "EUR"})
	text := map[string]any{"order_number": "PO-1", "note": "Note", "footer_note": "Footer", "custom_payment_method": "Barter", "payment_method": "custom"}
	foreign := map[string]any{"currency": "EUR", "exchange_rate": "25.5", "round_total": true, "vat_price_mode": "from_total_with_vat", "lines": []any{line("Design", "2", "121", "21")}}
	look := map[string]any{"language": "en", "iban_visibility": "always", "theme": "noir", "hide_bank_account": true, "show_already_paid_note": true, "due": 30}
	supplied := map[string]any{"original_number": "SUP-1", "payment_reference": "4242", "description": "Office", "bank_account_number": "123456/0100", "iban": "CZ6508000000192000145399", "swift_bic": "KOMBCZPP", "tags": []string{"rent"}}
	recurring := map[string]any{"start_on": "2027-01-31", "end_on": "2027-12-31", "period_unit": "month", "period_count": 2, "last_day_in_month": true}
	with := func(form map[string]any, groups ...map[string]any) map[string]any {
		for _, group := range groups {
			maps.Copy(form, group)
		}
		return form
	}
	return []patchTarget{
		{"invoice", "/invoices", "invoices", with(invoiceForm(s.buyer.ID, nil), text, foreign, look, map[string]any{
			"payment_reference": "4242", "custom_id": "ext", "private_note": "Private", "taxable_fulfillment_due": "2026-11-01", "tags": []string{"web"},
		})},
		{"proforma", "/invoices", "invoices", with(invoiceForm(s.buyer.ID, nil), map[string]any{"document_type": "proforma", "proforma_followup": "none"})},
		{"estimate", "/estimates", "estimates", with(estimateForm(s.buyer.ID, nil), foreign, map[string]any{
			"document_type": "quote", "language": "en", "expires_on": "2026-12-24", "order_number": "PO-1", "note": "Note", "footer_note": "Footer",
			"custom_id": "ext", "private_note": "Private", "tags": []string{"web"},
		})},
		{"expense", "/expenses", "expenses", with(expenseForm(s.buyer.ID, nil), supplied, foreign, map[string]any{
			"document_type": "bill", "received_on": "2026-11-04", "taxable_fulfillment_due": "2026-11-01", "due_on": "2026-11-16",
			"payment_method": "custom", "custom_payment_method": "Barter", "remind_due_date": true, "tax_deductible": true, "income_tax_cost": "10",
			"vat_deduction_percent": 40, "vat_coefficient": 60, "custom_id": "ext", "private_note": "Private",
		})},
		{"foreign service", "/expenses", "expenses", expenseForm(german.ID, map[string]any{
			"transferred_tax_liability": true, "vat_special_service": true, "lines": []any{line("Prague work", "1", "4000", "21")},
		})},
		{"car", "/expenses", "expenses", expenseForm(dealer.ID, map[string]any{
			"vat_car_limit": true, "vat_car_used_on": "2026-12-03", "vat_deduction_percent": 40, "lines": []any{line("Car", "1", "3000000", "21")},
		})},
		{"generator", "/generators", "generators", with(recurringForm(s.buyer.ID, nil), text, foreign, look, recurring, map[string]any{
			"document_type": "proforma", "bank_account_id": bank.ID, "send_email": true, "tax_date_at_end_of_last_month": true,
		})},
		{"expense generator", "/expense-generators", "expense_generators", with(expenseGeneratorForm(s.buyer.ID, nil), supplied, foreign, recurring, map[string]any{
			"document_type": "bill", "payment_method": "custom", "custom_payment_method": "Barter", "draft": true, "due": 30,
			"remind_due_date": true, "tax_deductible": true, "vat_deduction_percent": 40, "active": true,
		})},
		{"foreign expense generator", "/expense-generators", "expense_generators", expenseGeneratorForm(german.ID, map[string]any{
			"transferred_tax_liability": true, "reverse_charge_code": "5", "lines": []any{line("Cloud", "1", "4000", "21")},
		})},
	}
}

type patch struct{ send, want map[string]any }

func (s invoicesAPI) checkPatches(t *testing.T, target patchTarget, patches []patch) {
	t.Helper()
	for _, p := range append(patches, patch{map[string]any{}, map[string]any{}}) {
		id := idOfJSON(s.api.PostJSON(s.path(target.path), target.form).AssertCreated())
		before := storedRow(t, s.guest, target.table, id)
		s.api.PatchJSON(s.path(target.path+"/"+itoa(id)), p.send).AssertOK()
		if got := changedColumns(before, storedRow(t, s.guest, target.table, id)); !reflect.DeepEqual(got, p.want) {
			t.Errorf("patch %v changed %v, want %v", p.send, got, p.want)
		}
	}
}

func TestAPatchChangesOnlyTheColumnsItSends(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	off := func(fields ...string) []patch {
		var patches []patch
		for _, field := range fields {
			patches = append(patches, patch{map[string]any{field: false}, map[string]any{field: false}})
		}
		return patches
	}
	clear := func(fields ...string) []patch {
		var patches []patch
		for _, field := range fields {
			patches = append(patches, patch{map[string]any{field: nil}, map[string]any{field: nil}})
		}
		return patches
	}
	unsaved := map[string]any{"edit_version": "stale", "autosave": true, "autosave_key": "bad", "next_step": "bad", "proforma_id": 999, "inbox_file_id": 999}
	patches := map[string][]patch{
		"invoice": append(off("hide_bank_account", "show_already_paid_note", "round_total"),
			patch{map[string]any{"due": 0}, map[string]any{"due": 0.0, "due_on": "2026-11-02"}},
			patch{map[string]any{"due": 0, "due_on": "2026-11-20"}, map[string]any{"due": 0.0, "due_on": "2026-11-20"}},
			patch{map[string]any{"number": nil, "exchange_rate": nil, "corrected_invoice_id": nil, "estimate_id": nil, "generator_id": nil}, map[string]any{}},
			patch{unsaved, map[string]any{}},
		),
		"estimate": append(off("round_total"),
			patch{map[string]any{"number": nil, "exchange_rate": nil}, map[string]any{}},
			patch{unsaved, map[string]any{}},
		),
		"expense": append(append(off("round_total", "remind_due_date"), clear("due_on", "income_tax_cost", "vat_deduction_percent", "vat_coefficient")...),
			patch{map[string]any{"income_tax_cost": "0"}, map[string]any{"income_tax_cost": 0.0}},
			patch{map[string]any{"tax_deductible": false, "income_tax_cost": "0"}, map[string]any{"tax_deductible": false, "income_tax_cost": 0.0}},
			patch{map[string]any{"vat_deduction_percent": 0, "income_tax_cost": nil}, map[string]any{"vat_deduction_percent": 0.0, "income_tax_cost": nil}},
			patch{map[string]any{"vat_coefficient": 0}, map[string]any{"vat_coefficient": 0.0}},
			patch{map[string]any{"taxable_fulfillment_due": nil}, map[string]any{"taxable_fulfillment_due": "2026-11-02"}},
			patch{map[string]any{"contact_id": nil}, map[string]any{"contact_id": nil, "supplier": nil}},
			patch{map[string]any{"number": nil}, map[string]any{}},
			patch{unsaved, map[string]any{}},
		),
		"foreign service": off("vat_special_service"),
		"car": append(clear("vat_car_used_on"),
			patch{map[string]any{"vat_car_limit": false, "vat_car_used_on": nil}, map[string]any{"vat_car_limit": false, "vat_car_used_on": nil}},
		),
		"generator": append(append(off("hide_bank_account", "show_already_paid_note", "round_total", "send_email", "tax_date_at_end_of_last_month"), clear("end_on", "contact_id", "bank_account_id")...),
			patch{map[string]any{"due": 0}, map[string]any{"due": 0.0}},
			patch{map[string]any{"last_day_in_month": false}, map[string]any{"last_day_in_month": false}},
			patch{map[string]any{"recurring": false}, map[string]any{"recurring": false}},
			patch{map[string]any{"start_on": nil}, map[string]any{}},
		),
		"expense generator": append(append(off("round_total", "draft", "remind_due_date", "tax_deductible", "active"), clear("end_on", "vat_deduction_percent")...),
			patch{map[string]any{"due": 0}, map[string]any{"due": 0.0}},
			patch{map[string]any{"vat_deduction_percent": 0}, map[string]any{"vat_deduction_percent": 0.0}},
			patch{map[string]any{"last_day_in_month": false}, map[string]any{"last_day_in_month": false}},
			patch{map[string]any{"tags": []string{}}, map[string]any{"tags": []any{}}},
		),
		"foreign expense generator": clear("reverse_charge_code"),
	}
	for _, target := range s.patchTargets(t) {
		t.Run(target.name, func(t *testing.T) { s.checkPatches(t, target, patches[target.name]) })
	}
}

func TestAPatchKeepsTheExchangeRateUntilTheCurrencyChanges(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	for currency, rate := range map[string]string{"EUR": "24", "USD": "22"} {
		submit(t, s.web, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": currency, "rate": rate}).AssertRedirect("/settings/exchange-rates")
	}
	cleared := map[string]float64{"invoice": 25.5, "estimate": 25.5, "generator": 25.5, "expense": 24, "expense generator": 24}
	for _, target := range s.patchTargets(t) {
		afterNull, ok := cleared[target.name]
		if !ok {
			continue
		}
		t.Run(target.name, func(t *testing.T) {
			form := maps.Clone(target.form)
			delete(form, "bank_account_id")
			delete(form, "income_tax_cost")
			for _, p := range []struct {
				send map[string]any
				want float64
			}{
				{map[string]any{"currency": "EUR"}, 25.5},
				{map[string]any{"exchange_rate": nil}, afterNull},
				{map[string]any{"currency": "USD"}, 22},
				{map[string]any{"currency": "USD", "exchange_rate": "21.5"}, 21.5},
			} {
				id := idOfJSON(s.api.PostJSON(s.path(target.path), form).AssertCreated())
				s.api.PatchJSON(s.path(target.path+"/"+itoa(id)), p.send).AssertOK()
				if got := storedRow(t, s.guest, target.table, id)["exchange_rate"]; got != p.want {
					t.Errorf("patch %v left the rate %v, want %v", p.send, got, p.want)
				}
			}
		})
	}
}

func TestAPatchCanEmptyTheLinesAndTags(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	for _, target := range s.patchTargets(t) {
		t.Run(target.name, func(t *testing.T) {
			for _, field := range []string{"lines", "tags"} {
				form := maps.Clone(target.form)
				delete(form, "income_tax_cost")
				delete(form, "vat_car_used_on")
				delete(form, "vat_car_limit")
				path := s.path(target.path + "/" + itoa(idOfJSON(s.api.PostJSON(s.path(target.path), form).AssertCreated())))
				before := s.api.Get(path).AssertOK().JSON[map[string]any]()
				after := s.api.PatchJSON(path, map[string]any{field: []any{}}).AssertOK().JSON[map[string]any]()
				_, tagged := before["tags"]
				if field == "tags" && !tagged {
					continue
				}
				if got := after[field].([]any); len(got) != 0 {
					t.Errorf("%s left %v", field, got)
				}
				if total := after["total"]; field == "lines" && total != "0.00" || field == "tags" && total != before["total"] {
					t.Errorf("emptying %s made the total %v", field, total)
				}
			}
		})
	}
}

func TestAPatchRejectsNullWhereAValueIsNeeded(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	required := map[string][]string{
		"invoice": {"issued_on", "lines", "document_type", "draft", "due", "payment_method", "hide_bank_account", "currency", "language", "iban_visibility", "theme", "show_already_paid_note",
			"eet_transaction_at", "fiscalization", "round_total", "vat_price_mode", "transferred_tax_liability", "vat_domestic_rc", "tax_document_ids", "attachment_ids", "tags"},
		"proforma": {"proforma_followup"},
		"estimate": {"issued_on", "expires_on", "lines", "draft", "document_type", "currency", "language", "round_total", "vat_price_mode", "attachment_ids", "tags"},
		"expense": {"issued_on", "received_on", "lines", "draft", "document_type", "payment_method", "remind_due_date", "tax_deductible", "currency", "round_total", "vat_price_mode",
			"transferred_tax_liability", "eu_purchase", "vat_special_service", "vat_car_limit", "attachment_ids", "tags"},
		"generator": {"name", "lines", "document_type", "payment_method", "hide_bank_account", "due", "currency", "language", "iban_visibility", "theme", "show_already_paid_note",
			"fiscalization", "round_total", "vat_price_mode", "transferred_tax_liability", "recurring", "period_unit", "period_count", "last_day_in_month", "send_email", "tax_date_at_end_of_last_month"},
		"expense generator": {"name", "contact_id", "start_on", "lines", "draft", "document_type", "last_day_in_month", "period_count", "period_unit", "due", "remind_due_date", "tax_deductible",
			"payment_method", "currency", "round_total", "vat_price_mode", "transferred_tax_liability", "eu_purchase", "active", "tags"},
	}
	for _, target := range s.patchTargets(t) {
		fields, ok := required[target.name]
		if !ok {
			continue
		}
		t.Run(target.name, func(t *testing.T) {
			id := idOfJSON(s.api.PostJSON(s.path(target.path), target.form).AssertCreated())
			before := storedRow(t, s.guest, target.table, id)
			send := map[string]any{}
			for _, field := range fields {
				send[field] = nil
			}
			errs := s.api.PatchJSON(s.path(target.path+"/"+itoa(id)), send).AssertUnprocessable().JSON[struct {
				Errors map[string][]string `json:"errors"`
			}]().Errors
			for _, field := range fields {
				if want := []string{"The " + strings.ReplaceAll(field, "_", " ") + " field is required."}; !slices.Equal(errs[field], want) {
					t.Errorf("%s: got %v, want %v", field, errs[field], want)
				}
			}
			if len(errs) != len(fields) {
				t.Errorf("rejected %v, want %v", errs, fields)
			}
			if got := changedColumns(before, storedRow(t, s.guest, target.table, id)); len(got) != 0 {
				t.Errorf("rejected patch changed %v", got)
			}
		})
	}
}

func TestCreatingWithNullsUsesTheDefaults(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	assigned := []string{"id", "number", "number_seq", "payment_reference", "token", "lines"}
	optional := []string{
		"document_type", "draft", "number", "number_series_id", "taxable_fulfillment_due", "due", "due_on", "payment_method", "custom_payment_method", "hide_bank_account",
		"currency", "exchange_rate", "language", "bank_account_id", "iban_visibility", "order_number", "theme", "show_already_paid_note", "eet_transaction_at", "fiscalization",
		"note", "footer_note", "round_total", "vat_price_mode", "transferred_tax_liability", "vat_supply_count", "vat_adjustment_notified_on", "vat_turnover_class", "vat_turnover_amount",
		"reverse_charge_code", "proforma_followup", "custom_id", "private_note", "proforma_id", "tax_document_ids", "corrected_invoice_id", "estimate_id", "generator_id", "attachment_ids", "tags",
		"deal_id", "original_number", "description", "remind_due_date", "income_tax_cost", "tax_deductible", "bank_account_number", "iban", "swift_bic", "eu_purchase", "vat_special_service",
		"vat_car_limit", "vat_car_used_on", "vat_coefficient", "vat_deduction_percent", "inbox_file_id", "recurring", "end_on", "period_unit", "period_count", "last_day_in_month", "send_email",
		"tax_date_at_end_of_last_month", "active",
	}
	for _, target := range []patchTarget{
		{"invoice", "/invoices", "invoices", invoiceForm(s.buyer.ID, nil)},
		{"estimate", "/estimates", "estimates", estimateForm(s.buyer.ID, nil)},
		{"expense", "/expenses", "expenses", expenseForm(s.buyer.ID, nil)},
		{"generator", "/generators", "generators", generatorForm(s.buyer.ID, nil)},
		{"expense generator", "/expense-generators", "expense_generators", expenseGeneratorForm(s.buyer.ID, nil)},
	} {
		t.Run(target.name, func(t *testing.T) {
			omitted := storedRow(t, s.guest, target.table, idOfJSON(s.api.PostJSON(s.path(target.path), target.form).AssertCreated()))
			for _, field := range optional {
				target.form[field] = nil
			}
			nulled := storedRow(t, s.guest, target.table, idOfJSON(s.api.PostJSON(s.path(target.path), target.form).AssertCreated()))
			for _, column := range assigned {
				delete(nulled, column)
			}
			if got := changedColumns(omitted, nulled); len(got) != 0 {
				t.Errorf("nulls changed %v", got)
			}
		})
	}
}

func TestCreatingADocumentReportsAMissingDateWithTheOtherErrors(t *testing.T) {
	s := newInvoicesAPI(t)
	for _, target := range []struct {
		patchTarget
		required []string
	}{
		{patchTarget{"invoice", "/invoices", "invoices", invoiceForm(s.buyer.ID, nil)}, []string{"issued_on"}},
		{patchTarget{"estimate", "/estimates", "estimates", estimateForm(s.buyer.ID, nil)}, []string{"issued_on"}},
		{patchTarget{"expense", "/expenses", "expenses", expenseForm(s.buyer.ID, nil)}, []string{"issued_on"}},
		{patchTarget{"generator", "/generators", "generators", generatorForm(s.buyer.ID, nil)}, []string{"name"}},
		{patchTarget{"expense generator", "/expense-generators", "expense_generators", expenseGeneratorForm(s.buyer.ID, nil)}, []string{"contact_id", "name", "start_on"}},
	} {
		t.Run(target.name, func(t *testing.T) {
			for _, field := range target.required {
				delete(target.form, field)
			}
			target.form["currency"] = "XXX"
			errs := s.api.PostJSON(s.path(target.path), target.form).AssertUnprocessable().JSON[struct {
				Errors map[string]any `json:"errors"`
			}]().Errors
			want := slices.Sorted(slices.Values(append(target.required, "currency")))
			if got := slices.Sorted(maps.Keys(errs)); !slices.Equal(got, want) {
				t.Errorf("rejected %v, want %v", got, want)
			}
			s.guest.AssertDatabaseCount(target.table, 0)
		})
	}
}

func TestAWebSaveResetsTheFieldsItLeavesOutOrBlank(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	saves := map[string]struct {
		form map[string]any
		want map[string]any
	}{
		"invoice":  {invoiceForm(s.buyer.ID, map[string]any{"due": 5}), map[string]any{"due": 5.0, "due_on": "2026-11-07"}},
		"estimate": {estimateForm(s.buyer.ID, nil), map[string]any{}},
		"expense": {expenseForm(s.buyer.ID, nil), map[string]any{
			"document_type": "invoice", "payment_method": "bank", "custom_payment_method": nil, "received_on": "2026-11-02", "taxable_fulfillment_due": "2026-11-02",
			"due_on": nil, "income_tax_cost": nil, "round_total": false, "vat_coefficient": nil, "vat_deduction_percent": nil,
		}},
		"generator": {generatorForm(s.buyer.ID, nil), map[string]any{
			"document_type": "invoice", "payment_method": "bank", "bank_account_id": nil, "hide_bank_account": false, "due": 14.0, "iban_visibility": "automatically", "language": "cs",
			"theme": "folio", "show_already_paid_note": false, "round_total": false, "recurring": false, "start_on": nil, "end_on": nil, "next_occurrence_on": nil, "period_count": 1.0,
			"last_day_in_month": false, "send_email": false, "tax_date_at_end_of_last_month": false,
		}},
		"expense generator": {expenseGeneratorForm(s.buyer.ID, nil), map[string]any{
			"document_type": "invoice", "payment_method": "bank", "custom_payment_method": nil, "due": 14.0, "start_on": "2026-12-03", "next_occurrence_on": "2026-12-03", "end_on": nil,
			"period_count": 1.0, "last_day_in_month": false, "round_total": false, "vat_deduction_percent": nil, "tags": []any{},
		}},
	}
	blank := []string{
		"document_type", "payment_method", "hide_bank_account", "language", "iban_visibility", "theme", "show_already_paid_note", "round_total", "transferred_tax_liability",
		"taxable_fulfillment_due", "due_on", "income_tax_cost", "vat_coefficient", "vat_deduction_percent", "eu_purchase", "vat_special_service", "vat_car_limit", "reverse_charge_code",
		"recurring", "end_on", "period_unit", "period_count", "last_day_in_month", "send_email", "tax_date_at_end_of_last_month",
	}
	for _, target := range s.patchTargets(t) {
		save, ok := saves[target.name]
		if !ok {
			continue
		}
		for name, empty := range map[string][]string{"left out": nil, "blank": blank} {
			t.Run(target.name+" "+name, func(t *testing.T) {
				form := maps.Clone(save.form)
				for _, field := range []string{"lines", "currency", "exchange_rate", "vat_price_mode"} {
					form[field] = target.form[field]
				}
				if target.table == "invoices" || target.table == "estimates" {
					empty = slices.DeleteFunc(slices.Clone(empty), func(field string) bool { return field == "taxable_fulfillment_due" })
				}
				for _, field := range empty {
					form[field] = nil
				}
				id := idOfJSON(s.api.PostJSON(s.path(target.path), target.form).AssertCreated())
				before := storedRow(t, s.guest, target.table, id)
				page := target.path + "/" + itoa(id)
				submit(t, s.web.From(page+"/edit"), http.MethodPut, page, form).AssertRedirect(page)
				got := changedColumns(before, storedRow(t, s.guest, target.table, id))
				delete(got, "lines")
				if !reflect.DeepEqual(got, save.want) {
					t.Errorf("save changed %v, want %v", got, save.want)
				}
			})
		}
	}
}
