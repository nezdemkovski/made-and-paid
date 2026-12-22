package feature_test

import (
	"maps"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/tests"
)

func TestCompanyCreationConfirmsTheCurrencyAndAcceptsAnIANATimeZone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))
	client.Get("/register").AssertOK().AssertProp("countryDefaults.US.time_zone", "America/Chicago").AssertProp("countryDefaults.US.local_currency", "USD").AssertProp("countryDefaults.AQ.confirm_currency", true)
	form := signUpForm("clock@example.com")
	maps.Copy(form, map[string]any{"country": "US", "time_zone": "America/Los_Angeles", "local_currency": "USD"})
	for _, tc := range []struct {
		change, errors map[string]any
	}{
		{map[string]any{"time_zone": "Local"}, map[string]any{"time_zone": "The time zone field must be a valid timezone."}},
		{map[string]any{"local_currency": "EUR"}, map[string]any{"local_currency": "The selected local currency is invalid."}},
	} {
		invalid := maps.Clone(form)
		maps.Copy(invalid, tc.change)
		submit(t, client.From("/register"), http.MethodPost, "/register", invalid).AssertRedirectBack().AssertProp("errors", tc.errors)
		client.AssertDatabaseMissing("users", db.Values{"email": "clock@example.com"})
	}
	submit(t, client, http.MethodPost, "/register", form).AssertRedirect("/dashboard").AssertProp("account.time_zone", "America/Los_Angeles").AssertProp("account.local_currency", "USD")
	client.AssertDatabaseHas("companies", db.Values{"country": "US", "time_zone": "America/Los_Angeles"})
	extra := map[string]any{"name": "Polar", "country": "AQ"}
	submit(t, client, http.MethodPost, "/settings/accounts", extra).AssertInvalid("local_currency")
	extra["local_currency"] = "EUR"
	extra["time_zone"] = "Pacific/Auckland"
	submit(t, client, http.MethodPost, "/settings/accounts", extra).AssertRedirect("/dashboard").AssertProp("account.time_zone", "Pacific/Auckland").AssertProp("account.local_currency", "EUR")
}

func TestCompanyTimeZoneSetsTheWebAndAPIBusinessDayWithoutRewritingHistory(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(moment(t, "2026-04-01T06:59:59Z"))
	buyer := asseco(t, o.web)
	i := issue(t, o.web, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-04-01"}))
	o.web.Get("/reports/period").AssertOK().AssertProp("period.key", "2026-04")
	saveCompany(t, o.web, map[string]any{"time_zone": "America/Los_Angeles"})
	saveCompany(t, o.web, map[string]any{"city": "Praha"})
	for _, tc := range []struct {
		change, errors map[string]any
	}{
		{map[string]any{"time_zone": "Invalid/Zone"}, map[string]any{"time_zone": "The time zone field must be a valid timezone."}},
		{map[string]any{"local_currency": "USD"}, map[string]any{"local_currency": "The selected local currency is invalid."}},
	} {
		form := companyForm(map[string]any{"time_zone": "America/Los_Angeles"})
		maps.Copy(form, tc.change)
		submit(t, o.web.From("/settings/company"), http.MethodPut, "/settings/company", form).AssertRedirectBack().AssertProp("errors", tc.errors)
		o.web.Get("/settings/company").AssertOK().AssertProp("company.time_zone", "America/Los_Angeles").AssertProp("company.local_currency", "CZK")
	}
	api := o.guest.WithToken(accessToken(t, o.guest, issueCredential(t, o.web, "Clock")))
	api.Get(accountPath(o.account, "")).AssertOK().AssertJSONPath("time_zone", "America/Los_Angeles")
	for _, tc := range []struct{ at, day, period string }{
		{"2026-04-01T06:59:59Z", "2026-03-31", "2026-03"},
		{"2026-04-01T07:00:00Z", "2026-04-01", "2026-04"},
	} {
		o.guest.TravelTo(moment(t, tc.at))
		o.web.Get("/invoices/create").AssertOK().AssertProp("today", tc.day).AssertProp("values.issued_on", tc.day)
		api.Get(accountPath(o.account, "/invoices/create")).AssertOK().AssertJSONPath("issued_on", tc.day)
		o.web.Get("/reports/period").AssertOK().AssertProp("period.key", tc.period)
	}
	invoicePage(o.web, i.ID).AssertProp("invoice.issued_on", "2026-04-01").
		AssertProp("invoice.total", "308.64").AssertProp("invoice.total_local", "308.64")
}

func TestRecurringInvoicesAndRemindersWaitForMidnightAfterTheDSTChange(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(moment(t, "2026-03-08T17:00:00Z"))
	saveCompany(t, client, map[string]any{"time_zone": "America/Los_Angeles"})
	emails := mailtest.New(client)
	saveEmailSettings(t, client, map[string]any{"due_date_reminders": "send", "due_date_reminder_days": 3})
	buyer := emailedCustomer(t, client)
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-03-08", "due": 4}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/sent", nil)
	g := saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-03-09"}))
	sweep := func(at string) {
		client.TravelTo(moment(t, at))
		client.Command("invoices:issue-recurring").AssertSuccessful()
		client.Command("emails:send-reminders").AssertSuccessful()
	}
	sweep("2026-03-09T06:59:59Z")
	client.AssertDatabaseCount("invoices", 1)
	assertSubjects(t, emails)
	sweep("2026-03-09T07:00:00Z")
	sweep("2026-03-09T08:00:00Z")
	if issued := issuedFrom(t, client, g.ID); len(issued) != 1 || issued[0].IssuedOn.String() != "2026-03-09" {
		t.Fatalf("issued %v", issuedDays(issued))
	}
	assertSubjects(t, emails, "Blíží se splatnost faktury č. "+*inv.Number)
}
