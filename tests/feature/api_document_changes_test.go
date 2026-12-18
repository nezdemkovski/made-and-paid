package feature_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPIDeletionsCanBeRecoveredFromTheWebTrash(t *testing.T) {
	s := newInvoicesAPI(t)
	for _, doc := range []struct {
		resource string
		id       int64
	}{
		{"invoices", s.create(t, nil).ID},
		{"estimates", s.offer(t, nil).ID},
		{"expenses", apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, nil)).ID},
	} {
		t.Run(doc.resource, func(t *testing.T) {
			list := "/" + doc.resource
			path := list + "/" + itoa(doc.id)
			trash := "/trashed-" + doc.resource
			s.api.Delete(s.path(path)).AssertNoContent()
			s.api.Get(s.path(list)).AssertOK().AssertJSONPath("total", float64(0))
			s.api.Get(s.path(path)).AssertOK().AssertJSONPathWhere[string]("deleted_at", func(v string) bool { return v != "" })
			s.web.Get(trash).AssertOK().AssertProp(doc.resource+".data.0.id", doc.id)
			submit(t, s.web, http.MethodPut, trash+"/"+itoa(doc.id), nil).AssertRedirect(path)
			s.api.Get(s.path(path)).AssertOK().AssertJSONPath("deleted_at", nil)
			s.api.Get(s.path(list)).AssertOK().AssertJSONPath("data.0.id", float64(doc.id))
			s.web.Get(trash).AssertOK().AssertProp(doc.resource+".total", 0)
		})
	}
}

func TestAnInvoicePatchKeepsTheCustomDueDateUnlessDatesOrTermsAreSent(t *testing.T) {
	s := newInvoicesAPI(t)
	invoice := s.create(t, map[string]any{"due": 14, "due_on": "2026-11-30"})
	path := s.on(invoice.ID, "")

	s.api.PatchJSON(path, map[string]any{"private_note": "Checked"}).AssertOK().
		AssertJSONPath("private_note", "Checked").AssertJSONPath("due_on", "2026-11-30")
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "due_on": "2026-11-30"})
	s.guest.AssertDatabaseHas("events", db.Values{"invoice_id": invoice.ID, "name": string(models.EventInvoiceUpdated)})

	s.api.PatchJSON(path, map[string]any{"due_on": nil}).AssertOK().AssertJSONPath("due_on", "2026-11-16")
	s.api.PatchJSON(path, map[string]any{"due_on": "2026-11-30"}).AssertOK().AssertJSONPath("due_on", "2026-11-30")
	s.api.PatchJSON(path, map[string]any{"issued_on": "2026-11-03"}).AssertOK().AssertJSONPath("due_on", "2026-11-17")
	s.api.PatchJSON(path, map[string]any{"due": 0}).AssertOK().AssertJSONPath("due_on", "2026-11-03")
}

func TestAnEstimateExpiryCanBeOmittedButNotCleared(t *testing.T) {
	s := newInvoicesAPI(t)
	e := s.offer(t, map[string]any{"expires_on": "2026-12-18"})
	path := s.onEstimate(e.ID, "")
	s.api.PatchJSON(path, map[string]any{"issued_on": "2026-12-03"}).AssertOK().AssertJSONPath("expires_on", "2026-12-18")
	for _, blank := range []any{nil, ""} {
		response := s.api.PatchJSON(path, map[string]any{"issued_on": "2026-11-03", "expires_on": blank})
		assertAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_FAILED").
			AssertJSONPathWhere[[]any]("errors.expires_on", func(m []any) bool { return len(m) == 1 })
	}
	webPath := "/estimates/" + itoa(e.ID)
	submit(t, s.web.From(webPath+"/edit"), http.MethodPut, webPath, estimateForm(s.buyer.ID, map[string]any{"expires_on": ""})).
		AssertRedirectBackWithErrors("expires_on")
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": e.ID, "issued_on": "2026-12-03", "expires_on": "2026-12-18"})
}

