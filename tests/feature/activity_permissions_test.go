package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
)

func activityMember(t *testing.T, o apiOwner, role models.Role, section models.Section) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()
	member := o.guest.Create(factories.User)
	o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(member, role), onlySections(section)))
	web := o.guest.NewBrowser().ActingAs(&member)
	token := accessToken(t, o.guest, issueCredential(t, web, "Test"))
	return web, o.guest.WithToken(token)
}

func TestActivityFollowsTheReadersSectionsAcrossPagesAPIAndFeeds(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	contact := asseco(t, o.web)
	p := proforma(t, o.web, contact, "none", []any{line("Záloha", "1", "5000", "0")})
	onInvoice(t, o.web, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "5000"})
	expense := record(t, o.web, expenseForm(contact.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	o.web.Command("todos:scan").AssertSuccessful()
	todosPage(o.web, "").AssertProp("summary.all", 2)
	for _, section := range []models.Section{models.SectionInvoices, models.SectionExpenses} {
		t.Run(string(section), func(t *testing.T) {
			web, api := activityMember(t, o, models.RoleRead, section)
			count := 0
			hidden, visible := "/expenses/"+itoa(expense.ID), "/invoices/"+itoa(p.ID)
			if section == models.SectionExpenses {
				count = 1
				hidden, visible = visible, hidden
			}
			todosPage(web, "").AssertProp("summary.all", count).AssertProp("summary.reminders", count).AssertProp("todos.all", count).AssertProp("summary.others", 0)
			web.Get("/dashboard").AssertOK().AssertProp("todos.all", count)
			api.Get(accountPath(o.account, "/todos")).AssertOK().AssertJSONCount("data", count).AssertJSONPath("total", float64(count))
			names := apiEventNames(api.Get(accountPath(o.account, "/events")).AssertOK())
			joined := strings.Join(names, ",")
			if strings.Contains(joined, "expense_created") != (section == models.SectionExpenses) || strings.Contains(joined, "invoice_paid") != (section == models.SectionInvoices) || !strings.Contains(joined, "contact_created") {
				t.Fatalf("events %s", joined)
			}
			eventsPage(web, "").AssertProp("events.total", len(names))
			feeds := feedsOf(t, web)
			guest := o.guest.NewBrowser()
			if rss := readFeed(t, guest, feeds.Events); strings.Contains(rss, hidden+"</link>") || !strings.Contains(rss, visible+"</link>") {
				t.Error("event feed did not follow sections")
			}
			if rss := readFeed(t, guest, feeds.Todos); strings.Contains(rss, hidden+"</link>") || strings.Contains(rss, visible+"</link>") != (count > 0) {
				t.Error("todo feed did not follow sections")
			}
		})
	}
}

func TestOnlyAnExpenseWriterCanResolveAndReopenABankTodo(t *testing.T) {
	o := newAPIOwner(t)
	bank := newBankAccount(o.web, "CZK")
	imported(t, o.web, bank.ID, "test.gpc", gpc(gpcLine{amount: 120, vs: "42", name: "Unmatched"}), nil)
	item := todosOf(o.web, "")[0]
	path := "/todos/" + itoa(item.ID) + "/resolution"
	all := "/resolved-todos"
	reader, readAPI := activityMember(t, o, models.RoleRead, models.SectionExpenses)
	todosPage(reader, "").AssertProp("summary.all", 1).AssertProp("items.data.0.can_resolve", false)
	assertErrorPage(submit(t, reader, http.MethodPost, path, nil), http.StatusForbidden)
	assertErrorPage(submit(t, reader, http.MethodPost, all, map[string]any{}), http.StatusForbidden)
	readAPI.PostJSON(accountPath(o.account, path), nil).AssertForbidden()
	readAPI.PostJSON(accountPath(o.account, all), map[string]any{"category": "unpaired_payments"}).AssertForbidden()
	limited, limitedAPI := activityMember(t, o, models.RoleWrite, models.SectionInvoices)
	todosPage(limited, "").AssertProp("summary.all", 0).AssertProp("summary.unpaired_payments", 0)
	limitedAPI.Get(accountPath(o.account, "/events?category=payments")).AssertOK().AssertJSONCount("data", 0)
	limitedAPI.PostJSON(accountPath(o.account, path), nil).AssertNotFound()
	limitedAPI.PostJSON(accountPath(o.account, all), map[string]any{}).AssertNoContent()
	o.guest.AssertDatabaseHas("todos", db.Values{"id": item.ID, "resolved_at": nil})
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": item.Movement.ID, "pairing_state": "unpaired"})
	writer, api := activityMember(t, o, models.RoleWrite, models.SectionExpenses)
	todosPage(writer, "").AssertProp("items.data.0.can_resolve", true)
	api.PostJSON(accountPath(o.account, all), map[string]any{"category": "unpaired_payments"}).AssertNoContent()
	readAPI.DeleteJSON(accountPath(o.account, path)).AssertForbidden()
	assertErrorPage(submit(t, reader, http.MethodDelete, path, nil), http.StatusForbidden)
	limitedAPI.DeleteJSON(accountPath(o.account, path)).AssertNotFound()
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": item.Movement.ID, "pairing_state": "dismissed"})
	api.DeleteJSON(accountPath(o.account, path)).AssertNoContent()
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": item.Movement.ID, "pairing_state": "unpaired"})
}

func TestDigestDoesNotIncludeExpensesOutsideTheRecipientsSections(t *testing.T) {
	o := newAPIOwner(t)
	emails := mailtest.New(o.guest)
	invoices, _ := activityMember(t, o, models.RoleRead, models.SectionInvoices)
	expenses, _ := activityMember(t, o, models.RoleRead, models.SectionExpenses)
	notify(t, invoices, "expense_due_date_reminder", true)
	notify(t, expenses, "expense_due_date_reminder", true)
	o.guest.TravelTo(moment(t, "2026-12-02T10:00:00Z"))
	record(t, o.web, expenseForm(asseco(t, o.web).ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-05"}))
	o.web.Command("todos:scan").AssertSuccessful()
	digest(o.guest, moment(t, "2026-12-03T08:00:00Z"))
	got := digests(emails)
	if len(got) != 1 || !got[0].HasTo(userOf(t, expenses).Email) {
		t.Fatalf("expected just the expense reader's digest, got %d", len(got))
	}
}

func TestResolvingRemindersLeavesUnmatchedPaymentsForTheOwner(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	bank := newBankAccount(o.web, "CZK")
	imported(t, o.web, bank.ID, "test.gpc", gpc(gpcLine{amount: 120, vs: "42", name: "Unmatched"}), nil)
	item := todosOf(o.web, "?category=unpaired_payments")[0]
	record(t, o.web, expenseForm(asseco(t, o.web).ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	o.web.Command("todos:scan").AssertSuccessful()
	todosPage(o.web, "").AssertProp("summary.all", 2)
	submit(t, o.web.From("/todos"), http.MethodPost, "/resolved-todos", map[string]any{"category": "reminders"}).AssertRedirect("/todos").AssertProp("summary.reminders", 0).AssertProp("summary.unpaired_payments", 1)
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": item.Movement.ID, "pairing_state": "unpaired"})
	submit(t, o.web.From("/todos"), http.MethodPost, "/resolved-todos", nil).AssertRedirect("/todos").AssertProp("summary.all", 0)
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": item.Movement.ID, "pairing_state": "dismissed"})
	resolveTodo(t, o.web, item.ID, http.MethodDelete, "TODO_REOPENED")
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": item.Movement.ID, "pairing_state": "unpaired"})
}
