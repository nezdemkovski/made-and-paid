package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
)

func workspaceResultID(t *testing.T, res *webtest.Response) int64 {
	t.Helper()
	id := mcpResult(res).ID
	if id <= 0 {
		t.Fatalf("expected a stored record, got %s", res.Body)
	}
	return id
}

func TestMCPWorkspaceBillingAndDealLifecycle(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-11-05"))
	api := mcpClient(t, o.web, o.account)
	contact := map[string]any{"country": "cz", "name": "Atlas", "city": "Prague", "identities": ico("1234 5678")}
	id := workspaceResultID(t, mcpConfirmed(t, api, o.web, "create_contact", contact))
	o.guest.AssertDatabaseHas("events", db.Values{"contact_id": id, "name": models.EventContactCreated})
	mcpConfirmed(t, api, o.web, "create_contact", contact).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "CONTACT_ALREADY_EXISTS")
	mcpConfirmed(t, api, o.web, "create_contact", map[string]any{"name": "Private", "bank_account": "123456789/0100"}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", `validating "arguments": validating root: validating /properties/input: unexpected additional properties ["bank_account"]`)
	mcpConfirmed(t, api, o.web, "create_contact", map[string]any{"name": " "}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "Invalid field: name. Correct the value. Use a new request_id for changed input.")
	o.guest.AssertDatabaseCount("contacts", 1)
	mcpConfirmed(t, api, o.web, "update_contact", map[string]any{"contact_id": id, "city": "Brno"}).AssertJSONPath("result.structuredContent.id", id)
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": id, "name": "Atlas", "country": "CZ", "city": "Brno", "identities": db.NewJSON(models.Identities{{Type: "cz-ico", Code: "12345678"}})})
	o.guest.AssertDatabaseHas("events", db.Values{"contact_id": id, "name": models.EventContactUpdated})
	local := workspaceResultID(t, mcpConfirmed(t, api, o.web, "create_contact", map[string]any{"name": "Local"}))
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": local, "type": "customer", "country": "CZ", "suggestion_enabled": true, "identities": db.NewJSON(models.Identities{})})
	slovak := workspaceResultID(t, mcpConfirmed(t, api, o.web, "create_contact", map[string]any{"country": "SK", "name": "Studio", "identities": []map[string]any{{"type": "sk-dic", "code": "2020123456"}}}))
	mcpConfirmed(t, api, o.web, "update_contact", map[string]any{"contact_id": slovak, "country": "CZ"}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "Invalid field: identities.0.type. Correct the value. Use a new request_id for changed input.")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": slovak, "country": "SK", "identities": db.NewJSON(models.Identities{{Type: "sk-dic", Code: "2020123456"}})})
	mcpConfirmed(t, api, o.web, "update_contact", map[string]any{"contact_id": slovak, "country": "CZ", "identities": []any{}}).AssertJSONPath("result.structuredContent.id", slovak)
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": slovak, "country": "CZ", "identities": db.NewJSON(models.Identities{})})
	flow := newDealFlow(t, o.web, "Sales", "Start", "Quote")
	dealID := workspaceResultID(t, mcpConfirmed(t, api, o.web, "create_deal", map[string]any{"name": "Website", "contact_id": id, "deal_flow_id": flow, "amount": "1000", "currency": "EUR", "exchange_rate": "25.125"}))
	o.guest.AssertDatabaseHas("deals", db.Values{"id": dealID, "contact_id": id, "amount_local": "25125.00", "owner_id": o.user.ID})
	stageID := dealOf(o.web, dealID).Flow.Stages[1].ID
	mcpConfirmed(t, api, o.web, "move_deal", map[string]any{"deal_id": dealID, "deal_stage_id": stageID}).AssertJSONPath("result.structuredContent.id", dealID)
	o.guest.AssertDatabaseHas("deals", db.Values{"id": dealID, "deal_stage_id": stageID})
	stepID := workspaceResultID(t, mcpConfirmed(t, api, o.web, "add_deal_next_step", map[string]any{"deal_id": dealID, "name": "Send quote", "due_on": "2026-11-06"}))
	mcpConfirmed(t, api, o.web, "add_deal_next_step", map[string]any{"deal_id": dealID, "name": "Duplicate", "due_on": "2026-11-07"}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "DEAL_STEP_ACTIVE")
	o.guest.AssertDatabaseMissing("deal_next_steps", db.Values{"name": "Duplicate"})
	mcpCall(t, api, "get_deal", map[string]any{"id": dealID}).AssertJSONPath("result.structuredContent.next_step_id", stepID)
	mcpConfirmed(t, api, o.web, "complete_deal_next_step", map[string]any{"deal_id": dealID, "step_id": stepID}).AssertJSONPath("result.structuredContent.id", stepID)
	o.guest.AssertDatabaseHas("deal_next_steps", db.Values{"id": stepID, "deal_id": dealID, "completed_on": "2026-11-05"})
	o.guest.AssertDatabaseHas("deal_events", db.Values{"deal_id": dealID, "kind": models.DealStepDone})
}

