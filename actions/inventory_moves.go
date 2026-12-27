package actions

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax/reports"
)

var (
	errDirectionFixed          = apierr.New(http.StatusUnprocessableEntity, "INVENTORY_MOVE_DIRECTION_FIXED", "The direction of an existing movement cannot change").On("direction")
	ErrInventoryMoveNotFound   = apierr.NotFound("INVENTORY_MOVE_NOT_FOUND", "Stock move not found")
	errMoveFromDocument        = apierr.BadRequest("INVENTORY_MOVE_FROM_DOCUMENT", "A move created by a document changes with the document")
	errMovePriceRequired       = apierr.BadRequest("INVENTORY_PRICE_REQUIRED", "Enter the unit price in the move's currency").On("price")
	errMoveNativePriceRequired = apierr.BadRequest("INVENTORY_NATIVE_PRICE_REQUIRED", "Enter the unit price in the local currency").On("native_price")
)

const (
	firstInventoryYear = 2010
	inventorySuggested = 15
)

type InventoryPriceQuery struct {
	Currency string           `json:"price_currency,omitempty"`
	Day      *date.Date       `json:"price_date,omitempty"`
	Price    *numeric.Decimal `json:"unit_price,omitempty"`
}

type InventoryLocalPrice struct {
	Currency string           `json:"currency"`
	Date     *date.Date       `json:"date"`
	Price    *numeric.Decimal `json:"price"`
	Amount   *numeric.Decimal `json:"amount"`
}

func InventoryLocalPriceOf(ctx context.Context, accountID int64, q InventoryPriceQuery) (InventoryLocalPrice, error) {
	result := InventoryLocalPrice{Currency: q.Currency, Date: q.Day, Price: q.Price}
	if q.Price == nil || q.Day == nil {
		return result, nil
	}
	amount, err := money.ToAmount(*q.Price)
	if err != nil {
		return result, nil
	}
	lookup, err := ExchangeRateFor(ctx, accountID, q.Currency, q.Day)
	if err != nil || lookup.Rate == nil {
		return result, err
	}
	local := reports.LocalUnitPrice(reports.Conversion{Amount: amount, Rate: money.MustAmount(*lookup.Rate)})
	result.Amount = new(money.Trim(money.FromAmount(local.Amount)))
	return result, nil
}

type InventoryMoveForm struct {
	Direction   models.InventoryMoveDirection `json:"direction"`
	MovedOn     date.Date                     `json:"moved_on"`
	Quantity    numeric.Decimal               `json:"quantity"`
	Currency    string                        `json:"currency,omitempty" transform:"uppercase"`
	Price       *numeric.Decimal              `json:"price,omitempty"`
	NativePrice *numeric.Decimal              `json:"native_price,omitempty"`
	PrivateNote *string                       `json:"private_note,omitempty"`
}

func (f *InventoryMoveForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Direction, rule.Required, rule.In(models.InventoryMoveDirections...)),
		rule.Field(&f.MovedOn, rule.Required),
		rule.Field(&f.Quantity, rule.Required, rule.Min(0.001)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.Price, models.InventoryPrice{}),
		rule.Field(&f.NativePrice, models.InventoryPrice{}),
		rule.Field(&f.PrivateNote, rule.Max(5000)),
	)
}

type InventoryBatchLine struct {
	InventoryItemID int64            `json:"inventory_item_id"`
	Quantity        numeric.Decimal  `json:"quantity"`
	Currency        string           `json:"currency,omitempty" transform:"uppercase"`
	Price           *numeric.Decimal `json:"price,omitempty"`
	NativePrice     *numeric.Decimal `json:"native_price,omitempty"`
}

func (l *InventoryBatchLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.InventoryItemID, rule.Required),
		rule.Field(&l.Quantity, rule.Required, rule.Min(0.001)),
		rule.Field(&l.Currency, rule.Func(ValidCurrency)),
		rule.Field(&l.Price, models.InventoryPrice{}),
		rule.Field(&l.NativePrice, models.InventoryPrice{}),
	)
}

type InventoryBatchForm struct {
	Direction   models.InventoryMoveDirection `json:"direction"`
	MovedOn     date.Date                     `json:"moved_on"`
	PrivateNote *string                       `json:"private_note,omitempty"`
	Lines       []InventoryBatchLine          `json:"lines"`
}

