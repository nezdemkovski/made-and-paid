package actions

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax/decimal"
	"app/support/tax/inventory"
)

var (
	errInventoryNoMoves      = apierr.New(http.StatusForbidden, "INVENTORY_ITEM_NO_MOVES", "Only items with stock moves can be archived")
	ErrInventoryItemNotFound = apierr.NotFound("INVENTORY_ITEM_NOT_FOUND", "Inventory item not found")
	errInventoryNotStock     = apierr.BadRequest("INVENTORY_NOT_STOCK", "A price-list item has no stock moves")
	errInventoryHasMoves     = apierr.Conflict("INVENTORY_ITEM_HAS_MOVES", "The item has stock moves; archive it instead")
)

const (
	recentMoveDays    = 30
	inventoryMinQuery = 2
)

type InventoryItemView struct {
	models.InventoryItem
	Archived     bool             `json:"archived"`
	Quantity     *numeric.Decimal `json:"quantity"`
	BelowMinimum bool             `json:"below_minimum"`
	SaleValue    *numeric.Decimal `json:"sale_value"`
}

type InventoryItemDetail struct {
	InventoryItemView
	AverageCost    *numeric.Decimal    `json:"average_cost"`
	StocktakeValue *numeric.Decimal    `json:"stocktake_value"`
	PurchaseValue  *numeric.Decimal    `json:"purchase_value"`
	Margin         *numeric.Decimal    `json:"margin"`
	MarginAmount   *numeric.Decimal    `json:"margin_amount"`
	Moves          []InventoryMoveView `json:"moves"`
}

type InventoryMoveView struct {
	models.InventoryMove
	Margin        *numeric.Decimal `json:"margin"`
	InvoiceNumber *string          `json:"invoice_number"`
	ExpenseNumber *string          `json:"expense_number"`
}

type InventoryCounts struct {
	All         int `json:"all"`
	Stock       int `json:"stock"`
	PriceList   int `json:"price_list"`
	LowQuantity int `json:"low_quantity"`
	MoveIn      int `json:"move_in"`
	MoveOut     int `json:"move_out"`
	Archived    int `json:"archived"`
}

type InventoryFilters struct {
	Filter models.InventoryFilter `json:"filter,omitempty"`
	Q      string                 `json:"q,omitempty"`
}

type InventoryRemoved struct {
	Deleted  int `json:"deleted"`
	Archived int `json:"archived"`
}

type InventoryItemForm struct {
	Kind               models.InventoryItemKind   `json:"kind"`
	Name               string                     `json:"name"`
	Quantity           *numeric.Decimal           `json:"quantity,omitempty"`
	Sku                *string                    `json:"sku,omitempty"`
	ArticleNumberType  models.ArticleNumberType   `json:"article_number_type,omitempty"`
	ArticleNumber      *string                    `json:"article_number,omitempty"`
	SuggestFor         models.InventorySuggestFor `json:"suggest_for,omitempty"`
	UnitName           *string                    `json:"unit_name,omitempty"`
	MinQuantity        *numeric.Decimal           `json:"min_quantity,omitempty"`
	MaxQuantity        *numeric.Decimal           `json:"max_quantity,omitempty"`
	AllowBelowZero     bool                       `json:"allow_below_zero,omitempty"`
	NetRealizablePrice *numeric.Decimal           `json:"net_realizable_price,omitempty"`
	PurchasePrice      *numeric.Decimal           `json:"purchase_price,omitempty"`
	RetailPrice        *numeric.Decimal           `json:"retail_price"`
	RetailPrices       []models.RetailPrice       `json:"retail_prices,omitempty"`
	SupplyType         models.SupplyType          `json:"supply_type,omitempty"`
	PrivateNote        *string                    `json:"private_note,omitempty"`
}

func (f *InventoryItemForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, f.RulesFor(models.CurrentAccountID(r))...), nil
}

