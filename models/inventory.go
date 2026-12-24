package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/support/tax/reports"
)

type InventoryItemKind string

const (
	InventoryStock     InventoryItemKind = "stock"
	InventoryPriceList InventoryItemKind = "price_list"
)

var InventoryItemKinds = []InventoryItemKind{InventoryStock, InventoryPriceList}

type ArticleNumberType string

const (
	ArticleNumberIan  ArticleNumberType = "ian"
	ArticleNumberEan  ArticleNumberType = "ean"
	ArticleNumberIsbn ArticleNumberType = "isbn"
)

var ArticleNumberTypes = []ArticleNumberType{ArticleNumberIan, ArticleNumberEan, ArticleNumberIsbn}

type InventorySuggestFor string

const (
	SuggestForInvoices InventorySuggestFor = "invoices"
	SuggestForExpenses InventorySuggestFor = "expenses"
	SuggestForBoth     InventorySuggestFor = "both"
)

var InventorySuggestFors = []InventorySuggestFor{SuggestForInvoices, SuggestForExpenses, SuggestForBoth}

type SupplyType string

const (
	SupplyGoods   SupplyType = "goods"
	SupplyService SupplyType = "service"
)

var SupplyTypes = []SupplyType{SupplyGoods, SupplyService}

type InventoryMoveDirection string

const (
	MoveIn  InventoryMoveDirection = "in"
	MoveOut InventoryMoveDirection = "out"
)

var InventoryMoveDirections = []InventoryMoveDirection{MoveIn, MoveOut}

type InventoryFilter string

const (
	InventoryFilterAll         InventoryFilter = "all"
	InventoryFilterStock       InventoryFilter = "stock"
	InventoryFilterPriceList   InventoryFilter = "price_list"
	InventoryFilterLowQuantity InventoryFilter = "low_quantity"
	InventoryFilterMoveIn      InventoryFilter = "move_in"
	InventoryFilterMoveOut     InventoryFilter = "move_out"
	InventoryFilterArchived    InventoryFilter = "archived"
)

var InventoryFilters = []InventoryFilter{
	InventoryFilterAll, InventoryFilterStock, InventoryFilterPriceList, InventoryFilterLowQuantity,
	InventoryFilterMoveIn, InventoryFilterMoveOut, InventoryFilterArchived,
}

type InventoryContext string

const (
	InventoryForInvoices InventoryContext = "invoices"
	InventoryForExpenses InventoryContext = "expenses"
)

var InventoryContexts = []InventoryContext{InventoryForInvoices, InventoryForExpenses}

type InventoryPrice struct{}

func FitsInventoryPrice(value numeric.Decimal) bool {
	const limit = 100_000_000_000
	return value.Scale() <= reports.UnitPriceScale && value.Abs().Cmp(numeric.FromInt(limit)) < 0
}

func (InventoryPrice) Validate(_ context.Context, field validation.Field) error {
	if value, ok := field.Value.(numeric.Decimal); ok && !FitsInventoryPrice(value) {
		return field.Fail("Use at most 11 whole digits and 5 decimal places for a unit price.")
	}
	return nil
}

type RetailPrice struct {
	Currency string          `json:"currency" transform:"uppercase"`
	Amount   numeric.Decimal `json:"amount"`
}

func (p *RetailPrice) Rules() validation.Rules {
	return validation.For(p,

		rule.Field(&p.Currency, rule.Required, rule.Func(func(context.Context, validation.Field) error {
			if slices.Contains(Currencies, p.Currency) {
				return nil
			}
			return &validation.Failure{Rule: "in"}
		})),
		rule.Field(&p.Amount, rule.Required, InventoryPrice{}),
	)
}

type InventoryItem struct {
	model.Model

	ID                 int64                  `json:"id"`
	AccountID          int64                  `json:"-"`
	Kind               InventoryItemKind      `json:"kind"`
	Name               string                 `json:"name"`
	Sku                *string                `json:"sku"`
	ArticleNumberType  ArticleNumberType      `json:"article_number_type"`
	ArticleNumber      *string                `json:"article_number"`
	SuggestFor         InventorySuggestFor    `json:"suggest_for"`
	UnitName           *string                `json:"unit_name"`
	MinQuantity        *numeric.Decimal       `json:"min_quantity"`
	MaxQuantity        *numeric.Decimal       `json:"max_quantity"`
	AllowBelowZero     bool                   `json:"allow_below_zero"`
	NetRealizablePrice *numeric.Decimal       `json:"net_realizable_price"`
	PurchasePrice      *numeric.Decimal       `json:"purchase_price"`
	RetailPrice        numeric.Decimal        `json:"retail_price"`
	RetailPrices       db.JSON[[]RetailPrice] `json:"retail_prices"`
	SupplyType         SupplyType             `json:"supply_type"`
	PrivateNote        *string                `json:"private_note"`
	ArchivedAt         *time.Time             `json:"-"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"-"`

	Account *Account `json:"-" model:"belongs_to"`
}

func (i InventoryItem) IsStock() bool { return i.Kind == InventoryStock }

type InventoryMove struct {
	model.Model

	ID              int64            `json:"id"`
	AccountID       int64            `json:"-"`
	InventoryItemID int64            `json:"inventory_item_id"`
	MovedOn         date.Date        `json:"moved_on"`
	Quantity        numeric.Decimal  `json:"quantity"`
	Price           numeric.Decimal  `json:"price"`
	Currency        string           `json:"currency"`
	AcquisitionCost numeric.Decimal  `json:"acquisition_cost"`
	CurrencyPrice   *numeric.Decimal `json:"currency_price"`
	Opening         bool             `json:"-"`
	InvoiceID       *int64           `json:"invoice_id"`
	ExpenseID       *int64           `json:"expense_id"`
	LinePosition    *int             `json:"-"`
	PrivateNote     *string          `json:"private_note"`
	CreatedAt       time.Time        `json:"-"`
	UpdatedAt       time.Time        `json:"-"`
}

func (m InventoryMove) Direction() InventoryMoveDirection {
	if m.Quantity.Sign() < 0 {
		return MoveOut
	}
	return MoveIn
}