func (f *InventoryBatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Direction, rule.Required, rule.In(models.InventoryMoveDirections...)),
		rule.Field(&f.MovedOn, rule.Required),
		rule.Field(&f.PrivateNote, rule.Max(5000)),
		rule.Field(&f.Lines, rule.Required, rule.Min(1), rule.Max(200)),
	)
}

type InventoryMovePrice struct {
	Currency    string           `json:"currency"`
	Price       *numeric.Decimal `json:"price"`
	NativePrice *numeric.Decimal `json:"native_price"`
}

type InventoryMoveValues struct {
	Direction   models.InventoryMoveDirection `json:"direction"`
	MovedOn     date.Date                     `json:"moved_on"`
	Quantity    *numeric.Decimal              `json:"quantity"`
	Purchase    InventoryMovePrice            `json:"purchase"`
	Retail      InventoryMovePrice            `json:"retail"`
	PrivateNote *string                       `json:"private_note"`
}

type InventoryMonth struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

type InventoryOverviewItem struct {
	InventoryItemID int64               `json:"inventory_item_id"`
	Name            string              `json:"name"`
	UnitName        *string             `json:"unit_name"`
	Count           int                 `json:"count"`
	Received        numeric.Decimal     `json:"received"`
	Issued          numeric.Decimal     `json:"issued"`
	Margin          *numeric.Decimal    `json:"margin"`
	Moves           []InventoryMoveView `json:"moves"`
}

type InventoryMovesOverview struct {
	InventoryMonth
	Previous InventoryMonth          `json:"previous"`
	Next     InventoryMonth          `json:"next"`
	Years    []int                   `json:"years"`
	Items    []InventoryOverviewItem `json:"items"`
}

type InventoryMonthQuery struct {
	Year  int `json:"year,omitempty"`
	Month int `json:"month,omitempty"`
}

func (q *InventoryMonthQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Year, rule.Between(models.MinYear, models.MaxYear)), rule.Field(&q.Month, rule.Min(1), rule.Max(12)))
}

type InventorySuggestionQuery struct {
	Q        string                  `json:"q,omitempty"`
	Context  models.InventoryContext `json:"context,omitempty"`
	Currency string                  `json:"currency,omitempty" transform:"uppercase"`
}

type InventorySuggestion struct {
	ID                          int64            `json:"id"`
	Name                        string           `json:"name"`
	Sku                         *string          `json:"sku"`
	ArticleNumber               *string          `json:"article_number"`
	UnitName                    *string          `json:"unit_name"`
	UnitPrice                   numeric.Decimal  `json:"unit_price"`
	UnitPriceDefinedForCurrency bool             `json:"unit_price_defined_for_currency"`
	TrackQuantity               bool             `json:"track_quantity"`
	Quantity                    *numeric.Decimal `json:"quantity"`
}

type moveInput struct {
	Direction   models.InventoryMoveDirection
	MovedOn     date.Date
	Quantity    numeric.Decimal
	Currency    string
	Price       *numeric.Decimal
	NativePrice *numeric.Decimal
	PrivateNote *string
}

func (f InventoryMoveForm) input() moveInput {
	return moveInput{f.Direction, f.MovedOn, f.Quantity, f.Currency, f.Price, f.NativePrice, f.PrivateNote}
}

func moveValues(item models.InventoryItem, in moveInput, local string) (db.Values, error) {
	out := in.Direction == models.MoveOut
	currency := cmp.Or(in.Currency, local)
	foreign := currency != local
	if foreign && in.Price == nil {
		return nil, errMovePriceRequired
	}
	if foreign && in.NativePrice == nil {
		return nil, errMoveNativePriceRequired
	}
	var price any = in.Price
	switch {
	case foreign:
		price = *in.NativePrice
	case in.Price != nil:
		price = *in.Price
	case out:
		price = item.RetailPrice
	case item.PurchasePrice != nil:
		price = *item.PurchasePrice
	default:
		price = numeric.FromInt(0)
	}
	var currencyPrice any
	if foreign {
		currencyPrice = inventoryPrice(*in.Price, currency)
	}
	sign := 1
	if out {
		sign = -1
	}
	return db.Values{
		"moved_on": in.MovedOn, "quantity": db.Raw("?::numeric * ?", in.Quantity, sign), "price": price, "currency": currency,
		"currency_price": currencyPrice, "private_note": in.PrivateNote,
	}, nil
}

func moveSnapshot(move models.InventoryMove, item InventoryItemView) any {
	move.PrivateNote = nil
	return struct {
		models.InventoryMove
		Item InventoryItemView `json:"inventory_item"`
	}{move, item}
}

