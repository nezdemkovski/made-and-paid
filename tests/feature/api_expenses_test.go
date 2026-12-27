package feature_test

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type apiExpense struct {
	ID       int64 `json:"id"`
	Payments []struct {
		ID int64 `json:"id"`
	} `json:"payments"`
	Attachments []struct {
		ID int64 `json:"id"`
	} `json:"attachments"`
}

func newAPIInboxOwner(t *testing.T) apiOwner {
	t.Helper()
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Napojení" })
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	return apiOwner{guest: client, web: client.ActingAs(&user), user: user, account: account}
}

func apiRecord(t *testing.T, api *laraveltest.Client, account models.Account, form map[string]any) apiExpense {
	t.Helper()
	return api.PostJSON(accountPath(account, "/expenses"), form).AssertCreated().JSON[apiExpense]()
}

func dataURL(mimeType string, content []byte) string {
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(content)
}

func TestTheAPIListsExpensesWithThePagesAndChangeWindowFilters(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-02"))
	supplier, other := apiContact(o, "Asseco"), apiContact(o, "Telekom")
	api := apiAs(t, o, &o.user)
	paid := apiRecord(t, api, o.account, expenseForm(supplier.ID, map[string]any{"payment_reference": "111", "description": "Nájem kanceláře"}))
	api.PostJSON(accountPath(o.account, "/expenses/"+itoa(paid.ID)+"/payments"), map[string]any{"paid_on": "2026-11-02", "amount": "1000"}).AssertCreated()
	overdue := apiRecord(t, api, o.account, expenseForm(supplier.ID, map[string]any{"due_on": "2026-11-10", "document_type": "bill"}))
	o.guest.TravelTo(day(t, "2026-11-20"))
	api = apiAs(t, o, &o.user)
	open := apiRecord(t, api, o.account, expenseForm(other.ID, map[string]any{"issued_on": "2026-11-20", "due_on": "2026-12-04"}))
	o.guest.Create(factories.Expense.For(&o.account), func(e *models.Expense) { e.Draft = true })

	list := accountPath(o.account, "/expenses")
	api.Get(list).AssertOK().AssertJSONPath("total", float64(3)).AssertJSONPath("per_page", float64(40)).
		AssertJSONPath("data.0.id", float64(open.ID)).AssertJSONPath("data.0.display_status", "open").
		AssertJSONPath("data.1.total", "1000.00").AssertJSONMissingPath("data.0.account_id")
	api.Get(list+"?status=paid").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(paid.ID))
	api.Get(list+"?status=overdue").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(overdue.ID))
	api.Get(list+"?status=open").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(open.ID))
	api.Get(list+"?filter=unpaid").AssertOK().AssertJSONPath("total", float64(2))
	api.Get(list+"?document_type=bill").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(overdue.ID))
	api.Get(list+"?payment_reference=111").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(paid.ID))
	api.Get(list+"?number=N20261102").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(overdue.ID))
	api.Get(list+"?q=kancel").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(paid.ID))
	api.Get(list+"?contact_id="+itoa(other.ID)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(open.ID))
	api.Get(list+"?since=2026-11-10T00:00:00Z").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(open.ID)).
		AssertJSONPathWhere[string]("first_page_url", func(u string) bool { return u != "" })
	api.Get(list+"?until=2026-11-10T00:00:00Z").AssertOK().AssertJSONPath("total", float64(2))
	api.Get(list+"?month=2026-11&updated_since=2026-11-19T00:00:00%2B01:00").AssertOK().AssertJSONPath("total", float64(1))
	api.Get(list+"?status=late").AssertOK().AssertJSONPath("total", float64(3))
}

