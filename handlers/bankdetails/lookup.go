package bankdetails

import (
	"context"

	"go.laravel.com/inertia"

	"app/actions"
	"app/support/tax/country"
)

type Lookup struct {
	DomesticAccount string `json:"domestic_account,omitempty"`
}

func (q Lookup) Details() *inertia.Prop {
	return inertia.Optional(func(ctx context.Context) (*country.BankAccount, error) {
		return actions.DomesticBankAccountOf(ctx, q.DomesticAccount), nil
	})
}