func (changes *inventoryChanges) insertMove(ctx context.Context, accountID int64, item models.InventoryItem, in moveInput, local string) (int64, error) {
	values, err := moveValues(item, in, local)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	values["account_id"], values["inventory_item_id"], values["created_at"], values["updated_at"] = accountID, item.ID, now, now
	move, err := db.Table("inventory_moves").InsertReturning[models.InventoryMove](ctx, values)
	if err != nil {
		return 0, err
	}
	changes.move(models.WebhookInventoryMoveCreated, move)
	return move.ID, nil
}

func StoreInventoryMove(ctx context.Context, accountID, itemID int64, f InventoryMoveForm) (int64, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return 0, err
	}
	var id int64
	err = changeAccountData(ctx, accountID, func(ctx context.Context) error {
		item, err := findStockItem(ctx, accountID, itemID)
		if err != nil {
			return err
		}
		var changes inventoryChanges
		if id, err = changes.insertMove(ctx, accountID, item, f.input(), local); err != nil {
			return err
		}
		if err := assertNotBelowZero(ctx, []int64{item.ID}); err != nil {
			return err
		}
		return changes.send(ctx, accountID)
	})
	return id, err
}

func StoreInventoryBatch(ctx context.Context, accountID int64, f InventoryBatchForm) error {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return err
	}
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		var changes inventoryChanges
		ids := make([]int64, 0, len(f.Lines))
		for _, l := range f.Lines {
			item, err := findStockItem(ctx, accountID, l.InventoryItemID)
			if err != nil {
				return err
			}
			in := moveInput{f.Direction, f.MovedOn, l.Quantity, l.Currency, l.Price, l.NativePrice, f.PrivateNote}
			if _, err := changes.insertMove(ctx, accountID, item, in, local); err != nil {
				return err
			}
			ids = append(ids, item.ID)
		}
		if err := assertNotBelowZero(ctx, ids); err != nil {
			return err
		}
		return changes.send(ctx, accountID)
	})
}

func manualInventoryMove(ctx context.Context, accountID, id int64) (models.InventoryMove, error) {
	m, err := findForUpdate[models.InventoryMove](ctx, accountID, id)
	if err == nil && (m.InvoiceID != nil || m.ExpenseID != nil) {
		return m, errMoveFromDocument
	}
	return m, err
}

func UpdateInventoryMove(ctx context.Context, accountID, id int64, f InventoryMoveForm) (int64, error) {
	return updateInventoryMove(ctx, accountID, id, func(models.InventoryMove, string) InventoryMoveForm { return f })
}

func updateInventoryMove(ctx context.Context, accountID, id int64, formOf func(models.InventoryMove, string) InventoryMoveForm) (int64, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return 0, err
	}
	var itemID int64
	err = changeAccountData(ctx, accountID, func(ctx context.Context) error {
		m, err := manualInventoryMove(ctx, accountID, id)
		if err != nil {
			return err
		}
		item, err := Find[models.InventoryItem](ctx, accountID, m.InventoryItemID)
		if err != nil {
			return err
		}
		f := formOf(m, local)
		if f.Direction != m.Direction() {
			return errDirectionFixed
		}
		itemID = item.ID
		values, err := moveValues(item, f.input(), local)
		if err != nil {
			return err
		}
		values["updated_at"] = date.Now(ctx)
		move, err := db.Table("inventory_moves").WhereEq("id", m.ID).UpdateReturning[models.InventoryMove](ctx, values)
		if err != nil {
			return err
		}
		if err := assertNotBelowZero(ctx, []int64{item.ID}); err != nil {
			return err
		}
		var changes inventoryChanges
		changes.move(models.WebhookInventoryMoveUpdated, move)
		return changes.send(ctx, accountID)
	})
	return itemID, err
}

func DeleteInventoryMove(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		m, err := manualInventoryMove(ctx, accountID, id)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &m); err != nil {
			return err
		}
		if err := assertNotBelowZero(ctx, []int64{m.InventoryItemID}); err != nil {
			return err
		}
		var changes inventoryChanges
		changes.move(models.WebhookInventoryMoveRemoved, m)
		return changes.send(ctx, accountID)
	})
}

