package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
)

type bulkSkip struct {
	ID     int64   `json:"id"`
	Number *string `json:"number"`
	Reason string  `json:"reason"`
}

type bulkTag struct {
	Name string `json:"name"`
}

type bulkResult struct {
	Done    []int64    `json:"done"`
	Skipped []bulkSkip `json:"skipped"`
}

func bulk(t *testing.T, client *laraveltest.Client, kind string, form map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client.From("/"+kind), http.MethodPost, "/bulk-"+kind, form).AssertRedirect("/"+kind).AssertFlash("toast.code", "BULK_DONE")
}

func bulkDone(t *testing.T, client *laraveltest.Client, kind string, form map[string]any) bulkResult {
	t.Helper()
	return bulk(t, client, kind, form).Flash[bulkResult]("bulkResult")
}

func twoBulkInvoices(t *testing.T, client *laraveltest.Client) []invoiceView {
	t.Helper()
	buyer := addContact(t, client, map[string]any{"name": "Hromadný klient", "email": "hromadne@example.com"})
	form := invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Práce", "1", "1200", "0")}})
	return []invoiceView{issue(t, client, form), issue(t, client, form)}
}

func TestSelectedInvoicesArePaidWithoutThankYouEmails(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(day(t, "2026-11-20"))
	invoices := twoBulkInvoices(t, client)

	res := bulk(t, client, "invoices", map[string]any{"action": "pay", "ids": idsOf(invoices)}).
		AssertFlash("toast.params.done", 2).AssertFlash("toast.params.skipped", 0).AssertFlash("toast.params.action", "pay")
	if r := res.Flash[bulkResult]("bulkResult"); len(r.Done) != 2 || len(r.Skipped) != 0 {
		t.Fatalf("result %+v", r)
	}
	for _, i := range invoices {
		invoicePage(client, i.ID).AssertProp("invoice.status", "paid").AssertProp("invoice.paid_on", "2026-11-20")
	}
	again := bulkDone(t, client, "invoices", map[string]any{"action": "pay", "ids": idsOf(invoices)[:1], "pay_on_due_date": true})
	if len(again.Skipped) != 1 || again.Skipped[0].Reason != "INVOICE_ALREADY_PAID" || *again.Skipped[0].Number != *invoices[0].Number {
		t.Fatalf("again %+v", again)
	}
	emails.AssertNothingSent()
}

func TestBulkPaymentOnTheDueDate(t *testing.T) {
	client, _ := ownerClient(t)
	invoices := twoBulkInvoices(t, client)
	bulk(t, client, "invoices", map[string]any{"action": "pay", "ids": idsOf(invoices), "pay_on_due_date": true})
	invoicePage(client, invoices[0].ID).AssertProp("invoice.paid_on", "2026-11-16")
	e := record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"due_on": "2026-11-30"}))
	bulk(t, client, "expenses", map[string]any{"action": "pay", "ids": []int64{e.ID}, "pay_on_due_date": true})
	expensePage(client, e.ID).AssertProp("expense.paid_on", "2026-11-30")
}

func TestUnpaidInvoicesAreSentAndAPaidOneIsSkipped(t *testing.T) {
	client, _ := ownerClient(t)
	emails := mailtest.New(client)
	invoices := twoBulkInvoices(t, client)
	paid, open := invoices[0], invoices[1]
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)

	r := bulkDone(t, client, "invoices", map[string]any{"action": "send", "ids": idsOf(invoices)})
	if len(r.Done) != 1 || r.Done[0] != open.ID || len(r.Skipped) != 1 || r.Skipped[0].Reason != "INVOICE_ALREADY_PAID" {
		t.Fatalf("result %+v", r)
	}
	emails.AssertSentTimes[mails.Document](1)
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		return email.HasTo("hromadne@example.com") && email.Subject == "Faktura č. "+*open.Number
	})
	invoicePage(client, open.ID).AssertProp("invoice.status", "sent")

	draft := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"draft": true}))
	noEmail := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	r = bulkDone(t, client, "invoices", map[string]any{"action": "send", "ids": []int64{draft.ID, noEmail.ID}})
	if len(r.Skipped) != 2 || r.Skipped[0].Reason != "DRAFT_CANNOT_BE_SENT" || r.Skipped[1].Reason != "EMAIL_REQUIRED" {
		t.Fatalf("result %+v", r)
	}
}

