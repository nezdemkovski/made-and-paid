package feature_test

import (
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/support/eet"
	"app/tests"
)

var reverbEnv = laraveltest.Env(map[string]string{
	"BROADCAST_CONNECTION": "reverb", "REVERB_APP_ID": "app", "REVERB_APP_KEY": "key", "REVERB_APP_SECRET": "secret",
})

func accountChannel(accountID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("accounts.%d", accountID))
}

func subscribeTo(client *laraveltest.Client, accountID int64) *webtest.Response {
	return client.PostJSON("/broadcasting/auth", map[string]string{
		"socket_id": "123.456", "channel_name": fmt.Sprintf("private-accounts.%d", accountID),
	})
}

func TestRevisionTracksOnlyChangesInTheCurrentCompany(t *testing.T) {
	client, account := ownerClient(t)
	client.NewBrowser().GetJSON("/account-revision").AssertUnauthorized()
	client.GetJSON("/account-revision").AssertOK().AssertJSONPath("accountId", account.ID).AssertJSONPath("revision", 0)
	addContact(t, client, map[string]any{"name": "Studio"})
	client.GetJSON("/account-revision").AssertOK().AssertJSONPath("revision", 1)
	other, company := strangerWithAccount(client.NewBrowser())
	other.GetJSON("/account-revision").AssertOK().AssertJSONPath("accountId", company.ID).AssertJSONPath("revision", 0)
}

func TestAChangeInTheAccountIsAnnouncedOnItsChannel(t *testing.T) {
	client, account := ownerClient(t)
	broadcasts := broadcasttest.New(client)

	issue(t, client, invoiceForm(asseco(t, client).ID, nil))

	broadcasts.AssertBroadcasted(func(e events.AccountChanged, b broadcasttest.Broadcast) bool {
		return e.AccountID == account.ID && len(b.Channels) == 1 && b.Channels[0] == accountChannel(account.ID)
	})
}

func TestTheInventoryListAndCountsRefreshOnlyAfterSuccessfulChanges(t *testing.T) {
	client, account := ownerClient(t)
	broadcasts := broadcasttest.New(client)
	item := addStock(t, client, "HOST", nil)
	movedStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-12-01", "quantity": "1"})
	assertFlashedError(moveStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-12-02", "quantity": "20"}), "INVENTORY_BELOW_ZERO")
	submit(t, client.From("/inventory-items"), http.MethodPost, "/inventory-items/"+itoa(item.ID)+"/archive", nil).AssertProp("counts.archived", 1)

	if changes := broadcasts.Broadcasted[events.AccountChanged](); len(changes) != 3 {
		t.Errorf("inventory changes sent %d broadcasts, want 3", len(changes))
	}
	page := asInertia(client).Get("/inventory-items").AssertOK()
	for _, prop := range []string{"items", "counts"} {
		page.AssertSee(fmt.Sprintf(`"%s":{"listeners":[{"channel":{"name":"accounts.%d","type":"private"},"events":["AccountChanged"]}]}`, prop, account.ID))
	}
}

func TestOnlyAFullInertiaSaveSkipsRefreshingTheTabThatMadeIt(t *testing.T) {
	client, _ := ownerClient(t)
	broadcasts := broadcasttest.New(client)
	tab := asInertia(client).WithHeader(broadcast.SocketHeader, "123.456")
	addContact(t, tab, map[string]any{"name": "Full save"})
	addContact(t, tab.WithHeader("X-Inertia-Partial-Component", "Contacts/Show").WithHeader("X-Inertia-Partial-Data", "contact"), map[string]any{"name": "Partial save"})
	changes := broadcasts.Broadcasted[events.AccountChanged]()
	if len(changes) != 2 || changes[0].Socket != "123.456" || changes[1].Socket != "" {
		t.Errorf("unexpected broadcast recipients: %+v", changes)
	}
}

func TestAnEetAttemptInTheBackgroundIsAnnouncedEvenWhenItIsRetried(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.eet.Errors = []error{eet.ErrUnavailable}
	inv := eetInvoice(t, s, nil)
	broadcasts := broadcasttest.New(s.client)

	sendQueued(t, s)

	if sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale); sale.Status != models.EetPending || sale.Attempts != 1 {
		t.Fatalf("the sale is %s after %d attempts, want pending after 1", sale.Status, sale.Attempts)
	}
	broadcasts.AssertBroadcasted(func(e events.AccountChanged, _ broadcasttest.Broadcast) bool { return e.AccountID == s.account.ID })
}

func TestOnlyTheAccountsMembersListenToItsChannel(t *testing.T) {
	client := tests.New(t, reverbEnv)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	owner := client.ActingAs(&user)
	other := client.NewBrowser()
	strangerUser := other.Create(factories.User)
	memberOf(other, strangerUser, models.RoleOwner, "Cizí firma")

	subscribeTo(owner, account.ID).AssertOK()
	subscribeTo(other.ActingAs(&strangerUser), account.ID).AssertForbidden()
	subscribeTo(client.NewBrowser(), account.ID).AssertForbidden()
}

func TestTheInvoicePageReloadsWhenTheAccountChanges(t *testing.T) {
	client, account := ownerClient(t)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))

	asInertia(client).Get(fmt.Sprintf("/invoices/%d", inv.ID)).AssertOK().
		AssertSee(fmt.Sprintf(`"liveProps":{"events":{"listeners":[{"channel":{"name":"accounts.%d","type":"private"},"events":["AccountChanged"]}]}`, account.ID)).
		AssertSee(fmt.Sprintf(`"invoice":{"listeners":[{"channel":{"name":"accounts.%d","type":"private"},"events":["AccountChanged"]}]}`, account.ID))
}

