package feature_test

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

type mcpDocument struct {
	name, table, key string
	save, update     mcpscope.Tool
	preview          mcpscope.Tool
	create           map[string]any
	required         []string
	defaulted        []string
	patches          []patch
}

func mcpDocuments(s invoicesAPI) []mcpDocument {
	lines := []any{line("Consulting", "2", "125", "21")}
	return []mcpDocument{
		{
			"invoice", "invoices", "invoice_id", mcpscope.SaveInvoiceDraft, mcpscope.SaveInvoiceDraft, mcpscope.PreviewInvoice,
			map[string]any{"contact_id": s.buyer.ID, "issued_on": "2026-11-02", "due": 30, "round_total": true, "note": "Note", "lines": lines},
			[]string{"issued_on"}, []string{"currency", "language", "vat_price_mode", "payment_method"},
			[]patch{
				{map[string]any{"due": 0}, map[string]any{"due": 0.0, "due_on": "2026-11-02"}},
				{map[string]any{"due_on": "2026-11-20"}, map[string]any{"due_on": "2026-11-20"}},
				{map[string]any{"round_total": false}, map[string]any{"round_total": false, "rounding": 0.0, "total": 302.5, "total_local": 302.5, "payable": 302.5, "remaining": 302.5, "remaining_local": 302.5}},
				{map[string]any{"note": ""}, map[string]any{"note": nil}},
				{map[string]any{"exchange_rate": " ", "taxable_fulfillment_due": " ", "due_on": " "}, map[string]any{}},
			},
		},
		{
			"estimate", "estimates", "estimate_id", mcpscope.SaveEstimateDraft, mcpscope.SaveEstimateDraft, mcpscope.PreviewEstimate,
			map[string]any{"contact_id": s.buyer.ID, "issued_on": "2026-11-02", "expires_on": "2026-12-24", "note": "Note", "lines": lines},
			[]string{"issued_on", "expires_on"}, []string{"currency", "language", "vat_price_mode", "document_type"},
			[]patch{
				{map[string]any{"document_type": "quote"}, map[string]any{"document_type": "quote"}},
				{map[string]any{"note": ""}, map[string]any{"note": nil}},
			},
		},
		{
			"template", "generators", "generator_id", mcpscope.SaveInvoiceTemplate, mcpscope.SaveInvoiceTemplate, "",
			map[string]any{"name": "Hosting", "contact_id": s.buyer.ID, "due": 30, "note": "Note", "lines": lines},
			[]string{"name"}, []string{"currency", "language", "vat_price_mode", "document_type", "payment_method"},
			[]patch{
				{map[string]any{"due": 0}, map[string]any{"due": 0.0}},
				{map[string]any{"note": ""}, map[string]any{"note": nil}},
				{map[string]any{"exchange_rate": " "}, map[string]any{}},
			},
		},
		{
			"expense", "expenses", "expense_id", mcpscope.CreateExpense, mcpscope.UpdateExpense, mcpscope.PreviewExpense,
			map[string]any{"contact_id": s.buyer.ID, "issued_on": "2026-11-02", "due_on": "2026-11-16", "taxable_fulfillment_due": "2026-11-01", "original_number": "SUP-1", "description": "Office", "remind_due_date": true, "round_total": true, "lines": []any{line("Paper", "2", "100", "21")}},
			[]string{"issued_on", "received_on"}, []string{"currency", "vat_price_mode", "document_type", "payment_method"},
			[]patch{
				{map[string]any{"due_on": ""}, map[string]any{"due_on": nil}},
				{map[string]any{"taxable_fulfillment_due": " "}, map[string]any{"taxable_fulfillment_due": "2026-11-02"}},
				{map[string]any{"original_number": "", "description": " "}, map[string]any{"original_number": nil, "description": nil}},
				{map[string]any{"remind_due_date": false}, map[string]any{"remind_due_date": false}},
				{map[string]any{"tax_deductible": false}, map[string]any{"tax_deductible": false}},
				{map[string]any{"round_total": false}, map[string]any{"round_total": false}},
				{map[string]any{"exchange_rate": " "}, map[string]any{}},
			},
		},
		{
			"recurring expense", "expense_generators", "expense_generator_id", mcpscope.SaveRecurringExpense, mcpscope.SaveRecurringExpense, "",
			map[string]any{"name": "Rent", "contact_id": s.buyer.ID, "start_on": "2027-01-31", "end_on": "2027-12-31", "due": 30, "draft": true, "last_day_in_month": true, "round_total": true, "description": "Office", "lines": []any{line("Rent", "2", "100", "21")}},
			[]string{"name", "start_on"}, []string{"currency", "vat_price_mode", "document_type", "payment_method", "period_unit"},
			[]patch{
				{map[string]any{"due": 0}, map[string]any{"due": 0.0}},
				{map[string]any{"end_on": ""}, map[string]any{"end_on": nil}},
				{map[string]any{"draft": false}, map[string]any{"draft": false}},
				{map[string]any{"last_day_in_month": false}, map[string]any{"last_day_in_month": false}},
				{map[string]any{"round_total": false}, map[string]any{"round_total": false}},
				{map[string]any{"description": ""}, map[string]any{"description": nil}},
			},
		},
	}
}

