package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax/decimal"
)

type MCPStockFields struct {
	Sku           *string           `json:"sku,omitempty" jsonschema:"Required for a stock item."`
	UnitName      *string           `json:"unit_name,omitempty"`
	PurchasePrice *string           `json:"purchase_price,omitempty" jsonschema:"Unit cost in company currency, required for stock items."`
	SupplyType    models.SupplyType `json:"supply_type,omitempty" jsonschema:"goods or service."`
}

type MCPNewInventoryItem struct {
	Kind        models.InventoryItemKind `json:"kind" jsonschema:"stock or price_list."`
	Name        string                   `json:"name"`
	RetailPrice string                   `json:"retail_price" jsonschema:"Unit selling price in company currency."`
	MCPStockFields
}

func MCPCreateInventoryItem(ctx context.Context, accountID int64, input MCPNewInventoryItem) (int64, error) {
	invalid := mcpFormErrors{}
	form := InventoryItemForm{
		Kind: mcpTrim(input.Kind), Name: mcpTrim(input.Name),
		Quantity: new(numeric.FromInt(0)), Sku: mcpText(input.Sku), UnitName: mcpText(input.UnitName),
		PurchasePrice: invalid.decimal("/purchase_price", input.PurchasePrice),
		RetailPrice:   invalid.decimal("/retail_price", &input.RetailPrice),
		SupplyType:    mcpTrim(input.SupplyType),
	}
	if err := validateMCPForm(ctx, &form, invalid, form.RulesFor(accountID)...); err != nil {
		return 0, err
	}
	return StoreInventoryItem(ctx, accountID, form)
}

type MCPInventoryItemUpdate struct {
	InventoryItemID int64   `json:"inventory_item_id"`
	Name            *string `json:"name,omitempty"`
	RetailPrice     *string `json:"retail_price,omitempty" jsonschema:"Unit selling price in company currency."`
	MCPStockFields
}

func MCPUpdateInventoryItem(ctx context.Context, accountID int64, input MCPInventoryItemUpdate) (int64, error) {
	if input.Name == nil && input.RetailPrice == nil && input.MCPStockFields == (MCPStockFields{}) {
		return 0, apierr.BadRequest("NO_INVENTORY_CHANGES", "Supply at least one item field")
	}
	item, err := Find[models.InventoryItem](ctx, accountID, input.InventoryItemID)
	if err != nil {
		return 0, err
	}
	invalid := mcpFormErrors{}
	changes := InventoryItemChanges{
		Name: mcpScalarChange(invalid, "/name", input.Name), Sku: mcpTextChange(input.Sku),
		UnitName: mcpTextChange(input.UnitName), PurchasePrice: invalid.decimalChange("/purchase_price", input.PurchasePrice),
		RetailPrice: invalid.decimalValueChange("/retail_price", input.RetailPrice),
		SupplyType:  mcpScalarChange(invalid, "/supply_type", mcpOptional(input.SupplyType)),
	}
	if err := validateMCPForm(ctx, &changes, invalid, changes.RulesFor(item)...); err != nil {
		return 0, err
	}
	return item.ID, UpdateInventoryItem(ctx, accountID, item.ID, changes)
}

type MCPNewInventoryMove struct {
	InventoryItemID int64                         `json:"inventory_item_id"`
	Direction       models.InventoryMoveDirection `json:"direction" jsonschema:"in for a receipt or out for an issue."`
	MovedOn         string                        `json:"moved_on" jsonschema:"YYYY-MM-DD"`
	Quantity        string                        `json:"quantity" jsonschema:"Positive decimal string with at most three decimal places."`
	Currency        string                        `json:"currency" jsonschema:"Three-letter currency code."`
	Price           string                        `json:"price" jsonschema:"Unit price in the movement currency."`
	NativePrice     *string                       `json:"native_price,omitempty" jsonschema:"Unit price in company currency. Required for foreign movements only."`
}

func MCPRecordInventoryMove(ctx context.Context, accountID int64, input MCPNewInventoryMove) (int64, error) {
	invalid := mcpFormErrors{}
	form := InventoryMoveForm{
		Direction: mcpTrim(input.Direction),
		MovedOn:   ValueOr(invalid.date("/moved_on", &input.MovedOn), date.Date{}),
		Quantity:  ValueOr(invalid.decimal("/quantity", &input.Quantity), numeric.Decimal{}),
		Currency:  strings.ToUpper(mcpTrim(input.Currency)),
		Price:     sent(invalid.decimal("/price", &input.Price)), NativePrice: sent(invalid.decimal("/native_price", input.NativePrice)),
	}
	if err := validateMCPForm(ctx, &form, invalid); err != nil {
		return 0, err
	}
	if form.Price.Value == nil {
		return 0, errMovePriceRequired
	}
	if form.Currency == "" || (form.Currency == CountryCurrency(currentCountry(ctx)) && form.NativePrice.Value != nil) {
		return 0, apierr.BadRequest("INVALID_MOVEMENT_CURRENCY", "Supply a currency and only include a local price for foreign movements")
	}
	if money.Trim(form.Quantity).Scale() > decimal.QuantityScale {
		return 0, apierr.BadRequest("INVALID_MOVEMENT_QUANTITY", "Use at most three decimal places for the movement quantity")
	}
	return StoreInventoryMove(ctx, accountID, input.InventoryItemID, form)
}