func TestVatStatementsRefreshAfterSavingTheFilingProfile(t *testing.T) {
	client, account := ownerClient(t)
	broadcasts := broadcasttest.New(client)
	submit(t, client.From("/settings/vat-filing-profile"), http.MethodPut, "/settings/vat-filing-profile", map[string]any{"tax_office": "1"}).AssertRedirect("/settings/vat-filing-profile")
	broadcasts.AssertBroadcasted(func(e events.AccountChanged, _ broadcasttest.Broadcast) bool { return e.AccountID == account.ID })
	page := asInertia(client).Get("/vat-statements").AssertOK()
	for _, prop := range []string{"vatYear", "profile"} {
		page.AssertSee(fmt.Sprintf(`"%s":{"listeners":[{"channel":{"name":"accounts.%d","type":"private"},"events":["AccountChanged"]}]}`, prop, account.ID))
	}
}

func TestDocumentSummariesFollowFiltersAndLiveChanges(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-10"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Other"})
	for _, id := range []int64{buyer.ID, other.ID} {
		offer(t, client, estimateForm(id, nil))
		record(t, client, expenseForm(id, nil))
	}
	query := "?contact_id=" + itoa(buyer.ID)
	estimateList(client, query).AssertProp("estimates.total", 1).AssertProp("summary.all.count", 1).AssertProp("summary.active.amount", "8000.00")
	expenseList(client, query).AssertProp("expenses.total", 1).AssertProp("summary.this_month.count", 1).AssertProp("summary.unpaid.amount", "1000.00")
	expenseList(client, "?q=no-such-match").AssertProp("summary.all.count", 0)
	for _, path := range []string{"/estimates", "/expenses", "/invoices"} {
		page := asInertia(client).Get(path + query).AssertOK()
		total := "summary"
		if path == "/invoices" {
			total = "tabs"
		}
		for _, prop := range []string{total, "facets"} {
			page.AssertSee(fmt.Sprintf(`"%s":{"listeners":[{"channel":{"name":"accounts.%d","type":"private"},"events":["AccountChanged"]}]}`, prop, account.ID))
		}
	}
	client.TravelTo(day(t, "2028-01-01"))
	expenseList(client, query).AssertProp("summary.all.count", 0)
	history := query + "&date_from=2026-11-02&date_to=2026-11-02"
	expenseList(client, history).AssertProp("expenses.total", 1).AssertProp("summary.all.amount", "1000.00")
	estimateList(client, history).AssertProp("estimates.total", 1).AssertProp("summary.all.amount", "8000.00")
}

func TestAccountViewsSubscribeToTheirOwnChannel(t *testing.T) {
	client, account := ownerClient(t)
	contact := asseco(t, client)
	stock := addStock(t, client, "Monitor", nil)
	for _, tc := range []struct {
		path  string
		props []string
	}{
		{"/contacts", []string{"contacts"}},
		{"/contacts/" + itoa(contact.ID), []string{"contact", "events", "deals", "invoiceSections", "expenseSections", "overview"}},
		{"/contacts/" + itoa(contact.ID) + "?invoice_scope=paid&expense_scope=all&events_page=2&estimates=1", []string{"invoices", "expenses", "eventPage", "estimates"}},
		{"/inventory-items/" + itoa(stock.ID), []string{"item"}},
		{"/deals", []string{"deals"}},
		{"/deal-board", []string{"board"}},
		{"/reports/vat-threshold?year=2026", []string{"threshold"}},
		{"/generators", []string{"generators", "stats"}},
		{"/expense-generators", []string{"generators", "stats"}},
		{"/reports", []string{"report"}},
		{"/reports/period?year=2026&period=years", []string{"period"}},
		{"/reports/rankings", []string{"rankings"}},
		{"/reports/tags", []string{"report", "tags"}},
		{"/settings/taxes?year=2026", []string{"estimate", "taxYear"}},
		{"/settings/documents", []string{"settings", "vatRates", "vatPayer"}},
		{"/settings/taxes/profile", []string{"settings"}},
		{"/deal-next-steps", []string{"steps"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			page := asInertia(client).Get(tc.path).AssertOK()
			for _, prop := range tc.props {
				page.AssertJSONPath("liveProps."+prop+".listeners.0.channel.name", "accounts."+itoa(account.ID))
			}
		})
	}
}

func TestAccountEditorsAnnounceEachSave(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-01"))
	contact := asseco(t, client)
	flow := newDealFlow(t, client, "Sales", "New", "Offer")
	broadcasts := broadcasttest.New(client)
	check := func(want int) {
		t.Helper()
		if got := len(broadcasts.Broadcasted[events.AccountChanged]()); got != want {
			t.Errorf("got %d broadcasts, want %d", got, want)
		}
	}
	saveGenerator(t, client, generatorForm(contact.ID, nil))
	check(1)
	saveExpenseGenerator(t, client, expenseGeneratorForm(contact.ID, map[string]any{"start_on": "2026-12-10"}))
	check(2)
	openDeal(t, client, map[string]any{"contact_id": contact.ID, "name": "Design", "deal_flow_id": flow})
	check(3)
	submit(t, client, http.MethodPut, "/settings/documents", documentsForm(nil)).AssertRedirect("/settings/documents")
	check(4)
}
