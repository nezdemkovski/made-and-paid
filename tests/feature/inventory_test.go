package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

type stockMove struct {
	ID            int64   `json:"id"`
	MovedOn       string  `json:"moved_on"`
	Quantity      string  `json:"quantity"`
	Price         string  `json:"price"`
	Currency      string  `json:"currency"`
	CurrencyPrice *string `json:"currency_price"`
	Margin        *string `json:"margin"`
	InvoiceID     *int64  `json:"invoice_id"`
	InvoiceNumber *string `json:"invoice_number"`
	ExpenseID     *int64  `json:"expense_id"`
	ExpenseNumber *string `json:"expense_number"`
	PrivateNote   *string `json:"private_note"`
}

type stockItem struct {
	ID            int64       `json:"id"`
	Name          string      `json:"name"`
	Kind          string      `json:"kind"`
	Sku           *string     `json:"sku"`
	Archived      bool        `json:"archived"`
	Quantity      *string     `json:"quantity"`
	BelowMinimum  bool        `json:"below_minimum"`
	SaleValue     *string     `json:"sale_value"`
	AverageCost   *string     `json:"average_cost"`
	PurchaseValue *string     `json:"purchase_value"`
	Margin        *string     `json:"margin"`
	MarginAmount  *string     `json:"margin_amount"`
	MinQuantity   *string     `json:"min_quantity"`
	PrivateNote   *string     `json:"private_note"`
	Moves         []stockMove `json:"moves"`
}

func stockItemForm(sku string, overrides map[string]any) map[string]any {
	form := map[string]any{
		"kind": "stock", "name": "Šroubek " + sku, "sku": sku, "unit_name": "ks",
		"quantity": "10", "purchase_price": "100", "retail_price": "200",
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func addStock(t *testing.T, client *laraveltest.Client, sku string, overrides map[string]any) stockItem {
	t.Helper()
	return submit(t, client, http.MethodPost, "/inventory-items", stockItemForm(sku, overrides)).AssertInertia("Inventory/Show").Prop[stockItem]("item")
}

func stockOf(client *laraveltest.Client, id int64) stockItem {
	return client.Get("/inventory-items/" + itoa(id)).AssertOK().AssertInertia("Inventory/Show").Prop[stockItem]("item")
}

func moveStock(t *testing.T, client *laraveltest.Client, id int64, fields map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client.From("/inventory-items/"+itoa(id)), http.MethodPost, "/inventory-items/"+itoa(id)+"/moves", fields)
}

func movedStock(t *testing.T, client *laraveltest.Client, id int64, fields map[string]any) stockItem {
	t.Helper()
	return moveStock(t, client, id, fields).AssertInertia("Inventory/Show").AssertFlash("toast.code", "INVENTORY_MOVE_CREATED").Prop[stockItem]("item")
}

func stockInvoice(t *testing.T, client *laraveltest.Client, form map[string]any) models.Invoice {
	t.Helper()
	submit(t, client, http.MethodPost, "/invoices", form).AssertRedirectContains("/invoices/")
	inv, err := model.Query[models.Invoice]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return inv
}

func lastMove(item stockItem) stockMove {
	return item.Moves[len(item.Moves)-1]
}

func str(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

func TestAStockItemsQuantityBecomesItsOpeningReceipt(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))

	client.Get("/inventory-items/create").AssertOK().AssertInertia("Inventory/Create").
		AssertProp("values.kind", "stock").AssertProp("values.local_currency", "CZK").AssertProp("values.suggest_for", "both").
		AssertProp("articleNumberTypes", []any{"ian", "ean", "isbn"}).AssertProp("suggestFors", []any{"invoices", "expenses", "both"}).
		AssertProp("supplyTypes", []any{"goods", "service"})
	item := addStock(t, client, "SR-1", nil)

	if item.Kind != "stock" || str(item.Quantity) != "10.000" || str(item.SaleValue) != "2000.00" || str(item.AverageCost) != "100.00" ||
		len(item.Moves) != 1 || item.Moves[0].Quantity != "10.000" || item.Moves[0].Price != "100.00000" || item.Moves[0].MovedOn != "2026-11-05" ||
		item.Moves[0].Currency != "CZK" {
		t.Fatalf("item: %+v", item)
	}
	client.AssertDatabaseHas("inventory_moves", db.Values{"account_id": account.ID, "inventory_item_id": item.ID, "opening": true})
	client.Get("/inventory-items/create?from="+itoa(item.ID)).AssertOK().
		AssertProp("values.name", item.Name).AssertProp("values.sku", "SR-1").AssertProp("values.quantity", nil)
}