func TestTheAPICreatesShowsUpdatesLocksAndTrashesAnExpense(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-20"))
	supplier := apiContact(o, "Asseco Central Europe, a.s.")
	api := apiAs(t, o, &o.user)
	list := accountPath(o.account, "/expenses")
	invalidTags := []string{"software", strings.Repeat("a", 51)}
	assertAPIError(api.PostJSON(list, expenseForm(supplier.ID, map[string]any{"tags": invalidTags})), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[map[string]any]("errors", hasError("tags.1"))
	o.guest.AssertDatabaseCount("expenses", 0)

	created := api.PostJSON(list, expenseForm(supplier.ID, map[string]any{
		"original_number": "FV-1", "description": "Licence", "tags": []string{"software"},
		"lines": []any{line("Licence", "2", "500", "21")},
	})).AssertCreated().
		AssertJSONPath("number", "N20261101").AssertJSONPath("supplier.name", "Asseco Central Europe, a.s.").
		AssertJSONPath("total", "1210.00").AssertJSONPath("vat_total", "210.00").AssertJSONPath("status", "open").
		AssertJSONPath("tags.0.name", "software").AssertJSONPath("created_by_name", "Napojení")
	id := created.JSON[apiExpense]().ID
	o.guest.AssertDatabaseHas("events", db.Values{"account_id": o.account.ID, "expense_id": id, "name": string(models.EventExpenseCreated)})
	path := accountPath(o.account, "/expenses/"+itoa(id))
	api.Get(path).AssertOK().AssertJSONPath("id", float64(id)).AssertJSONPath("original_number", "FV-1").AssertJSONPath("lines.0.name", "Licence")
	assertAPIError(api.PatchJSON(path, map[string]any{"tags": invalidTags, "description": "Changed"}), http.StatusUnprocessableEntity, "VALIDATION_FAILED").
		AssertJSONPathWhere[map[string]any]("errors", hasError("tags.1"))
	api.Get(path).AssertOK().AssertJSONCount("tags", 1).AssertJSONPath("tags.0.name", "software").AssertJSONPath("description", "Licence")

	api.PostJSON(accountPath(o.account, "/expenses"), map[string]any{"payment_reference": "abc", "currency": "XXX"}).AssertUnprocessable().
		AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.issued_on", func(m []any) bool { return len(m) == 1 }).
		AssertJSONPathWhere[[]any]("errors.payment_reference", func(m []any) bool { return len(m) == 1 }).
		AssertJSONPathWhere[[]any]("errors.currency", func(m []any) bool { return len(m) == 1 })

	api.PatchJSON(path, map[string]any{"description": "Licence na rok"}).AssertOK().
		AssertJSONPath("description", "Licence na rok").AssertJSONPath("original_number", "FV-1").
		AssertJSONPath("lines.0.quantity", "2").AssertJSONPath("total", "1210.00").AssertJSONPath("number", "N20261101").
		AssertJSONPath("tags.0.name", "software")
	api.PatchJSON(path, map[string]any{"lines": []any{line("Licence", "1", "500", "21")}}).AssertOK().AssertJSONPath("total", "605.00")
	api.PatchJSON(path, map[string]any{"issued_on": nil}).AssertUnprocessable().
		AssertJSONPathWhere[[]any]("errors.issued_on", func(m []any) bool { return len(m) == 1 })
	invAPIInvalid(api.PatchJSON(path, map[string]any{"tax_deductible": "ano", "lines": "Licence"}), "tax_deductible", "lines")
	api.Get(path).AssertOK().AssertJSONPath("total", "605.00").AssertJSONPath("description", "Licence na rok")

	api.Post(path+"/lock", nil).AssertOK().AssertJSONPathWhere[string]("locked_at", func(s string) bool { return s != "" }).
		AssertJSONPath("actions.unlock", true)
	api.PatchJSON(path, map[string]any{"description": "Zamčený"}).AssertBadRequest().AssertJSONPath("error.code", "EXPENSE_LOCKED")
	api.Delete(path).AssertBadRequest().AssertJSONPath("error.code", "EXPENSE_LOCKED")
	api.Delete(path+"/lock").AssertOK().AssertJSONPath("locked_at", nil)
	api.Get(path).AssertOK().AssertJSONPath("locked_at", nil).AssertJSONPath("description", "Licence na rok")

	api.Delete(path).AssertNoContent()
	api.Get(accountPath(o.account, "/expenses")).AssertOK().AssertJSONPath("total", float64(0))
	api.Post(path+"/lock", nil).AssertBadRequest().AssertJSONPath("error.code", "EXPENSE_DELETED")
}

func TestTheAPIRecordsAndRemovesExpensePayments(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(time.Date(2026, 11, 5, 23, 30, 0, 0, time.UTC))
	supplier := apiContact(o, "Asseco")
	api := apiAs(t, o, &o.user)
	e := apiRecord(t, api, o.account, expenseForm(supplier.ID, map[string]any{"payment_reference": "777", "lines": []any{line("Nájem", "1", "1210", "0")}}))
	path := accountPath(o.account, "/expenses/"+itoa(e.ID))

	payment := api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1000"}).AssertCreated().
		AssertJSONPath("paid_on", "2026-11-05").AssertJSONPath("amount", "1000.00").AssertJSONPath("payment_reference", "777").
		JSON[struct {
		ID int64 `json:"id"`
	}]()
	api.Get(path).AssertOK().AssertJSONPath("status", "open").AssertJSONPath("remaining", "210.00").AssertJSONPath("payments.0.id", float64(payment.ID))
	api.PostJSON(path+"/payments", map[string]any{"amount": "1", "paid_on": ""}).AssertUnprocessable().
		AssertJSONPathWhere[[]any]("errors.paid_on", func(m []any) bool { return len(m) == 1 })
	api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-06", "amount": "-1"}).AssertBadRequest().
		AssertJSONPath("error.code", "PAYMENT_AMOUNT_INVALID").AssertJSONPathWhere[[]any]("errors.amount", func(m []any) bool { return len(m) == 1 })
	api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-06", "amount": "1", "bank_account_id": newBankAccount(stranger(o.guest.NewBrowser()), "CZK").ID}).AssertBadRequest().
		AssertJSONPath("error.code", "BANK_ACCOUNT_NOT_FOUND")
	api.PostJSON(path+"/payments", map[string]any{}).AssertCreated().AssertJSONPath("amount", "210.00").AssertJSONPath("paid_on", "2026-11-06")
	api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-06", "amount": "1"}).AssertBadRequest().
		AssertJSONPath("error.code", "EXPENSE_STATE_UNCHANGED")
	api.Get(path).AssertOK().AssertJSONPath("status", "paid").AssertJSONPath("paid_on", "2026-11-06").AssertJSONPath("remaining", "0.00")

	api.Delete(path + "/payments/" + itoa(payment.ID)).AssertNoContent()
	api.Get(path).AssertOK().AssertJSONPath("status", "open").AssertJSONPath("paid_on", nil).AssertJSONPath("paid_amount", "210.00")
	api.Delete(path+"/payments/"+itoa(payment.ID)).AssertNotFound().AssertJSONPath("error.code", "PAYMENT_NOT_FOUND")
}

func TestTheAPIAttachesDownloadsAndRemovesExpenseFiles(t *testing.T) {
	o := newAPIInboxOwner(t)
	supplier := apiContact(o, "Asseco")
	api := apiAs(t, o, &o.user)
	e := apiRecord(t, api, o.account, expenseForm(supplier.ID, nil))
	path := accountPath(o.account, "/expenses/"+itoa(e.ID))

	attached := api.Upload(path+"/attachments", nil, webtest.File{Field: "file", Name: "uctenka.pdf", Content: pdf}).AssertCreated().
		AssertJSONPath("attachments.0.name", "uctenka.pdf").JSON[apiExpense]()
	file := path + "/attachments/" + itoa(attached.Attachments[0].ID)
	api.Get(file).AssertOK().AssertHeader("Content-Type", "application/pdf").AssertSee("%PDF-1.4")
	api.Upload(path+"/attachments", nil).AssertUnprocessable().AssertJSONPathWhere[[]any]("errors.file", func(m []any) bool { return len(m) == 1 })

	api.Delete(file).AssertNoContent()
	api.Get(file).AssertNotFound().AssertJSONPath("error.code", "FILE_NOT_FOUND")
	api.Get(path).AssertOK().AssertJSONPath("attachments", []any{})
}

func TestTheAPIUploadsInboxFilesAsDataURLsOrFormsAndTurnsThemIntoExpenses(t *testing.T) {
	o := newAPIInboxOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	api := apiAs(t, o, &o.user)
	files := accountPath(o.account, "/inbox/files")

	isdoc := api.PostJSON(files, map[string]any{"attachment": dataURL("application/xml", isdocInvoice("FV-117", "27082440", "Konzultant s.r.o.", "false")), "filename": "FV-117.isdoc"}).
		AssertCreated().AssertJSONPath("name", "FV-117.isdoc").AssertJSONPath("structured", true).AssertJSONPath("status", "new").
		JSON[inboxFileView]()
	unnamed := api.PostJSON(files, map[string]any{"attachment": dataURL("application/pdf", pdf)}).AssertCreated().
		AssertJSONPath("name", "attachment.pdf").AssertJSONPath("mime_type", "application/pdf").JSON[inboxFileView]()
	form := api.Upload(files, nil, webtest.File{Field: "file", Name: "uctenka.pdf", Content: pdf}).AssertCreated().
		AssertJSONPath("name", "uctenka.pdf").JSON[inboxFileView]()
	o.guest.Disk("local").AssertContents(storedFile(t, o.guest, unnamed.ID).Path, string(pdf))

	api.PostJSON(files, map[string]any{"attachment": "not a data url"}).AssertUnprocessable().AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.attachment", func(m []any) bool { return len(m) == 1 })
	api.PostJSON(files, map[string]any{"attachment": "data:application/pdf;base64,***"}).AssertUnprocessable().
		AssertJSONPathWhere[[]any]("errors.attachment", func(m []any) bool { return len(m) == 1 })
	api.PostJSON(files, map[string]any{}).AssertUnprocessable().AssertJSONPathWhere[[]any]("errors.file", func(m []any) bool { return len(m) == 1 })
	api.PostJSON(files, map[string]any{"attachment": dataURL("application/pdf", make([]byte, 4097<<10))}).AssertUnprocessable().
		AssertJSONPathWhere[[]any]("errors.attachment", func(m []any) bool { return len(m) == 1 })

	api.Get(files).AssertOK().AssertJSONPath("total", float64(3)).AssertJSONPath("data.0.id", float64(form.ID)).AssertJSONPath("data.2.id", float64(isdoc.ID))
	api.Get(files+"/"+itoa(unnamed.ID)).AssertOK().AssertHeader("Content-Type", "application/pdf").AssertSee("%PDF-1.4")
	api.PatchJSON(files+"/"+itoa(form.ID), map[string]any{"note": "Zaplatit do pátku"}).AssertOK().AssertJSONPath("note", "Zaplatit do pátku")

	prefill := api.Get(accountPath(o.account, "/expenses/create?inbox_file_id="+itoa(isdoc.ID))).AssertOK().
		AssertJSONPath("isdoc.currency", "CZK").AssertJSONPath("isdoc.total", "1350").AssertJSONPath("isdoc.vat_total", nil).
		AssertJSONPath("original_number", "FV-117").AssertJSONPath("lines.0.name", "Konzultace").
		AssertJSONPath("contact_id", nil).AssertJSONPath("suggested_supplier.name", "Konzultant s.r.o.").
		JSON[struct {
		Supplier map[string]any `json:"suggested_supplier"`
	}]()
	o.guest.AssertDatabaseMissing("contacts", db.Values{"account_id": o.account.ID, "name": "Konzultant s.r.o."})
	supplier := api.PostJSON(accountPath(o.account, "/contacts"), prefill.Supplier).AssertCreated().JSON[contact]()
	api.PostJSON(accountPath(o.account, "/expenses"), expenseForm(supplier.ID, map[string]any{"inbox_file_id": isdoc.ID, "original_number": "FV-117"})).
		AssertCreated().AssertJSONPath("supplier.name", "Konzultant s.r.o.").AssertJSONPath("attachments.0.name", "FV-117.isdoc")

	e := apiRecord(t, api, o.account, expenseForm(supplier.ID, nil))
	api.PostJSON(files+"/"+itoa(form.ID)+"/attachment", map[string]any{"expense_id": e.ID}).AssertCreated().
		AssertJSONPath("id", float64(e.ID)).AssertJSONPath("attachments.0.name", "uctenka.pdf")
	api.PostJSON(files+"/"+itoa(unnamed.ID)+"/attachment", map[string]any{}).AssertUnprocessable().
		AssertJSONPathWhere[[]any]("errors.expense_id", func(m []any) bool { return len(m) == 1 })
	api.Get(files).AssertOK().AssertJSONPath("total", float64(1))

	api.Delete(files + "/" + itoa(unnamed.ID)).AssertNoContent()
	api.Delete(files+"/"+itoa(unnamed.ID)).AssertNotFound().AssertJSONPath("error.code", "INBOX_FILE_NOT_FOUND")
	api.PostJSON(files, map[string]any{"attachment": dataURL("application/pdf", pdf)}).AssertCreated()
	api.Delete(accountPath(o.account, "/inbox")).AssertNoContent()
	api.Get(files).AssertOK().AssertJSONPath("total", float64(0))
}

func TestTheAPIEnforcesTheInboxFileLimitEvenWithAnAttachment(t *testing.T) {
	o := newAPIInboxOwner(t)
	api := apiAs(t, o, &o.user)
	files := accountPath(o.account, "/inbox/files")
	api.Upload(files, url.Values{"attachment": {dataURL("application/pdf", pdf)}}, webtest.FakeFile("file", "large.pdf", 4097)).
		AssertUnprocessable().AssertJSONPathWhere[[]any]("errors.file", func(m []any) bool { return len(m) == 1 })
	api.Get(files).AssertOK().AssertJSONPath("total", float64(0))
}

func TestTheAPIOnlyChangesAnInboxNoteWhenProvided(t *testing.T) {
	o := newAPIInboxOwner(t)
	queuetest.New(o.guest)
	hook := addWebhook(t, o.web, webhookForm(map[string]any{"events": []string{"inbox_file_updated"}}))
	api := apiAs(t, o, &o.user)
	files := accountPath(o.account, "/inbox/files")
	file := api.PostJSON(files, map[string]any{"attachment": dataURL("application/pdf", pdf)}).AssertCreated().JSON[inboxFileView]()
	path := files + "/" + itoa(file.ID)

	api.PatchJSON(path, map[string]any{"note": "Paid"}).AssertOK().AssertJSONPath("note", "Paid")
	api.PatchJSON(path, map[string]any{}).AssertOK().AssertJSONPath("note", "Paid")
	o.guest.AssertDatabaseHas("files", db.Values{"id": file.ID, "inbox_note": "Paid"})
	api.PatchJSON(path, map[string]any{"note": nil}).AssertOK().AssertJSONPath("note", nil)
	o.guest.AssertDatabaseHas("files", db.Values{"id": file.ID, "inbox_note": nil})
	assertWebhookSequence(t, deliveriesOf(t, o.guest, hook.ID), models.WebhookInboxFileUpdated, models.WebhookInboxFileUpdated)
}

func TestTheAPIKeepsAnotherAccountsExpensesAndInbox(t *testing.T) {
	o := newAPIInboxOwner(t)
	api := apiAs(t, o, &o.user)
	owner, foreign := strangerWithAccount(o.guest.NewBrowser())
	theirSupplier := asseco(t, owner)
	theirs := record(t, owner, expenseForm(theirSupplier.ID, map[string]any{"description": "Cizí"}))
	payment := onExpense(t, owner, http.MethodPost, theirs.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}, "PAYMENT_RECORDED").Prop[int64]("expense.payments.0.id")
	theirFile := uploaded(t, owner, "cizi.pdf", pdf).ID
	mine := apiRecord(t, api, o.account, expenseForm(apiContact(o, "Moje").ID, nil))

	path := accountPath(o.account, "/expenses/"+itoa(theirs.ID))
	api.Get(path).AssertNotFound().AssertJSONPath("error.code", "EXPENSE_NOT_FOUND")
	api.PatchJSON(path, map[string]any{"description": "Moje"}).AssertNotFound().AssertJSONPath("error.code", "EXPENSE_NOT_FOUND")
	api.Delete(path).AssertNotFound().AssertJSONPath("error.code", "EXPENSE_NOT_FOUND")
	api.Post(path+"/lock", nil).AssertNotFound().AssertJSONPath("error.code", "EXPENSE_NOT_FOUND")
	api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-05", "amount": "1"}).AssertNotFound().AssertJSONPath("error.code", "EXPENSE_NOT_FOUND")
	api.Delete(path+"/payments/"+itoa(payment)).AssertNotFound().AssertJSONPath("error.code", "EXPENSE_NOT_FOUND")
	api.Delete(accountPath(o.account, "/expenses/"+itoa(mine.ID)+"/payments/"+itoa(payment))).AssertNotFound().AssertJSONPath("error.code", "PAYMENT_NOT_FOUND")
	api.PostJSON(accountPath(o.account, "/expenses"), expenseForm(theirSupplier.ID, nil)).AssertBadRequest().AssertJSONPath("error.code", "SUPPLIER_NOT_FOUND")
	api.Get(accountPath(o.account, "/expenses")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(mine.ID))
	api.Get(accountPath(foreign, "/expenses")).AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")

	files := accountPath(o.account, "/inbox/files/"+itoa(theirFile))
	api.Get(files).AssertNotFound().AssertJSONPath("error.code", "INBOX_FILE_NOT_FOUND")
	api.PatchJSON(files, map[string]any{"note": "x"}).AssertNotFound().AssertJSONPath("error.code", "INBOX_FILE_NOT_FOUND")
	api.Delete(files).AssertNotFound().AssertJSONPath("error.code", "INBOX_FILE_NOT_FOUND")
	api.PostJSON(files+"/attachment", map[string]any{"expense_id": mine.ID}).AssertNotFound().AssertJSONPath("error.code", "INBOX_FILE_NOT_FOUND")
	api.Get(accountPath(o.account, "/expenses/"+itoa(mine.ID)+"/attachments/"+itoa(theirFile))).AssertNotFound().AssertJSONPath("error.code", "FILE_NOT_FOUND")

	api.Delete(accountPath(o.account, "/inbox")).AssertNoContent()

	o.guest.AssertDatabaseHas("expenses", db.Values{"id": theirs.ID, "description": "Cizí", "deleted_at": nil, "locked_at": nil})
	expensePage(owner, theirs.ID).AssertPropCount("expense.payments", 1).AssertProp("expense.payments.0.id", payment).AssertProp("expense.remaining", "999.00")
	o.guest.AssertDatabaseHas("files", db.Values{"id": theirFile, "inbox_status": string(models.InboxFileNew), "inbox_note": nil, "expense_id": nil})
}