func InventoryMoveValuesOf(ctx context.Context, accountID, itemID, fromMoveID int64, editing bool) (InventoryMoveValues, error) {
	item, err := findStockItem(ctx, accountID, itemID)
	if err != nil {
		return InventoryMoveValues{}, err
	}
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return InventoryMoveValues{}, err
	}
	retail := item.RetailPrice
	values := InventoryMoveValues{
		Direction: models.MoveIn, MovedOn: models.Today(ctx),
		Purchase: InventoryMovePrice{Currency: local, Price: item.PurchasePrice},
		Retail:   InventoryMovePrice{Currency: local, Price: &retail},
	}
	if fromMoveID == 0 {
		return values, nil
	}
	m, err := model.Query[models.InventoryMove]().WhereEq("account_id", accountID).WhereEq("inventory_item_id", item.ID).WhereEq("id", fromMoveID).First(ctx)
	if err != nil {
		return values, notFound[models.InventoryMove](err)
	}
	f := inventoryMoveFormOf(m, local)
	own := InventoryMovePrice{Currency: f.Currency, Price: f.Price, NativePrice: f.NativePrice}
	values.Direction, values.Quantity, values.PrivateNote = f.Direction, &f.Quantity, f.PrivateNote
	other := InventoryMovePrice{Currency: local}
	if m.Direction() == models.MoveOut {
		values.Retail = own
		if editing {
			values.Purchase = other
		}
	} else {
		values.Purchase = own
		if editing {
			values.Retail = other
		}
	}
	if editing {
		values.MovedOn = m.MovedOn
	}
	return values, nil
}

func inventoryMoveFormOf(m models.InventoryMove, local string) InventoryMoveForm {
	f := InventoryMoveForm{
		Direction: m.Direction(), Quantity: m.Quantity.Abs(), MovedOn: m.MovedOn, Currency: m.Currency, Price: &m.Price, PrivateNote: m.PrivateNote,
	}
	if m.Currency != local {
		f.Price, f.NativePrice = m.CurrencyPrice, &m.Price
	}
	return f
}

type overviewRow struct {
	inventoryMoveRow
	ItemName    string          `db:"item_name"`
	ItemUnit    *string         `db:"item_unit"`
	RetailPrice numeric.Decimal `db:"item_retail_price"`
}

func InventoryMovesOverviewOf(ctx context.Context, accountID int64, q InventoryMonthQuery) (InventoryMovesOverview, error) {
	today := models.Today(ctx)
	current := monthOf(today)
	year, month, thisYear := current.Year, current.Month, current.Year
	if q.Year != 0 {
		year = q.Year
	}
	if q.Month != 0 {
		month = q.Month
	}
	from, err := date.Parse(fmt.Sprintf("%04d-%02d-01", year, month))
	if err != nil {
		return InventoryMovesOverview{}, err
	}
	to := from.AddMonths(1).AddDays(-1)
	o := InventoryMovesOverview{
		InventoryMonth: InventoryMonth{year, month}, Previous: monthOf(from.AddMonths(-1)), Next: monthOf(from.AddMonths(1)),
		Items: []InventoryOverviewItem{},
	}
	for y := firstInventoryYear; y <= max(thisYear, year); y++ {
		o.Years = append(o.Years, y)
	}

	rows, err := db.Select[overviewRow](ctx, `select m.*, inv.number as invoice_number, exp.number as expense_number, i.name as item_name,
		i.unit_name as item_unit, i.retail_price as item_retail_price
		from inventory_moves m join inventory_items i on i.id = m.inventory_item_id left join invoices inv on inv.id = m.invoice_id
		left join expenses exp on exp.id = m.expense_id
		where m.account_id = ? and m.moved_on between ? and ? order by lower(i.name), i.id, m.moved_on, m.id`, accountID, from, to)
	if err != nil || len(rows) == 0 {
		return o, err
	}
	var ids []int64
	periodByItem := make(map[int64][]*overviewRow)
	for i := range rows {
		row := &rows[i]
		id := row.InventoryItemID
		if len(periodByItem[id]) == 0 {
			ids = append(ids, id)
		}
		periodByItem[id] = append(periodByItem[id], row)
	}
	history := db.Table("inventory_moves").WhereEq("account_id", accountID).WhereIn("inventory_item_id", ids).
		Where("moved_on", "<=", to).Select("id", "inventory_item_id", "moved_on", "quantity", "price", "opening")
	historyByItem := make(map[int64][]models.InventoryMove, len(ids))
	for move, err := range history.Cursor[models.InventoryMove](ctx) {
		if err != nil {
			return o, err
		}
		id := move.InventoryItemID
		historyByItem[id] = append(historyByItem[id], move)
	}
	for _, id := range ids {
		inPeriod := periodByItem[id]
		periodIDs := make([]int64, len(inPeriod))
		for i, row := range inPeriod {
			periodIDs[i] = row.ID
		}
		v := valuate(ctx, historyByItem[id], inPeriod[0].RetailPrice, periodIDs)
		margins := map[int64]*numeric.Decimal{}
		for _, m := range v.Margins {
			margins[int64(m.ID)] = optionalDecimal(m.Margin)
		}
		item := InventoryOverviewItem{
			InventoryItemID: id, Name: inPeriod[0].ItemName, UnitName: inPeriod[0].ItemUnit, Count: len(inPeriod),
			Received: money.FromAmount(v.Received.Amount), Issued: money.FromAmount(v.Issued.Amount), Margin: optionalDecimal(v.AverageMargin),
		}
		for _, r := range inPeriod {
			item.Moves = append(item.Moves, InventoryMoveView{InventoryMove: r.InventoryMove, Margin: margins[r.ID], InvoiceNumber: r.InvoiceNumber, ExpenseNumber: r.ExpenseNumber})
		}
		o.Items = append(o.Items, item)
	}
	return o, nil
}

