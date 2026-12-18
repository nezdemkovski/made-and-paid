package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type invAPISession struct {
	apiOwner
	api  *laraveltest.Client
	base string
}

func newInvAPISession(t *testing.T) invAPISession {
	t.Helper()
	o := newAPIOwner(t)
	o.guest.TravelTo(day(t, "2026-12-03"))
	token := accessToken(t, o.guest, issueCredential(t, o.web, "Sklad"))
	return invAPISession{apiOwner: o, api: o.guest.WithToken(token), base: "/api/accounts/" + itoa(o.account.ID)}
}

func (s invAPISession) memberAPI(t *testing.T, role models.Role, sections ...models.Section) *laraveltest.Client {
	t.Helper()
	member := s.guest.Create(factories.User)
	s.guest.Create(factories.Invitation.For(&s.account).State(factories.Member(member, role), onlySections(sections...)))
	return s.guest.WithToken(accessToken(t, s.guest, issueCredential(t, s.guest.ActingAs(&member), "Člen")))
}

func invAPIInvalid(res *webtest.Response, fields ...string) *webtest.Response {
	res.AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED")
	for _, f := range fields {
		res.AssertJSONPathWhere[[]any]("errors."+f, func(m []any) bool { return len(m) > 0 })
	}
	return res
}

func invCreatedID(res *webtest.Response) int64 {
	return int64(res.JSON[struct {
		ID int64 `json:"id"`
	}]().ID)
}

func TestTheAPICreatesListsAndChangesInventoryItems(t *testing.T) {
	s := newInvAPISession(t)
	items := s.base + "/inventory-items"

	stock := s.api.PostJSON(items, stockItemForm("SR-1", map[string]any{"min_quantity": "12", "article_number": "8590000000001"})).
		AssertStatus(http.StatusCreated).AssertJSONPath("kind", "stock").AssertJSONPath("sku", "SR-1").
		AssertJSONPath("quantity", "10.000").AssertJSONPath("sale_value", "2000.00").AssertJSONPath("average_cost", "100.00").
		AssertJSONPath("below_minimum", true).AssertJSONCount("moves", 1)
	stockID := invCreatedID(stock)
	price := invCreatedID(s.api.PostJSON(items, map[string]any{"kind": "price_list", "name": "Montáž", "retail_price": "500"}).
		AssertStatus(http.StatusCreated).AssertJSONPath("quantity", nil))

	invAPIInvalid(s.api.PostJSON(items, map[string]any{"kind": "stock", "name": ""}), "name", "sku", "quantity", "purchase_price", "retail_price")
	invAPIInvalid(s.api.PostJSON(items, stockItemForm("SR-1", nil)), "sku")

	s.api.Get(items).AssertOK().AssertJSONPath("total", float64(2)).AssertJSONPath("per_page", float64(40)).
		AssertJSONPath("data.0.name", "Montáž").AssertJSONPath("data.1.id", float64(stockID))
	s.api.Get(items+"?filter=low_quantity").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(stockID))
	s.api.Get(items+"?filter=price_list").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(price))
	s.api.Get(items+"?sku=SR-1").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(stockID))
	s.api.Get(items+"?article_number=8590000000001").AssertOK().AssertJSONPath("total", float64(1))
	s.api.Get(items+"?q=mont").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(price))
	s.api.Get(items+"?since=2026-12-04T00:00:00Z").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(items+"?updated_since=2026-12-02T00:00:00Z&q=mont").AssertOK().AssertJSONPath("total", float64(1)).
		AssertJSONPathWhere[string]("first_page_url", func(u string) bool { return u != "" })

	item := items + "/" + itoa(stockID)
	s.api.Get(item).AssertOK().AssertJSONPath("name", "Šroubek SR-1").AssertJSONPath("min_quantity", "12.000")
	s.api.PatchJSON(item, map[string]any{"name": "Šroub", "min_quantity": nil}).AssertOK().
		AssertJSONPath("name", "Šroub").AssertJSONPath("min_quantity", nil).AssertJSONPath("retail_price", "200.00").AssertJSONPath("below_minimum", false)
	invAPIInvalid(s.api.PatchJSON(item, map[string]any{"name": ""}), "name")

	assertAPIError(s.api.Delete(item), http.StatusConflict, "INVENTORY_ITEM_HAS_MOVES")
	s.api.Post(item+"/archive", nil).AssertOK().AssertJSONPath("archived", true)
	s.api.Get(items).AssertOK().AssertJSONPath("total", float64(1))
	s.api.Get(items+"?filter=archived").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(stockID))
	s.api.Delete(item+"/archive").AssertOK().AssertJSONPath("archived", false)

	s.api.Delete(items + "/" + itoa(price)).AssertNoContent()
	s.guest.AssertDatabaseMissing("inventory_items", db.Values{"id": price})
	assertAPIError(s.api.Get(items+"/"+itoa(price)), http.StatusNotFound, "INVENTORY_ITEM_NOT_FOUND")
}

