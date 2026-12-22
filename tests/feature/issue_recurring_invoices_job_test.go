package feature_test

import (
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

func issuedFrom(t *testing.T, client *laraveltest.Client, generatorID int64) []models.Invoice {
	t.Helper()
	list, err := model.Query[models.Invoice]().WhereEq("generator_id", generatorID).OrderBy("issued_on").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func issuedDays(list []models.Invoice) []string {
	out := []string{}
	for _, i := range list {
		out = append(out, i.IssuedOn.String())
	}
	return out
}

func TestADueRecurringInvoiceIsIssuedOnItsDayAndOnlyOnce(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-04", "tax_date_at_end_of_last_month": true, "due": 10}))

	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.AssertDatabaseCount("invoices", 0)

	client.TravelTo(day(t, "2026-12-04"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.Command("invoices:issue-recurring").AssertSuccessful()

	issued := issuedFrom(t, client, g.ID)
	if len(issued) != 1 {
		t.Fatalf("issued %d invoices, want 1", len(issued))
	}
	i := issued[0]
	invoicePage(client, i.ID).AssertProp("events.0.actor.kind", "system").AssertPropMissing("events.0.actor.name")
	if i.AccountID != account.ID || i.Draft || i.Number == nil || *i.Number != "2026-0001" || i.Lines.V[0].Name != "Hosting 12/2026" ||
		i.TaxableFulfillmentDue.String() != "2026-11-30" || i.DueOn.String() != "2026-12-14" || i.Client.V.Name != "Asseco Central Europe, a.s." {
		t.Errorf("issued %+v", i)
	}
	generatorPage(client, g.ID).AssertProp("generator.next_occurrence_on", "2027-01-04").AssertProp("generator.state", "active")
}

func TestMissedOccurrencesAreCaughtUpUntilTheEndDate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2027-01-31"))
	buyer := asseco(t, client)
	monthly := saveGenerator(t, client, recurringForm(buyer.ID, nil))
	ending := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"end_on": "2027-03-15", "last_day_in_month": true}))

	client.TravelTo(day(t, "2027-04-10"))
	client.Command("invoices:issue-recurring").AssertSuccessful()

	if got := issuedDays(issuedFrom(t, client, monthly.ID)); !slices.Equal(got, []string{"2027-01-31", "2027-02-28", "2027-03-31"}) {
		t.Errorf("monthly issued on %v", got)
	}
	if got := issuedDays(issuedFrom(t, client, ending.ID)); len(got) != 2 || got[0] != "2027-01-31" || got[1] != "2027-02-28" {
		t.Errorf("ending issued on %v", got)
	}
	generatorPage(client, monthly.ID).AssertProp("generator.next_occurrence_on", "2027-04-30")
	generatorPage(client, ending.ID).AssertProp("generator.state", "finished").AssertProp("generator.active", false).AssertProp("generator.next_occurrence_on", "2027-03-31")
	client.AssertDatabaseCount("invoices", 5)
}

func TestPausedTemplatesAndOtherAccountsRecurringInvoicesKeepTheirOwn(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	paused := saveGenerator(t, client, recurringForm(buyer.ID, nil))
	onGenerator(t, client, http.MethodPost, paused.ID, "/pause", "GENERATOR_PAUSED")
	template := saveGenerator(t, client, generatorForm(buyer.ID, map[string]any{"start_on": "2026-12-03"}))
	foreign := stranger(client)
	alienBuyer := addContact(t, foreign, map[string]any{"name": "Cizí odběratel"})
	alien := saveGenerator(t, foreign, recurringForm(alienBuyer.ID, nil))

	client.Command("invoices:issue-recurring").AssertSuccessful()

	if n := len(issuedFrom(t, client, paused.ID)) + len(issuedFrom(t, client, template.ID)); n != 0 {
		t.Errorf("issued %d invoices from a paused recurring invoice or a template", n)
	}
	alienInvoices := issuedFrom(t, client, alien.ID)
	if len(alienInvoices) != 1 || alienInvoices[0].AccountID == account.ID || alienInvoices[0].Client.V.Name != "Cizí odběratel" {
		t.Errorf("the other account's invoices %+v", alienInvoices)
	}
	invoiceList(client, "").AssertProp("invoices.total", 0)
	invoiceList(foreign, "").AssertProp("invoices.total", 1)
}

func TestARecurringInvoiceThatCannotBeIssuedDoesNotStopTheOthers(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	broken := saveGenerator(t, client, recurringForm(buyer.ID, nil))
	client.Delete("/contacts/" + itoa(buyer.ID)).AssertRedirect("/contacts")
	other := addContact(t, client, map[string]any{"name": "Spolehlivý odběratel"})
	working := saveGenerator(t, client, recurringForm(other.ID, nil))

	client.Command("invoices:issue-recurring").AssertFailed()

	if n := len(issuedFrom(t, client, broken.ID)); n != 0 {
		t.Errorf("issued %d invoices without a client", n)
	}
	if n := len(issuedFrom(t, client, working.ID)); n != 1 {
		t.Errorf("issued %d invoices, want 1", n)
	}
	generatorPage(client, broken.ID).AssertProp("generator.next_occurrence_on", "2026-12-03")
}