func TestAStockItemNeedsItsSkuQuantityAndPricesAndKeepsTheSkuUnique(t *testing.T) {
	client, _ := ownerClient(t)
	form := client.From("/inventory-items/create")

	submit(t, form, http.MethodPost, "/inventory-items", map[string]any{"kind": "stock", "name": "Bez SKU"}).
		AssertInvalid("sku", "quantity", "purchase_price", "retail_price").AssertInertia("Inventory/Create")
	submit(t, client, http.MethodPost, "/inventory-items", map[string]any{"kind": "price_list", "name": "Konzultace", "retail_price": "900"}).
		AssertInertia("Inventory/Show").AssertProp("item.quantity", nil).AssertProp("item.sale_value", nil).AssertProp("item.average_cost", nil)
	submit(t, form, http.MethodPost, "/inventory-items", map[string]any{"kind": "stock", "name": "x", "retail_price": "x"}).AssertInvalid("retail_price")

	item := addStock(t, client, "SR-1", nil)
	submit(t, form, http.MethodPost, "/inventory-items", stockItemForm("SR-1", nil)).AssertInvalid("sku")
	path := "/inventory-items/" + itoa(item.ID)
	submit(t, client, http.MethodPatch, path, map[string]any{"sku": "SR-1", "name": "Přejmenovaný"}).
		AssertInertia("Inventory/Show").AssertProp("item.name", "Přejmenovaný").AssertFlash("toast.code", "INVENTORY_ITEM_SAVED")
	submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{"sku": nil}).AssertInvalid("sku")
	client.AssertDatabaseCount("inventory_items", 2)
	client.AssertDatabaseHas("inventory_items", db.Values{"id": item.ID, "sku": "SR-1"})
	addStock(t, stranger(client), "SR-1", nil)
}

func TestAnItemChangesOnlyTheFieldsSent(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SR-1", map[string]any{"min_quantity": "5", "private_note": "Sklad B"})
	path := "/inventory-items/" + itoa(item.ID)

	client.Get(path+"/edit").AssertOK().AssertInertia("Inventory/Edit").AssertProp("item.private_note", "Sklad B").
		AssertProp("supplyTypes", []any{"goods", "service"}).AssertProp("articleNumberTypes.1", "ean")
	submit(t, client, http.MethodPatch, path, map[string]any{"private_note": "Sklad C"}).
		AssertProp("item.private_note", "Sklad C").AssertProp("item.min_quantity", "5.000").AssertProp("item.retail_price", "200.00")
	submit(t, client, http.MethodPatch, path, map[string]any{"min_quantity": nil, "retail_prices": []any{map[string]any{"currency": "eur", "amount": "8"}, map[string]any{"currency": "CZK", "amount": "1"}}}).
		AssertProp("item.min_quantity", nil).AssertProp("item.private_note", "Sklad C").
		AssertProp("item.retail_prices", []any{map[string]any{"currency": "EUR", "amount": "8"}})
	submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{"retail_prices": []any{map[string]any{"currency": "XXX", "amount": "8"}}}).
		AssertInvalid("retail_prices.0.currency")
}

func TestTheWeightedAverageCostMarginsAndAMonthsOverview(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-02-10"))
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "0", "retail_price": "150"})
	movedStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2025-12-20", "quantity": "10", "price": "100"})
	movedStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2026-01-05", "quantity": "10", "price": "140"})
	after := movedStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-01-10", "quantity": "5", "price": "150"})

	if str(after.Quantity) != "15.000" || str(after.AverageCost) != "120.00" || str(after.PurchaseValue) != "1800.00" ||
		str(after.SaleValue) != "2250.00" || str(after.MarginAmount) != "30.00" || str(after.Margin) != "20.0" {
		t.Fatalf("valuation: %+v", after)
	}
	if len(after.Moves) != 3 || after.Moves[0].Quantity != "-5.000" || str(after.Moves[0].Margin) != "20.0" || after.Moves[2].Margin != nil {
		t.Fatalf("moves: %+v", after.Moves)
	}

	other := addStock(t, client, "SR-0", map[string]any{"quantity": "0"})
	movedStock(t, client, other.ID, map[string]any{"direction": "in", "moved_on": "2025-12-20", "quantity": "4", "price": "30"})
	movedStock(t, client, other.ID, map[string]any{"direction": "out", "moved_on": "2026-01-10", "quantity": "2", "price": "50"})

	client.Get("/inventory-moves?year=2026&month=1").AssertOK().AssertInertia("InventoryMoves/Index").
		AssertProp("overview.previous", map[string]any{"year": 2025, "month": 12}).
		AssertProp("overview.next", map[string]any{"year": 2026, "month": 2}).
		AssertProp("overview.years.0", 2010).AssertProp("overview.years.16", 2026).
		AssertPropCount("overview.items", 2).
		AssertProp("overview.items.0.inventory_item_id", other.ID).
		AssertProp("overview.items.0.count", 1).AssertProp("overview.items.0.issued", "-2.000").
		AssertProp("overview.items.0.margin", "40.0").
		AssertProp("overview.items.1.inventory_item_id", item.ID).
		AssertProp("overview.items.1.count", 2).
		AssertProp("overview.items.1.received", "10.000").AssertProp("overview.items.1.issued", "-5.000").
		AssertProp("overview.items.1.margin", "20.0").AssertProp("overview.items.1.moves.1.margin", "20.0")
	client.Get("/inventory-moves").AssertOK().AssertProp("overview.month", 2).AssertProp("overview.items", []any{})
	client.Get("/inventory-moves?month=13").AssertOK().AssertProp("overview.month", 2)
}

func TestStockIssuedWithoutAnyReceiptHasNoCost(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "0", "retail_price": "0", "allow_below_zero": true})

	after := movedStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-01-01", "quantity": "1.5", "price": "10"})

	if str(after.Quantity) != "-1.500" || after.AverageCost != nil || after.PurchaseValue != nil || after.Margin != nil || after.Moves[0].Margin != nil {
		t.Fatalf("valuation: %+v", after)
	}
	moveStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2026-01-01", "quantity": true}).AssertInvalid("quantity")
	moveStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2026-01-01", "quantity": "0"}).AssertInvalid("quantity")
	if got := stockOf(client, item.ID); len(got.Moves) != len(after.Moves) || str(got.Quantity) != "-1.500" {
		t.Fatalf("a refused receipt was kept: %+v", got)
	}
}

