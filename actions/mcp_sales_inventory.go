package actions

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/mcpscope"
	"app/models"
	"app/support/apierr"
)

type MCPInventoryQuery struct {
	Query string `json:"query,omitempty" jsonschema:"Match item name, SKU or article number."`
	Page  int    `json:"page,omitempty"`
}

type MCPInventoryItem struct {
	ID             int64                    `json:"id"`
	Kind           models.InventoryItemKind `json:"kind"`
	Name           string                   `json:"name"`
	Sku            *string                  `json:"sku,omitempty"`
	ArticleNumber  *string                  `json:"article_number,omitempty"`
	UnitName       *string                  `json:"unit_name,omitempty"`
	Currency       string                   `json:"currency"`
	RetailPrice    string                   `json:"retail_price"`
	Quantity       string                   `json:"quantity,omitempty"`
	SaleValue      string                   `json:"sale_value,omitempty"`
	AverageCost    string                   `json:"average_cost,omitempty"`
	StocktakeValue string                   `json:"stocktake_value,omitempty"`
	PurchaseValue  string                   `json:"purchase_value,omitempty"`
	BelowMinimum   bool                     `json:"below_minimum"`
	Archived       bool                     `json:"archived"`
}

func MCPInventoryItems(ctx context.Context, accountID int64, input MCPInventoryQuery) (MCPPage[MCPInventoryItem], error) {
	q := inventoryRows(ctx, accountID).WhereNull("archived_at").Select("id", "kind", "name", "sku", "article_number", "unit_name", "retail_price", "on_stock", "low")
	if term := strings.TrimSpace(input.Query); term != "" {
		if utf8.RuneCountInString(term) > 255 || strings.ContainsRune(term, 0) {
			return MCPPage[MCPInventoryItem]{}, apierr.BadRequest("INVALID_INVENTORY_QUERY", "Invalid inventory query")
		}
		pattern := models.Containing(term)
		q = q.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("sku", pattern, false).OrWhereLike("article_number", pattern, false)
		})
	}
	rows, err := mcpRows[inventoryRow](ctx, q.OrderBy("name").OrderBy("id"), input.Page)
	if err != nil {
		return MCPPage[MCPInventoryItem]{}, err
	}
	return mcpMapPage(rows, func(row inventoryRow) MCPInventoryItem { return mcpItem(ctx, row.view(ctx)) }), nil
}

func MCPInventoryItemOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPInventoryItem, error) {
	record, err := Find[models.InventoryItem](ctx, accountID, input.ID)
	if err != nil {
		return MCPInventoryItem{}, err
	}
	var moves []models.InventoryMove
	if record.IsStock() {
		moves, err = db.Table("inventory_moves").WhereEq("account_id", accountID).WhereEq("inventory_item_id", record.ID).
			Select("id", "moved_on", "quantity", "price", "opening").Get[models.InventoryMove](ctx)
		if err != nil {
			return MCPInventoryItem{}, err
		}
	}
	detail := valuedInventoryItem(record, valuate(ctx, moves, record.RetailPrice, nil))
	item := mcpItem(ctx, detail.InventoryItemView)
	item.AverageCost = stockDecimal(detail.AverageCost)
	item.StocktakeValue = stockDecimal(detail.StocktakeValue)
	item.PurchaseValue = stockDecimal(detail.PurchaseValue)
	return item, nil
}

func mcpItem(ctx context.Context, item InventoryItemView) MCPInventoryItem {
	return MCPInventoryItem{ID: item.ID, Kind: item.Kind, Name: item.Name, Sku: item.Sku, ArticleNumber: item.ArticleNumber, UnitName: item.UnitName,
		Currency: CountryCurrency(currentCountry(ctx)), RetailPrice: item.RetailPrice.String(), Quantity: stockDecimal(item.Quantity), SaleValue: stockDecimal(item.SaleValue),
		BelowMinimum: item.BelowMinimum, Archived: item.Archived}
}

func stockDecimal(value *numeric.Decimal) string {
	if value == nil {
		return ""
	}
	return value.String()
}

type MCPInventoryMoveQuery struct {
	InventoryItemID int64 `json:"inventory_item_id,omitempty"`
	Page            int   `json:"page,omitempty"`
}

type MCPInventoryMove struct {
	ID              int64  `json:"id"`
	InventoryItemID int64  `json:"inventory_item_id"`
	MovedOn         string `json:"moved_on"`
	Quantity        string `json:"quantity"`
	LocalCurrency   string `json:"local_currency"`
	LocalUnitPrice  string `json:"local_unit_price"`
	InvoiceID       *int64 `json:"invoice_id,omitempty"`
	ExpenseID       *int64 `json:"expense_id,omitempty"`
}

func MCPInventoryMoves(ctx context.Context, accountID int64, input MCPInventoryMoveQuery) (MCPPage[MCPInventoryMove], error) {
	q := mcpMoveRows(ctx, accountID)
	if input.InventoryItemID != 0 {
		q = q.WhereEq("inventory_item_id", input.InventoryItemID)
	}
	return mcpRows[MCPInventoryMove](ctx, q.OrderByDesc("moved_on").OrderByDesc("id"), input.Page)
}

func MCPInventoryMoveOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPInventoryMove, error) {
	move, err := mcpMoveRows(ctx, accountID).WhereEq("id", input.ID).First[MCPInventoryMove](ctx)
	return move, notFound[models.InventoryMove](err)
}

func mcpMoveRows(ctx context.Context, accountID int64) *db.Query {
	fields := []string{"id", "inventory_item_id"}
	if mcpscope.Has(ctx, mcpscope.InvoicesRead) {
		fields = append(fields, "invoice_id")
	}
	if mcpscope.Has(ctx, mcpscope.ExpensesRead) && models.Can(ctx, models.ViewSection(models.SectionExpenses)) {
		fields = append(fields, "expense_id")
	}
	return db.Table("inventory_moves").WhereEq("account_id", accountID).Select(fields...).
		SelectRaw("to_char(moved_on, 'YYYY-MM-DD') as moved_on, quantity::text as quantity, price::text as local_unit_price, ?::text as local_currency", CountryCurrency(currentCountry(ctx)))
}
