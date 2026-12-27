package feature_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type dealStep struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	AssigneeID   *int64  `json:"assignee_id"`
	AssigneeName *string `json:"assignee_name"`
	CompletedOn  *string `json:"completed_on"`
	Overdue      bool    `json:"overdue"`
	DueToday     bool    `json:"due_today"`
}

type dealHistory struct {
	ID   int64   `json:"id"`
	Type string  `json:"type"`
	Kind *string `json:"kind"`
	Text *string `json:"text"`
}

type dealView struct {
	ID          int64         `json:"id"`
	Name        string        `json:"name"`
	DealFlowID  int64         `json:"deal_flow_id"`
	DealStageID int64         `json:"deal_stage_id"`
	StageName   string        `json:"stage_name"`
	Status      string        `json:"status"`
	ClosedOn    *string       `json:"closed_on"`
	Amount      *string       `json:"amount"`
	AmountLocal *string       `json:"amount_local"`
	Currency    string        `json:"currency"`
	Rate        string        `json:"exchange_rate"`
	OwnerName   *string       `json:"owner_name"`
	NextStep    *dealStep     `json:"next_step"`
	NextSteps   []dealStep    `json:"next_steps"`
	History     []dealHistory `json:"history"`
	Assignees   []struct {
		ID int64 `json:"id"`
	} `json:"assignees"`
	Flow struct {
		Stages []struct {
			ID    int64  `json:"id"`
			Name  string `json:"name"`
			InUse bool   `json:"in_use"`
		} `json:"stages"`
	} `json:"flow"`
}

func dealContact(client *laraveltest.Client, account models.Account, name string) models.Contact {
	return client.Create(factories.Contact.For(&account).State(func(_ *factory.Faker, c *models.Contact) { c.Name = name }))
}

func newDealFlow(t *testing.T, client *laraveltest.Client, name string, stages ...string) int64 {
	t.Helper()
	if len(stages) == 0 {
		stages = []string{"Oslovení", "Nabídka poslána", "Vyjednávání", "Finalizace"}
	}
	list := []any{}
	for _, s := range stages {
		list = append(list, map[string]any{"name": s})
	}
	submit(t, client, http.MethodPost, "/settings/deal-flows", map[string]any{"name": name, "stages": list}).AssertOK().AssertFlash("toast.code", "DEAL_FLOW_CREATED")
	flows := client.Get("/settings/deal-flows").AssertOK().Prop[[]struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}]("flows")
	return flows[len(flows)-1].ID
}

func openDeal(t *testing.T, client *laraveltest.Client, fields map[string]any) dealView {
	t.Helper()
	return submit(t, client, http.MethodPost, "/deals", fields).AssertInertia("Deals/Show").AssertFlash("toast.code", "DEAL_CREATED").Prop[dealView]("deal")
}

func dealOf(client *laraveltest.Client, id int64) dealView {
	return client.Get("/deals/" + itoa(id)).AssertOK().AssertInertia("Deals/Show").Prop[dealView]("deal")
}

func strangerWithAccount(client *laraveltest.Client) (*laraveltest.Client, models.Account) {
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Cizí firma")
	return client.ActingAs(&user), account
}

func kinds(h []dealHistory) []string {
	out := []string{}
	for _, item := range h {
		if item.Kind != nil {
			out = append(out, *item.Kind+":"+str(item.Text))
		} else {
			out = append(out, "note:"+str(item.Text))
		}
	}
	return out
}

