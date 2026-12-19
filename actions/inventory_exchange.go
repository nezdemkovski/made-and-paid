package actions

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/spreadsheet"
)

type InventoryExportFilter string

const (
	InventoryExportAll        InventoryExportFilter = "all"
	InventoryExportPriceList  InventoryExportFilter = "price_list"
	InventoryExportStockItems InventoryExportFilter = "stock_items"
)

var InventoryExportFilters = []InventoryExportFilter{InventoryExportAll, InventoryExportPriceList, InventoryExportStockItems}

var InventoryCsvColumns = []string{
	"name", "sku", "article_number", "article_number_type", "quantity", "unit_name", "min_quantity", "max_quantity",
	"native_purchase_price", "native_retail_price", "supply_type", "suggest_for", "allow_below_zero",
}

type itemQuantity struct {
	ID       int64           `db:"id"`
	Quantity numeric.Decimal `db:"quantity"`
}

func stockLevelsOn(ctx context.Context, accountID int64, on *date.Date) (map[int64]numeric.Decimal, error) {
	query := "select inventory_item_id as id, sum(quantity) as quantity from inventory_moves where account_id = ?"
	args := []any{accountID}
	if on != nil {
		query += " and moved_on <= ?"
		args = append(args, *on)
	}
	rows, err := db.Select[itemQuantity](ctx, query+" group by inventory_item_id", args...)
	out := map[int64]numeric.Decimal{}
	for _, r := range rows {
		out[r.ID] = r.Quantity
	}
	return out, err
}

