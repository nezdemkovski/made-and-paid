package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type uninvoicedView struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	LastIssuedOn    string `json:"last_issued_on"`
	DaysSince       int    `json:"days_since"`
	AverageInterval int    `json:"average_interval"`
	AverageAmount   string `json:"average_amount"`
}

func latelyUninvoiced(client *laraveltest.Client) []uninvoicedView {
	return client.Get("/contacts/lately-uninvoiced").AssertOK().AssertInertia("UninvoicedContacts/Index").Prop[[]uninvoicedView]("contacts")
}

func contactOverview(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/contacts/overview" + query).AssertOK().AssertInertia("ContactOverview/Index")
}

func uninvoicedIDs(rows []uninvoicedView) []int64 {
	ids := []int64{}
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	return ids
}

func TestLatelyUninvoicedContactsWereInvoicedRegularlyButNotLately(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	sleeping := addContact(t, client, map[string]any{"name": "Spící"})
	sell(t, client, sleeping.ID, "2026-05-17", "1000", nil)
	sell(t, client, sleeping.ID, "2026-06-16", "1500", nil)
	active := addContact(t, client, map[string]any{"name": "Aktivní"})
	sell(t, client, active.ID, "2026-10-24", "100", nil)
	sell(t, client, active.ID, "2026-11-28", "100", nil)
	justOver := addContact(t, client, map[string]any{"name": "Těsně přes"})
	sell(t, client, justOver.ID, "2026-10-13", "100", nil)
	sell(t, client, justOver.ID, "2026-11-02", "100", nil)
	atLimit := addContact(t, client, map[string]any{"name": "Na hraně"})
	sell(t, client, atLimit.ID, "2026-10-14", "100", nil)
	sell(t, client, atLimit.ID, "2026-11-03", "100", nil)
	once := addContact(t, client, map[string]any{"name": "Jednou"})
	sell(t, client, once.ID, "2026-01-05", "100", nil)
	old := addContact(t, client, map[string]any{"name": "Dávno"})
	sell(t, client, old.ID, "2024-10-01", "100", nil)
	sell(t, client, old.ID, "2024-11-01", "100", nil)
	cancelled := addContact(t, client, map[string]any{"name": "Stornovaný"})
	sell(t, client, cancelled.ID, "2026-03-01", "100", nil)
	second := sell(t, client, cancelled.ID, "2026-04-01", "100", nil)
	onInvoice(t, client, http.MethodPost, second.ID, "/cancellation", nil)

	rows := latelyUninvoiced(client)

	if len(rows) != 2 || rows[0].ID != sleeping.ID || rows[1].ID != justOver.ID {
		t.Fatalf("listed %+v", rows)
	}
	want := uninvoicedView{ID: sleeping.ID, Name: "Spící", LastIssuedOn: "2026-06-16", DaysSince: 170, AverageInterval: 30, AverageAmount: "1250.00"}
	if rows[0] != want {
		t.Fatalf("row %+v, want %+v", rows[0], want)
	}
	if rows[1].DaysSince != 31 || rows[1].AverageInterval != 20 {
		t.Fatalf("just over %+v", rows[1])
	}
}

func TestContactInvoiceSummariesExcludeVat(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := addContact(t, client, map[string]any{"name": "Spící"})
	for _, entry := range []struct{ on, price string }{{"2025-09-04", "100"}, {"2025-10-04", "200"}} {
		sell(t, client, buyer.ID, entry.on, entry.price, map[string]any{"lines": []any{line("Práce", "1", entry.price, "21")}})
	}
	rows := latelyUninvoiced(client)
	if len(rows) != 1 || rows[0].AverageAmount != "150.00" {
		t.Fatalf("listed %+v", rows)
	}
	contactDetail(client, buyer.ID, "").LoadDeferredProps().
		AssertProp("invoiceSections.0.scope", "unpaid").AssertProp("invoiceSections.0.total", "300.00")
}