func TestADealTypeStartsWithTheDefaultStagesAndKeepsStagesThatDealsAreIn(t *testing.T) {
	client, account := ownerClient(t)

	client.Get("/deals/create").AssertRedirect("/settings/deal-flows/create")
	client.Get("/settings/deal-flows/create").AssertOK().AssertInertia("DealFlows/Create").
		AssertProp("values.number", 1).AssertPropMissing("values.stages")
	submit(t, client.From("/settings/deal-flows/create"), http.MethodPost, "/settings/deal-flows", map[string]any{"name": "Typ 1", "stages": []any{}}).AssertInvalid("stages")
	submit(t, client.From("/settings/deal-flows/create"), http.MethodPost, "/settings/deal-flows", map[string]any{"name": "Typ 1", "stages": []any{map[string]any{"name": ""}}}).
		AssertInvalid("stages.0.name")
	submit(t, client, http.MethodPost, "/settings/deal-flows", map[string]any{"name": "Typ 1", "stages": []any{map[string]any{"name": "A"}}}).AssertInertia("Deals/Create")
	submit(t, client, http.MethodPost, "/settings/deal-flows", map[string]any{"name": "Typ 2", "stages": []any{map[string]any{"name": "A"}}}).AssertInertia("DealFlows/Index")
	for _, f := range client.Get("/settings/deal-flows").Prop[[]struct {
		ID int64 `json:"id"`
	}]("flows") {
		submit(t, client, http.MethodDelete, "/settings/deal-flows/"+itoa(f.ID), nil).AssertOK()
	}
	flowID := newDealFlow(t, client, "Typ 1")
	client.Get("/settings/deal-flows/create").AssertOK().AssertProp("values.number", 2)

	buyer := dealContact(client, account, "Asseco")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID})
	client.Get("/settings/deal-flows/"+itoa(flowID)+"/edit").AssertOK().AssertInertia("DealFlows/Edit").
		AssertProp("flow.deal_count", 1).AssertProp("flow.stages.0.in_use", true).AssertProp("flow.stages.1.in_use", false)
	stages := deal.Flow.Stages
	path := "/settings/deal-flows/" + itoa(flowID)

	assertFlashedError(submit(t, client.From(path+"/edit"), http.MethodPut, path, map[string]any{"name": "Typ 1", "stages": []any{map[string]any{"id": stages[1].ID, "name": "Jen druhý"}}}),
		"DEAL_STAGE_IN_USE")
	submit(t, client, http.MethodPut, path, map[string]any{"name": "Prodej", "stages": []any{
		map[string]any{"id": stages[0].ID, "name": "První kontakt"}, map[string]any{"name": "Schůzka"}, map[string]any{"id": stages[2].ID, "name": "Vyjednávání"},
	}}).AssertInertia("DealFlows/Index").AssertProp("flows.0.name", "Prodej")
	flow := dealOf(client, deal.ID).Flow
	if len(flow.Stages) != 3 || flow.Stages[0].ID != stages[0].ID || flow.Stages[0].Name != "První kontakt" || flow.Stages[1].Name != "Schůzka" ||
		flow.Stages[2].ID != stages[2].ID {
		t.Fatalf("stages: %+v", flow.Stages)
	}

	assertFlashedError(submit(t, client.From(path+"/edit"), http.MethodDelete, path, nil), "DEAL_FLOW_IN_USE")
	empty := newDealFlow(t, client, "Prázdný", "Jediný")
	submit(t, client, http.MethodDelete, "/settings/deal-flows/"+itoa(empty), nil).AssertInertia("DealFlows/Index").AssertPropCount("flows", 1)
}

func TestDealFlowViewsKeepCountsAndOrderedStagesForEachAccount(t *testing.T) {
	client, account := ownerClient(t)
	flowID := newDealFlow(t, client, "Sales", "Proposal", "Lead", "Follow-up")
	unusedID := newDealFlow(t, client, "Partnerships", "Introduction")
	legacy := models.DealFlow{AccountID: account.ID, Name: "Legacy"}
	if err := model.Create(client.Context(), &legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.DealStage]().WhereEq("deal_flow_id", flowID).
		WhereEq("name", "Proposal").Update(client.Context(), db.Values{"position": 2}); err != nil {
		t.Fatal(err)
	}
	buyer := dealContact(client, account, "Buyer")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Website", "deal_flow_id": flowID})
	openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Hosting", "deal_flow_id": flowID})
	other, otherAccount := strangerWithAccount(client)
	foreignID := newDealFlow(t, other, "Foreign", "Intake")
	foreignBuyer := dealContact(other, otherAccount, "Foreign buyer")
	openDeal(t, other, map[string]any{"contact_id": foreignBuyer.ID, "name": "Foreign deal", "deal_flow_id": foreignID})

	client.Get("/settings/deal-flows").AssertOK().AssertPropCount("flows", 3).
		AssertProp("flows.0.id", flowID).AssertProp("flows.0.deal_count", 2).
		AssertPropCount("flows.0.stages", 3).
		AssertProp("flows.0.stages.0.name", "Lead").AssertProp("flows.0.stages.0.in_use", true).
		AssertProp("flows.0.stages.1.name", "Proposal").AssertProp("flows.0.stages.1.in_use", false).
		AssertProp("flows.0.stages.2.name", "Follow-up").AssertProp("flows.0.stages.2.in_use", false).
		AssertProp("flows.1.id", unusedID).AssertProp("flows.1.deal_count", 0).
		AssertProp("flows.1.stages.0.in_use", false).
		AssertProp("flows.2.id", legacy.ID).AssertProp("flows.2.stages", []any{}).AssertProp("flows.2.deal_count", 0)
	client.Get("/deals/"+itoa(deal.ID)).AssertOK().AssertProp("deal.flow.deal_count", 2).
		AssertProp("deal.flow.stages.0.in_use", true).AssertProp("deal.flow.stages.1.in_use", false)
	client.Get("/settings/deal-flows/" + itoa(foreignID) + "/edit").AssertNotFound()
}