func TestStockCannotDropBelowZeroUnlessTheItemAllowsIt(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "3"})

	assertFlashedError(moveStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-01-01", "quantity": "5"}), "INVENTORY_BELOW_ZERO")
	if str(stockOf(client, item.ID).Quantity) != "3.000" {
		t.Fatal("the refused issue was kept")
	}

	path := "/inventory-items/" + itoa(item.ID)
	submit(t, client, http.MethodPatch, path, map[string]any{"allow_below_zero": true}).AssertInertia("Inventory/Show")
	after := movedStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-01-01", "quantity": "5"})
	if str(after.Quantity) != "-2.000" || lastMove(after).Price != "200.00000" {
		t.Fatalf("issue at the retail price: %+v", after)
	}
	assertFlashedError(submit(t, client.From(path+"/edit"), http.MethodPatch, path, map[string]any{"allow_below_zero": false}), "INVENTORY_BELOW_ZERO")
}

func TestAMoveInAnotherCurrencyIsValuedInTheLocalOneAndCanBeEditedCopiedAndDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "5"})

	moveStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2026-11-05", "quantity": "1", "currency": "EUR", "price": "5"}).
		AssertInvalid("native_price")
	moveStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2026-11-05", "quantity": "1", "currency": "EUR", "native_price": "125"}).
		AssertInvalid("price")
	after := movedStock(t, client, item.ID, map[string]any{"direction": "in", "moved_on": "2026-11-05", "quantity": "2", "currency": "eur",
		"price": "5", "native_price": "125", "private_note": "eur in"})
	eur := after.Moves[0]
	if eur.Price != "125.00000" || eur.Currency != "EUR" || str(eur.CurrencyPrice) != "5.00" || str(after.AverageCost) != "107.14" {
		t.Fatalf("eur move: %+v %s", eur, str(after.AverageCost))
	}

	client.Get("/inventory-moves/"+itoa(eur.ID)+"/edit").AssertOK().AssertInertia("InventoryMoves/Edit").
		AssertProp("values.direction", "in").AssertProp("values.moved_on", "2026-11-05").AssertProp("values.quantity", "2.000").
		AssertProp("values.purchase", map[string]any{"currency": "EUR", "price": "5.00", "native_price": "125.00000"}).
		AssertProp("values.retail", map[string]any{"currency": "CZK", "price": nil, "native_price": nil})
	client.Get("/inventory-items/"+itoa(item.ID)+"/moves/create?from="+itoa(eur.ID)).AssertOK().AssertInertia("InventoryMoves/Create").
		AssertProp("values.moved_on", "2026-11-05").AssertProp("values.quantity", "2.000").AssertProp("values.retail.price", "200.00")
	client.Get("/inventory-items/"+itoa(item.ID)+"/moves/create").AssertOK().
		AssertProp("values.quantity", nil).AssertProp("values.purchase.price", "100.00").AssertProp("values.retail.price", "200.00")

	updated := submit(t, client, http.MethodPut, "/inventory-moves/"+itoa(eur.ID), map[string]any{"direction": "in", "moved_on": "2026-11-05", "quantity": "3",
		"currency": "EUR", "price": "5", "native_price": "125"}).AssertInertia("Inventory/Show").Prop[stockItem]("item")
	if str(updated.Quantity) != "8.000" || updated.Moves[0].ID != eur.ID {
		t.Fatalf("updated: %+v", updated)
	}
	submit(t, client, http.MethodDelete, "/inventory-moves/"+itoa(eur.ID), nil).AssertInertia("Inventory/Show").AssertFlash("toast.code", "INVENTORY_MOVE_DELETED")
	if str(stockOf(client, item.ID).Quantity) != "5.000" {
		t.Fatal("the move was not deleted")
	}
}

func TestAPriceListItemHasNoMovesAndIsDeletedWhileAStockItemWithMovesIsArchived(t *testing.T) {
	client, _ := ownerClient(t)
	client.Get("/inventory-items/create?kind=price_list").AssertOK().AssertProp("values.kind", "price_list")
	service := submit(t, client, http.MethodPost, "/inventory-items", map[string]any{"kind": "price_list", "name": "Konzultace", "retail_price": "900"}).
		Prop[stockItem]("item")
	assertFlashedError(moveStock(t, client, service.ID, map[string]any{"direction": "in", "moved_on": "2026-01-01", "quantity": "1"}), "INVENTORY_NOT_STOCK")
	submit(t, client, http.MethodDelete, "/inventory-items/"+itoa(service.ID), nil).AssertInertia("Inventory/Index").AssertFlash("toast.code", "INVENTORY_ITEM_DELETED")
	client.AssertDatabaseMissing("inventory_items", db.Values{"id": service.ID})

	item := addStock(t, client, "SR-1", nil)
	path := "/inventory-items/" + itoa(item.ID)
	assertFlashedError(submit(t, client.From(path), http.MethodDelete, path, nil), "INVENTORY_ITEM_HAS_MOVES")
	submit(t, client.From(path), http.MethodPost, path+"/archive", nil).AssertInertia("Inventory/Show").AssertProp("item.archived", true)
	client.Get("/inventory-items").AssertOK().AssertProp("items.data", []any{}).AssertProp("counts.archived", 1)
	client.Get("/inventory-items?filter=archived").AssertOK().AssertProp("filter", "archived").AssertProp("items.data.0.id", item.ID)
	client.Get("/inventory-batches/create").AssertOK().AssertInertia("InventoryBatches/Create").AssertProp("items", []any{})
	submit(t, client.From(path), http.MethodDelete, path+"/archive", nil).AssertProp("item.archived", false)
}