func (f *InventoryItemForm) RulesFor(accountID int64) []validation.FieldRules {
	stock := f.Kind == models.InventoryStock
	return []validation.FieldRules{
		rule.Field(&f.Kind, rule.Required, rule.In(models.InventoryItemKinds...)),
		rule.Field(&f.Name, rule.Required, rule.Max(1000)),
		rule.Field(&f.Quantity, rule.When(stock, rule.Required)),
		rule.Field(&f.Sku, rule.When(stock, rule.Required), rule.Max(255), uniqueSku(accountID, 0)),
		rule.Field(&f.ArticleNumberType, rule.In(models.ArticleNumberTypes...)),
		rule.Field(&f.ArticleNumber, rule.Max(255)),
		rule.Field(&f.SuggestFor, rule.In(models.InventorySuggestFors...)),
		rule.Field(&f.UnitName, rule.Max(50)),
		rule.Field(&f.NetRealizablePrice, rule.Min(0), models.InventoryPrice{}),
		rule.Field(&f.PurchasePrice, rule.When(stock, rule.Required), models.InventoryPrice{}),
		rule.Field(&f.RetailPrice, rule.Required, models.InventoryPrice{}),
		rule.Field(&f.RetailPrices, rule.Max(20)),
		rule.Field(&f.SupplyType, rule.In(models.SupplyTypes...)),
		rule.Field(&f.PrivateNote, rule.Max(5000)),
	}
}

type InventoryItemChanges struct {
	Name               validation.Sometimes[string]                     `json:"name,omitzero"`
	Sku                validation.Sometimes[*string]                    `json:"sku,omitzero"`
	ArticleNumberType  validation.Sometimes[models.ArticleNumberType]   `json:"article_number_type,omitzero"`
	ArticleNumber      validation.Sometimes[*string]                    `json:"article_number,omitzero"`
	SuggestFor         validation.Sometimes[models.InventorySuggestFor] `json:"suggest_for,omitzero"`
	UnitName           validation.Sometimes[*string]                    `json:"unit_name,omitzero"`
	MinQuantity        validation.Sometimes[*numeric.Decimal]           `json:"min_quantity,omitzero"`
	MaxQuantity        validation.Sometimes[*numeric.Decimal]           `json:"max_quantity,omitzero"`
	AllowBelowZero     validation.Sometimes[bool]                       `json:"allow_below_zero,omitzero"`
	NetRealizablePrice validation.Sometimes[*numeric.Decimal]           `json:"net_realizable_price,omitzero"`
	PurchasePrice      validation.Sometimes[*numeric.Decimal]           `json:"purchase_price,omitzero"`
	RetailPrice        validation.Sometimes[numeric.Decimal]            `json:"retail_price,omitzero"`
	RetailPrices       validation.Sometimes[[]models.RetailPrice]       `json:"retail_prices,omitzero"`
	SupplyType         validation.Sometimes[models.SupplyType]          `json:"supply_type,omitzero"`
	PrivateNote        validation.Sometimes[*string]                    `json:"private_note,omitzero"`
}

func (f *InventoryItemChanges) RulesFor(item models.InventoryItem) []validation.FieldRules {
	accountID := item.AccountID
	stock := item.IsStock()
	return []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(1000)),
		rule.Field(&f.Sku, rule.When(stock, rule.Required), rule.Max(255), uniqueSku(accountID, item.ID)),
		rule.Field(&f.ArticleNumberType, rule.Required, rule.In(models.ArticleNumberTypes...)),
		rule.Field(&f.ArticleNumber, rule.Max(255)),
		rule.Field(&f.SuggestFor, rule.Required, rule.In(models.InventorySuggestFors...)),
		rule.Field(&f.UnitName, rule.Max(50)),
		rule.Field(&f.NetRealizablePrice, rule.Min(0), models.InventoryPrice{}),
		rule.Field(&f.PurchasePrice, rule.When(stock, rule.Required), models.InventoryPrice{}),
		rule.Field(&f.RetailPrice, rule.Required, models.InventoryPrice{}),
		rule.Field(&f.RetailPrices, rule.Max(20)),
		rule.Field(&f.SupplyType, rule.Required, rule.In(models.SupplyTypes...)),
		rule.Field(&f.PrivateNote, rule.Max(5000)),
	}
}

