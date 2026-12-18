package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/jobs"
)

func TestExpenseExportsOmitDraftsByDateAndSelection(t *testing.T) {
	c, _ := exportsOwner(t)
	supplier := asseco(t, c)
	e := record(t, c, expenseForm(supplier.ID, map[string]any{"draft": true}))
	issued := record(t, c, expenseForm(supplier.ID, map[string]any{"description": "Issued rent"}))
	x := exported(t, c, map[string]any{"kind": "expenses", "format": "csv", "period": "1y", "year": 2026, "lock_exported": true})
	selected := exported(t, c, map[string]any{"kind": "expenses", "format": "csv", "ids": []int64{e.ID, issued.ID}})
	for _, result := range []exportView{x, selected} {
		if result.Count != 1 {
			t.Fatalf("export %d included %d expenses", result.ID, result.Count)
		}
		assertContains(t, downloaded(c, result), "Issued rent")
	}
	c.Get("/expenses/"+itoa(e.ID)).AssertOK().AssertProp("expense.locked_at", nil)
	if c.Get("/expenses/" + itoa(issued.ID)).AssertOK().Prop[*string]("expense.locked_at") == nil {
		t.Fatal("exported expense was not locked")
	}
}

func TestReceiptArchiveOnlyLocksIncludedExpenses(t *testing.T) {
	c, _ := exportsOwner(t)
	e := record(t, c, expenseForm(asseco(t, c).ID, nil))
	other := record(t, c, expenseForm(asseco(t, c).ID, nil))
	attach(c, "/expenses/"+itoa(other.ID)+"/attachments", "receipt.pdf", pdf)
	q := queuetest.New(c)
	x := requestedExport(t, c, map[string]any{"kind": "expenses", "format": "zip", "ids": []int64{e.ID, other.ID}, "lock_exported": true})
	c.Attempt(queuedExportJob(t, q, x.ID)).AssertSucceeded()
	c.AssertDatabaseHas("exports", db.Values{"id": x.ID, "count": 1})
	c.Get("/exports").AssertOK().AssertProp("exports.0.omitted_count", 1)
	if n := len(zipped(t, downloaded(c, x))); n != 1 {
		t.Fatalf("archive contains %d files", n)
	}
	if c.Get("/expenses/" + itoa(other.ID)).AssertOK().Prop[*string]("expense.locked_at") == nil {
		t.Error("included expense is not locked")
	}
	c.Get("/expenses/"+itoa(e.ID)).AssertOK().AssertProp("expense.locked_at", nil)
}

func TestSelectedInvoiceExportSkipsDrafts(t *testing.T) {
	c, _ := exportsOwner(t)
	buyer, invs := twoExportedInvoices(t, c)
	draft := issue(t, c, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	x := exported(t, c, map[string]any{"kind": "invoices", "format": "csv", "ids": []int64{draft.ID, invs[0].ID}, "lock_exported": true})
	if x.Count != 1 {
		t.Fatalf("explicit selection exported %d invoices", x.Count)
	}
	assertContains(t, downloaded(c, x), *invs[0].Number+",invoice,")
	if invoicePage(c, invs[0].ID).Prop[*string]("invoice.locked_at") == nil {
		t.Fatal("exported invoice was not locked")
	}
	invoicePage(c, draft.ID).AssertProp("invoice.locked_at", nil)
}

func TestExportRejectsInvalidSelections(t *testing.T) {
	c, _ := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, c)
	for _, item := range []struct {
		field string
		value any
	}{
		{"statuses", []string{}},
		{"statuses", []string{"unknown"}},
		{"statuses", []string{"paid", "unknown"}},
		{"ids", []int64{}},
		{"ids", nil},
		{"statuses", nil},
	} {
		submit(t, c.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "invoices", "format": "csv", "period": "1y", "year": 2026, item.field: item.value, "lock_exported": true}).AssertInvalid(item.field)
	}
	for _, i := range invoices {
		invoicePage(c, i.ID).AssertProp("invoice.locked_at", nil)
	}
	c.AssertDatabaseCount("exports", 0)
}

func TestExpenseArchiveWithoutAttachmentsDoesNotQueueOrLock(t *testing.T) {
	c, _ := exportsOwner(t)
	expense := record(t, c, expenseForm(asseco(t, c).ID, nil))
	queue := queuetest.New(c)
	assertFlashedError(submit(t, c.From("/exports/create"), http.MethodPost, "/exports", map[string]any{"kind": "expenses", "format": "zip", "ids": []int64{expense.ID}, "lock_exported": true}), "EXPORT_EMPTY")
	queue.AssertNotPushed[jobs.GenerateExport]()
	c.AssertDatabaseCount("exports", 0)
	c.Get("/expenses/"+itoa(expense.ID)).AssertOK().AssertProp("expense.locked_at", nil)
}
