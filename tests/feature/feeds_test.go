package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type feedLinks struct {
	Events string `json:"events"`
	Todos  string `json:"todos"`
}

func feedsOf(t *testing.T, client *laraveltest.Client) feedLinks {
	t.Helper()
	links := client.Get("/events").AssertOK().AssertInertia("Events/Index").Prop[feedLinks]("feeds")
	if again := client.Get("/todos").AssertOK().Prop[feedLinks]("feeds"); again != links {
		t.Fatalf("todos page links %+v, events page %+v", again, links)
	}
	return links
}

func feedPath(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	return u.RequestURI()
}

func readFeed(t *testing.T, guest *laraveltest.Client, link string) string {
	t.Helper()
	return string(guest.Get(feedPath(t, link)).AssertOK().AssertHeader("Content-Type", "application/rss+xml; charset=utf-8").Body)
}

func TestTheEventsFeedListsTheAccountsLatestEventsForAFeedReader(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	preferCzechNotices(t, client)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))

	links := feedsOf(t, client)
	if !strings.Contains(links.Events, "/public/feeds/events.rss?token=") || !strings.Contains(links.Todos, "/public/feeds/todos.rss?token=") {
		t.Fatalf("links %+v", links)
	}
	if again := feedsOf(t, client); again != links {
		t.Fatalf("the token changed: %+v, then %+v", links, again)
	}

	rss := strings.ReplaceAll(readFeed(t, guest, links.Events), " ", " ")
	for _, want := range []string{
		"<title>" + *inv.Number + "</title>",
		"<description>Vystavena – Asseco Central Europe, a.s. – na ",
		"/invoices/" + itoa(inv.ID) + "</link>",
		"<description>Vytvořen kontakt – Asseco Central Europe, a.s.</description>",
		"/contacts/" + itoa(buyer.ID) + "</link>",
		"<language>cs-cz</language>",
	} {
		if !strings.Contains(rss, want) {
			t.Errorf("missing %q in\n%s", want, rss)
		}
	}
}

func TestTheTodosFeedReadsAsTheNotificationsPage(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	preferCzechNotices(t, client)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	expense := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-23", "due_on": "2026-12-06"}))
	client.Command("todos:scan").AssertSuccessful()

	rss := readFeed(t, guest, feedsOf(t, client).Todos)
	want := "<description>Splatnost nákladu " + *expense.Number + " je 06. 12. 2026 · Asseco Central Europe, a.s. · "
	if !strings.Contains(rss, want) || !strings.Contains(rss, "/expenses/"+itoa(expense.ID)+"</link>") {
		t.Fatalf("missing %q in\n%s", want, rss)
	}
}

func TestAFeedNeedsAValidTokenOfACurrentMember(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	accountant := joined(client, account, models.RoleAccountant)
	links := feedsOf(t, accountant)
	readFeed(t, client, links.Events)

	assertErrorPage(client.Get("/public/feeds/events.rss?token=nope"), http.StatusNotFound)
	assertErrorPage(client.Get("/public/feeds/events.rss"), http.StatusNotFound)
	client.Get(strings.Replace(feedPath(t, links.Events), "events.rss", "calendar.ics", 1)).AssertNotFound()

	member, err := model.Query[models.Membership]().WhereEq("account_id", account.ID).WhereEq("role", models.RoleAccountant).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	submit(t, client.ActingAs(&owner), http.MethodDelete, "/settings/members/"+itoa(member.ID), nil).AssertRedirect("/settings/members")
	assertErrorPage(client.Get(feedPath(t, links.Events)), http.StatusNotFound)
	assertErrorPage(client.Get(feedPath(t, links.Todos)), http.StatusNotFound)
}

func TestAnotherAccountsFeedShowsOnlyItsOwnEvents(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	buyer := asseco(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, nil))

	rss := readFeed(t, guest, feedsOf(t, stranger(client)).Events)
	if strings.Contains(rss, *inv.Number) || strings.Contains(rss, "Asseco") || strings.Contains(rss, "<item>") {
		t.Fatalf("another account's feed shows this one's events:\n%s", rss)
	}
	if mine := readFeed(t, guest, feedsOf(t, client).Events); !strings.Contains(mine, *inv.Number) {
		t.Fatalf("own feed lost its events:\n%s", mine)
	}
}

func TestTheEventsFeedPrintsAPaymentInItsInvoicesCurrency(t *testing.T) {
	client, guest, _ := ownerAndGuest(t)
	preferCzechNotices(t, client)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{"currency": "EUR", "exchange_rate": "25"}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100"})

	rss := strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(readFeed(t, guest, feedsOf(t, client).Events))
	if want := "<description>Přijata platba (100,00 €)"; !strings.Contains(rss, want) {
		t.Fatalf("missing %q in\n%s", want, rss)
	}
}