func TestClearingAnInvoiceTaxableDateUsesTheNewIssueDate(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	invoice := s.create(t, map[string]any{"taxable_fulfillment_due": "2026-11-01"})
	path := s.on(invoice.ID, "")
	s.api.PatchJSON(path, map[string]any{"issued_on": "2026-12-03"}).AssertOK().AssertJSONPath("taxable_fulfillment_due", "2026-11-01")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": nil}).AssertOK().AssertJSONPath("taxable_fulfillment_due", "2026-12-03")
	webPath := "/invoices/" + itoa(invoice.ID)
	submit(t, s.web, http.MethodPut, webPath, invoiceForm(s.buyer.ID, map[string]any{"taxable_fulfillment_due": ""})).
		AssertRedirect(webPath)
	s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "issued_on": "2026-11-02", "taxable_fulfillment_due": "2026-11-02"})
}

func TestAnExpenseRequiresAReceiptDateButAllowsClearingTaxableAndDueDates(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	expense := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, map[string]any{
		"issued_on": "2026-11-02", "received_on": "2026-11-04", "taxable_fulfillment_due": "2026-11-01", "due_on": "2026-11-16",
	}))
	webPath := "/expenses/" + itoa(expense.ID)
	path := s.path(webPath)
	s.api.PatchJSON(path, map[string]any{"issued_on": "2026-12-03"}).AssertOK().
		AssertJSONPath("received_on", "2026-11-04").AssertJSONPath("taxable_fulfillment_due", "2026-11-01").AssertJSONPath("due_on", "2026-11-16")
	response := s.api.PatchJSON(path, map[string]any{"received_on": nil, "issued_on": "2026-11-03"})
	assertAPIError(response, http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.received_on", func(m []any) bool { return len(m) == 1 })
	submit(t, s.web.From(webPath+"/edit"), http.MethodPut, webPath, expenseForm(s.buyer.ID, map[string]any{"received_on": ""})).
		AssertRedirectBackWithErrors("received_on")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": nil, "due_on": nil}).AssertOK().
		AssertJSONPath("received_on", "2026-11-04").AssertJSONPath("taxable_fulfillment_due", "2026-12-03").AssertJSONPath("due_on", nil)
}

type interveningDocumentEdit struct {
	table    string
	id       int64
	issuedOn date.Date
}

func (e *interveningDocumentEdit) Install(t testing.TB, options *laravel.Options) {
	options.QueryListener = func(ctx context.Context, query db.ExecutedQuery) {
		if e.table == "" {
			return
		}
		sql := strings.ReplaceAll(strings.ToLower(query.SQL), `"`, "")
		read := strings.Contains(sql, "from "+e.table+" ")
		if strings.HasPrefix(sql, "update "+e.table+" ") || read && strings.Contains(sql, "for no key update") {
			e.table = ""
			return
		}
		if !read {
			return
		}
		name := e.table
		e.table = ""
		e.issuedOn = e.issuedOn.AddDays(1)
		if _, err := db.Table(name).WhereEq("id", e.id).Update(ctx, db.Values{"issued_on": e.issuedOn}); err != nil {
			t.Fatal(err)
		}
		e.table = name
	}
}

func TestDocumentPatchesKeepEditsMadeBeforeTheWriteLock(t *testing.T) {
	for _, table := range []string{"invoices", "estimates", "expenses"} {
		t.Run(table, func(t *testing.T) {
			var edit interveningDocumentEdit
			client := tests.New(t, &edit)
			client.TravelTo(day(t, "2026-11-05"))
			o := apiOwner{guest: client, user: client.Create(factories.User)}
			o.account = memberOf(client, o.user, models.RoleOwner, "Moje firma")
			contact := apiContact(o, "Asseco")
			api := apiAs(t, o, &o.user)

			path := accountPath(o.account, "/"+table)
			doc := api.PostJSON(path, map[string]any{
				"contact_id": contact.ID, "issued_on": "2026-11-02", "lines": []any{line("Design", "1", "250", "0")},
			}).AssertCreated().JSON[struct {
				ID       int64     `json:"id"`
				IssuedOn date.Date `json:"issued_on"`
			}]()

			edit = interveningDocumentEdit{table: table, id: doc.ID, issuedOn: doc.IssuedOn}
			response := api.PatchJSON(path+"/"+itoa(doc.ID), map[string]any{"private_note": "Checked"}).AssertOK()
			if edit.issuedOn == doc.IssuedOn {
				t.Fatal("no edit between binding and writing the document")
			}
			response.AssertJSONPath("private_note", "Checked").AssertJSONPath("issued_on", edit.issuedOn.String())
			client.AssertDatabaseHas(table, db.Values{"id": doc.ID, "private_note": "Checked", "issued_on": edit.issuedOn})
		})
	}
}