func TestInventoryListAndDetailRoundFractionalStockToCents(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "FRAC", map[string]any{"quantity": "1.005", "retail_price": "1"})
	if str(item.SaleValue) != "1.01" {
		t.Fatal(str(item.SaleValue))
	}
	client.Get("/inventory-items").AssertOK().AssertProp("items.data.0.sale_value", "1.01")
}

func TestTheListFiltersSearchesAndCountsItems(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	low := addStock(t, client, "LOW-1", map[string]any{"name": "Matice", "quantity": "2", "min_quantity": "2"})
	addStock(t, client, "SR-1", map[string]any{"name": "Šroub", "quantity": "4", "article_number": "8594000000001"})
	submit(t, client, http.MethodPost, "/inventory-items", map[string]any{"kind": "price_list", "name": "Konzultace", "retail_price": "900"}).AssertInertia("Inventory/Show")
	movedStock(t, client, low.ID, map[string]any{"direction": "out", "moved_on": "2026-11-01", "quantity": "1"})

	page := client.Get("/inventory-items").AssertOK().AssertInertia("Inventory/Index").
		AssertProp("counts", map[string]any{"all": 3, "stock": 2, "price_list": 1, "low_quantity": 1, "move_in": 2, "move_out": 1, "archived": 0})
	items := page.Prop[[]stockItem]("items.data")
	if len(items) != 3 || items[0].Name != "Konzultace" || items[1].Name != "Matice" || !items[1].BelowMinimum || str(items[2].SaleValue) != "800.00" {
		t.Fatalf("items: %+v", items)
	}
	client.Get("/inventory-items?filter=low_quantity").AssertOK().AssertProp("items.data.0.name", "Matice").AssertPropCount("items.data", 1)
	client.Get("/inventory-items?filter=price_list").AssertOK().AssertProp("items.data.0.name", "Konzultace").AssertProp("items.data.0.sale_value", nil).AssertPropCount("items.data", 1)
	client.Get("/inventory-items?filter=move_out").AssertOK().AssertProp("items.data.0.name", "Matice").AssertPropCount("items.data", 1)
	client.Get("/inventory-items?q=85940").AssertOK().AssertProp("q", "85940").AssertProp("items.data.0.name", "Šroub").AssertPropCount("items.data", 1)
	client.Get("/inventory-items?q=s").AssertOK().AssertProp("items.data.2.name", "Šroub")
	client.TravelTo(day(t, "2026-12-20"))
	client.Get("/inventory-items").AssertOK().AssertProp("counts.move_in", 0).AssertProp("counts.move_out", 0)
}

func TestInventoryPagesKeepTheFilterAndSearchWithCountsForTheWholeCatalogue(t *testing.T) {
	client, account := ownerClient(t)
	catalogue := factories.InventoryItem.For(&account)
	services := client.CreateMany(41, catalogue, func(i *models.InventoryItem) { i.Name = "Hosting" })
	client.Create(catalogue, func(i *models.InventoryItem) { i.Name = "Development" })
	addStock(t, client, "HOST", map[string]any{"name": "Hosting"})

	first := client.Get("/inventory-items?filter=price_list&q=Host").AssertOK().
		AssertProp("counts.all", 43).AssertProp("counts.stock", 1).AssertProp("counts.price_list", 42).
		AssertProp("items.total", 41).AssertProp("items.data.39.id", services[39].ID).AssertPropCount("items.data", 40)
	next := first.Prop[string]("items.next_page_url")
	if !strings.Contains(next, "filter=price_list") || !strings.Contains(next, "q=Host") {
		t.Fatalf("the next inventory page lost its filters: %s", next)
	}
	client.Get(next).AssertOK().AssertProp("items.current_page", 2).AssertProp("items.data.0.id", services[40].ID).
		AssertPropCount("items.data", 1).AssertProp("counts.all", 43)
}

func TestSuggestionsFollowTheDocumentKindAndCurrency(t *testing.T) {
	client, account := ownerClient(t)
	submit(t, client, http.MethodPost, "/inventory-items", map[string]any{"kind": "price_list", "name": "Jen náklady", "retail_price": "10", "purchase_price": "4", "suggest_for": "expenses"}).
		AssertInertia("Inventory/Show")
	addStock(t, client, "SR-1", map[string]any{"name": "Šroub", "retail_prices": []any{map[string]any{"currency": "EUR", "amount": "8.5"}}})
	addStock(t, stranger(client), "SR-1", map[string]any{"name": "Cizí šroub"})
	suggest := func(q actions.InventorySuggestionQuery) []actions.InventorySuggestion {
		list, err := actions.InventorySuggestionsOf(client.Context(), account.ID, q)
		if err != nil {
			t.Fatal(err)
		}
		return list
	}

	if got := suggest(actions.InventorySuggestionQuery{Context: models.InventoryForInvoices, Q: "Jen"}); len(got) != 0 {
		t.Fatalf("an expense item suggested for invoices: %+v", got)
	}
	got := suggest(actions.InventorySuggestionQuery{Context: models.InventoryForExpenses, Q: "Jen"})
	if len(got) != 1 || got[0].UnitPrice.String() != "4.00" || got[0].TrackQuantity || got[0].Quantity != nil {
		t.Fatalf("for expenses: %+v", got)
	}
	got = suggest(actions.InventorySuggestionQuery{Context: models.InventoryForInvoices, Currency: "EUR"})
	if len(got) != 1 || got[0].UnitPrice.String() != "8.5" || !got[0].UnitPriceDefinedForCurrency || got[0].Quantity.String() != "10.000" {
		t.Fatalf("in euros: %+v", got)
	}
	if got = suggest(actions.InventorySuggestionQuery{Q: "%"}); len(got) != 0 {
		t.Fatalf("a percent sign matched every item: %+v", got)
	}
	got = suggest(actions.InventorySuggestionQuery{Currency: "USD", Q: "roub"})
	if len(got) != 1 || got[0].UnitPrice.String() != "200.00" || got[0].UnitPriceDefinedForCurrency {
		t.Fatalf("in dollars: %+v", got)
	}
}

