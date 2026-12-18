package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/events"
	"app/models"
)

func TestCompletedTodoHistoryCanReopenItsOldestReminder(t *testing.T) {
	client, account := ownerClient(t)
	ids, err := db.Select[int64](client.Context(), `insert into todos (account_id, kind, category, key, created_at, updated_at, resolved_at)
		select ?, ?, ?, 'reminder:' || n, now(), now(), now() from generate_series(1, 301) n order by n returning id`, account.ID, models.TodoDealNextStep, models.TodosReminders)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
pages:
	for page := 1; len(seen) < len(ids); page++ {
		items := todosOf(client, "?completion=completed&category=reminders&page="+itoa(int64(page)))
		if len(items) == 0 {
			t.Fatalf("history ended after %d of %d completed reminders", len(seen), len(ids))
		}
		for _, item := range items {
			if seen[item.ID] {
				t.Errorf("page %d repeated reminder %d after %d of %d unique reminders", page, item.ID, len(seen), len(ids))
				break pages
			}
			seen[item.ID] = true
		}
	}
	if !seen[ids[0]] {
		t.Error("oldest reminder is missing")
	}
	resolveTodo(t, client, ids[0], http.MethodDelete, "TODO_REOPENED")
	todosPage(client, "?category=reminders").AssertProp("items.data.0.id", ids[0]).AssertProp("summary.reminders", 1)
}

func TestMovingAnOverdueStepRetiresItsOldReminder(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, "Asseco").ID, "name": "Website", "deal_flow_id": newDealFlow(t, client, "Sales")})
	path := "/deals/" + itoa(deal.ID) + "/next-steps"
	step := submit(t, client, http.MethodPost, path, map[string]any{"name": "Call", "due_on": "2026-11-04"}).Prop[dealView]("deal").NextStep
	client.Command("todos:scan").AssertSuccessful()
	todosPage(client, "?category=reminders").AssertProp("items.data.0.due_on", "2026-11-04")
	submit(t, client, http.MethodPut, path+"/"+itoa(step.ID), map[string]any{"name": "Call", "due_on": "2026-11-06"}).AssertProp("deal.next_step.due_on", "2026-11-06")
	todosPage(client, "?category=reminders&completion=completed").AssertProp("items.data.0.due_on", "2026-11-04")
	if got := todosOf(client, "?category=reminders"); len(got) != 0 {
		t.Errorf("%d open reminders immediately after moving the step into the future", len(got))
	}
	client.Command("todos:scan").AssertSuccessful()
	if got := todosOf(client, "?category=reminders"); len(got) != 0 {
		t.Errorf("%d open reminders after scanning before the new deadline", len(got))
	}
	client.TravelTo(day(t, "2026-11-07"))
	client.Command("todos:scan").AssertSuccessful()
	client.Command("todos:scan").AssertSuccessful()
	reminders := todosOf(client, "?category=reminders")
	if len(reminders) != 1 || reminders[0].DueOn == nil || *reminders[0].DueOn != "2026-11-06" {
		t.Errorf("want one reminder for November 6, got %d reminders", len(reminders))
	}
}

func TestDigestRecipientsShareOneAccountScan(t *testing.T) {
	client, account := ownerClient(t)
	emails := mailtest.New(client)
	client.TravelTo(moment(t, "2026-11-05T10:00:00Z"))
	for _, member := range []models.Role{models.RoleRead, models.RoleWrite} {
		notify(t, joined(client, account, member), "deal_next_steps_due_today", true)
	}
	notify(t, client, "deal_next_steps_due_today", true)
	deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, "Asseco").ID, "name": "Website", "deal_flow_id": newDealFlow(t, client, "Sales")})
	submit(t, client, http.MethodPost, "/deals/"+itoa(deal.ID)+"/next-steps", map[string]any{"name": "Call", "due_on": "2026-11-04"}).AssertOK()
	broadcasts := broadcasttest.New(client)
	client.Command("todos:scan").AssertSuccessful()
	if got := len(broadcasts.Broadcasted[events.AccountChanged]()); got != 1 {
		t.Fatalf("first scan triggered %d broadcasts, want 1", got)
	}
	ctx := client.Context()
	for _, stmt := range []string{
		`create temporary table reminder_writes (operation text) on commit drop`,
		`create function pg_temp.record_reminder_write() returns trigger language plpgsql as $$ begin insert into reminder_writes values (TG_OP); return null; end $$`,
		`create trigger count_reminder_writes after insert or update on todos for each statement execute function pg_temp.record_reminder_write()`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	client.Command("todos:scan").AssertSuccessful()
	writes := func() int {
		n, err := db.SelectOne[int](ctx, "select count(*) from reminder_writes")
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	perScan := writes()
	digest(client, moment(t, "2026-11-06T08:00:00Z"))
	if got := len(digests(emails)); got != 3 {
		t.Errorf("sent %d digests for three subscribers", got)
	}
	if got := writes() - perScan; got != perScan {
		t.Errorf("three subscribers triggered %d todo write statements, one scan uses %d", got, perScan)
	}
	if got := len(broadcasts.Broadcasted[events.AccountChanged]()); got != 1 {
		t.Errorf("unchanged scans triggered %d extra broadcasts, want none", got-1)
	}
	t.Logf("one scan uses %d write statements, digest batch uses %d", perScan, writes()-perScan)
}
