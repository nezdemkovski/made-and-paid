package feature_test

import (
	"net/http"
	"testing"
)

func TestRecurringInvoiceResumedDayAfterFebruary(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	g := saveGenerator(t, client, recurringForm(asseco(t, client).ID, map[string]any{"start_on": "2026-12-04"}))
	path := "/generators/" + itoa(g.ID)
	onGenerator(t, client, http.MethodPost, g.ID, "/pause", "GENERATOR_PAUSED")
	submit(t, client, http.MethodDelete, path+"/pause", map[string]any{"next_occurrence_on": "2027-01-31"}).AssertRedirect(path).AssertProp("generator.next_occurrence_on", "2027-01-31")
	client.TravelTo(day(t, "2027-01-31"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", "2027-02-28")
	client.TravelTo(day(t, "2027-02-28"))
	client.Command("invoices:issue-recurring").AssertSuccessful()
	client.AssertDatabaseCount("invoices", 2)
	client.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", "2027-03-31")
}

func TestResumedMonthlyInvoiceKeepsTheDayAfterLeapFebruary(t *testing.T) {
	for _, tc := range []struct {
		day, march string
		end        bool
	}{{"2028-01-30", "2028-03-30", false}, {"2028-01-31", "2028-03-31", true}} {
		t.Run(tc.day, func(t *testing.T) {
			c, _ := ownerClient(t)
			c.TravelTo(day(t, "2027-12-03"))
			g := saveGenerator(t, c, recurringForm(asseco(t, c).ID, map[string]any{"start_on": "2027-12-04", "last_day_in_month": tc.end}))
			path := "/generators/" + itoa(g.ID)
			onGenerator(t, c, http.MethodPost, g.ID, "/pause", "GENERATOR_PAUSED")
			submit(t, c, http.MethodDelete, path+"/pause", map[string]any{"next_occurrence_on": tc.day}).AssertRedirect(path)
			c.TravelTo(day(t, "2028-02-29"))
			c.Command("invoices:issue-recurring").AssertSuccessful()
			c.AssertDatabaseCount("invoices", 2)
			c.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", tc.march)
		})
	}
}