func uniqueSku(accountID, except int64) validation.Rule {
	return model.Unique[models.InventoryItem]("sku").Where("account_id", accountID).Ignore(except)
}

func findStockItem(ctx context.Context, accountID, id int64) (models.InventoryItem, error) {
	i, err := Find[models.InventoryItem](ctx, accountID, id)
	if err == nil && !i.IsStock() {
		return i, errInventoryNotStock
	}
	return i, err
}

type inventoryRow struct {
	models.InventoryItem
	OnStock numeric.Decimal `db:"on_stock"`
	Low     bool            `db:"low"`
}

func (r inventoryRow) view(ctx context.Context) InventoryItemView {
	v := InventoryItemView{InventoryItem: r.InventoryItem, Archived: r.ArchivedAt != nil, BelowMinimum: r.Low}
	if r.IsStock() {
		sale := inventory.SaleValue(decimal.NewQuantity(money.MustAmount(r.OnStock)), decimal.NewMoney(money.MustAmount(r.RetailPrice)).In(reportCurrency(ctx)))
		v.Quantity, v.SaleValue = &r.OnStock, optionalDecimal(&sale)
	}
	return v
}

func inventoryRows(ctx context.Context, accountID int64) *db.Query {
	since := models.Today(ctx).AddDays(-recentMoveDays)
	moves := db.Table("inventory_moves").Select("inventory_item_id").
		SelectRaw("sum(quantity) as quantity, bool_or(quantity > 0 and moved_on >= ?) as received, bool_or(quantity < 0 and moved_on >= ?) as issued", since, since).
		WhereEq("account_id", accountID).GroupBy("inventory_item_id")
	items := db.Table("inventory_items as i").Select("i.*").
		SelectRaw(`coalesce(q.quantity, 0) as on_stock,
		i.kind = ? and i.min_quantity is not null and coalesce(q.quantity, 0) <= i.min_quantity as low,
		coalesce(q.received, false) as moved_in, coalesce(q.issued, false) as moved_out`, models.InventoryStock).
		LeftJoinSub(moves, "q", "q.inventory_item_id", "=", "i.id").
		WhereEq("i.account_id", accountID)
	return db.TableSub(items, "inventory_rows")
}

func InventoryCountsOf(ctx context.Context, accountID int64) (InventoryCounts, error) {
	return inventoryRows(ctx, accountID).SelectRaw(`
		count(*) filter (where archived_at is null) as "all",
		count(*) filter (where archived_at is null and kind = ?) as stock,
		count(*) filter (where archived_at is null and kind <> ?) as price_list,
		count(*) filter (where archived_at is null and low) as low_quantity,
		count(*) filter (where archived_at is null and moved_in) as move_in,
		count(*) filter (where archived_at is null and moved_out) as move_out,
		count(*) filter (where archived_at is not null) as archived`,
		models.InventoryStock, models.InventoryStock).First[InventoryCounts](ctx)
}

type inventoryMoveRow struct {
	models.InventoryMove
	InvoiceNumber *string `db:"invoice_number"`
	ExpenseNumber *string `db:"expense_number"`
}

