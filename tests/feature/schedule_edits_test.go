package feature_test

import (
	"slices"
	"testing"
)

func TestMonthEndDoesNotReplay(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2027-01-20"))
	b := asseco(t, c)
	f := recurringForm(b.ID, map[string]any{"start_on": "2027-01-31"})
	g := saveGenerator(t, c, f)
	c.TravelTo(day(t, "2027-04-01"))
	c.Command("invoices:issue-recurring").AssertSuccessful()
	before := issuedDays(issuedFrom(t, c, g.ID))
	if len(before) != 3 {
		t.Fatal(before)
	}
	f["last_day_in_month"] = true
	path := "/generators/" + itoa(g.ID)
	submit(t, c, "PUT", path, f).AssertRedirect(path).AssertFlash("toast.code", "GENERATOR_SAVED")
	c.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", "2027-04-30")
	c.Command("invoices:issue-recurring").AssertSuccessful()
	if after := issuedDays(issuedFrom(t, c, g.ID)); !slices.Equal(before, after) {
		t.Fatalf("before %v, after %v", before, after)
	}
}

func TestFrequencyChangeDoesNotReplay(t *testing.T) {
	s := newInvAPISession(t)
	b := s.contact("X")
	path := s.base + "/expense-generators"
	id := invCreatedID(s.api.PostJSON(path, expenseGeneratorForm(b.ID, nil)).AssertCreated())
	s.guest.AssertDatabaseCount("expenses", 1)
	path += "/" + itoa(id)
	s.api.PatchJSON(path, map[string]any{"period_count": 2}).AssertOK().AssertJSONPath("occurrences", float64(1)).AssertJSONPath("next_occurrence_on", "2027-02-03")
	s.guest.AssertDatabaseCount("expenses", 1)
}

func TestGeneratorResolvesNewCurrency(t *testing.T) {
	s := newInvoicesAPI(t)
	submit(t, s.web, "POST", "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).AssertRedirect("/settings/exchange-rates")
	for name, f := range map[string]map[string]any{"generators": generatorForm(s.buyer.ID, nil), "expense-generators": expenseGeneratorForm(s.buyer.ID, nil)} {
		path := s.path("/" + name)
		id := invCreatedID(s.api.PostJSON(path, f).AssertCreated())
		path += "/" + itoa(id)
		s.api.PatchJSON(path, map[string]any{"currency": "EUR"}).AssertOK().AssertJSONPath("exchange_rate", "25.000000")
		s.api.PatchJSON(path, map[string]any{"currency": "USD", "exchange_rate": "23.45"}).AssertOK().AssertJSONPath("exchange_rate", "23.450000")
		s.api.PatchJSON(path, map[string]any{"name": "Revised"}).AssertOK().AssertJSONPath("exchange_rate", "23.450000")
		s.api.PatchJSON(path, map[string]any{"currency": "EUR"}).AssertOK().AssertJSONPath("exchange_rate", "25.000000")
	}
}

func TestResumingAnActiveExpenseCannotRepeatToday(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-03"))
	g := saveExpenseGenerator(t, c, expenseGeneratorForm(asseco(t, c).ID, nil))
	path := "/expense-generators/" + itoa(g.ID)
	c.AssertDatabaseCount("expenses", 1)
	for attempt := range 3 {
		if attempt == 2 {
			submit(t, c, "POST", path+"/pause", nil).AssertRedirect(path)
		}
		submit(t, c.From(path), "DELETE", path+"/pause", map[string]any{"next_occurrence_on": "2026-12-03"}).AssertOK()
		c.Command("expenses:create-recurring").AssertSuccessful()
	}
	c.AssertDatabaseCount("expenses", 1)
	c.Get(path).AssertOK().AssertProp("generator.next_occurrence_on", "2027-01-03")
}

func TestInvoiceCannotResumePastEndDate(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-03"))
	g := saveGenerator(t, c, recurringForm(asseco(t, c).ID, map[string]any{"start_on": "2026-12-04", "end_on": "2027-01-04"}))
	onGenerator(t, c, "POST", g.ID, "/pause", "GENERATOR_PAUSED")
	path := "/generators/" + itoa(g.ID)
	submit(t, c.From(path), "DELETE", path+"/pause", map[string]any{"next_occurrence_on": "2027-01-05"}).AssertInvalid("next_occurrence_on")
	c.Get(path).AssertOK().AssertProp("generator.active", false)
	submit(t, c.From(path), "DELETE", path+"/pause", map[string]any{"next_occurrence_on": "2027-01-04"}).AssertRedirect(path)
	c.Get(path).AssertOK().AssertProp("generator.active", true).AssertProp("generator.next_occurrence_on", "2027-01-04")
}