func TestTheAPIExpensesNeedTheExpensesSection(t *testing.T) {
	o := newAPIOwner(t)
	supplier := apiContact(o, "Asseco")
	e := apiRecord(t, apiAs(t, o, &o.user), o.account, expenseForm(supplier.ID, nil))

	invoicer := o.guest.Create(factories.User)
	o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(invoicer, models.RoleWrite), onlySections(models.SectionInvoices)))
	api := apiAs(t, o, &invoicer)
	api.Get(accountPath(o.account, "/expenses")).AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")
	api.Get(accountPath(o.account, "/expenses/"+itoa(e.ID))).AssertForbidden()
	api.PostJSON(accountPath(o.account, "/expenses"), expenseForm(supplier.ID, nil)).AssertForbidden()
	api.Get(accountPath(o.account, "/inbox/files")).AssertForbidden()

	reader := o.guest.Create(factories.User)
	o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(reader, models.RoleRead), onlySections(models.SectionExpenses)))
	api = apiAs(t, o, &reader)
	api.Get(accountPath(o.account, "/expenses/"+itoa(e.ID))).AssertOK()
	api.Get(accountPath(o.account, "/inbox/files")).AssertOK()
	api.PatchJSON(accountPath(o.account, "/expenses/"+itoa(e.ID)), map[string]any{"description": "Ne"}).AssertForbidden()
	api.Post(accountPath(o.account, "/expenses/"+itoa(e.ID)+"/lock"), nil).AssertForbidden()
	api.PostJSON(accountPath(o.account, "/expenses/"+itoa(e.ID)+"/payments"), map[string]any{"paid_on": "2026-11-05", "amount": "1"}).AssertForbidden()
	api.PostJSON(accountPath(o.account, "/inbox/files"), map[string]any{"attachment": dataURL("application/pdf", pdf)}).AssertForbidden()
	o.guest.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "locked_at": nil})
	o.guest.AssertDatabaseCount("expense_payments", 0)
}

