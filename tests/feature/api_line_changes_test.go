package feature_test

import (
	"net/http"
	"testing"
)

func TestTheAPIChangesOneLineWithoutReplacingItsNeighbours(t *testing.T) {
	s := newInvAPISession(t)
	buyer := s.contact("Buyer")
	type document struct {
		ID    int64 `json:"id"`
		Lines []struct {
			ID string `json:"id"`
		} `json:"lines"`
	}
	for _, resource := range []struct {
		path string
		form func(int64, map[string]any) map[string]any
	}{{"/invoices", invoiceForm}, {"/estimates", estimateForm}, {"/expenses", expenseForm}, {"/generators", generatorForm}, {"/expense-generators", expenseGeneratorForm}} {
		t.Run(resource.path[1:], func(t *testing.T) {
			lines := []any{line("First", "1", "100", "0"), line("Second", "2", "25", "0")}
			form := resource.form(buyer.ID, map[string]any{"lines": lines})
			created := s.api.PostJSON(s.base+resource.path, form).AssertCreated().JSON[document]()
			a, b := created.Lines[0].ID, created.Lines[1].ID
			if a == "" || b == "" || a == b {
				t.Fatal("missing or duplicate line IDs")
			}
			path := s.base + resource.path + "/" + itoa(created.ID)
			invalid := map[string]any{"id": a, "quantity": "3", "unit_price": nil}
			assertAPIError(s.api.PatchJSON(path, map[string]any{"line_changes": []any{invalid}}), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
				AssertJSONPathWhere[map[string]any]("errors", hasError("line_changes.0.unit_price"))
			s.api.Get(path).AssertOK().AssertJSONPath("lines.0.quantity", "1").AssertJSONPath("total", "150.00")

			edit := map[string]any{"id": a, "quantity": "3"}
			remove := map[string]any{"id": a, "delete": true}
			s.api.PatchJSON(path, map[string]any{"line_changes": []any{edit}}).AssertOK().AssertJSONCount("lines", 2).AssertJSONPath("lines.0.id", a).AssertJSONPath("lines.1.id", b).AssertJSONPath("lines.1.name", "Second").AssertJSONPath("total", "350.00")
			s.api.PatchJSON(path, map[string]any{"lines": lines, "line_changes": []any{remove}}).AssertUnprocessable()
			s.api.PatchJSON(path, map[string]any{"line_changes": []any{edit, remove}}).AssertUnprocessable()
			s.api.PatchJSON(path, map[string]any{"line_changes": []any{remove}}).AssertOK().AssertJSONCount("lines", 1).AssertJSONPath("lines.0.id", b).AssertJSONPath("total", "50.00")
			s.api.PatchJSON(path, map[string]any{"line_changes": []any{map[string]any{"id": b, "quantity": "9"}, edit}}).AssertUnprocessable()
			s.api.Get(path).AssertOK().AssertJSONCount("lines", 1).AssertJSONPath("total", "50.00")
		})
	}
}