func TestTagsAreAddedAndRemovedOnSelectedDocuments(t *testing.T) {
	client, _ := ownerClient(t)
	invoices := twoBulkInvoices(t, client)
	submit(t, client, http.MethodPut, "/invoices/"+itoa(invoices[0].ID)+"/tags", map[string]any{"tags": []string{"Starý", "Zůstává"}})

	bulk(t, client, "invoices", map[string]any{"action": "tags", "ids": idsOf(invoices), "add_tags": []string{"Projekt", "zůstává"}, "remove_tags": []string{"starý"}})
	first := invoicePage(client, invoices[0].ID).Prop[[]bulkTag]("invoice.tags")
	second := invoicePage(client, invoices[1].ID).Prop[[]bulkTag]("invoice.tags")
	names := func(tags []bulkTag) string {
		out := []string{}
		for _, t := range tags {
			out = append(out, t.Name)
		}
		slices.Sort(out)
		return strings.Join(out, ",")
	}
	if names(first) != "Projekt,Zůstává" || names(second) != "Projekt,Zůstává" {
		t.Fatalf("tags %s / %s", names(first), names(second))
	}
}

func TestLockedInvoicesAreNotDeletedUntilUnlocked(t *testing.T) {
	client, _ := ownerClient(t)
	invoices := twoBulkInvoices(t, client)
	ids := idsOf(invoices)
	bulk(t, client, "invoices", map[string]any{"action": "lock", "ids": ids})

	refused := bulkDone(t, client, "invoices", map[string]any{"action": "delete", "ids": ids})
	if len(refused.Skipped) != 2 || refused.Skipped[0].Reason != "INVOICE_LOCKED" || refused.Skipped[1].Reason != "INVOICE_LOCKED" {
		t.Fatalf("refused %+v", refused)
	}
	bulk(t, client, "invoices", map[string]any{"action": "unlock", "ids": ids})
	bulk(t, client, "invoices", map[string]any{"action": "delete", "ids": ids})
	for _, i := range invoices {
		client.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "locked_at": nil})
		if invoicePage(client, i.ID).Prop[*string]("invoice.deleted_at") == nil {
			t.Fatalf("invoice %d is not in the trash", i.ID)
		}
	}
	trashed := bulkDone(t, client, "invoices", map[string]any{"action": "lock", "ids": ids[:1]})
	if trashed.Skipped[0].Reason != "INVOICE_DELETED" {
		t.Fatalf("trashed %+v", trashed)
	}
}