func TestADealStartsInTheFirstStageAndIsValuedInTheLocalCurrency(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := dealContact(client, account, "Asseco")
	flowID := newDealFlow(t, client, "Typ 1")

	client.Get("/deals/create?contact_id="+itoa(buyer.ID)).AssertOK().AssertInertia("Deals/Create").
		AssertProp("contacts.0.name", "Asseco").
		AssertProp("values.contact_id", buyer.ID).AssertProp("values.deal_flow_id", flowID).AssertProp("values.currency", "CZK").
		AssertProp("values.start_date", "2026-11-05").AssertProp("flows.0.id", flowID)
	for field, message := range map[string]string{"contact_id": "The contact id field is required.", "name": "The name field is required."} {
		form := map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID}
		delete(form, field)
		submit(t, client.From("/deals/create"), http.MethodPost, "/deals", form).AssertRedirect("/deals/create").AssertInvalidMessage(field, message)
	}
	client.AssertDatabaseCount("deals", 0)

	eventsAheadOfNotes := `select setval(pg_get_serial_sequence('deal_events', 'id'),
		greatest(nextval(pg_get_serial_sequence('deal_events', 'id')), nextval(pg_get_serial_sequence('deal_notes', 'id')) + 1000))`
	if _, err := db.Exec(client.Context(), eventsAheadOfNotes); err != nil {
		t.Fatal(err)
	}
	czk := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID, "amount": "50000", "exchange_rate": "3", "note": "Volal pan Novák"})
	if czk.StageName != "Oslovení" || czk.Status != "open" || str(czk.AmountLocal) != "50000.00" || czk.Rate != "1.000000" || str(czk.OwnerName) == "<nil>" {
		t.Fatalf("deal: %+v", czk)
	}
	if got := kinds(czk.History); !slices.Equal(got, []string{"note:Volal pan Novák", "stage_changed:Oslovení"}) {
		t.Fatalf("history: %v", got)
	}
	eur := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Export", "deal_flow_id": flowID, "amount": "1000", "currency": "eur", "exchange_rate": "25.125"})
	if eur.Currency != "EUR" || str(eur.AmountLocal) != "25125.00" {
		t.Fatalf("eur deal: %+v", eur)
	}
	client.Get("/deals/create?from="+itoa(eur.ID)).AssertOK().AssertProp("values.name", "Export").AssertProp("values.currency", "EUR").AssertProp("values.amount", "1000.00")

	client.Get("/deal-board").AssertOK().AssertInertia("Deals/Board").
		AssertProp("board.flow_id", flowID).AssertProp("board.columns.0.name", "Oslovení").
		AssertProp("board.columns.0.total", "75125.00").AssertProp("board.columns.1.total", "0.00").
		AssertProp("board.columns.0.deals.0.name", "Export")
	client.Get("/deals").AssertOK().AssertInertia("Deals/Index").AssertProp("status", "open").AssertProp("deals.1.name", "Nový web")
	client.Get("/deals?contact_id="+itoa(buyer.ID)).AssertOK().AssertProp("deals.0.contact_name", "Asseco")

	other, otherAccount := strangerWithAccount(client)
	submit(t, other.From("/deals/create"), http.MethodPost, "/deals", map[string]any{"contact_id": buyer.ID, "name": "x", "deal_flow_id": newDealFlow(t, other, "Cizí")}).
		AssertInvalid("contact_id")
	other.Get("/deals/create").AssertOK().AssertProp("contacts", []any{})
	submit(t, other, http.MethodPost, "/deals", map[string]any{"contact_id": dealContact(client, otherAccount, "Další").ID, "name": "x", "deal_flow_id": flowID}).AssertNotFound()
	client.AssertDatabaseCount("deals", 2)
}