func TestAnExpenseDraftReservesItsManualNumberWithoutAdvancingTheSeries(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-20"))
	supplier := apiContact(o, "Supplier")
	api := apiAs(t, o, &o.user)
	list := accountPath(o.account, "/expenses")
	form := expenseForm(supplier.ID, map[string]any{"draft": true, "number": "D-17"})
	draft := api.PostJSON(list, form).AssertCreated().AssertJSONPath("draft", true).AssertJSONPath("number", "D-17").JSON[apiExpense]()
	path := list + "/" + itoa(draft.ID)
	api.Get(path).AssertOK().AssertJSONPath("number", "D-17")
	o.web.Get("/expenses/"+itoa(draft.ID)+"/edit").AssertOK().AssertProp("values.number", "D-17")
	api.PostJSON(list, form).AssertStatus(http.StatusConflict).AssertJSONPath("error.code", "NUMBER_TAKEN")
	api.PatchJSON(path, map[string]any{"number": "D-17"}).AssertOK().AssertJSONPath("number", "D-17")
	assertAPIError(api.PatchJSON(path, map[string]any{"draft": false}), http.StatusBadRequest, "NUMBER_FORMAT_INVALID")
	api.Get(path).AssertOK().AssertJSONPath("draft", true).AssertJSONPath("number", "D-17")
	api.PatchJSON(path, map[string]any{"number": "N20261117"}).AssertOK()
	other := api.PostJSON(list, expenseForm(supplier.ID, map[string]any{"draft": true})).AssertCreated().AssertJSONPath("number", nil).JSON[apiExpense]()
	otherPath := list + "/" + itoa(other.ID)
	api.PatchJSON(otherPath, map[string]any{"number": "N20261117"}).AssertStatus(http.StatusConflict).AssertJSONPath("error.code", "NUMBER_TAKEN")
	api.PatchJSON(otherPath, map[string]any{"draft": false}).AssertOK().AssertJSONPath("number", "N20261101")
	api.PatchJSON(path, map[string]any{"draft": false}).AssertOK().AssertJSONPath("number", "N20261117")
	api.PostJSON(list, expenseForm(supplier.ID, nil)).AssertCreated().AssertJSONPath("number", "N20261118")
}

