package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestADocumentAlreadyInTheTrashIsNotTrashedAgain(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC))
	buyer := asseco(t, client)
	e := offered(t, client, estimateForm(buyer.ID, nil)).Prop[struct {
		ID int64 `json:"id"`
	}]("estimate")
	path := "/estimates/" + itoa(e.ID)
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/estimates")

	client.TravelTo(time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC))
	assertFlashedError(submit(t, client.From(path), http.MethodDelete, path, nil), "ESTIMATE_DELETED")
	client.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "deleted_at": time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)})

	inv := issue(t, client, invoiceForm(buyer.ID, nil))
	submit(t, client, http.MethodDelete, "/invoices/"+itoa(inv.ID), nil).AssertRedirect("/invoices")
	assertFlashedError(submit(t, client.From("/invoices/"+itoa(inv.ID)), http.MethodDelete, "/invoices/"+itoa(inv.ID), nil), "INVOICE_DELETED")

	expense := recorded(t, client, expenseForm(buyer.ID, nil)).Prop[struct {
		ID int64 `json:"id"`
	}]("expense")
	submit(t, client, http.MethodDelete, "/expenses/"+itoa(expense.ID), nil).AssertRedirect("/expenses")
	assertFlashedError(refusedOnExpense(t, client, http.MethodDelete, expense.ID, "", nil), "EXPENSE_DELETED")
}

func TestAnInvoiceOutlivesTheEstimateItWasIssuedFrom(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	e := offered(t, client, estimateForm(buyer.ID, nil)).Prop[struct {
		ID int64 `json:"id"`
	}]("estimate")
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"estimate_id": e.ID}))

	submit(t, client, http.MethodDelete, "/estimates/"+itoa(e.ID), nil).AssertRedirect("/estimates")
	submit(t, client.From("/trashed-estimates"), http.MethodDelete, "/trashed-estimates/"+itoa(e.ID), nil).AssertRedirect("/trashed-estimates")

	client.AssertDatabaseMissing("estimates", db.Values{"id": e.ID})
	invoicePage(client, inv.ID).AssertProp("invoice.estimate_id", nil)
}

func TestTheInvoiceTrashComesFortyAPage(t *testing.T) {
	client, account := ownerClient(t)
	deleted := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	for range 41 {
		client.Create(factories.Invoice.For(account), func(i *models.Invoice) { i.DeletedAt = &deleted })
	}

	page := client.Get("/trashed-invoices?sort=old").AssertOK()

	page.AssertProp("invoices.total", 41).AssertProp("invoices.last_page", 2).AssertPropCount("invoices.data", 40)
	if next := page.Prop[string]("invoices.next_page_url"); !strings.Contains(next, "page=2") || !strings.Contains(next, "sort=old") {
		t.Fatalf("next page %q", next)
	}
}

func TestTrashExpiresAfter120DaysWithOnlyItsOwnAttachments(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	now := day(t, "2027-05-01")
	type document struct {
		table   string
		id      int64
		fileID  int64
		stored  string
		expired bool
	}
	var docs []document
	for _, age := range []int{121, 120, 119, 122} {
		client.TravelTo(now.AddDate(0, 0, -age))
		for _, doc := range []document{
			{table: "invoices", id: issue(t, client, invoiceForm(buyer.ID, nil)).ID},
			{table: "estimates", id: offered(t, client, estimateForm(buyer.ID, nil)).Prop[int64]("estimate.id")},
			{table: "expenses", id: record(t, client, expenseForm(buyer.ID, nil)).ID},
		} {
			path := "/" + doc.table + "/" + itoa(doc.id)
			attach(client, path+"/attachments", "test.pdf", pdf).AssertRedirect(path)
			doc.fileID = attachmentsOf(client, path, strings.TrimSuffix(doc.table, "s"))[0].ID
			doc.stored = client.Find[models.File](doc.fileID).Path
			submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/" + doc.table)
			if age == 122 {
				submit(t, client, http.MethodPut, "/trashed-"+doc.table+"/"+itoa(doc.id), nil).AssertRedirect(path)
			} else {
				doc.expired = age >= 120
			}
			docs = append(docs, doc)
		}
	}
	client.TravelTo(now)
	for range 2 {
		client.Attempt(jobs.PurgeTrash{}).AssertSucceeded()
		for _, doc := range docs {
			if doc.expired {
				client.AssertDatabaseMissing(doc.table, db.Values{"id": doc.id})
				client.AssertDatabaseMissing("files", db.Values{"id": doc.fileID})
				client.Disk("local").AssertMissing(doc.stored)
			} else {
				client.AssertDatabaseHas(doc.table, db.Values{"id": doc.id})
				client.AssertDatabaseHas("files", db.Values{"id": doc.fileID})
				client.Disk("local").AssertExists(doc.stored)
			}
		}
	}
}