func TestADealMovesThroughStagesClosesAndReopens(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := dealContact(client, account, "Asseco")
	flowID := newDealFlow(t, client, "Typ 1")
	other := newDealFlow(t, client, "Jiný", "A", "B")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID})
	path := "/deals/" + itoa(deal.ID)
	stages := deal.Flow.Stages

	submit(t, client.From("/deal-board"), http.MethodPut, path+"/stage", map[string]any{"deal_stage_id": stages[2].ID}).AssertInertia("Deals/Board")
	submit(t, client.From(path), http.MethodPut, path+"/stage", map[string]any{"deal_stage_id": stages[2].ID}).AssertInertia("Deals/Show").AssertProp("deal.stage_name", "Vyjednávání")
	submit(t, client, http.MethodPut, path+"/stage", map[string]any{"deal_stage_id": stages[2].ID}).AssertOK()
	otherStage := client.Get("/settings/deal-flows/" + itoa(other) + "/edit").Prop[int64]("flow.stages.0.id")
	submit(t, client.From(path), http.MethodPut, path+"/stage", map[string]any{"deal_stage_id": otherStage}).AssertInvalid("deal_stage_id")

	won := submit(t, client, http.MethodPost, path+"/closure", map[string]any{"status": "won"}).
		AssertProp("deal.actions", map[string]any{"new_estimate": false, "close": false, "reopen": true, "edit": false}).Prop[dealView]("deal")
	if won.Status != "won" || str(won.ClosedOn) != "2026-11-05" || won.StageName != "Vyjednávání" {
		t.Fatalf("won: %+v", won)
	}
	if got := kinds(won.History); len(got) != 3 || got[0] != "won:<nil>" || got[1] != "stage_changed:Vyjednávání" || got[2] != "stage_changed:Oslovení" {
		t.Fatalf("history: %v", got)
	}
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/closure", map[string]any{"status": "lost"}), "DEAL_CLOSED")
	submit(t, client.From(path), http.MethodPost, path+"/closure", map[string]any{"status": "open"}).AssertInvalid("status")
	client.Get("/deal-board").AssertOK().AssertProp("board.columns.2.deals", []any{})
	client.Get("/deals?status=won").AssertOK().AssertProp("deals.0.id", deal.ID)

	reopened := submit(t, client, http.MethodDelete, path+"/closure", nil).Prop[dealView]("deal")
	if reopened.Status != "open" || reopened.ClosedOn != nil || kinds(reopened.History)[0] != "reopened:<nil>" {
		t.Fatalf("reopened: %+v", reopened)
	}

	changed := submit(t, client, http.MethodPatch, path, map[string]any{"name": "Web a e-shop", "deal_flow_id": other}).Prop[dealView]("deal")
	if changed.Name != "Web a e-shop" || changed.DealFlowID != other || changed.StageName != "A" || kinds(changed.History)[0] != "stage_changed:A" {
		t.Fatalf("changed: %+v", changed)
	}
	client.Get(path+"/edit").AssertOK().AssertInertia("Deals/Edit").AssertProp("deal.name", "Web a e-shop").AssertProp("contacts.0.name", "Asseco")
	submit(t, client, http.MethodPatch, path, map[string]any{"currency": "EUR", "exchange_rate": "25", "amount": "10"}).AssertProp("deal.amount_local", "250.00")
	submit(t, client, http.MethodPatch, path, map[string]any{"currency": "CZK"}).AssertProp("deal.exchange_rate", "1.000000").AssertProp("deal.name", "Web a e-shop")
	submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{"name": nil}).AssertInvalid("name")
}

func TestADealHasOneNextStepAtATimeAndAHistoryOfNotes(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	buyer := dealContact(client, account, "Asseco")
	flowID := newDealFlow(t, client, "Typ 1")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID})
	path := "/deals/" + itoa(deal.ID)
	colleague := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Name = "Adam Abel" }))
	client.Create(factories.Invitation.For(&account).State(factories.Member(colleague, models.RoleWrite)))
	outsider := client.Create(factories.User)

	assignees := dealOf(client, deal.ID).Assignees
	if len(assignees) != 2 || assignees[1].ID != colleague.ID {
		t.Fatalf("the owner first, then the members: %+v", assignees)
	}
	first := submit(t, client, http.MethodPost, path+"/next-steps", map[string]any{"name": "Poslat nabídku", "due_on": "2026-11-04"}).Prop[dealView]("deal")
	if first.NextStep == nil || first.NextStep.Name != "Poslat nabídku" || !first.NextStep.Overdue || str(first.NextStep.AssigneeName) == "<nil>" {
		t.Fatalf("first step: %+v", first.NextStep)
	}
	assertFlashedError(submit(t, client.From(path), http.MethodPost, path+"/next-steps", map[string]any{"name": "Druhý", "due_on": "2026-11-06"}), "DEAL_STEP_ACTIVE")
	step := path + "/next-steps/" + itoa(first.NextStep.ID)
	submit(t, client.From(path), http.MethodPut, step, map[string]any{"name": "Poslat nabídku", "due_on": "2026-11-05", "assignee_id": outsider.ID}).AssertInvalid("assignee_id")
	moved := submit(t, client, http.MethodPut, step, map[string]any{"name": "Zavolat", "due_on": "2026-11-05", "assignee_id": colleague.ID}).Prop[dealView]("deal")
	if moved.NextStep.Name != "Zavolat" || !moved.NextStep.DueToday || moved.NextStep.Overdue || *moved.NextStep.AssigneeID != colleague.ID {
		t.Fatalf("moved step: %+v", moved.NextStep)
	}
	client.Get("/deal-next-steps").AssertOK().AssertInertia("Deals/NextSteps").
		AssertProp("steps.0.name", "Zavolat").AssertProp("steps.0.deal_name", "Nový web").AssertProp("steps.0.contact_name", "Asseco").AssertProp("steps.0.due_today", true)

	done := submit(t, client, http.MethodPost, step+"/completion", nil).Prop[dealView]("deal")
	if done.NextStep != nil || str(done.NextSteps[0].CompletedOn) != "2026-11-05" || kinds(done.History)[0] != "step_done:Zavolat" {
		t.Fatalf("done: %+v", done)
	}
	client.Get("/deal-next-steps").AssertOK().AssertProp("steps", []any{})
	submit(t, client, http.MethodPost, path+"/next-steps", map[string]any{"name": "Follow-up", "due_on": "2026-11-10"}).AssertOK()
	assertFlashedError(submit(t, client.From(path), http.MethodDelete, step+"/completion", nil), "DEAL_STEP_ACTIVE")
	second := dealOf(client, deal.ID).NextStep
	submit(t, client, http.MethodDelete, path+"/next-steps/"+itoa(second.ID), nil).AssertProp("deal.next_step", nil)
	submit(t, client, http.MethodDelete, step+"/completion", nil).AssertProp("deal.next_step.name", "Zavolat")

	noted := submit(t, client, http.MethodPost, path+"/notes", map[string]any{"text": "Chtějí i e-shop"}).Prop[dealView]("deal")
	note := noted.History[0]
	if note.Type != "note" || str(note.Text) != "Chtějí i e-shop" {
		t.Fatalf("the newest first: %+v", noted.History)
	}
	submit(t, client.From(path), http.MethodPost, path+"/notes", map[string]any{"text": ""}).AssertInvalid("text")
	submit(t, client, http.MethodPut, path+"/notes/"+itoa(note.ID), map[string]any{"text": "Chtějí e-shop"}).AssertProp("deal.history.0.text", "Chtějí e-shop")
	submit(t, client, http.MethodDelete, path+"/notes/"+itoa(note.ID), nil).AssertOK()
	client.AssertDatabaseMissing("deal_notes", db.Values{"id": note.ID})

	client.Get("/deals").AssertOK().AssertProp("deals.0.next_step.name", "Zavolat")
	submit(t, client, http.MethodPost, path+"/closure", map[string]any{"status": "lost"}).AssertOK()
	client.Get("/deal-next-steps").AssertOK().AssertProp("steps", []any{})
}