func InventoryItemDetailOf(ctx context.Context, accountID, id int64) (InventoryItemDetail, error) {
	item, err := Find[models.InventoryItem](ctx, accountID, id)
	if err != nil {
		return InventoryItemDetail{}, err
	}
	moves, err := db.Select[inventoryMoveRow](ctx, `select m.*, i.number as invoice_number, e.number as expense_number from inventory_moves m
		left join invoices i on i.id = m.invoice_id left join expenses e on e.id = m.expense_id
		where m.account_id = ? and m.inventory_item_id = ? order by m.moved_on desc, m.id desc`, accountID, id)
	if err != nil {
		return InventoryItemDetail{}, err
	}
	plain := make([]models.InventoryMove, 0, len(moves))
	for _, m := range moves {
		plain = append(plain, m.InventoryMove)
	}
	v := valuate(ctx, plain, item.RetailPrice, nil)
	margins := map[int64]*numeric.Decimal{}
	for _, m := range v.Margins {
		margins[int64(m.ID)] = optionalDecimal(m.Margin)
	}

	d := valuedInventoryItem(item, v)
	d.Moves = make([]InventoryMoveView, 0, len(moves))
	for _, m := range moves {
		d.Moves = append(d.Moves, InventoryMoveView{InventoryMove: m.InventoryMove, Margin: margins[m.ID], InvoiceNumber: m.InvoiceNumber, ExpenseNumber: m.ExpenseNumber})
	}
	return d, nil
}

func valuedInventoryItem(item models.InventoryItem, v inventory.Valuation) InventoryItemDetail {
	d := InventoryItemDetail{
		InventoryItemView: InventoryItemView{InventoryItem: item, Archived: item.ArchivedAt != nil},
	}
	if item.IsStock() {
		quantity, sale := money.FromAmount(v.Quantity.Amount), money.FromAmount(v.SaleValue.Amount)
		d.Quantity, d.SaleValue = &quantity, &sale
		d.BelowMinimum = item.MinQuantity != nil && quantity.Cmp(*item.MinQuantity) <= 0
		if item.NetRealizablePrice != nil {
			d.StocktakeValue = optionalDecimal(v.StocktakeValue(decimal.NewMoney(money.MustAmount(*item.NetRealizablePrice))))
		}
		d.AverageCost, d.PurchaseValue, d.Margin, d.MarginAmount = optionalDecimal(v.AverageCost), optionalDecimal(v.PurchaseValue), optionalDecimal(v.Margin), optionalDecimal(v.MarginAmount)
	}
	return d
}

func valuate(ctx context.Context, moves []models.InventoryMove, retail numeric.Decimal, period []int64) inventory.Valuation {
	opts := inventory.Options{RetailPrice: decimal.NewMoney(money.MustAmount(retail)).In(reportCurrency(ctx)), Moves: make([]inventory.Move, 0, len(moves))}
	for _, m := range moves {
		opts.Moves = append(opts.Moves, inventory.Move{
			ID: int(m.ID), MovedOn: m.MovedOn.String(), Quantity: decimal.NewQuantity(money.MustAmount(m.Quantity)),
			AcquisitionCost: decimal.NewMoney(money.MustAmount(m.AcquisitionCost)),
			Price:           decimal.NewMoney(money.MustAmount(m.Price)), Opening: m.Opening,
		})
	}
	for _, id := range period {
		opts.PeriodIDs = append(opts.PeriodIDs, int(id))
	}
	return inventory.Value(opts)
}

func optionalDecimal(m *decimal.Money) *numeric.Decimal {
	if m == nil {
		return nil
	}
	d := money.FromAmount(m.Amount)
	return &d
}

func itemWebhook(ctx context.Context, accountID, id int64, event models.WebhookEvent) error {
	return inventoryChanges{{event: event, itemID: id}}.send(ctx, accountID)
}