func monthOf(d date.Date) InventoryMonth {
	t := d.In(time.UTC)
	return InventoryMonth{t.Year(), int(t.Month())}
}

type suggestionRow struct {
	models.InventoryItem
	OnStock numeric.Decimal `db:"on_stock"`
}

func InventorySuggestionsOf(ctx context.Context, accountID int64, q InventorySuggestionQuery) ([]InventorySuggestion, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return nil, err
	}
	where, args := "", []any{accountID}
	if q.Context != "" {
		wanted := models.SuggestForInvoices
		if q.Context == models.InventoryForExpenses {
			wanted = models.SuggestForExpenses
		}
		where, args = where+" and i.suggest_for in (?, ?)", append(args, wanted, models.SuggestForBoth)
	}
	if q.Q != "" {
		p := models.Containing(q.Q)
		where, args = where+" and (i.name ilike ? or i.sku ilike ? or i.article_number ilike ?)", append(args, p, p, p)
	}
	rows, err := db.Select[suggestionRow](ctx, `select i.*, coalesce((select sum(quantity) from inventory_moves m where m.inventory_item_id = i.id), 0) as on_stock
		from inventory_items i where i.account_id = ? and i.archived_at is null`+where+` order by lower(i.name), i.id limit ?`,
		append(args, inventorySuggested)...)
	if err != nil {
		return nil, err
	}
	list := make([]InventorySuggestion, 0, len(rows))
	for _, r := range rows {
		s := InventorySuggestion{
			ID: r.ID, Name: r.Name, Sku: r.Sku, ArticleNumber: r.ArticleNumber, UnitName: r.UnitName, UnitPrice: r.RetailPrice,
			UnitPriceDefinedForCurrency: q.Currency == "" || q.Currency == local, TrackQuantity: r.IsStock(),
		}
		if q.Context == models.InventoryForExpenses {
			s.UnitPrice = numeric.FromInt(0)
			if r.PurchasePrice != nil {
				s.UnitPrice = *r.PurchasePrice
			}
		}
		if q.Currency != "" && q.Currency != local {
			for _, p := range r.RetailPrices.V {
				if p.Currency == q.Currency {
					s.UnitPrice, s.UnitPriceDefinedForCurrency = p.Amount, true
				}
			}
		}
		if r.IsStock() {
			s.Quantity = &r.OnStock
		}
		list = append(list, s)
	}
	return list, nil
}

type stockLine struct {
	InventoryItemID int64           `db:"inventory_item_id"`
	LinePosition    int             `db:"line_position"`
	Quantity        numeric.Decimal `db:"quantity"`
	AcquisitionCost numeric.Decimal `db:"acquisition_cost"`
	Price           numeric.Decimal `db:"price"`
	ExchangeRate    numeric.Decimal `db:"exchange_rate"`
	MovedOn         date.Date       `db:"moved_on"`
}

func syncInvoiceStock(ctx context.Context, accountID, invoiceID int64) error {
	wanted, err := db.Select[stockLine](ctx, `select it.id as inventory_item_id, l.position - 1 as line_position,
		-((l.line->>'quantity')::numeric) as quantity, (i.line_summaries->(l.position::int - 1)->>'net_unit_price')::numeric as price, i.exchange_rate,
		i.issued_on as moved_on
		from invoices i cross join lateral jsonb_array_elements(i.lines) with ordinality as l(line, position)
		join inventory_items it on it.id = (l.line->>'inventory_item_id')::bigint and it.account_id = i.account_id and it.kind = ?
		where i.id = ? and i.account_id = ? and `+liveInvoice+` and i.document_type = ?
		order by l.position`, models.InventoryStock, invoiceID, accountID, models.DocumentTypeInvoice)
	if err != nil {
		return err
	}
	return syncStockMoves(ctx, accountID, "invoice_id", invoiceID, wanted)
}

