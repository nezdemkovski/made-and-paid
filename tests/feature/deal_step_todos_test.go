package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"
)

func TestAnOverdueDealStepRaisesATodoUntilItIsDone(t *testing.T) {
	client, account := ownerClient(t)
	preferCzechNotices(t, client)
	emails := mailtest.New(client)
	notify(t, client, "deal_next_steps_due_today", true)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := dealContact(client, account, "Asseco")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": newDealFlow(t, client, "Typ 1")})
	path := "/deals/" + itoa(deal.ID)
	step := submit(t, client, http.MethodPost, path+"/next-steps", map[string]any{"name": "Zavolat", "due_on": "2026-11-06"}).Prop[dealView]("deal").NextStep

	client.TravelTo(day(t, "2026-11-06"))
	client.Command("todos:scan").AssertSuccessful()
	client.AssertDatabaseCount("todos", 0)

	client.TravelTo(moment(t, "2026-11-07T08:00:00Z"))
	client.Command("todos:scan").AssertSuccessful()
	client.Command("todos:scan").AssertSuccessful()
	client.AssertDatabaseCount("todos", 1)
	todosPage(client, "?category=reminders").AssertProp("items.data.0.kind", "deal_next_step").AssertProp("items.data.0.deal_id", deal.ID).
		AssertProp("items.data.0.deal_name", "Nový web").AssertProp("items.data.0.step_name", "Zavolat").AssertProp("items.data.0.due_on", "2026-11-06").
		AssertProp("items.data.0.resolved_at", nil)

	digest(client, moment(t, "2026-11-08T07:00:00Z"))
	sent := digests(emails)
	if len(sent) != 1 || !strings.Contains(sent[0].Text, "Další krok obchodního případu") || !strings.Contains(sent[0].Text, "Nový web: Zavolat, termín 06. 11. 2026") {
		t.Fatalf("digests %+v", sent)
	}

	submit(t, client, http.MethodPost, path+"/next-steps/"+itoa(step.ID)+"/completion", nil).AssertOK()
	client.Command("todos:scan").AssertSuccessful()
	todosPage(client, "?category=reminders").AssertProp("items.data", []any{})
	client.AssertDatabaseMissing("todos", db.Values{"kind": "deal_next_step", "resolved_at": nil})
}

func TestAClosedDealsStepIsNoLongerATodo(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, "Asseco").ID, "name": "Nový web", "deal_flow_id": newDealFlow(t, client, "Typ 1")})
	path := "/deals/" + itoa(deal.ID)
	submit(t, client, http.MethodPost, path+"/next-steps", map[string]any{"name": "Zavolat", "due_on": "2026-11-04"}).AssertOK()
	client.Command("todos:scan").AssertSuccessful()
	client.AssertDatabaseHas("todos", db.Values{"kind": "deal_next_step", "resolved_at": nil})

	submit(t, client, http.MethodPost, path+"/closure", map[string]any{"status": "won"}).AssertOK()
	client.Command("todos:scan").AssertSuccessful()
	client.AssertDatabaseMissing("todos", db.Values{"kind": "deal_next_step", "resolved_at": nil})

	stranger(client).Get("/todos").AssertOK().AssertProp("items.data", []any{})
}