func TestAnInvoiceLinePickedFromStockIssuesItAndFollowsTheInvoice(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "13", "retail_price": "250"})
	buyer := asseco(t, client)
	picked := func(quantity string) map[string]any {
		l := line("Šroubek", quantity, "250", "0")
		l["inventory_item_id"] = item.ID
		return l
	}

	inv := stockInvoice(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{picked("2"), line("Doprava", "1", "100", "0")}}))
	current := stockOf(client, item.ID)
	issueMove := lastMove(current)
	if str(current.Quantity) != "11.000" || issueMove.Quantity != "-2.000" || issueMove.Price != "250.00000" || issueMove.InvoiceID == nil ||
		*issueMove.InvoiceID != inv.ID || str(issueMove.InvoiceNumber) != *inv.Number || issueMove.MovedOn != "2026-11-02" {
		t.Fatalf("issue: %+v", current)
	}
	path := "/invoices/" + itoa(inv.ID)
	movePath := "/inventory-moves/" + itoa(issueMove.ID)
	assertFlashedError(submit(t, client.From(movePath+"/edit"), http.MethodPut, movePath, map[string]any{"direction": "out", "moved_on": "2026-11-02", "quantity": "1"}),
		"INVENTORY_MOVE_FROM_DOCUMENT")
	assertFlashedError(submit(t, client.From("/inventory-items/"+itoa(item.ID)), http.MethodDelete, movePath, nil), "INVENTORY_MOVE_FROM_DOCUMENT")

	submit(t, client, http.MethodPut, path, invoiceForm(buyer.ID, map[string]any{"lines": []any{picked("3")}}))
	current = stockOf(client, item.ID)
	if str(current.Quantity) != "10.000" || lastMove(current).ID != issueMove.ID || lastMove(current).Quantity != "-3.000" {
		t.Fatalf("edited: %+v", current)
	}

	submit(t, client, http.MethodDelete, path, nil)
	if str(stockOf(client, item.ID).Quantity) != "13.000" {
		t.Fatal("trashing the invoice did not return the stock")
	}
	submit(t, client, http.MethodPut, "/trashed-invoices/"+itoa(inv.ID), nil)
	if str(stockOf(client, item.ID).Quantity) != "10.000" {
		t.Fatal("restoring the invoice did not issue the stock again")
	}
	submit(t, client, http.MethodDelete, path, nil)
	submit(t, client, http.MethodDelete, "/trashed-invoices/"+itoa(inv.ID), nil)
	client.AssertDatabaseCount("inventory_moves", 1)
}

func TestOnlyIssuedInvoicesInTheAccountsOwnStockMoveIt(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "1"})
	buyer := asseco(t, client)
	picked := line("Šroubek", "2", "200", "0")
	picked["inventory_item_id"] = item.ID

	assertFlashedError(submit(t, client.From("/inventory-items/"+itoa(item.ID)), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"lines": []any{picked}})), "INVENTORY_BELOW_ZERO")
	client.AssertDatabaseCount("invoices", 0)

	stockInvoice(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{picked}, "draft": true}))
	stockInvoice(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{picked}, "document_type": "proforma"}))
	foreign := addStock(t, stranger(client), "SR-1", nil)
	other := line("Cizí", "1", "200", "0")
	other["inventory_item_id"] = foreign.ID
	stockInvoice(t, client, invoiceForm(buyer.ID, map[string]any{"lines": []any{other}}))

	client.AssertDatabaseCount("invoices", 3)
	client.AssertDatabaseCount("inventory_moves", 2)
	client.AssertDatabaseHas("inventory_moves", db.Values{"inventory_item_id": foreign.ID, "invoice_id": nil})
}

func expenseMove(item stockItem, expenseID int64) *stockMove {
	for _, m := range item.Moves {
		if m.ExpenseID != nil && *m.ExpenseID == expenseID {
			return &m
		}
	}
	return nil
}