func syncExpenseStock(ctx context.Context, accountID, expenseID int64) error {
	wanted, err := db.Select[stockLine](ctx, `select it.id as inventory_item_id, l.position - 1 as line_position,
		(l.line->>'quantity')::numeric as quantity,
		coalesce((l.line->>'acquisition_cost')::numeric,0) as acquisition_cost,
		(e.line_summaries->(l.position::int - 1)->>'net_unit_price')::numeric as price, e.exchange_rate,
		e.issued_on as moved_on
		from expenses e cross join lateral jsonb_array_elements(e.lines) with ordinality as l(line, position)
		join inventory_items it on it.id = (l.line->>'inventory_item_id')::bigint and it.account_id = e.account_id and it.kind = ?
		where e.id = ? and e.account_id = ? and `+liveExpense+`
		order by l.position`, models.InventoryStock, expenseID, accountID)
	if err != nil {
		return err
	}
	return syncStockMoves(ctx, accountID, "expense_id", expenseID, wanted)
}

func syncStockMoves(ctx context.Context, accountID int64, column string, documentID int64, wanted []stockLine) error {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return err
	}
	existing, err := model.Query[models.InventoryMove]().WhereEq("account_id", accountID).WhereEq(column, documentID).
		OrderBy("line_position").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(wanted)+len(existing))
	for _, w := range wanted {
		ids = append(ids, w.InventoryItemID)
	}
	for _, m := range existing {
		ids = append(ids, m.InventoryItemID)
	}
	before, err := stockLevels(ctx, ids)
	if err != nil {
		return err
	}

	var changes inventoryChanges
	now := date.Now(ctx)
	for i, w := range wanted {
		price := reports.LocalUnitPrice(reports.Conversion{Amount: money.MustAmount(w.Price), Rate: money.MustAmount(w.ExchangeRate)})
		values := db.Values{
			"inventory_item_id": w.InventoryItemID, "moved_on": w.MovedOn, "quantity": w.Quantity, "price": money.FromAmount(price.Amount),
			"acquisition_cost": w.AcquisitionCost,
			"currency":         local, "currency_price": nil, "line_position": w.LinePosition, "updated_at": now,
		}
		if i < len(existing) {
			old := existing[i]
			if old.InventoryItemID == w.InventoryItemID && old.MovedOn == w.MovedOn && old.Quantity.Cmp(w.Quantity) == 0 && old.Price.Cmp(money.FromAmount(price.Amount)) == 0 && old.AcquisitionCost.Cmp(w.AcquisitionCost) == 0 && old.Currency == local && old.LinePosition != nil && *old.LinePosition == w.LinePosition {
				continue
			}
			move, err := db.Table("inventory_moves").WhereEq("id", old.ID).UpdateReturning[models.InventoryMove](ctx, values)
			if err != nil {
				return err
			}
			changes.move(models.WebhookInventoryMoveUpdated, move)
			continue
		}
		values["account_id"], values[column], values["created_at"] = accountID, documentID, now
		move, err := db.Table("inventory_moves").InsertReturning[models.InventoryMove](ctx, values)
		if err != nil {
			return err
		}
		changes.move(models.WebhookInventoryMoveCreated, move)
	}
	if len(existing) > len(wanted) {
		var stale []int64
		for _, m := range existing[len(wanted):] {
			stale = append(stale, m.ID)
			changes.move(models.WebhookInventoryMoveRemoved, m)
		}
		if _, err := model.Query[models.InventoryMove]().WhereIn("id", stale).Delete(ctx); err != nil {
			return err
		}
	}

	after, err := stockLevels(ctx, ids)
	if err != nil {
		return err
	}
	var decreased []int64
	for id, q := range after {
		if q.Cmp(before[id]) < 0 {
			decreased = append(decreased, id)
		}
	}
	if err := assertNotBelowZero(ctx, decreased); err != nil {
		return err
	}
	return changes.send(ctx, accountID)
}

func (q *InventorySuggestionQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Context, rule.In(models.InventoryContexts...)))
}