func TestTheAPIPagesAndFiltersInventoryItems(t *testing.T) {
	s := newInvAPISession(t)
	items := s.base + "/inventory-items"
	n := 0
	s.guest.CreateMany(42, factories.InventoryItem.For(&s.account), func(i *models.InventoryItem) {
		sku, article := fmt.Sprintf("P-%02d", n), fmt.Sprintf("85900000%05d", n)
		i.Name, i.Sku, i.ArticleNumber = fmt.Sprintf("Položka %02d", n), &sku, &article
		n++
	})

	s.api.Get(items).AssertOK().AssertJSONPath("total", float64(42)).AssertJSONCount("data", 40).
		AssertJSONPath("data.0.name", "Položka 00").AssertJSONPath("data.39.name", "Položka 39")
	s.api.Get(items+"?q=Polo&page=2").AssertOK().AssertJSONPath("total", float64(42)).AssertJSONPath("current_page", float64(2)).
		AssertJSONCount("data", 2).AssertJSONPath("data.0.name", "Položka 40").AssertJSONPath("data.1.sku", "P-41").
		AssertJSONPathWhere[string]("prev_page_url", func(u string) bool { return strings.Contains(u, "q=Polo") })
	s.api.Get(items+"?sku=P-07").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.name", "Položka 07")
	s.api.Get(items+"?article_number=8590000000012").AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.sku", "P-12")
	s.api.Get(items+"?sku=P-07&article_number=8590000000012").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(items+"?since=2026-12-03T00:00:00Z&page=2").AssertOK().AssertJSONPath("total", float64(42)).AssertJSONCount("data", 2)
	s.api.Get(items+"?since=2026-12-04T00:00:00Z").AssertOK().AssertJSONPath("total", float64(0)).AssertJSONCount("data", 0)
	s.api.Get(items+"?filter=stock").AssertOK().AssertJSONPath("total", float64(0))
}