func TestSelectedInvoicesPrintAsOnePdf(t *testing.T) {
	client, account := exportsOwner(t)
	invoices := twoBulkInvoices(t, client)
	pdfs := httpclienttest.New(client).
		Respond(gotenbergConvert, httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			for _, invoice := range invoices {
				if strings.Contains(string(req.Files[0].Contents), *invoice.Number) {
					return httpclienttest.Text("%PDF-1.7 " + *invoice.Number)
				}
			}
			return httpclienttest.Status(http.StatusBadRequest)
		})).
		Respond(gotenbergMerge, httpclienttest.Text("%PDF-1.7 both")).PreventStrayRequests()
	queued := queuetest.New(client)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleRead)).State(onlySections(models.SectionInvoices)))
	reader := client.ActingAs(&user)
	path := "/invoice-bundles"
	response := submit(t, reader, http.MethodPost, path, map[string]any{"ids": []int64{invoices[1].ID, invoices[0].ID, invoices[1].ID}}).
		AssertRedirect(path).AssertInertia("Exports/Index").AssertProp("invoiceBundles", true).
		AssertProp("exports.0.status", "pending")
	e := response.Flash[exportView]("createdExport")
	file := path + "/" + itoa(e.ID)
	pdfs.AssertNothingSent()
	reader.Get(file).AssertNotFound()

	preferCzechNotices(t, reader)
	reader.Attempt(queuedExportJob(t, queued, e.ID)).AssertSucceeded()
	reader.Get(path).AssertInertia("Exports/Index").AssertProp("exports.0.status", "ready").AssertProp("exports.0.count", 2)
	body := reader.Get(file).AssertOK().AssertHeader("Content-Type", "application/pdf").
		AssertHeader("Content-Disposition", "inline; filename=invoices.pdf").Body
	if body != "%PDF-1.7 both" {
		t.Fatalf("pdf %q", body)
	}
	pdfs.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, gotenbergMerge) && len(req.Files) == 2 &&
			req.Files[0].Name == "00000.pdf" && strings.HasSuffix(string(req.Files[0].Contents), *invoices[1].Number) &&
			req.Files[1].Name == "00001.pdf" && strings.HasSuffix(string(req.Files[1].Contents), *invoices[0].Number)
	})
	reader.Get("/files/" + itoa(exportFileID(t, client, e.ID))).AssertOK()
	assertErrorPage(reader.Get("/exports"), http.StatusForbidden)

	outsider := stranger(client)
	assertErrorPage(outsider.Get(file), http.StatusNotFound)
	assertErrorPage(submit(t, outsider, http.MethodPost, path, map[string]any{"ids": idsOf(invoices)}), http.StatusNotFound)

	reportsUser := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(reportsUser, models.RoleRead)).State(onlySections(models.SectionReports)))
	reports := client.ActingAs(&reportsUser)
	reports.Get("/exports").AssertOK().AssertProp("exports", []any{})
	assertErrorPage(reports.Get(file), http.StatusForbidden)
	assertErrorPage(reports.Get("/files/"+itoa(exportFileID(t, client, e.ID))), http.StatusForbidden)
	assertErrorPage(submit(t, reports, http.MethodPost, path, map[string]any{"ids": idsOf(invoices)}), http.StatusForbidden)
}

func TestSelectedExpensesArePaidLockedTaggedAndDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-20"))
	supplier := asseco(t, client)
	expenses := []expenseView{record(t, client, expenseForm(supplier.ID, nil)), record(t, client, expenseForm(supplier.ID, nil))}
	ids := []int64{expenses[0].ID, expenses[1].ID}

	bulk(t, client, "expenses", map[string]any{"action": "pay", "ids": ids}).AssertFlash("toast.params.done", 2)
	for _, e := range expenses {
		expensePage(client, e.ID).AssertProp("expense.paid_on", "2026-11-20").AssertProp("expense.status", "paid")
	}
	if r := bulkDone(t, client, "expenses", map[string]any{"action": "pay", "ids": ids[:1]}); r.Skipped[0].Reason != "EXPENSE_ALREADY_PAID" {
		t.Fatalf("again %+v", r)
	}
	bulk(t, client, "expenses", map[string]any{"action": "tags", "ids": ids, "add_tags": []string{"Kancelář"}})
	expensePage(client, ids[1]).AssertProp("expense.tags.0.name", "Kancelář")
	bulk(t, client, "expenses", map[string]any{"action": "lock", "ids": ids})
	if r := bulkDone(t, client, "expenses", map[string]any{"action": "delete", "ids": ids}); len(r.Skipped) != 2 || r.Skipped[0].Reason != "EXPENSE_LOCKED" {
		t.Fatalf("delete %+v", r)
	}
	bulk(t, client, "expenses", map[string]any{"action": "unlock", "ids": ids})
	bulk(t, client, "expenses", map[string]any{"action": "delete", "ids": ids})
	client.Get("/trashed-expenses").AssertOK().AssertProp("expenses.total", 2)
	for _, id := range ids {
		if expensePage(client, id).Prop[*string]("expense.deleted_at") == nil {
			t.Fatalf("expense %d was not moved to trash", id)
		}
	}

	submit(t, client.From("/invoices"), http.MethodPost, "/bulk-invoices", map[string]any{"action": "pay", "ids": []int64{}}).AssertRedirectBackWithErrors("ids")
}