func TestEstimatesLinkToADealThatKeepsItsContact(t *testing.T) {
	client, account := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := dealContact(client, account, "Asseco")
	flowID := newDealFlow(t, client, "Typ 1")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID, "currency": "EUR", "exchange_rate": "25"})
	form := actions.EstimateForm{
		ContactID: validation.Sometimes[*int64]{Value: &buyer.ID, Present: true}, IssuedOn: date.Of(day(t, "2026-11-02")), DealID: validation.Sometimes[*int64]{Value: &deal.ID, Present: true},
		Lines: []models.DocumentLine{{Name: "Návrh", Quantity: numeric.FromInt(1), UnitPrice: numeric.MustParse("111.11"), VatRate: numeric.FromInt(21)}},
	}

	id, err := actions.StoreEstimate(client.Context(), account.ID, form)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/deals/"+itoa(deal.ID)).AssertOK().AssertProp("deal.estimates.0.id", id).AssertProp("deal.estimates.0.subtotal", "111.11")
	client.Get("/estimates/"+itoa(id)).AssertOK().AssertProp("estimate.total", "134.44")
	client.Get("/estimates/create?deal_id="+itoa(deal.ID)).AssertOK().AssertInertia("Estimates/Create").
		AssertProp("values.deal_id", deal.ID).AssertProp("values.contact_id", buyer.ID).AssertProp("values.currency", "EUR")
	client.Get("/estimates/create").AssertOK().AssertProp("values.deal_id", nil)
	estimateList(client, "?deal_id="+itoa(deal.ID)).AssertProp("estimates.total", 1)
	outsider, otherAccount := strangerWithAccount(client.NewBrowser())
	foreignDeal := openDeal(t, outsider, map[string]any{"contact_id": dealContact(outsider, otherAccount, "Cizí").ID, "name": "Cizí", "deal_flow_id": newDealFlow(t, outsider, "Cizí")})
	estimateList(client, "?deal_id="+itoa(foreignDeal.ID)).AssertProp("estimates.total", 0)
	assertErrorPage(stranger(client).Get("/estimates/create?deal_id="+itoa(deal.ID)), http.StatusNotFound)

	draft := true
	foreign := actions.EstimateForm{IssuedOn: form.IssuedOn, Draft: &draft, DealID: validation.Sometimes[*int64]{Value: &deal.ID, Present: true}}
	if _, err := actions.StoreEstimate(client.Context(), otherAccount.ID, foreign); err != actions.ErrDealNotFound {
		t.Fatalf("another account's deal: %v", err)
	}

	assertFlashedError(submit(t, client.From("/deals/"+itoa(deal.ID)), http.MethodDelete, "/contacts/"+itoa(buyer.ID), nil), "CONTACT_IN_USE")
	client.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID})
	submit(t, client, http.MethodDelete, "/deals/"+itoa(deal.ID), nil).AssertInertia("Deals/Board").AssertFlash("toast.code", "DEAL_DELETED")
	client.AssertDatabaseHas("estimates", db.Values{"id": id, "deal_id": nil})
}