func StoreInventoryItem(ctx context.Context, accountID int64, f InventoryItemForm) (int64, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return 0, err
	}
	stock := f.Kind == models.InventoryStock
	item := models.InventoryItem{
		AccountID: accountID, Kind: f.Kind, Name: f.Name, Sku: f.Sku, ArticleNumberType: cmp.Or(f.ArticleNumberType, models.ArticleNumberIan),
		ArticleNumber: f.ArticleNumber, SuggestFor: cmp.Or(f.SuggestFor, models.SuggestForBoth), UnitName: f.UnitName,
		PurchasePrice: optionalInventoryPrice(f.PurchasePrice, local), RetailPrice: inventoryPrice(*f.RetailPrice, local), RetailPrices: db.NewJSON(foreignPrices(f.RetailPrices, local)),
		SupplyType: cmp.Or(f.SupplyType, models.SupplyGoods), PrivateNote: f.PrivateNote,
	}
	if stock {
		item.NetRealizablePrice = optionalInventoryPrice(f.NetRealizablePrice, local)
		item.MinQuantity, item.MaxQuantity, item.AllowBelowZero = f.MinQuantity, f.MaxQuantity, f.AllowBelowZero
	}
	err = changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
		if !stock || f.Quantity.IsZero() {
			return itemWebhook(ctx, accountID, item.ID, models.WebhookInventoryItemCreated)
		}
		price := numeric.FromInt(0)
		if item.PurchasePrice != nil {
			price = *item.PurchasePrice
		}
		now := date.Now(ctx)
		move, err := db.Table("inventory_moves").InsertReturning[models.InventoryMove](ctx, db.Values{
			"account_id": accountID, "inventory_item_id": item.ID, "moved_on": models.Today(ctx), "quantity": *f.Quantity,
			"price": price, "currency": local, "opening": true, "created_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		if err := assertNotBelowZero(ctx, []int64{item.ID}); err != nil {
			return err
		}
		var changes inventoryChanges
		changes.item(models.WebhookInventoryItemCreated, item.ID)
		changes.move(models.WebhookInventoryMoveCreated, move)
		return changes.send(ctx, accountID)
	})
	return item.ID, err
}

func inventoryPrice(value numeric.Decimal, code string) numeric.Decimal {
	if money.FitsCurrency(value, code) {
		return money.WithPrecision(value, code)
	}
	return value
}

func optionalInventoryPrice(value *numeric.Decimal, code string) *numeric.Decimal {
	if value == nil {
		return nil
	}
	return new(inventoryPrice(*value, code))
}

func foreignPrices(prices []models.RetailPrice, local string) []models.RetailPrice {
	out := []models.RetailPrice{}
	for _, p := range prices {
		if p.Currency != "" && p.Currency != local {
			out = append(out, p)
		}
	}
	return out
}

func UpdateInventoryItem(ctx context.Context, accountID, id int64, f InventoryItemChanges) error {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return err
	}
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		item, err := findForUpdate[models.InventoryItem](ctx, accountID, id)
		if err != nil {
			return err
		}
		values := db.Values{
			"name": f.Name, "sku": f.Sku, "article_number_type": f.ArticleNumberType, "article_number": f.ArticleNumber,
			"suggest_for": f.SuggestFor, "unit_name": f.UnitName,
			"supply_type": f.SupplyType, "private_note": f.PrivateNote,
		}
		if price, ok := f.PurchasePrice.Get(); ok {
			values["purchase_price"] = optionalInventoryPrice(price, local)
		}
		if price, ok := f.RetailPrice.Get(); ok {
			values["retail_price"] = inventoryPrice(price, local)
		}
		if prices, ok := f.RetailPrices.Get(); ok {
			values["retail_prices"] = foreignPrices(prices, local)
		}
		if item.IsStock() {
			if price, ok := f.NetRealizablePrice.Get(); ok {
				values["net_realizable_price"] = optionalInventoryPrice(price, local)
			}
			values["min_quantity"], values["max_quantity"], values["allow_below_zero"] = f.MinQuantity, f.MaxQuantity, f.AllowBelowZero
		}
		if err := model.Update(ctx, &item, values); err != nil {
			return err
		}
		if allow, ok := f.AllowBelowZero.Get(); ok && !allow && item.IsStock() {
			if err := assertNotBelowZero(ctx, []int64{item.ID}); err != nil {
				return err
			}
		}
		return itemWebhook(ctx, accountID, id, models.WebhookInventoryItemUpdated)
	})
}