func TestAnExpenseLinePickedFromStockReceivesItAndFollowsTheExpense(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SR-1", map[string]any{"quantity": "12", "purchase_price": "120"})
	supplier := asseco(t, client)
	picked := func(quantity, price, vat string) map[string]any {
		l := line("Šroubek", quantity, price, vat)
		l["inventory_item_id"] = item.ID
		return l
	}

	e := record(t, client, expenseForm(supplier.ID, map[string]any{"lines": []any{picked("2", "100", "0"), line("Doprava", "1", "100", "0")}}))
	current := stockOf(client, item.ID)
	receipt := expenseMove(current, e.ID)
	if receipt == nil || str(current.Quantity) != "14.000" || receipt.Quantity != "2.000" || receipt.Price != "100.00000" ||
		str(receipt.ExpenseNumber) != *e.Number || receipt.MovedOn != "2026-11-02" || receipt.InvoiceID != nil || str(current.AverageCost) != "117.14" {
		t.Fatalf("receipt: %+v %+v", current, receipt)
	}
	movePath := "/inventory-moves/" + itoa(receipt.ID)
	assertFlashedError(submit(t, client.From("/inventory-items/"+itoa(item.ID)), http.MethodDelete, movePath, nil), "INVENTORY_MOVE_FROM_DOCUMENT")

	path := "/expenses/" + itoa(e.ID)
	submit(t, client, http.MethodPut, path, expenseForm(supplier.ID, map[string]any{"vat_price_mode": "from_total_with_vat", "lines": []any{picked("3", "121", "21")}}))
	current = stockOf(client, item.ID)
	if edited := expenseMove(current, e.ID); str(current.Quantity) != "15.000" || edited == nil || edited.ID != receipt.ID || edited.Price != "100.00000" {
		t.Fatalf("edited: %+v", current)
	}

	submit(t, client, http.MethodDelete, path, nil)
	if str(stockOf(client, item.ID).Quantity) != "12.000" {
		t.Fatal("trashing the expense kept the stock it received")
	}
	submit(t, client, http.MethodPut, "/trashed-expenses/"+itoa(e.ID), nil)
	if str(stockOf(client, item.ID).Quantity) != "15.000" {
		t.Fatal("restoring the expense did not receive the stock again")
	}

	record(t, client, expenseForm(supplier.ID, map[string]any{"draft": true, "lines": []any{picked("5", "100", "0")}}))
	foreign := addStock(t, stranger(client), "SR-1", nil)
	other := line("Cizí", "1", "200", "0")
	other["inventory_item_id"] = foreign.ID
	record(t, client, expenseForm(supplier.ID, map[string]any{"lines": []any{other}}))
	client.AssertDatabaseCount("inventory_moves", 3)
	client.AssertDatabaseHas("inventory_moves", db.Values{"inventory_item_id": foreign.ID, "expense_id": nil})
}

func TestTheWholeBatchIsReceivedOrNothing(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-05"))
	a := addStock(t, client, "A", map[string]any{"quantity": "1"})
	b := addStock(t, client, "B", map[string]any{"quantity": "1"})
	batch := client.From("/inventory-batches/create")

	client.Get("/inventory-batches/create").AssertOK().AssertProp("movedOn", "2026-11-05").AssertProp("localCurrency", "CZK").AssertProp("items.1.id", b.ID)
	submit(t, batch, http.MethodPost, "/inventory-batches", map[string]any{"direction": "in", "moved_on": "2026-11-05", "private_note": "dodávka",
		"lines": []any{map[string]any{"inventory_item_id": a.ID, "quantity": "1"}, map[string]any{"inventory_item_id": b.ID, "quantity": "4", "price": "90"}}}).
		AssertInertia("InventoryMoves/Index").AssertFlash("toast.code", "INVENTORY_MOVES_CREATED")
	after := stockOf(client, b.ID)
	if str(after.Quantity) != "5.000" || after.Moves[0].Price != "90.00000" || str(after.Moves[0].PrivateNote) != "dodávka" {
		t.Fatalf("batch: %+v", after)
	}

	assertFlashedError(submit(t, batch, http.MethodPost, "/inventory-batches", map[string]any{"direction": "out", "moved_on": "2026-11-05",
		"lines": []any{map[string]any{"inventory_item_id": a.ID, "quantity": "1"}, map[string]any{"inventory_item_id": b.ID, "quantity": "6"}}}),
		"INVENTORY_BELOW_ZERO")
	if str(stockOf(client, a.ID).Quantity) != "2.000" {
		t.Fatal("part of a refused batch was kept")
	}
	submit(t, batch, http.MethodPost, "/inventory-batches", map[string]any{"direction": "in", "moved_on": "2026-11-05", "lines": []any{}}).AssertInvalid("lines")
}

func TestClearingTheInventoryArchivesWhatMovedAndDeletesTheRest(t *testing.T) {
	client, _ := ownerClient(t)
	moved := addStock(t, client, "A", nil)
	empty := addStock(t, client, "B", map[string]any{"quantity": "0"})
	submit(t, client, http.MethodPost, "/inventory-items", map[string]any{"kind": "price_list", "name": "Konzultace", "retail_price": "900"}).AssertInertia("Inventory/Show")
	foreign := addStock(t, stranger(client), "C", map[string]any{"quantity": "0"})

	submit(t, client, http.MethodDelete, "/price-list", nil).AssertInertia("Inventory/Index").AssertFlash("removed", map[string]any{"deleted": 1, "archived": 0})
	submit(t, client, http.MethodDelete, "/inventory", nil).AssertInertia("Inventory/Index").AssertFlash("removed", map[string]any{"deleted": 1, "archived": 1})

	client.AssertDatabaseMissing("inventory_items", db.Values{"id": empty.ID})
	client.AssertDatabaseHas("inventory_items", db.Values{"id": moved.ID})
	client.AssertDatabaseHas("inventory_items", db.Values{"id": foreign.ID, "archived_at": nil})
}