func TestMCPWorkspaceStockChangesRespectPrecisionAndTheIssuerCurrency(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{{"CZ", "CZK"}, {"DE", "EUR"}, {"US", "USD"}} {
		t.Run(tc.country, func(t *testing.T) {
			o := newAPIOwner(t)
			o.guest.TravelTo(day(t, "2026-11-05"))
			companyIn(t, o.web, o.account, tc.country)
			api := mcpClient(t, o.web, o.account)
			item := map[string]any{"name": "Part", "kind": "stock", "sku": "A1", "purchase_price": "12.50", "retail_price": "20"}
			id := workspaceResultID(t, mcpConfirmed(t, api, o.web, "create_inventory_item", item))
			o.guest.AssertDatabaseCount("inventory_moves", 0)
			mcpConfirmed(t, api, o.web, "update_inventory_item", map[string]any{"inventory_item_id": id, "retail_price": "20.25"}).AssertJSONPath("result.structuredContent.id", id)
			o.guest.AssertDatabaseHas("inventory_items", db.Values{"id": id, "name": "Part", "sku": "A1", "retail_price": "20.25"})
			input := map[string]any{"inventory_item_id": id, "direction": "in", "quantity": "2", "currency": tc.currency, "moved_on": "2026-11-05", "price": "12.50"}
			moveID := workspaceResultID(t, mcpConfirmed(t, api, o.web, "record_inventory_move", input))
			o.guest.AssertDatabaseHas("inventory_moves", db.Values{"id": moveID, "inventory_item_id": id, "quantity": "2", "price": "12.50", "currency": tc.currency})
			mcpCall(t, api, "get_inventory_item", map[string]any{"id": id}).AssertJSONPath("result.structuredContent.sale_value", "40.50").AssertJSONPath("result.structuredContent.purchase_value", "25.00")
			input["currency"] = "GBP"
			mcpConfirmed(t, api, o.web, "record_inventory_move", input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVENTORY_NATIVE_PRICE_REQUIRED. Check native_price. Use a new request_id for changed input.")
			input["currency"] = tc.currency
			input["quantity"] = "0.0015"
			mcpConfirmed(t, api, o.web, "record_inventory_move", input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVALID_MOVEMENT_QUANTITY")
			input["quantity"] = "3"
			input["direction"] = "out"
			mcpConfirmed(t, api, o.web, "record_inventory_move", input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "INVENTORY_BELOW_ZERO")
			o.guest.AssertDatabaseCount("inventory_moves", 1)
		})
	}
}

func TestMCPWorkspaceTasksRequireTheSourceSectionAndPreserveBankPairing(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	bank := newBankAccount(o.web, "CZK")
	imported(t, o.web, bank.ID, "test.gpc", gpc(gpcLine{amount: 120, vs: "42", name: "Unmatched"}), nil)
	task := todosOf(o.web, "")[0]
	input := map[string]any{"task_id": task.ID}
	_, limited := mcpMember(t, o, models.RoleWrite, models.SectionInvoices)
	mcpWrite(t, limited, "resolve_task", input).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "TODO_NOT_FOUND")
	writer, api := mcpMember(t, o, models.RoleWrite, models.SectionExpenses)
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": task.Movement.ID, "pairing_state": models.PairingUnpaired})
	mcpConfirmed(t, api, writer, "resolve_task", input).AssertJSONPath("result.structuredContent.id", task.ID)
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": task.Movement.ID, "pairing_state": models.PairingDismissed})
	mcpConfirmed(t, api, writer, "reopen_task", input).AssertJSONPath("result.structuredContent.id", task.ID)
	o.guest.AssertDatabaseHas("bank_movements", db.Values{"id": task.Movement.ID, "pairing_state": models.PairingUnpaired})
	o.guest.AssertDatabaseHas("todos", db.Values{"id": task.ID, "resolved_at": nil})
}

func TestMCPWorkspaceRejectsHiddenToolsAndForeignRecords(t *testing.T) {
	o := newAPIOwner(t)
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionInvoices)
	discovery := mcpRequest(t, reader, "tools/list", map[string]any{}).AssertOK()
	for _, name := range []string{"create_contact", "update_contact", "create_deal", "move_deal", "add_deal_next_step", "complete_deal_next_step", "resolve_task", "reopen_task", "create_inventory_item", "update_inventory_item", "record_inventory_move"} {
		discovery.AssertDontSee(name)
		mcpCall(t, reader, name, map[string]any{}).AssertJSONPath("error.code", -32602)
	}
	_, writer := mcpMember(t, o, models.RoleWrite, models.SectionExpenses)
	mcpCall(t, writer, "record_inventory_move", map[string]any{}).AssertJSONPath("error.code", -32602)
	other, foreign := strangerWithAccount(o.guest.NewBrowser())
	c := dealContact(other, foreign, "Foreign")
	d := openDeal(t, other, map[string]any{"name": "Foreign", "contact_id": c.ID, "deal_flow_id": newDealFlow(t, other, "Sales")})
	stock := addStock(t, other, "A2", nil)
	api := mcpClient(t, o.web, o.account)
	mcpWrite(t, api, "update_contact", map[string]any{"contact_id": c.ID, "name": "Wrong"}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "REQUEST_NOT_FOUND. Stop this operation and dependent steps.")
	mcpConfirmed(t, api, o.web, "move_deal", map[string]any{"deal_id": d.ID, "deal_stage_id": d.Flow.Stages[1].ID}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "REQUEST_NOT_FOUND. Stop this operation and dependent steps.")
	mcpWrite(t, api, "update_inventory_item", map[string]any{"inventory_item_id": stock.ID, "name": "Wrong"}).AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "REQUEST_NOT_FOUND. Stop this operation and dependent steps.")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "name": "Foreign"})
	o.guest.AssertDatabaseHas("deals", db.Values{"id": d.ID, "deal_stage_id": d.DealStageID})
	o.guest.AssertDatabaseHas("inventory_items", db.Values{"id": stock.ID, "name": stock.Name})
}

