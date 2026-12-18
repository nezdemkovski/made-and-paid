package bankdetails

import (
	"context"

	"go.laravel.com/inertia"

	"app/actions"
	"app/support/tax/countries/cz/spayd"
)

type Lookup struct {
	DomesticAccount string `json:"domestic_account,omitempty"`
}

func (q Lookup) Details() *inertia.Prop {
	return inertia.Optional(func(ctx context.Context) (*spayd.BankDetails, error) {
		if !actions.CurrentCapabilities(ctx).DomesticBankLookup {
			return nil, nil
		}
		return spayd.Details(q.DomesticAccount), nil
	})
}