func TestAnotherAccountsInventoryIsNotFound(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SR-1", nil)
	other := stranger(client)
	path := "/inventory-items/" + itoa(item.ID)
	move := "/inventory-moves/" + itoa(item.Moves[0].ID)

	other.Get(path).AssertNotFound()
	other.Get(path + "/edit").AssertNotFound()
	other.Get("/inventory-items/create?from=" + itoa(item.ID)).AssertNotFound()
	submit(t, other, http.MethodPatch, path, map[string]any{"name": "x"}).AssertNotFound()
	submit(t, other, http.MethodDelete, path, nil).AssertNotFound()
	submit(t, other, http.MethodPost, path+"/archive", nil).AssertNotFound()
	other.Get(path + "/moves/create").AssertNotFound()
	submit(t, other, http.MethodPost, path+"/moves", map[string]any{"direction": "in", "moved_on": "2026-01-01", "quantity": "1"}).AssertNotFound()
	submit(t, other, http.MethodPost, "/inventory-batches", map[string]any{"direction": "in", "moved_on": "2026-01-01",
		"lines": []any{map[string]any{"inventory_item_id": item.ID, "quantity": "1"}}}).AssertNotFound()
	other.Get(move + "/edit").AssertNotFound()
	submit(t, other, http.MethodPut, move, map[string]any{"direction": "in", "moved_on": "2026-01-01", "quantity": "1"}).AssertNotFound()
	submit(t, other, http.MethodDelete, move, nil).AssertNotFound()
	other.Get("/inventory-items").AssertOK().AssertProp("items.data", []any{})
	other.Get("/inventory-moves").AssertOK().AssertProp("overview.items", []any{})
	other.Get("/inventory-batches/create").AssertOK().AssertProp("items", []any{})
	submit(t, other, http.MethodDelete, "/inventory", nil).AssertFlash("removed", map[string]any{"deleted": 0, "archived": 0})
	client.AssertDatabaseHas("inventory_items", db.Values{"id": item.ID, "archived_at": nil})
	client.AssertDatabaseCount("inventory_moves", 1)
}

func TestTheInventoryBelongsToTheInvoicesSection(t *testing.T) {
	client, account := ownerClient(t)
	item := addStock(t, client, "SR-1", nil)

	reader := joined(client, account, models.RoleRead)
	reader.Get("/inventory-items/" + itoa(item.ID)).AssertOK()
	submit(t, reader, http.MethodPost, "/inventory-items", stockItemForm("SR-2", nil)).AssertForbidden()
	client.AssertDatabaseMissing("inventory_items", db.Values{"sku": "SR-2"})

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionExpenses)))
	client.ActingAs(&user).Get("/inventory-items").AssertForbidden()
}

func TestForeignStockMovesUseTheLocalUnitPrice(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	item := addStock(t, client, "EUR-1", map[string]any{"quantity": "0"})
	form := func(quantity string) map[string]any {
		l := line("Stock", quantity, "33.33", "21")
		l["inventory_item_id"] = item.ID
		return map[string]any{"currency": "EUR", "exchange_rate": "24.495", "lines": []any{l}}
	}
	purchase := record(t, client, expenseForm(buyer.ID, form("4")))
	sale := stockInvoice(t, client, invoiceForm(buyer.ID, form("3")))
	current := stockOf(client, item.ID)
	receipt := expenseMove(current, purchase.ID)
	if receipt == nil || receipt.Price != "816.41835" || receipt.Quantity != "4.000" || str(current.Quantity) != "1.000" {
		t.Fatalf("receipt: %+v", current)
	}
	for _, m := range current.Moves {
		if m.InvoiceID != nil && *m.InvoiceID == sale.ID && m.Price == "816.41835" && m.Quantity == "-3.000" {
			return
		}
	}
	t.Fatalf("missing invoice move: %+v", current.Moves)
}

func TestStockMovesSuggestAnEditableLocalUnitPrice(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	item := addStock(t, client, "PRICE-EUR", map[string]any{"quantity": "2"})
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.51"}).AssertValid()
	create := "/inventory-items/" + itoa(item.ID) + "/moves/create"
	query := map[string]any{"price_currency": "EUR", "price_date": "2026-12-15", "unit_price": "5"}
	suggests := func(path string) {
		t.Helper()
		lookUpOnForm(client, path, "localPrice", query).AssertProp("localPrice.amount", "122.55").AssertProp("localPrice.currency", "EUR").AssertProp("localPrice.price", "5").AssertProp("localPrice.date", "2026-12-15")
	}
	for _, direction := range []string{"in", "out"} {
		suggests(create)
		form := map[string]any{"direction": direction, "moved_on": "2026-12-15", "quantity": "1", "currency": "EUR", "price": "5", "native_price": ""}
		before := stockOf(client, item.ID)
		moveStock(t, client, item.ID, form).AssertInvalid("native_price")
		if current := stockOf(client, item.ID); len(current.Moves) != len(before.Moves) || str(current.Quantity) != str(before.Quantity) {
			t.Fatalf("cleared local price changed stock on %s", direction)
		}
		form["native_price"] = "126.25"
		saved := movedStock(t, client, item.ID, form)
		if saved.Moves[0].Price != "126.25000" {
			t.Fatalf("override %+v", saved.Moves[0])
		}
		movePath := "/inventory-moves/" + itoa(saved.Moves[0].ID)
		edit := movePath + "/edit"
		suggests(edit)
		form["native_price"] = nil
		submit(t, client.From(edit), http.MethodPatch, movePath, form).AssertInvalid("native_price")
		if current := stockOf(client, item.ID); current.Moves[0].Price != "126.25000" || str(current.Moves[0].CurrencyPrice) != "5.00" {
			t.Fatalf("cleared local price overwrote %s move: %+v", direction, current.Moves[0])
		}
	}
	query["price_currency"] = "USD"
	query["price_date"] = "2027-01-01"
	lookUpOnForm(client, create, "localPrice", query).AssertProp("localPrice.amount", nil)
}