func TestAnotherAccountsDealsAreNotFound(t *testing.T) {
	client, account := ownerClient(t)
	buyer := dealContact(client, account, "Asseco")
	flowID := newDealFlow(t, client, "Typ 1")
	deal := openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID})
	submit(t, client, http.MethodPost, "/deals/"+itoa(deal.ID)+"/next-steps", map[string]any{"name": "Zavolat", "due_on": "2026-11-05"})
	client.Travel(time.Minute)
	noted := submit(t, client, http.MethodPost, "/deals/"+itoa(deal.ID)+"/notes", map[string]any{"text": "Original note"}).Prop[dealView]("deal")
	other := stranger(client)
	path := "/deals/" + itoa(deal.ID)
	step := path + "/next-steps/" + itoa(noted.NextStep.ID)
	note := path + "/notes/" + itoa(noted.History[0].ID)

	other.Get(path).AssertNotFound()
	other.Get(path + "/edit").AssertNotFound()
	other.Get("/deals/create?from=" + itoa(deal.ID)).AssertNotFound()
	submit(t, other, http.MethodPatch, path, map[string]any{"name": "x"}).AssertNotFound()
	submit(t, other, http.MethodDelete, path, nil).AssertNotFound()
	submit(t, other, http.MethodPut, path+"/stage", map[string]any{"deal_stage_id": deal.DealStageID}).AssertNotFound()
	submit(t, other, http.MethodPost, path+"/closure", map[string]any{"status": "won"}).AssertNotFound()
	submit(t, other, http.MethodDelete, path+"/closure", nil).AssertNotFound()
	submit(t, other, http.MethodPost, path+"/next-steps", map[string]any{"name": "x", "due_on": "2026-11-05"}).AssertNotFound()
	submit(t, other, http.MethodPut, step, map[string]any{"name": "x", "due_on": "2026-11-05"}).AssertNotFound()
	submit(t, other, http.MethodPost, step+"/completion", nil).AssertNotFound()
	submit(t, other, http.MethodDelete, step, nil).AssertNotFound()
	submit(t, other, http.MethodPut, note, map[string]any{"text": "x"}).AssertNotFound()
	submit(t, other, http.MethodDelete, note, nil).AssertNotFound()
	submit(t, other, http.MethodPost, path+"/notes", map[string]any{"text": "x"}).AssertNotFound()
	other.Get("/settings/deal-flows/" + itoa(flowID) + "/edit").AssertNotFound()
	submit(t, other, http.MethodPut, "/settings/deal-flows/"+itoa(flowID), map[string]any{"name": "x", "stages": []any{map[string]any{"name": "x"}}}).AssertNotFound()
	submit(t, other, http.MethodDelete, "/settings/deal-flows/"+itoa(flowID), nil).AssertNotFound()
	other.Get("/deals").AssertOK().AssertProp("deals", []any{})
	other.Get("/deal-board").AssertOK().AssertProp("board.flows", []any{}).AssertProp("board.flow_id", nil)
	other.Get("/deal-next-steps").AssertOK().AssertProp("steps", []any{})
	other.Get("/settings/deal-flows").AssertOK().AssertProp("flows", []any{})

	after := dealOf(client, deal.ID)
	if after.Name != "Nový web" || after.Status != "open" || after.DealStageID != deal.DealStageID ||
		after.NextStep == nil || after.NextStep.ID != noted.NextStep.ID || after.NextStep.Name != "Zavolat" || len(after.History) != 2 {
		t.Fatalf("the other account changed the deal: %+v", after)
	}
	client.AssertDatabaseHas("deal_notes", db.Values{"id": noted.History[0].ID, "text": "Original note"})
	client.AssertDatabaseHas("deal_flows", db.Values{"id": flowID, "name": "Typ 1"})
}

func TestDealsBelongToContactsAndDealTypesToSettings(t *testing.T) {
	client, account := ownerClient(t)
	flowID := newDealFlow(t, client, "Typ 1")

	reader := joined(client, account, models.RoleRead)
	reader.Get("/deal-board").AssertOK()
	submit(t, reader, http.MethodPost, "/settings/deal-flows", map[string]any{"name": "x", "stages": []any{map[string]any{"name": "x"}}}).AssertForbidden()
	client.AssertDatabaseCount("deal_flows", 1)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	writer.Get("/deal-board").AssertOK()
	writer.Get("/settings/deal-flows/" + itoa(flowID) + "/edit").AssertOK()
}