func TestMCPChangesOnlyTheColumnsItSends(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	api := mcpClient(t, s.web, s.account)
	for _, doc := range mcpDocuments(s) {
		t.Run(doc.name, func(t *testing.T) {
			for _, p := range doc.patches {
				id := mcpResult(mcpWrite(t, api, doc.save, doc.create).AssertJSONMissingPath("result.isError")).ID
				before := storedRow(t, s.guest, doc.table, id)
				input := maps.Clone(p.send)
				input[doc.key] = id
				mcpWrite(t, api, doc.update, input).AssertJSONPath("result.structuredContent.id", id)
				if got := changedColumns(before, storedRow(t, s.guest, doc.table, id)); !reflect.DeepEqual(got, p.want) {
					t.Errorf("%v changed %v, want %v", p.send, got, p.want)
				}
			}
		})
	}
}

func TestMCPDefaultsBlankTextOnCreateAndRefusesItOnUpdate(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	api := mcpClient(t, s.web, s.account)
	for _, doc := range mcpDocuments(s) {
		t.Run(doc.name, func(t *testing.T) {
			id := mcpResult(mcpWrite(t, api, doc.save, doc.create).AssertJSONMissingPath("result.isError")).ID
			before := storedRow(t, s.guest, doc.table, id)
			refused := func(tool mcpscope.Tool, input map[string]any, field string) {
				t.Helper()
				mcpWrite(t, api, tool, input).AssertJSONPath("result.isError", true).
					AssertJSONPath("result.content.0.text", "Invalid field: "+field+". Correct the value. Use a new request_id for changed input.")
			}
			for _, field := range slices.Concat(doc.required, doc.defaulted) {
				refused(doc.update, map[string]any{doc.key: id, field: "  "}, field)
			}
			if got := changedColumns(before, storedRow(t, s.guest, doc.table, id)); len(got) != 0 {
				t.Errorf("refused updates changed %v", got)
			}
			for _, field := range doc.required {
				input := maps.Clone(doc.create)
				input[field] = "  "
				refused(doc.save, input, field)
			}
			s.guest.AssertDatabaseCount(doc.table, 1)
			input := maps.Clone(doc.create)
			for _, field := range doc.defaulted {
				input[field] = "  "
			}
			created := storedRow(t, s.guest, doc.table, mcpResult(mcpWrite(t, api, doc.save, input).AssertJSONMissingPath("result.isError")).ID)
			for _, field := range doc.defaulted {
				if created[field] != before[field] {
					t.Errorf("blank %s became %v, want %v", field, created[field], before[field])
				}
			}
		})
	}
}

func TestMCPPreviewsTheAmountsItWrites(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	api := mcpClient(t, s.web, s.account)
	change := map[string]any{"currency": "EUR", "exchange_rate": "25.5", "round_total": false, "vat_price_mode": "from_total_with_vat", "lines": []any{line("Design", "3", "10.54", "21")}}
	for _, doc := range mcpDocuments(s) {
		if doc.preview == "" {
			continue
		}
		t.Run(doc.name, func(t *testing.T) {
			check := func(shown map[string]any, id int64) {
				t.Helper()
				for _, field := range []string{"currency", "exchange_rate", "subtotal", "vat_total", "total", "total_local"} {
					stored, err := db.SelectOne[string](s.guest.Context(), "select "+field+"::text from "+doc.table+" where id = ?", id)
					if err != nil {
						t.Fatal(err)
					}
					if shown[field] != stored {
						t.Errorf("previewed %s %v, wrote %s", field, shown[field], stored)
					}
				}
			}
			preview := func(input map[string]any) map[string]any {
				t.Helper()
				return mcpCall(t, api, string(doc.preview), input).AssertJSONMissingPath("result.isError").JSON[struct {
					Result struct {
						Content map[string]any `json:"structuredContent"`
					} `json:"result"`
				}]().Result.Content
			}
			shown := preview(doc.create)
			s.guest.AssertDatabaseCount(doc.table, 0)
			id := mcpResult(mcpWrite(t, api, doc.save, doc.create).AssertJSONMissingPath("result.isError")).ID
			check(shown, id)

			input := maps.Clone(change)
			input[doc.key] = id
			if doc.update == mcpscope.UpdateExpense {
				shown = previewExpenseUpdate(t, s, input)
			} else {
				shown = preview(input)
			}
			mcpWrite(t, api, doc.update, input).AssertJSONPath("result.structuredContent.id", id)
			check(shown, id)
			if shown["total"] != "31.62" || shown["total_local"] != "806.31" {
				t.Errorf("previewed %v", shown)
			}
		})
	}
}

func previewExpenseUpdate(t *testing.T, s invoicesAPI, input map[string]any) map[string]any {
	t.Helper()
	membership, err := model.Query[models.Membership]().WhereEq("account_id", s.account.ID).WhereEq("user_id", s.user.ID).First(s.guest.Context())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var edit actions.MCPExpenseEdit
	if err := json.Unmarshal(raw, &edit); err != nil {
		t.Fatal(err)
	}
	calculation, err := actions.MCPPreviewExpenseUpdate(models.WithMembership(s.guest.Context(), membership), s.account.ID, edit)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = json.Marshal(calculation)
	if err != nil {
		t.Fatal(err)
	}
	var shown map[string]any
	if err := json.Unmarshal(raw, &shown); err != nil {
		t.Fatal(err)
	}
	return shown
}
