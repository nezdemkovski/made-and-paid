package actions

import (
	"context"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type InventoryItemListQuery struct {
	Filter        models.InventoryFilter `json:"filter,omitempty"`
	Q             string                 `json:"q,omitempty"`
	Sku           string                 `json:"sku,omitempty"`
	ArticleNumber string                 `json:"article_number,omitempty"`
	models.ChangeWindow
}

func (q *InventoryItemListQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Filter, rule.In(models.InventoryFilters...)))
}

type InventoryMoveListQuery struct {
	InventoryItemID int64 `json:"inventory_item_id,omitempty"`
	Year            int   `json:"year,omitempty"`
	Month           int   `json:"month,omitempty"`
	models.ChangeWindow
}

func (q *InventoryMoveListQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Year, rule.Between(models.MinYear, models.MaxYear)), rule.Field(&q.Month, rule.Min(1), rule.Max(12)))
}

func InventoryItemsOf(ctx context.Context, accountID int64, q InventoryItemListQuery, page pagination.Page) (*pagination.Paginator[InventoryItemView], error) {
	query := inventoryRows(ctx, accountID)
	if term := strings.TrimSpace(q.Q); len([]rune(term)) >= inventoryMinQuery {
		pattern := models.Containing(term)
		query = query.WhereRaw("(name ilike ? or sku ilike ? or article_number ilike ?)", pattern, pattern, pattern)
	}
	if q.Filter == models.InventoryFilterArchived {
		query = query.WhereNotNull("archived_at")
	} else {
		query = query.WhereNull("archived_at")
	}
	switch q.Filter {
	case models.InventoryFilterStock:
		query = query.WhereEq("kind", models.InventoryStock)
	case models.InventoryFilterPriceList:
		query = query.WhereNe("kind", models.InventoryStock)
	case models.InventoryFilterLowQuantity:
		query = query.WhereEq("low", true)
	case models.InventoryFilterMoveIn:
		query = query.WhereEq("moved_in", true)
	case models.InventoryFilterMoveOut:
		query = query.WhereEq("moved_out", true)
	}
	rows, err := query.
		WhereEqIf(q.Sku != "", "sku", q.Sku).
		WhereEqIf(q.ArticleNumber != "", "article_number", q.ArticleNumber).
		Scope(models.RowsChangedWithin(q.ChangeWindow)).
		OrderByRaw("lower(name)").OrderBy("id").Paginate[inventoryRow](ctx, page)
	if err != nil {
		return nil, err
	}
	return rows.Map(func(row inventoryRow) InventoryItemView { return row.view(ctx) }), nil
}

func InventoryMovesOf(ctx context.Context, accountID int64, q InventoryMoveListQuery, page pagination.Page) (*pagination.Paginator[models.InventoryMove], error) {
	query := model.Query[models.InventoryMove]().WhereEq("account_id", accountID).
		WhereEqIf(q.InventoryItemID != 0, "inventory_item_id", q.InventoryItemID)
	if q.Year != 0 {
		query = query.WhereYear("moved_on", "=", q.Year)
	}
	if q.Month != 0 {
		query = query.WhereMonth("moved_on", "=", q.Month)
	}
	query = query.Scope(models.ChangedWithin[models.InventoryMove](q.ChangeWindow))
	return query.OrderByDesc("moved_on").OrderByDesc("id").Paginate(ctx, page)
}