func TestTheAPIMovesStock(t *testing.T) {
	s := newInvAPISession(t)
	stockID := invCreatedID(s.api.PostJSON(s.base+"/inventory-items", stockItemForm("SR-1", nil)).AssertStatus(http.StatusCreated))
	other := invCreatedID(s.api.PostJSON(s.base+"/inventory-items", stockItemForm("SR-2", nil)).AssertStatus(http.StatusCreated))
	moves, item := s.base+"/inventory-moves", s.base+"/inventory-items/"+itoa(stockID)

	out := s.api.PostJSON(item+"/moves", map[string]any{"direction": "out", "moved_on": "2026-12-01", "quantity": "4", "price": "250", "private_note": "Eshop"}).
		AssertStatus(http.StatusCreated).AssertJSONPath("inventory_item_id", float64(stockID)).
		AssertJSONPath("quantity", "-4.000").AssertJSONPath("price", "250.00000").AssertJSONPath("currency", "CZK").AssertJSONPath("private_note", "Eshop")
	outID := invCreatedID(out)
	s.api.Get(item).AssertOK().AssertJSONPath("quantity", "6.000")

	invAPIInvalid(s.api.PostJSON(item+"/moves", map[string]any{"direction": "sideways", "quantity": "0"}), "direction", "moved_on", "quantity")
	assertAPIError(s.api.PostJSON(item+"/moves", map[string]any{"direction": "out", "moved_on": "2026-12-02", "quantity": "7"}), http.StatusBadRequest, "INVENTORY_BELOW_ZERO")
	assertAPIError(s.api.PostJSON(item+"/moves", map[string]any{"direction": "in", "moved_on": "2026-12-02", "quantity": "1", "currency": "EUR"}), http.StatusBadRequest, "INVENTORY_PRICE_REQUIRED").
		AssertJSONPathWhere[[]any]("errors.price", func(m []any) bool { return len(m) > 0 })
	s.guest.AssertDatabaseCount("inventory_moves", 3)

	s.api.Get(moves).AssertOK().AssertJSONPath("total", float64(3)).AssertJSONPath("data.2.id", float64(outID))
	s.api.Get(moves+"?inventory_item_id="+itoa(other)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.inventory_item_id", float64(other))
	s.api.Get(moves+"?year=2026&month=12").AssertOK().AssertJSONPath("total", float64(3))
	s.api.Get(moves+"?year=2026&month=11").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(moves+"?until=2026-12-02T00:00:00Z").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(moves+"?since=2026-12-02T00:00:00Z&updated_since=2026-12-02T00:00:00Z").AssertOK().AssertJSONPath("total", float64(3))

	move := moves + "/" + itoa(outID)
	s.api.Get(move).AssertOK().AssertJSONPath("quantity", "-4.000")
	s.api.PatchJSON(move, map[string]any{"moved_on": "2026-12-02", "quantity": "5"}).AssertOK().
		AssertJSONPath("quantity", "-5.000").AssertJSONPath("moved_on", "2026-12-02").AssertJSONPath("price", "250.00000").AssertJSONPath("private_note", "Eshop")
	invAPIInvalid(s.api.PatchJSON(move, map[string]any{"direction": "sideways", "quantity": "0"}), "direction", "quantity")
	assertAPIError(s.api.PatchJSON(move, map[string]any{"quantity": "11"}), http.StatusBadRequest, "INVENTORY_BELOW_ZERO")
	s.api.Get(item).AssertOK().AssertJSONPath("quantity", "5.000")
	s.api.Delete(move).AssertNoContent()
	s.api.Get(item).AssertOK().AssertJSONPath("quantity", "10.000")
	assertAPIError(s.api.Get(move), http.StatusNotFound, "INVENTORY_MOVE_NOT_FOUND")

	price := invCreatedID(s.api.PostJSON(s.base+"/inventory-items", map[string]any{"kind": "price_list", "name": "Montáž", "retail_price": "500"}).AssertStatus(http.StatusCreated))
	assertAPIError(s.api.PostJSON(s.base+"/inventory-items/"+itoa(price)+"/moves", map[string]any{"direction": "in", "moved_on": "2026-12-02", "quantity": "1"}),
		http.StatusBadRequest, "INVENTORY_NOT_STOCK")
}

func TestAMoveMadeByAnInvoiceIsNotChangedThroughTheAPI(t *testing.T) {
	s := newInvAPISession(t)
	stockID := invCreatedID(s.api.PostJSON(s.base+"/inventory-items", stockItemForm("SR-1", nil)).AssertStatus(http.StatusCreated))
	invoice := s.guest.Create(factories.Invoice.For(&s.account))
	opening := s.api.Get(s.base + "/inventory-moves").JSON[struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data[0].ID
	if _, err := db.Table("inventory_moves").WhereEq("id", opening).Update(s.guest.Context(), db.Values{"invoice_id": invoice.ID}); err != nil {
		t.Fatal(err)
	}
	move := s.base + "/inventory-moves/" + itoa(opening)
	assertAPIError(s.api.PatchJSON(move, map[string]any{"quantity": "3"}), http.StatusBadRequest, "INVENTORY_MOVE_FROM_DOCUMENT")
	assertAPIError(s.api.Delete(move), http.StatusBadRequest, "INVENTORY_MOVE_FROM_DOCUMENT")
	s.api.Get(s.base+"/inventory-items/"+itoa(stockID)).AssertOK().AssertJSONPath("quantity", "10.000")
}

func TestTheAPIServesNoOtherAccountsInventory(t *testing.T) {
	s := newInvAPISession(t)
	owner, _ := strangerWithAccount(s.guest.NewBrowser())
	theirs := addStock(t, owner, "CZ-1", map[string]any{"name": "Cizí zboží", "quantity": "3", "purchase_price": "10"})
	theirMove := lastMove(theirs).ID
	item, move := s.base+"/inventory-items/"+itoa(theirs.ID), s.base+"/inventory-moves/"+itoa(theirMove)

	s.api.Get(s.base+"/inventory-items?filter=stock").AssertOK().AssertJSONPath("total", float64(0))
	s.api.Get(s.base+"/inventory-moves?inventory_item_id="+itoa(theirs.ID)).AssertOK().AssertJSONPath("total", float64(0))
	assertAPIError(s.api.Get(item), http.StatusNotFound, "INVENTORY_ITEM_NOT_FOUND")
	assertAPIError(s.api.PatchJSON(item, map[string]any{"name": "Moje"}), http.StatusNotFound, "INVENTORY_ITEM_NOT_FOUND")
	assertAPIError(s.api.Post(item+"/archive", nil), http.StatusNotFound, "INVENTORY_ITEM_NOT_FOUND")
	assertAPIError(s.api.PostJSON(item+"/moves", map[string]any{"direction": "out", "moved_on": "2026-12-02", "quantity": "1"}), http.StatusNotFound, "INVENTORY_ITEM_NOT_FOUND")
	assertAPIError(s.api.Delete(item), http.StatusNotFound, "INVENTORY_ITEM_NOT_FOUND")
	assertAPIError(s.api.Get(move), http.StatusNotFound, "INVENTORY_MOVE_NOT_FOUND")
	assertAPIError(s.api.PatchJSON(move, map[string]any{"direction": "in", "moved_on": "2026-12-02", "quantity": "9"}), http.StatusNotFound, "INVENTORY_MOVE_NOT_FOUND")
	assertAPIError(s.api.Delete(move), http.StatusNotFound, "INVENTORY_MOVE_NOT_FOUND")

	s.guest.AssertDatabaseHas("inventory_items", db.Values{"id": theirs.ID, "name": "Cizí zboží", "archived_at": nil})
	stock := stockOf(owner, theirs.ID)
	if str(stock.Quantity) != "3.000" || len(stock.Moves) != 1 || lastMove(stock).ID != theirMove {
		t.Fatalf("foreign request changed stock: %+v", stock)
	}
}

func TestTheAPIInventoryNeedsTheInvoicesSection(t *testing.T) {
	s := newInvAPISession(t)
	stockID := invCreatedID(s.api.PostJSON(s.base+"/inventory-items", stockItemForm("SR-1", nil)).AssertStatus(http.StatusCreated))
	item := s.base + "/inventory-items/" + itoa(stockID)

	outsider := s.memberAPI(t, models.RoleWrite, models.SectionExpenses)
	assertAPIError(outsider.Get(s.base+"/inventory-items"), http.StatusForbidden, "FORBIDDEN")
	assertAPIError(outsider.Get(s.base+"/inventory-moves"), http.StatusForbidden, "FORBIDDEN")
	assertAPIError(outsider.PatchJSON(item, map[string]any{"name": "Cizí"}), http.StatusForbidden, "FORBIDDEN")

	reader := s.memberAPI(t, models.RoleRead, models.SectionInvoices)
	reader.Get(item).AssertOK()
	assertAPIError(reader.Post(item+"/archive", nil), http.StatusForbidden, "FORBIDDEN")
	assertAPIError(reader.PostJSON(item+"/moves", map[string]any{"direction": "in", "moved_on": "2026-12-02", "quantity": "1"}), http.StatusForbidden, "FORBIDDEN")

	s.guest.AssertDatabaseHas("inventory_items", db.Values{"id": stockID, "name": "Šroubek SR-1", "archived_at": nil})
	s.guest.AssertDatabaseCount("inventory_moves", 1)
}

func TestTheAPIProtectsMoveDirectionAndUnmovedItems(t *testing.T) {
	s := newInvAPISession(t)
	items := s.base + "/inventory-items"
	id := invCreatedID(s.api.PostJSON(items, stockItemForm("NEW", map[string]any{"quantity": "0"})).AssertCreated())
	path := items + "/" + itoa(id)
	assertAPIError(s.api.Post(path+"/archive", nil), http.StatusForbidden, "INVENTORY_ITEM_NO_MOVES")
	s.api.Get(path).AssertJSONPath("archived", false)
	id = invCreatedID(s.api.PostJSON(items, stockItemForm("OLD", nil)).AssertCreated())
	path = items + "/" + itoa(id)
	out := invCreatedID(s.api.PostJSON(path+"/moves", map[string]any{"direction": "out", "moved_on": "2026-12-01", "quantity": "4", "price": "250"}).AssertCreated())
	move := s.base + "/inventory-moves/" + itoa(out)
	assertAPIError(s.api.PatchJSON(move, map[string]any{"direction": "in", "quantity": "5"}), http.StatusUnprocessableEntity, "INVENTORY_MOVE_DIRECTION_FIXED")
	s.api.Get(move).AssertJSONPath("quantity", "-4.000")
	s.api.Get(path).AssertJSONPath("quantity", "6.000")
}

func TestStockValuationRoundsOnceInTheCompanyCurrency(t *testing.T) {
	for _, tc := range []struct{ country, purchase, retail, average, purchaseValue, sale, margin string }{
		{"KW", "0.107", "0.307", "0.107", "0.161", "0.461", "0.200"},
		{"JP", "101", "125", "101", "152", "188", "24"},
		{"CZ", "15.625", "21.125", "15.63", "23.44", "31.69", "5.50"},
	} {
		t.Run(tc.country, func(t *testing.T) {
			s := newInvAPISession(t)
			companyIn(t, s.web, s.account, tc.country)
			path := s.base + "/inventory-items"
			form := stockItemForm("PREC", map[string]any{"quantity": "1.5", "purchase_price": tc.purchase, "retail_price": tc.retail})
			created := s.api.PostJSON(path, form).AssertCreated().AssertJSONPath("purchase_price", tc.purchase).
				AssertJSONPath("retail_price", tc.retail).AssertJSONPath("average_cost", tc.average).
				AssertJSONPath("purchase_value", tc.purchaseValue).AssertJSONPath("sale_value", tc.sale).AssertJSONPath("margin_amount", tc.margin)
			s.api.Get(path).AssertOK().AssertJSONPath("data.0.sale_value", tc.sale)
			s.web.Get("/inventory-items").AssertOK().AssertProp("items.data.0.sale_value", tc.sale)
			item := path + "/" + itoa(invCreatedID(created))
			invAPIInvalid(s.api.PatchJSON(item, map[string]any{"retail_price": "1.123456"}), "retail_price")
			invAPIInvalid(s.api.PatchJSON(item, map[string]any{"purchase_price": "100000000000"}), "purchase_price")
			invAPIInvalid(s.api.PostJSON(item+"/moves", map[string]any{"direction": "in", "quantity": "1", "moved_on": "2026-12-01", "price": "0.123456"}), "price")
			s.api.Get(item).AssertOK().AssertJSONPath("retail_price", tc.retail)
		})
	}
}