func TestForeignDealsNeedARateForTheSelectedCurrency(t *testing.T) {
	client, account := ownerClient(t)
	buyer := dealContact(client, account, "Asseco")
	flow := newDealFlow(t, client, "Sales")
	form := map[string]any{"contact_id": buyer.ID, "deal_flow_id": flow, "name": "Export", "amount": "33.33", "currency": "EUR"}
	submit(t, client.From("/deals/create"), http.MethodPost, "/deals", form).AssertInvalid("exchange_rate")
	client.AssertDatabaseCount("deals", 0)
	form["exchange_rate"] = "24.495"
	form["amount"], form["currency"] = "100.4", "JPY"
	submit(t, client.From("/deals/create"), http.MethodPost, "/deals", form).AssertInvalid("amount")
	client.AssertDatabaseCount("deals", 0)
	form["amount"], form["currency"] = "33.33", "EUR"
	deal := openDeal(t, client, form)
	path := "/deals/" + itoa(deal.ID)
	client.Get(path).AssertProp("deal.amount_local", "816.42")
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.495"}).AssertRedirect("/settings/exchange-rates")
	for _, url := range []string{"/deals/create", path + "/edit"} {
		lookUpOnForm(client, url, "exchangeRate", map[string]any{"rate_currency": "EUR"}).AssertProp("exchangeRate.rate", "24.495000").AssertProp("exchangeRate.fixed", true)
	}
	submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{"currency": "USD"}).AssertInvalid("exchange_rate")
	client.Get(path).AssertProp("deal.currency", "EUR").AssertProp("deal.amount_local", "816.42")
	submit(t, client, http.MethodPatch, path, map[string]any{"amount": "100"}).AssertProp("deal.amount_local", "2449.50")
	submit(t, client, http.MethodPatch, path, map[string]any{"exchange_rate": "24.51"}).AssertProp("deal.amount_local", "2451.00")
	submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{"exchange_rate": ""}).AssertInvalid("exchange_rate")
	client.Get(path).AssertProp("deal.exchange_rate", "24.510000").AssertProp("deal.amount_local", "2451.00")
	submit(t, client, http.MethodPatch, path, map[string]any{"exchange_rate": "25"}).AssertProp("deal.amount_local", "2500.00")
	for _, tc := range []struct{ field, value string }{{"amount", "33.334"}, {"exchange_rate", "24.4950001"}} {
		submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{tc.field: tc.value}).AssertInvalid(tc.field)
		client.Get(path).AssertProp("deal.amount", "100.00").AssertProp("deal.amount_local", "2500.00").AssertProp("deal.exchange_rate", "25.000000")
	}
	submit(t, client, http.MethodPatch, path, map[string]any{"amount": "33.330", "exchange_rate": "24.4950000"}).AssertProp("deal.amount", "33.33").AssertProp("deal.amount_local", "816.42")
	submit(t, client, http.MethodPatch, path, map[string]any{"amount": nil}).AssertProp("deal.amount_local", nil)
}

func TestTheBoardAddsUpStageValuesInTheCompanyCurrency(t *testing.T) {
	for _, c := range []struct{ country, first, second, total string }{
		{"CZ", "0.1", "0.2", "0.30"},
		{"DE", "0.1", "0.2", "0.30"},
		{"US", "1000.10", "600.05", "1600.15"},
		{"JP", "1000", "600", "1600"},
	} {
		t.Run(c.country, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, c.country)
			buyer := dealContact(client, account, "Buyer")
			flow := newDealFlow(t, client, "Sales", "Lead", "Offer", "Contract")
			form := func(name string, amount any) map[string]any {
				return map[string]any{"contact_id": buyer.ID, "deal_flow_id": flow, "name": name, "amount": amount}
			}
			openDeal(t, client, form("First", c.first))
			openDeal(t, client, form("Second", c.second))
			unpriced := openDeal(t, client, form("Unpriced", nil))
			submit(t, client, http.MethodPut, "/deals/"+itoa(unpriced.ID)+"/stage", map[string]any{"deal_stage_id": unpriced.Flow.Stages[1].ID}).AssertOK()
			openDeal(t, client, form("Also unpriced", nil))
			closed := openDeal(t, client, form("Closed", "900"))
			submit(t, client, http.MethodPost, "/deals/"+itoa(closed.ID)+"/closure", map[string]any{"status": "won"}).AssertOK()

			client.Get("/deal-board").AssertOK().AssertPropCount("board.columns.0.deals", 3).
				AssertProp("board.columns.0.total", c.total).AssertProp("board.columns.1.total", "0.00").AssertProp("board.columns.2.total", "0.00")
		})
	}
}