func TestBulkExpensesRejectInvoiceMailActionsInTheInterfaceLanguage(t *testing.T) {
	client, _ := ownerClient(t)
	expense := record(t, client, expenseForm(asseco(t, client).ID, nil))
	emails := mailtest.New(client)
	browser := asInertia(client).WithHeader("X-Interface-Language", "cs").From("/expenses")
	for _, action := range []string{"send", "remind"} {
		submit(t, browser, http.MethodPost, "/bulk-expenses", map[string]any{"action": action, "ids": []int64{expense.ID}}).
			AssertRedirect("/expenses").AssertInvalidMessage("action", "Vyberte platnou akci.")
	}
	expensePage(client, expense.ID).AssertProp("expense.status", "open")
	emails.AssertNothingSent()
}

func TestBulkTagsProcessEachExpenseOnceAndSkipTrashedExpenses(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	first := record(t, client, expenseForm(supplier.ID, nil))
	second := record(t, client, expenseForm(supplier.ID, nil))
	trashed := record(t, client, expenseForm(supplier.ID, nil))
	bulk(t, client, "expenses", map[string]any{"action": "delete", "ids": []int64{trashed.ID}})

	result := bulkDone(t, client, "expenses", map[string]any{
		"action": "tags", "add_tags": []string{"Travel", "Fuel"},
		"ids": []int64{second.ID, trashed.ID, first.ID, second.ID, trashed.ID},
	})
	if !slices.Equal(result.Done, []int64{second.ID, first.ID}) || len(result.Skipped) != 1 || result.Skipped[0].ID != trashed.ID || result.Skipped[0].Reason != "EXPENSE_DELETED" {
		t.Errorf("result %+v", result)
	}
	client.AssertDatabaseMissing("expense_tag", db.Values{"expense_id": trashed.ID})
	for _, id := range []int64{first.ID, second.ID} {
		expensePage(client, id).AssertProp("expense.tags.0.name", "Travel").AssertProp("expense.tags.1.name", "Fuel")
	}
}

func TestAnAccountantLocksInBulkButChangesNothingElse(t *testing.T) {
	client, account := ownerClient(t)
	invoices := twoBulkInvoices(t, client)
	ids := idsOf(invoices)

	accountant := joined(client, account, models.RoleAccountant)
	bulk(t, accountant, "invoices", map[string]any{"action": "lock", "ids": ids}).AssertFlash("toast.params.done", 2)
	assertErrorPage(submit(t, accountant, http.MethodPost, "/bulk-invoices", map[string]any{"action": "pay", "ids": ids}), http.StatusForbidden)
	reader := joined(client, account, models.RoleRead)
	assertErrorPage(submit(t, reader, http.MethodPost, "/bulk-invoices", map[string]any{"action": "lock", "ids": ids}), http.StatusForbidden)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	assertErrorPage(submit(t, writer, http.MethodPost, "/bulk-expenses", map[string]any{"action": "lock", "ids": ids}), http.StatusForbidden)
	for _, i := range invoices {
		invoicePage(client, i.ID).AssertProp("invoice.status", "open")
	}
}