func TestLatelyUninvoicedContactsStayInTheirAccount(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	other := stranger(client)
	foreign := addContact(t, other, map[string]any{"name": "Cizí spící"})
	sell(t, other, foreign.ID, "2026-05-17", "1000", nil)
	sell(t, other, foreign.ID, "2026-06-16", "1000", nil)

	if rows := latelyUninvoiced(client); len(rows) != 0 {
		t.Fatalf("sees foreign %+v", rows)
	}
	contactOverview(client, "").AssertProp("uninvoiced", []any{}).AssertProp("total", 0).AssertProp("recent", []any{})
	if ids := uninvoicedIDs(latelyUninvoiced(other)); len(ids) != 1 || ids[0] != foreign.ID {
		t.Fatalf("other account lists %v", ids)
	}
	if found := contactOverview(client, "?q=Ciz").ReloadOnly("found").Prop[[]contact]("found"); len(found) != 0 {
		t.Fatalf("finds foreign %+v", found)
	}
}

func TestTheContactOverviewShowsTheNewestContactsAndTheLatelyUninvoiced(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	sleeping := addContact(t, client, map[string]any{"name": "Spící"})
	sell(t, client, sleeping.ID, "2026-05-17", "1000", nil)
	sell(t, client, sleeping.ID, "2026-06-16", "1000", nil)
	newest := sleeping
	for _, name := range []string{"Alfa", "Beta", "Gama", "Delta", "Epsilon"} {
		newest = addContact(t, client, map[string]any{"name": name, "email": name + "@firma.cz"})
	}
	client.Create(factories.Contact.For(account), func(c *models.Contact) { c.Name = "Archiv"; c.Archived = true })

	page := contactOverview(client, "").AssertProp("total", 7).
		AssertProp("uninvoiced.0.name", "Spící").AssertPropMissing("found").AssertDeferred("rankings")
	recent := page.Prop[[]contact]("recent")
	if len(recent) != 5 || recent[0].ID != newest.ID || recent[4].Name != "Alfa" {
		t.Fatalf("recent %+v", recent)
	}
	page.LoadDeferredProps().AssertProp("rankings.year", 2026).AssertProp("rankings.customers.0.name", "Spící").
		AssertProp("rankings.customers.0.amount", "2000.00").AssertProp("rankings.suppliers", []any{})

	if found := contactOverview(client, "?q=archiv").ReloadOnly("found").Prop[[]contact]("found"); len(found) != 0 {
		t.Fatalf("finds archived %+v", found)
	}
	found := contactOverview(client, "?q=FIRMA.cz").ReloadOnly("found").Prop[[]contact]("found")
	if names := names(contactPage{Data: found}); len(names) != 5 || names[0] != "Alfa" {
		t.Fatalf("found %v", names)
	}
}

func TestSearchingTheContactOverviewSkipsTheInvoiceHistoryAndOtherContactLists(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	contact := asseco(t, client)
	page := contactOverview(client, "?q=Asseco")
	contacts, invoices := queries.CountFrom("contacts"), queries.CountFrom("invoices")
	page.ReloadOnly("found").AssertProp("found.0.id", contact.ID)
	if got := queries.CountFrom("contacts") - contacts; got != 1 {
		t.Errorf("search read contacts %d times, want one", got)
	}
	if queries.CountFrom("invoices") != invoices {
		t.Error("search loaded the invoice history")
	}
}

func TestMembersWithoutInvoicesSeeTheOverviewWithoutInvoiceFigures(t *testing.T) {
	client, account := ownerClient(t)
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionExpenses)))
	reader := client.ActingAs(&user)

	contactOverview(reader, "").AssertPropMissing("uninvoiced").AssertPropMissing("rankings")
	assertErrorPage(reader.Get("/contacts/lately-uninvoiced"), http.StatusForbidden)
	contactOverview(joined(client, account, models.RoleAccountant), "").AssertProp("uninvoiced", []any{})
}

func TestTheContactExportPageOffersThreeFormats(t *testing.T) {
	client, _ := ownerClient(t)

	client.Get("/contacts/export").AssertOK().AssertInertia("ContactExports/Index").AssertProp("formats", []string{"csv", "xml", "vcf"})
}
