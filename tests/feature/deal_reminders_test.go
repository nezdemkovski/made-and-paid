package feature_test

import (
	"net/http"
	"testing"
)

func TestRelationshipOverdueStepReturnsToReminders(t *testing.T) {
	for _, target := range []string{"deal", "step"} {
		t.Run(target, func(t *testing.T) {
			client, account := ownerClient(t)
			client.TravelTo(day(t, "2026-11-05"))
			deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, "Asseco").ID, "name": "Website", "deal_flow_id": newDealFlow(t, client, "Sales")})
			path := "/deals/" + itoa(deal.ID)
			step := submit(t, client, http.MethodPost, path+"/next-steps", map[string]any{"name": "Call", "due_on": "2026-11-04"}).Prop[dealView]("deal").NextStep
			scan := func(want int) {
				t.Helper()
				client.Command("todos:scan").AssertSuccessful()
				if got := len(todosOf(client, "?category=reminders")); got != want {
					t.Fatalf("expected %d active reminders, got %d", want, got)
				}
			}
			scan(1)
			endpoint := path + "/closure"
			body := map[string]any{"status": "won"}
			if target == "step" {
				endpoint = path + "/next-steps/" + itoa(step.ID) + "/completion"
				body = nil
			}
			submit(t, client, http.MethodPost, endpoint, body).AssertOK()
			scan(0)
			submit(t, client, http.MethodDelete, endpoint, nil).AssertOK()
			scan(1)
			scan(1)
			resolveTodo(t, client, todosOf(client, "?category=reminders")[0].ID, http.MethodPost, "TODO_RESOLVED")
			submit(t, client, http.MethodPost, endpoint, body).AssertOK()
			submit(t, client, http.MethodDelete, endpoint, nil).AssertOK()
			scan(0)
		})
	}
}