func DeleteInventoryItem(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		item, err := findForUpdate[models.InventoryItem](ctx, accountID, id)
		if err != nil {
			return err
		}
		moved, err := model.Query[models.InventoryMove]().WhereEq("inventory_item_id", item.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if moved {
			return errInventoryHasMoves
		}
		if err := itemWebhook(ctx, accountID, id, models.WebhookInventoryItemRemoved); err != nil {
			return err
		}
		return model.Delete(ctx, &item)
	})
}

func ArchiveInventoryItem(ctx context.Context, accountID, id int64, archived bool) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		item, err := findForUpdate[models.InventoryItem](ctx, accountID, id)
		if err != nil {
			return err
		}
		if archived == (item.ArchivedAt != nil) {
			return nil
		}
		event := models.WebhookInventoryItemUnarchived
		var at any
		if archived {
			at = date.Now(ctx)
			moved, err := model.Query[models.InventoryMove]().WhereEq("inventory_item_id", item.ID).Exists(ctx)
			if err != nil {
				return err
			}
			if !moved {
				return errInventoryNoMoves
			}
			event = models.WebhookInventoryItemArchived
		}
		if err := model.Update(ctx, &item, db.Values{"archived_at": at}); err != nil {
			return err
		}
		return itemWebhook(ctx, accountID, id, event)
	})
}

func DeletePriceList(ctx context.Context, accountID int64) (InventoryRemoved, error) {
	return clearItems(ctx, accountID, true)
}

func ClearInventory(ctx context.Context, accountID int64) (InventoryRemoved, error) {
	return clearItems(ctx, accountID, false)
}

func clearItems(ctx context.Context, accountID int64, priceListOnly bool) (InventoryRemoved, error) {
	var out InventoryRemoved
	err := changeAccountData(ctx, accountID, func(ctx context.Context) error {
		var changes inventoryChanges
		remove := db.Table("inventory_items").WhereEq("account_id", accountID)
		if priceListOnly {
			remove = remove.WhereEq("kind", models.InventoryPriceList)
		} else {
			moved := "id in (select inventory_item_id from inventory_moves where account_id = ?)"
			archived, err := db.Table("inventory_items").Select("id").WhereEq("account_id", accountID).WhereNull("archived_at").WhereRaw(moved, accountID).UpdateReturning[[]int64](ctx, db.Values{"archived_at": date.Now(ctx)})
			if err != nil {
				return err
			}
			out.Archived = len(archived)
			for _, id := range archived {
				changes.item(models.WebhookInventoryItemArchived, id)
			}
			remove = remove.WhereRaw("not "+moved, accountID)
		}
		deleted, err := remove.DeleteReturning[[]models.InventoryItem](ctx)
		if err != nil {
			return err
		}
		out.Deleted = len(deleted)
		changes.remove(deleted)
		return changes.send(ctx, accountID)
	})
	return out, err
}

type stockLevel struct {
	ID       int64           `db:"id"`
	Name     string          `db:"name"`
	Quantity numeric.Decimal `db:"quantity"`
}

func stockLevels(ctx context.Context, ids []int64) (map[int64]numeric.Decimal, error) {
	levels := map[int64]numeric.Decimal{}
	if len(ids) == 0 {
		return levels, nil
	}
	rows, err := db.Select[stockLevel](ctx, `select i.id, i.name, coalesce(sum(m.quantity), 0) as quantity from inventory_items i
		left join inventory_moves m on m.inventory_item_id = i.id where i.id in (?) group by i.id`, db.In(ids))
	for _, r := range rows {
		levels[r.ID] = r.Quantity
	}
	return levels, err
}