func TestAnAccountantLocksOneDocumentButChangesNothingElse(t *testing.T) {
	client, account := ownerClient(t)
	inv := twoBulkInvoices(t, client)[0]
	supplier := asseco(t, client)
	e := record(t, client, expenseForm(supplier.ID, nil))

	accountant := joined(client, account, models.RoleAccountant)
	onInvoice(t, accountant, http.MethodPost, inv.ID, "/lock", nil).AssertFlash("toast.code", "INVOICE_LOCKED")
	invoicePage(client, inv.ID).AssertProp("invoice.actions.unlock", true)
	onInvoice(t, accountant, http.MethodDelete, inv.ID, "/lock", nil).AssertFlash("toast.code", "INVOICE_UNLOCKED").AssertProp("invoice.locked_at", nil)
	onExpense(t, accountant, http.MethodPost, e.ID, "/lock", nil, "EXPENSE_LOCKED").AssertProp("expense.actions.unlock", true)
	onExpense(t, accountant, http.MethodDelete, e.ID, "/lock", nil, "EXPENSE_UNLOCKED").AssertProp("expense.locked_at", nil)

	assertErrorPage(submit(t, accountant, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/paid", nil), http.StatusForbidden)
	assertErrorPage(submit(t, accountant, http.MethodPut, "/invoices/"+itoa(inv.ID), invoiceForm(supplier.ID, nil)), http.StatusForbidden)
	assertErrorPage(submit(t, accountant, http.MethodPost, "/expenses/"+itoa(e.ID)+"/paid", nil), http.StatusForbidden)
	assertErrorPage(submit(t, accountant, http.MethodPut, "/expenses/"+itoa(e.ID), expenseForm(supplier.ID, nil)), http.StatusForbidden)

	reader := joined(client, account, models.RoleRead)
	assertErrorPage(submit(t, reader, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/lock", nil), http.StatusForbidden)
	assertErrorPage(submit(t, reader, http.MethodPost, "/expenses/"+itoa(e.ID)+"/lock", nil), http.StatusForbidden)

	invoicePage(client, inv.ID).AssertProp("invoice.status", "open").AssertProp("invoice.locked_at", nil)
	expensePage(client, e.ID).AssertProp("expense.status", "open").AssertProp("expense.locked_at", nil)
}

func TestAnotherAccountsDocumentsAreSkipped(t *testing.T) {
	client, _ := ownerClient(t)
	invoices := twoBulkInvoices(t, client)
	e := record(t, client, expenseForm(asseco(t, client).ID, nil))

	other := stranger(client)
	r := bulkDone(t, other, "invoices", map[string]any{"action": "delete", "ids": idsOf(invoices)})
	if len(r.Done) != 0 || len(r.Skipped) != 2 || r.Skipped[0].Reason != "INVOICE_NOT_FOUND" || r.Skipped[0].Number != nil {
		t.Fatalf("result %+v", r)
	}
	if r := bulkDone(t, other, "expenses", map[string]any{"action": "pay", "ids": []int64{e.ID}}); r.Skipped[0].Reason != "EXPENSE_NOT_FOUND" {
		t.Fatalf("expenses %+v", r)
	}
	for _, i := range invoices {
		client.AssertDatabaseHas("invoices", db.Values{"id": i.ID, "deleted_at": nil})
	}
	expensePage(client, e.ID).AssertProp("expense.status", "open")
}

func TestBulkRemindersOnlyReachDistinctOverdueInvoices(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-17"))
	emails := mailtest.New(client)
	overdue := twoBulkInvoices(t, client)
	buyer := addContact(t, client, map[string]any{"name": "Other", "email": "skip@example.com"})
	paid := issue(t, client, invoiceForm(buyer.ID, nil))
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	today := issue(t, client, invoiceForm(buyer.ID, map[string]any{"due_on": "2026-11-17"}))
	ids := []int64{overdue[0].ID, paid.ID, today.ID, overdue[1].ID, overdue[0].ID}
	r := bulkDone(t, client, "invoices", map[string]any{"action": "remind", "ids": ids})
	if !slices.Equal(r.Done, idsOf(overdue)) || len(r.Skipped) != 2 || r.Skipped[0].ID != paid.ID || r.Skipped[1].ID != today.ID {
		t.Fatalf("result %+v", r)
	}
	emails.AssertSentTimes[mails.Document](2)
	for _, inv := range overdue {
		emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
			return email.HasTo("hromadne@example.com") && email.Subject == "[PO SPLATNOSTI] Faktura č. "+*inv.Number
		})
		invoicePage(client, inv.ID).AssertProp("events.0.name", "invoice_reminder_sent").AssertProp("invoice.sent_at", nil)
	}
}

func TestBulkMailSkipsBothSidesOfACorrection(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	emails := mailtest.New(client)
	buyer := addContact(t, client, map[string]any{"name": "Other", "email": "skip@example.com"})
	original := issue(t, client, invoiceForm(buyer.ID, nil))
	correction := issue(t, client, invoiceForm(buyer.ID, map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "note": "Correction", "lines": []any{line("Discount", "1", "-50", "21")}}))
	for _, action := range []string{"send", "remind"} {
		r := bulkDone(t, client, "invoices", map[string]any{"action": action, "ids": []int64{original.ID, correction.ID}})
		if len(r.Done) != 0 || len(r.Skipped) != 2 || r.Skipped[0].Reason != "INVOICE_HAS_CORRECTION" || r.Skipped[1].Reason != "CORRECTION_NOT_SENT" {
			t.Fatalf("result %+v", r)
		}
	}
	emails.AssertNothingSent()
}