func TestMCPInventoryChecksUniqueSKUsOnTheCallersContextOutsideAToolTransaction(t *testing.T) {
	o := newAPIOwner(t)
	other, _ := strangerWithAccount(o.guest.NewBrowser())
	addStock(t, other, "B1", nil)
	addStock(t, o.web, "A1", nil)
	membership, err := model.Query[models.Membership]().WhereEq("account_id", o.account.ID).WhereEq("user_id", o.user.ID).First(o.guest.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx := models.WithMembership(o.guest.Context(), membership)
	item := actions.MCPNewInventoryItem{
		Kind: models.InventoryStock, Name: "Part", RetailPrice: "20",
		MCPStockFields: actions.MCPStockFields{Sku: new("B1"), PurchasePrice: new("12.50")},
	}
	id, err := actions.MCPCreateInventoryItem(ctx, o.account.ID, item)
	if err != nil {
		t.Fatalf("another company's SKU rejected the form: %v", err)
	}
	item.Sku = new("A1")
	_, err = actions.MCPCreateInventoryItem(ctx, o.account.ID, item)
	invalid, ok := errors.AsType[*web.InputError](err)
	if !ok || len(invalid.Fields) != 1 || invalid.Fields[0].Field != "sku" {
		t.Fatalf("duplicate SKU returned %v, want a single sku error", err)
	}
	update := actions.MCPInventoryItemUpdate{
		InventoryItemID: id, RetailPrice: new(" 0 "),
		MCPStockFields: actions.MCPStockFields{Sku: new("B1")},
	}
	if _, err := actions.MCPUpdateInventoryItem(ctx, o.account.ID, update); err != nil {
		t.Fatalf("the item's own SKU or zero price rejected the update: %v", err)
	}
	for _, tc := range []struct {
		field string
		stock actions.MCPStockFields
	}{
		{"sku", actions.MCPStockFields{Sku: new("A1")}},
		{"purchase_price", actions.MCPStockFields{PurchasePrice: new(" ")}},
	} {
		update.MCPStockFields = tc.stock
		_, err := actions.MCPUpdateInventoryItem(ctx, o.account.ID, update)
		invalid, ok := errors.AsType[*web.InputError](err)
		if !ok || len(invalid.Fields) != 1 || invalid.Fields[0].Field != tc.field {
			t.Fatalf("update returned %v, want a single %s error", err, tc.field)
		}
	}
	o.guest.AssertDatabaseHas("inventory_items", db.Values{"id": id, "account_id": o.account.ID, "sku": "B1", "retail_price": "0", "purchase_price": "12.50"})
	o.guest.AssertDatabaseCount("inventory_items", 3)
}