func TestADealShowsItsEarliestOpenStepAndPeopleWhoLeft(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, "Asseco").ID, "name": "Website", "deal_flow_id": newDealFlow(t, client, "Sales")})
	former := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Name = "Former Colleague" }))
	if _, err := model.Query[models.Deal]().WhereEq("id", deal.ID).Update(client.Context(), db.Values{"owner_id": former.ID}); err != nil {
		t.Fatal(err)
	}
	done := date.Of(day(t, "2026-11-01"))
	for _, step := range []models.DealNextStep{
		{Name: "Later", DueOn: date.Of(day(t, "2026-11-09"))},
		{Name: "Completed", DueOn: done, CompletedOn: &done},
		{Name: "Earliest", DueOn: date.Of(day(t, "2026-11-04")), AssigneeID: &former.ID},
		{Name: "Same day", DueOn: date.Of(day(t, "2026-11-04"))},
	} {
		step.DealID = deal.ID
		if err := model.Create(client.Context(), &step); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/deals").AssertOK().AssertProp("deals.0.next_step.name", "Earliest").
		AssertProp("deals.0.next_step.assignee_name", "Former Colleague").AssertProp("deals.0.next_step.overdue", true)
	shown := dealOf(client, deal.ID)
	if shown.NextStep.Name != "Earliest" || str(shown.OwnerName) != "Former Colleague" || len(shown.NextSteps) != 4 ||
		shown.NextSteps[0].Name != "Same day" || shown.NextSteps[0].AssigneeName != nil || shown.NextSteps[3].Name != "Later" {
		t.Fatalf("deal: %+v", shown)
	}
	if _, err := db.Table("deals").WhereEq("id", deal.ID).Update(client.Context(), db.Values{"owner_id": nil}); err != nil {
		t.Fatal(err)
	}
	client.Get("/deals/"+itoa(deal.ID)).AssertOK().AssertProp("deal.owner_name", nil)
}

func TestClosedDealsStartWithTheMostRecentlyClosed(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	buyer, flow := dealContact(client, account, "Asseco"), newDealFlow(t, client, "Sales")
	ids := map[string]int64{}
	for _, name := range []string{"Oldest", "Newest", "Same day"} {
		ids[name] = openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": name, "deal_flow_id": flow}).ID
	}
	for _, name := range []string{"Oldest", "Same day", "Newest"} {
		submit(t, client, http.MethodPost, "/deals/"+itoa(ids[name])+"/closure", map[string]any{"status": "won"}).AssertOK()
		if name == "Oldest" {
			client.Travel(24 * time.Hour)
		}
	}
	client.Get("/deals?status=won").AssertOK().AssertPropCount("deals", 3).
		AssertProp("deals.0.name", "Same day").AssertProp("deals.1.name", "Newest").AssertProp("deals.2.name", "Oldest")
}

func TestADealNeverShowsAContactOrStageOfAnotherCompany(t *testing.T) {
	client, account := ownerClient(t)
	flow := newDealFlow(t, client, "Sales", "Lead")
	deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, "Buyer").ID, "name": "Website", "deal_flow_id": flow})
	other, otherAccount := strangerWithAccount(client.NewBrowser())
	foreign := openDeal(t, other, map[string]any{"contact_id": dealContact(other, otherAccount, "Foreign buyer").ID, "name": "Foreign", "deal_flow_id": newDealFlow(t, other, "Foreign", "Foreign stage")})
	foreignContact := other.Get("/deals").Prop[int64]("deals.0.contact_id")

	for column, id := range map[string]int64{"contact_id": foreignContact, "deal_stage_id": foreign.DealStageID} {
		own := client.Get("/deals").AssertOK().AssertPropCount("deals", 1).Prop[int64]("deals.0." + column)
		if _, err := db.Table("deals").WhereEq("id", deal.ID).Update(client.Context(), db.Values{column: id}); err != nil {
			t.Fatal(err)
		}
		client.Get("/deals").AssertOK().AssertProp("deals", []any{})
		client.Get("/deal-board").AssertOK().AssertProp("board.columns.0.deals", []any{})
		client.Get("/deals/" + itoa(deal.ID)).AssertNotFound()
		if _, err := db.Table("deals").WhereEq("id", deal.ID).Update(client.Context(), db.Values{column: own}); err != nil {
			t.Fatal(err)
		}
	}
	client.Get("/deals").AssertOK().AssertProp("deals.0.id", deal.ID)
}

func TestDealPagesReadTheSameNumberOfTimesForMoreDeals(t *testing.T) {
	var reads tests.QueryCounter
	client := tests.New(t, &reads)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Example")
	client = client.ActingAs(&user)
	add := func(name string) int64 {
		flow := newDealFlow(t, client, name, "Lead", "Offer")
		deal := openDeal(t, client, map[string]any{"contact_id": dealContact(client, account, name).ID, "name": name, "deal_flow_id": flow})
		submit(t, client, http.MethodPost, "/deals/"+itoa(deal.ID)+"/next-steps", map[string]any{"name": "Call", "due_on": "2026-11-05"}).AssertOK()
		return deal.ID
	}
	first := add("First")
	paths := []string{"/deals", "/deal-board", "/deals/" + itoa(first), "/settings/deal-flows"}
	counts := func() map[string]int {
		out := map[string]int{}
		for _, path := range paths {
			before := reads.Count()
			client.Get(path).AssertOK()
			out[path] = reads.Count() - before
		}
		return out
	}
	one := counts()
	for _, name := range []string{"Second", "Third", "Fourth"} {
		add(name)
	}
	if many := counts(); !maps.Equal(one, many) {
		t.Fatalf("queries for one deal: %v, for four: %v", one, many)
	}
}