func plainNumber(d *numeric.Decimal) string {
	if d == nil {
		return ""
	}
	s := d.String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func InventoryCSV(ctx context.Context, accountID int64, filter InventoryExportFilter) (spreadsheet.File, error) {
	ctx, err := withPersonalLanguage(ctx)
	if err != nil {
		return spreadsheet.File{}, err
	}
	q := model.Query[models.InventoryItem]().WhereEq("account_id", accountID).WhereNull("archived_at")
	switch filter {
	case InventoryExportPriceList:
		q = q.WhereEq("kind", models.InventoryPriceList)
	case InventoryExportStockItems:
		q = q.WhereEq("kind", models.InventoryStock)
	}
	items, err := q.OrderByRaw("lower(name)").OrderBy("id").Get(ctx)
	if err != nil {
		return spreadsheet.File{}, err
	}
	levels, err := stockLevelsOn(ctx, accountID, nil)
	if err != nil {
		return spreadsheet.File{}, err
	}
	rows := [][]string{InventoryCsvColumns}
	for _, i := range items {
		quantity := ""
		if i.Kind == models.InventoryStock {
			level := levels[i.ID]
			quantity = plainNumber(&level)
		}
		retail := i.RetailPrice
		rows = append(rows, []string{
			i.Name, ValueOr(i.Sku, ""), ValueOr(i.ArticleNumber, ""), string(i.ArticleNumberType), quantity, ValueOr(i.UnitName, ""),
			plainNumber(i.MinQuantity), plainNumber(i.MaxQuantity), plainNumber(i.PurchasePrice), plainNumber(&retail),
			string(i.SupplyType), string(i.SuggestFor), strconv.FormatBool(i.AllowBelowZero),
		})
	}
	return spreadsheet.File{Name: noticeLocale(ctx).Text("sklad.csv", "inventory.csv", "lager.csv"), Data: spreadsheet.PlainCSV(rows)}, nil
}

func InventoryStocktake(ctx context.Context, accountID int64, on date.Date) (spreadsheet.File, error) {
	ctx, err := withPersonalLanguage(ctx)
	if err != nil {
		return spreadsheet.File{}, err
	}
	items, err := ActiveStockItems(ctx, accountID)
	if err != nil {
		return spreadsheet.File{}, err
	}
	levels, err := stockLevelsOn(ctx, accountID, &on)
	if err != nil {
		return spreadsheet.File{}, err
	}
	rows := [][]spreadsheet.Cell{spreadsheet.Texts("name", "sku", "article_number", "article_number_type", "quantity", "unit_name")}
	for _, i := range items {
		level := levels[i.ID]
		rows = append(rows, []spreadsheet.Cell{
			spreadsheet.Text(i.Name), spreadsheet.OptionalText(i.Sku), spreadsheet.OptionalText(i.ArticleNumber), spreadsheet.Text(string(i.ArticleNumberType)),
			spreadsheet.Number(plainNumber(&level)), spreadsheet.OptionalText(i.UnitName),
		})
	}
	text := noticeLocale(ctx).Text
	data, err := spreadsheet.XLSX(spreadsheet.Sheet{Name: text("Inventura ", "Stocktake ", "Inventur ") + on.String(), Rows: rows})
	return spreadsheet.File{Name: text("inventura-", "stocktake-", "inventur-") + on.String() + ".xlsx", Data: data}, err
}

type inventoryImportRow struct {
	row      int
	name     string
	sku      string
	quantity *numeric.Decimal
	values   db.Values
}

func importDecimal(v string, r importRow, field string) (*numeric.Decimal, bool) {
	if v == "" {
		return nil, true
	}
	d, err := numeric.Parse(strings.Replace(strings.Join(strings.Fields(v), ""), ",", ".", 1))
	if err != nil {
		r.fail(field, "not_a_number")
		return nil, false
	}
	return &d, true
}

func importChoice[T ~string](v string, choices []T, r importRow, field string, values db.Values) {
	if v == "" {
		return
	}
	choice := T(strings.ToLower(v))
	if !slices.Contains(choices, choice) {
		r.fail(field, "invalid")
		return
	}
	values[field] = choice
}

func parseInventoryRecord(rec spreadsheet.Record, r importRow, local string) inventoryImportRow {
	out := inventoryImportRow{row: r.row, name: strings.TrimSpace(rec["name"]), sku: rec["sku"], values: db.Values{}}
	out.quantity, _ = importDecimal(rec["quantity"], r, "quantity")
	if out.name != "" {
		out.values["name"] = out.name
	}
	if out.sku != "" {
		out.values["sku"] = out.sku
	}
	if rec.Has("article_number") {
		out.values["article_number"] = orNil(rec["article_number"])
	}
	if rec.Has("unit_name") {
		out.values["unit_name"] = orNil(rec["unit_name"])
	}
	for _, field := range []string{"min_quantity", "max_quantity"} {
		if rec.Has(field) {
			if d, ok := importDecimal(rec[field], r, field); ok {
				out.values[field] = d
			}
		}
	}
	for _, column := range []string{"purchase_price", "retail_price"} {
		field := "native_" + column
		if !rec.Has(field) || (column == "retail_price" && rec[field] == "") {
			continue
		}
		d, ok := importDecimal(rec[field], r, field)
		if !ok {
			continue
		}
		if d != nil && !models.FitsInventoryPrice(*d) {
			r.fail(field, "invalid")
			continue
		}
		out.values[column] = optionalInventoryPrice(d, local)
	}
	importChoice(rec["article_number_type"], models.ArticleNumberTypes, r, "article_number_type", out.values)
	importChoice(rec["supply_type"], models.SupplyTypes, r, "supply_type", out.values)
	importChoice(rec["suggest_for"], models.InventorySuggestFors, r, "suggest_for", out.values)
	if v := strings.ToLower(rec["allow_below_zero"]); v != "" {
		out.values["allow_below_zero"] = slices.Contains([]string{"true", "1", "ano", "yes"}, v)
	}
	return out
}

func ImportInventory(ctx context.Context, accountID int64, f ImportForm) (ImportResult, error) {
	keys, records, err := readImport(f)
	if err != nil {
		return ImportResult{}, err
	}
	if !slices.Contains(keys, "name") && !slices.Contains(keys, "sku") {
		return ImportResult{Errors: []ImportError{{Row: 1, Field: "name", Code: "missing_column"}}}, nil
	}
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return ImportResult{}, err
	}
	ctx, err = withPersonalLanguage(ctx)
	if err != nil {
		return ImportResult{}, err
	}
	result := ImportResult{Errors: []ImportError{}}
	rows := make([]inventoryImportRow, 0, len(records))
	skus := make([]string, 0, len(records))
	seen := map[string]bool{}
	for i, rec := range records {
		r := importRow{row: i + 2, errors: &result.Errors}
		p := parseInventoryRecord(rec, r, local)
		rows = append(rows, p)
		if p.sku == "" {
			if p.quantity != nil {
				r.fail("sku", "required")
			}
			continue
		}
		if seen[p.sku] {
			r.fail("sku", "duplicate")
		}
		seen[p.sku] = true
		skus = append(skus, p.sku)
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := db.Select[models.InventoryItem](ctx, `select id, sku, kind from inventory_items
			where account_id = ? and sku = any(?) order by id for no key update`, accountID, skus)
		if err != nil {
			return err
		}
		bySku := map[string]models.InventoryItem{}
		for _, item := range existing {
			bySku[*item.Sku] = item
		}
		for _, p := range rows {
			r := importRow{row: p.row, errors: &result.Errors}
			item, known := bySku[p.sku]
			if known && !item.IsStock() && p.quantity != nil {
				r.fail("sku", "invalid")
			}
			if !known && p.name == "" {
				r.fail("name", "required")
			}
		}
		if len(result.Errors) > 0 {
			return nil
		}
		if err := saveInventoryRows(ctx, accountID, local, rows, bySku, &result); err != nil {
			return err
		}
		return announceChange(ctx, accountID)
	})
	return result, err
}