func TestMonthlyMarginWeightsSalesByRevenue(t *testing.T) {
	c, _ := ownerClient(t)
	c.TravelTo(day(t, "2026-12-15"))
	item := addStock(t, c, "MARGINS", map[string]any{"quantity": "0"})
	move := func(direction, quantity, price string) {
		movedStock(t, c, item.ID, map[string]any{"direction": direction, "moved_on": "2026-12-15", "quantity": quantity, "price": price})
	}
	move("in", "2", "1")
	move("out", "1", "3")
	move("out", "1", "1")
	c.Get("/inventory-moves").AssertOK().AssertProp("overview.items.0.margin", "50.0")
	move("in", "3", "1")
	move("out", "2", "3")
	move("out", "1", "1")
	c.Get("/inventory-moves").AssertOK().AssertProp("overview.items.0.margin", "54.5")
}

func TestStockImportAndForeignMovementsPreserveUnitPrices(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "JP")
	client.TravelTo(day(t, "2026-11-05"))
	importCsv(client, "/inventory-imports/create", "/inventory-imports", "comma",
		"name,sku,quantity,native_purchase_price,native_retail_price\nStock,PREC,2,100.125,120.50\n").AssertRedirect("/inventory-items")
	row := client.Get("/inventory-items").AssertOK().AssertProp("items.data.0.sale_value", "241").Prop[stockItem]("items.data.0")
	after := movedStock(t, client, row.ID, map[string]any{"direction": "in", "moved_on": "2026-11-05", "quantity": "1", "currency": "KWD", "price": "0.307", "native_price": "150.255"})
	if str(after.Moves[0].CurrencyPrice) != "0.307" || str(after.PurchaseValue) != "351" {
		t.Fatalf("foreign move %v, value %v", str(after.Moves[0].CurrencyPrice), str(after.PurchaseValue))
	}
	assertContains(t, string(client.Get("/inventory-export").AssertOK().Body), "100.125,120.5")
	res := importCsv(client, "/inventory-imports/create", "/inventory-imports", "comma", "sku,native_retail_price\nPREC,2.123456\n")
	assertFlashedError(res, "IMPORT_INVALID")
	client.AssertDatabaseHas("inventory_items", db.Values{"sku": "PREC", "retail_price": "120.5"})
}

func TestStockListAndMovementValuationAgreeAfterFractionalIssue(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SIGNED", map[string]any{"quantity": "2.125", "retail_price": "3.50"})
	detail := movedStock(t, client, item.ID, map[string]any{"direction": "out", "moved_on": "2026-12-03", "quantity": "0.375"})
	if str(detail.Quantity) != "1.750" || str(detail.SaleValue) != "6.13" {
		t.Fatalf("detail quantity %s value %s", str(detail.Quantity), str(detail.SaleValue))
	}
	client.Get("/inventory-items").AssertOK().AssertProp("items.data.0.quantity", str(detail.Quantity)).AssertProp("items.data.0.sale_value", str(detail.SaleValue))
}

func TestAllocatedFreightChangesStockCostWithoutChangingTheSupplierBill(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "FRT", map[string]any{"quantity": "2"})
	supplier := asseco(t, client)
	l := line("Stock", "1", "130", "0")
	l["inventory_item_id"], l["acquisition_cost"] = item.ID, "30"
	form := expenseForm(supplier.ID, map[string]any{"lines": []any{l, line("Freight", "1", "30", "0")}})
	expense := recorded(t, client, form).AssertProp("expense.total", "160.00").Prop[expenseView]("expense")
	if got := str(stockOf(client, item.ID).AverageCost); got != "120.00" {
		t.Fatal(got)
	}
	l["acquisition_cost"] = "15"
	submit(t, client, http.MethodPut, "/expenses/"+itoa(expense.ID), form)
	if got := str(stockOf(client, item.ID).PurchaseValue); got != "345.00" {
		t.Fatal(got)
	}
}

func TestStocktakeUsesDeclaredNetProceedsWithoutOverwritingCostOrRetail(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "NET", map[string]any{"quantity": "2", "retail_price": "90", "net_realizable_price": "85"})
	movedStock(t, client, item.ID, map[string]any{"direction": "in", "quantity": "1", "price": "130", "moved_on": "2026-01-01"})
	movedStock(t, client, item.ID, map[string]any{"direction": "out", "quantity": "1", "price": "90", "moved_on": "2026-01-02"})
	path := "/inventory-items/" + itoa(item.ID)
	client.Get(path).AssertInertia("Inventory/Show").AssertProp("item.purchase_value", "220.00").AssertProp("item.sale_value", "180.00").AssertProp("item.stocktake_value", "170.00")
	submit(t, client, http.MethodPatch, path, map[string]any{"net_realizable_price": "125"}).AssertProp("item.stocktake_value", "220.00")
	submit(t, client, http.MethodPatch, path, map[string]any{"net_realizable_price": nil}).AssertProp("item.stocktake_value", nil)
}