func TestTheAPIExpenseSearchIncludesSupplierIdentifiersAndPrivateNotes(t *testing.T) {
	o := newAPIOwner(t)
	supplier := apiContact(o, "AlphaSearch", func(c *models.Contact) {
		c.Identities = db.NewJSON(models.Identities{{Type: "cz-ico", Code: "27082440"}})
		c.VatNo = new("CZ12345679")
	})
	other := apiContact(o, "Other")
	api := apiAs(t, o, &o.user)
	target := apiRecord(t, api, o.account, expenseForm(supplier.ID, map[string]any{"private_note": "Note_Search%"}))
	apiRecord(t, api, o.account, expenseForm(other.ID, map[string]any{"private_note": "NoteXSearch-no"}))
	for _, term := range []string{"alphasearch", "27082440", "cz12345679", "note_search%25"} {
		api.Get(accountPath(o.account, "/expenses?q="+term)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(target.ID))
	}
}

func TestTheAPIExportsTheReopenedExpenseAndEditsOnlySelectedTags(t *testing.T) {
	s := newInvAPISession(t)
	buyer := s.contact("Supplier")
	create := func() int64 {
		return apiRecord(t, s.api, s.account, expenseForm(buyer.ID, map[string]any{"lines": []any{line("Service", "1", "100", "0")}, "tags": []string{"Old"}})).ID
	}
	first, second, untouched := create(), create(), create()
	path := s.base + "/expenses/" + itoa(first)
	s.api.PatchJSON(path, map[string]any{"tags": []string{"Replaced"}}).AssertOK().AssertJSONCount("tags", 1).AssertJSONPath("tags.0.name", "Replaced")
	s.api.PostJSON(path+"/payments", map[string]any{"amount": "40"}).AssertCreated()
	paid := idOfJSON(s.api.PostJSON(path+"/payments", map[string]any{"amount": "60"}).AssertCreated())
	s.api.Get(path).AssertJSONPath("remaining", "0.00")
	s.api.Delete(path + "/payments/" + itoa(paid)).AssertNoContent()
	s.api.Get(path).AssertJSONPath("status", "open").AssertJSONPath("remaining", "60.00")
	xml := s.api.Get(path+"/isdoc").AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8")
	assertContains(t, xml.Body, "<PayableAmount>100.00</PayableAmount>", "<PaidDepositsAmount>0.00</PaidDepositsAmount>")
	foreign := stranger(s.web.NewBrowser())
	other := record(t, foreign, expenseForm(asseco(t, foreign).ID, map[string]any{"tags": []string{"Alien"}}))
	s.api.Get(s.base + "/expenses/" + itoa(other.ID) + "/isdoc").AssertNotFound()
	bulk := s.base + "/bulk-expenses"
	s.api.PostJSON(bulk, map[string]any{"ids": []int64{first}, "action": "send"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("errors", map[string]any{"action": []any{"The selected action is invalid."}})
	body := map[string]any{"ids": []int64{first, second, other.ID}, "action": "tags", "add_tags": []string{"Selected"}, "remove_tags": []string{"Old", "Replaced"}}
	s.api.PostJSON(bulk, body).AssertOK().AssertJSONPath("done", []any{float64(first), float64(second)}).AssertJSONPath("skipped.0.id", float64(other.ID))
	for _, id := range []int64{first, second} {
		s.api.Get(s.base+"/expenses/"+itoa(id)).AssertJSONCount("tags", 1).AssertJSONPath("tags.0.name", "Selected")
	}
	s.api.Get(s.base+"/expenses/"+itoa(untouched)).AssertJSONPath("tags.0.name", "Old")
	expensePage(foreign, other.ID).AssertProp("expense.tags.0.name", "Alien")
	reader := s.memberAPI(t, models.RoleRead, models.SectionInvoices)
	reader.Get(path + "/isdoc").AssertForbidden()
	reader.PostJSON(bulk, body).AssertForbidden()
	accountant := s.memberAPI(t, models.RoleAccountant)
	accountant.PostJSON(bulk, body).AssertForbidden()
	accountant.PostJSON(bulk, map[string]any{"action": "lock", "ids": []int64{first}}).AssertOK().AssertJSONPath("done.0", float64(first))
}

func TestExpenseDraftKeepsTheSelectedSeriesUntilIssue(t *testing.T) {
	o := newAPIOwner(t)
	supplier := apiContact(o, "Supplier")
	submit(t, o.web, http.MethodPost, "/settings/number-series", map[string]any{"type": "expense", "format": "E#dddd#"}).AssertRedirect("/settings/number-series")
	extra := seriesOf(o.web, "expense")[1]
	api := apiAs(t, o, &o.user)
	list := accountPath(o.account, "/expenses")
	draft := api.PostJSON(list, expenseForm(supplier.ID, map[string]any{"draft": true, "number_series_id": extra.ID})).AssertCreated().AssertJSONPath("number", nil).JSON[apiExpense]()
	path := list + "/" + itoa(draft.ID)
	form := "/expenses/" + itoa(draft.ID) + "/edit"
	o.web.Get(form).AssertOK().AssertProp("values.number_series_id", extra.ID)
	api.PatchJSON(path, map[string]any{"number_series_id": nil}).AssertOK()
	o.web.Get(form).AssertOK().AssertProp("values.number_series_id", nil)
	api.PatchJSON(path, map[string]any{"number_series_id": extra.ID}).AssertOK()
	api.PatchJSON(path, map[string]any{"private_note": "still a draft"}).AssertOK()
	o.web.Get(form).AssertOK().AssertProp("values.number_series_id", extra.ID)
	api.PatchJSON(path, map[string]any{"draft": false}).AssertOK().AssertJSONPath("number", "E0001")
}

func TestExpenseDraftOnlyAcceptsItsAccountsExpenseSeries(t *testing.T) {
	o := newAPIOwner(t)
	supplier := apiContact(o, "Supplier")
	invoice := seriesOf(o.web, "invoice")[0]
	api := apiAs(t, o, &o.user)
	foreign := seriesOf(stranger(o.guest.NewBrowser()), "expense")[0]
	list := accountPath(o.account, "/expenses")
	form := expenseForm(supplier.ID, map[string]any{"draft": true, "number": "D-17", "number_series_id": foreign.ID})
	assertAPIError(api.PostJSON(list, form), http.StatusNotFound, "NUMBER_SERIES_NOT_FOUND")
	form["number_series_id"] = invoice.ID
	assertAPIError(api.PostJSON(list, form), http.StatusBadRequest, "NUMBER_SERIES_TYPE")
	o.guest.AssertDatabaseCount("expenses", 0)
	delete(form, "number_series_id")
	draft := api.PostJSON(list, form).AssertCreated().JSON[apiExpense]()
	path := list + "/" + itoa(draft.ID)
	assertAPIError(api.PatchJSON(path, map[string]any{"number_series_id": foreign.ID}), http.StatusNotFound, "NUMBER_SERIES_NOT_FOUND")
	o.guest.AssertDatabaseHas("expenses", db.Values{"id": draft.ID, "number": "D-17", "number_series_id": nil})
	o.guest.AssertDatabaseHas("number_series", db.Values{"id": foreign.ID, "format": foreign.Format})
}

func TestExpenseDraftCannotBePaidOrLocked(t *testing.T) {
	o := newAPIInboxOwner(t)
	o.guest.TravelTo(day(t, "2026-11-05"))
	b := apiContact(o, "Supplier")
	api := apiAs(t, o, &o.user)
	e := apiRecord(t, api, o.account, expenseForm(b.ID, map[string]any{"draft": true}))
	path := accountPath(o.account, "/expenses/"+itoa(e.ID))
	api.PostJSON(path+"/payments", map[string]any{"paid_on": "2026-11-02", "amount": "1000"}).AssertBadRequest().AssertJSONPath("error.code", "EXPENSE_STATE_UNCHANGED")
	api.Post(path+"/lock", nil).AssertBadRequest().AssertJSONPath("error.code", "EXPENSE_STATE_UNCHANGED")
	api.Get(path).AssertOK().AssertJSONPath("draft", true).AssertJSONPath("locked_at", nil).AssertJSONPath("status", "open")
	o.guest.AssertDatabaseCount("expense_payments", 0)
}

func TestCzechNonPayerKeepsDraftDeductionWhenOnlyDescriptionChanges(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "CZ")
	e := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, map[string]any{"draft": true, "vat_deduction_percent": 40}))
	s.web.Get("/expenses/"+itoa(e.ID)+"/edit").AssertOK().AssertProp("values.vat_deduction_percent", 40)
	s.api.PatchJSON(s.path("/expenses/"+itoa(e.ID)), map[string]any{"description": "Office"}).AssertOK()
	s.web.AssertDatabaseHas("expenses", db.Values{"id": e.ID, "description": "Office", "vat_deduction_percent": 40})
}