func saveInventoryRows(ctx context.Context, accountID int64, local string, rows []inventoryImportRow, bySku map[string]models.InventoryItem, result *ImportResult) error {
	now, today := date.Now(ctx), models.Today(ctx)
	var changes inventoryChanges
	touched := []int64{}
	for _, p := range rows {
		p.values["updated_at"] = now
		if known, ok := bySku[p.sku]; ok {
			delete(p.values, "sku")
			if _, err := db.Table("inventory_items").WhereEq("id", known.ID).Update(ctx, p.values); err != nil {
				return err
			}
			result.Updated++
			changes.item(models.WebhookInventoryItemUpdated, known.ID)
			if known.IsStock() && (p.quantity != nil || p.values["allow_below_zero"] == false) {
				touched = append(touched, known.ID)
			}
			if p.quantity == nil {
				continue
			}
			moves, err := db.Select[models.InventoryMove](ctx, `insert into inventory_moves (account_id, inventory_item_id, moved_on, quantity, price, currency, private_note, created_at, updated_at)
					select ?, i.id, ?, d.diff, case when d.diff > 0 then coalesce(i.purchase_price, 0) else i.retail_price end, ?, ?, ?, ?
					from inventory_items i
					cross join lateral (select ?::numeric - coalesce(sum(m.quantity), 0) as diff from inventory_moves m where m.inventory_item_id = i.id) d
					where i.id = ? and d.diff <> 0 returning *`,
				accountID, today, local, noticeLocale(ctx).Text("Inventura (import)", "Stocktake (import)", "Inventur (Import)"), now, now, *p.quantity, known.ID)
			if err != nil {
				return err
			}
			for _, m := range moves {
				changes.move(models.WebhookInventoryMoveCreated, m)
			}
			continue
		}
		kind := models.InventoryPriceList
		if p.quantity != nil {
			kind = models.InventoryStock
		}
		p.values["account_id"], p.values["kind"], p.values["created_at"] = accountID, kind, now
		if _, ok := p.values["retail_price"]; !ok {
			p.values["retail_price"] = inventoryPrice(numeric.FromInt(0), local)
		}
		p.values["retail_prices"] = db.NewJSON([]models.RetailPrice{})
		id, err := db.Table("inventory_items").InsertGetID(ctx, p.values)
		if err != nil {
			return err
		}
		result.Created++
		changes.item(models.WebhookInventoryItemCreated, id)
		if kind != models.InventoryStock || p.quantity.IsZero() {
			continue
		}
		touched = append(touched, id)
		moves, err := db.Select[models.InventoryMove](ctx, `insert into inventory_moves (account_id, inventory_item_id, moved_on, quantity, price, currency, opening, created_at, updated_at)
				select ?, id, ?, ?, coalesce(purchase_price, 0), ?, true, ?, ? from inventory_items where id = ? returning *`,
			accountID, today, *p.quantity, local, now, now, id)
		if err != nil {
			return err
		}
		for _, m := range moves {
			changes.move(models.WebhookInventoryMoveCreated, m)
		}
	}
	if err := assertNotBelowZero(ctx, touched); err != nil {
		return err
	}
	return changes.send(ctx, accountID)
}
