package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type InventoryMoveChanges struct {
	Direction   validation.Sometimes[models.InventoryMoveDirection] `json:"direction"`
	MovedOn     validation.Sometimes[date.Date]                     `json:"moved_on"`
	Quantity    validation.Sometimes[numeric.Decimal]               `json:"quantity"`
	Currency    validation.Sometimes[string]                        `json:"currency" transform:"uppercase"`
	Price       validation.Sometimes[*numeric.Decimal]              `json:"price"`
	NativePrice validation.Sometimes[*numeric.Decimal]              `json:"native_price"`
	PrivateNote validation.Sometimes[*string]                       `json:"private_note"`
}

func (f *InventoryMoveChanges) Rules() validation.Rules {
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

func ChangeInventoryMove(ctx context.Context, accountID, id int64, c InventoryMoveChanges) error {
	_, err := updateInventoryMove(ctx, accountID, id, c.over)
	return err
}

func (c InventoryMoveChanges) over(m models.InventoryMove, local string) InventoryMoveForm {
	f := inventoryMoveFormOf(m, local)
	change(&f.Direction, c.Direction)
	change(&f.MovedOn, c.MovedOn)
	change(&f.Quantity, c.Quantity)
	change(&f.Currency, c.Currency)
	change(&f.Price, c.Price)
	change(&f.NativePrice, c.NativePrice)
	change(&f.PrivateNote, c.PrivateNote)
	return f
}