func assertNotBelowZero(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	if _, err := db.Table("inventory_items").WhereIn("id", ids).OrderBy("id").LockForNoKeyUpdate().Pluck[int64](ctx, "id"); err != nil {
		return err
	}
	below, err := db.Select[stockLevel](ctx, `select i.id, i.name, sum(m.quantity) as quantity from inventory_items i
		join inventory_moves m on m.inventory_item_id = i.id
		where i.id in (?) and i.kind = ? and not i.allow_below_zero
		group by i.id having sum(m.quantity) < 0 order by i.id limit 1`, db.In(ids), models.InventoryStock)
	if err != nil || len(below) == 0 {
		return err
	}
	return apierr.BadRequest("INVENTORY_BELOW_ZERO", fmt.Sprintf("The quantity of %s would drop below zero", below[0].Name)).With("item_id", below[0].ID)
}

func (f *InventoryFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Filter, rule.In(models.InventoryFilters...)))
}

type InventoryItemPrefill struct {
	Kind              models.InventoryItemKind   `json:"kind"`
	Name              string                     `json:"name"`
	Quantity          *numeric.Decimal           `json:"quantity"`
	Sku               *string                    `json:"sku"`
	ArticleNumberType models.ArticleNumberType   `json:"article_number_type"`
	ArticleNumber     *string                    `json:"article_number"`
	SuggestFor        models.InventorySuggestFor `json:"suggest_for"`
	UnitName          *string                    `json:"unit_name"`
	MinQuantity       *numeric.Decimal           `json:"min_quantity"`
	MaxQuantity       *numeric.Decimal           `json:"max_quantity"`
	AllowBelowZero    bool                       `json:"allow_below_zero"`
	PurchasePrice     *numeric.Decimal           `json:"purchase_price"`
	RetailPrice       *numeric.Decimal           `json:"retail_price"`
	RetailPrices      []models.RetailPrice       `json:"retail_prices"`
	SupplyType        models.SupplyType          `json:"supply_type"`
	LocalCurrency     string                     `json:"local_currency"`
}

func InventoryItemPrefillOf(ctx context.Context, accountID int64, kind models.InventoryItemKind, fromID int64) (InventoryItemPrefill, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return InventoryItemPrefill{}, err
	}
	p := InventoryItemPrefill{
		Kind: cmp.Or(kind, models.InventoryStock), ArticleNumberType: models.ArticleNumberIan, SuggestFor: models.SuggestForBoth,
		SupplyType: models.SupplyGoods, RetailPrices: []models.RetailPrice{}, LocalCurrency: local,
	}
	if fromID == 0 {
		return p, nil
	}
	src, err := Find[models.InventoryItem](ctx, accountID, fromID)
	if err != nil {
		return p, err
	}
	retail := src.RetailPrice
	p.Kind, p.Name, p.Sku, p.ArticleNumberType, p.ArticleNumber = src.Kind, src.Name, src.Sku, src.ArticleNumberType, src.ArticleNumber
	p.SuggestFor, p.UnitName, p.MinQuantity, p.MaxQuantity, p.AllowBelowZero = src.SuggestFor, src.UnitName, src.MinQuantity, src.MaxQuantity, src.AllowBelowZero
	p.PurchasePrice, p.RetailPrice, p.RetailPrices, p.SupplyType = src.PurchasePrice, &retail, src.RetailPrices.V, src.SupplyType
	return p, nil
}

type InventoryItemQuery struct {
	Kind models.InventoryItemKind `json:"kind,omitempty"`
	From int64                    `json:"from,omitempty"`
}

func (q *InventoryItemQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Kind, rule.In(models.InventoryItemKinds...)))
}

func ActiveStockItems(ctx context.Context, accountID int64) ([]models.InventoryItem, error) {
	return model.Query[models.InventoryItem]().WhereEq("account_id", accountID).WhereEq("kind", models.InventoryStock).
		WhereNull("archived_at").OrderByRaw("lower(name)").OrderBy("id").Get(ctx)
}
