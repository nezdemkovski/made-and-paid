package documentforms

import (
	"context"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
)

type Lookups struct {
	Currency     string     `json:"currency,omitempty" transform:"uppercase"`
	LineSearch   string     `json:"line_search,omitempty"`
	RateDate     *date.Date `json:"rate_date,omitempty"`
	RateCurrency string     `json:"rate_currency,omitempty" transform:"uppercase"`
	ContactQuery string     `json:"contact_query,omitempty"`
	Selected     int64      `json:"contact_selected,omitempty"`
}

type contactMatches struct {
	options []actions.ContactOption
	limited bool
}

type Form struct {
	Contacts     []models.ContactType
	Series       []models.NumberSeriesType
	Defaults     func(context.Context, int64) (actions.DocumentDefaults, error)
	Inventory    models.InventoryContext
	BankAccounts bool
	Tags         bool
	Discount     bool
}

func EditProps[M, D, V any](name string, document M, load func(context.Context, M) (D, error), values func(D) V) inertia.Props {
	detail := laravel.Once(func(ctx context.Context) (D, error) { return load(ctx, document) })
	return inertia.Props{
		name: detail,
		"values": func(ctx context.Context) (V, error) {
			d, err := detail(ctx)
			if err != nil {
				var zero V
				return zero, err
			}
			return values(d), nil
		},
	}
}

func (f Form) Render(r *web.Request, component string, props inertia.Props) *web.Response {
	lookups, err := r.Query[Lookups]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	search := actions.ContactSearch{Term: lookups.ContactQuery, Selected: lookups.Selected, Types: f.Contacts}
	matches := laravel.Once(func(ctx context.Context) (contactMatches, error) {
		options, limited, err := actions.ContactMatchesOf(ctx, accountID, search)
		return contactMatches{options, limited}, err
	})
	props["contacts"] = func(ctx context.Context) ([]actions.ContactOption, error) {
		m, err := matches(ctx)
		return m.options, err
	}
	props["contactsLimited"] = func(ctx context.Context) (bool, error) {
		m, err := matches(ctx)
		return m.limited, err
	}
	if len(f.Series) > 0 {
		props["numberSeries"] = func(ctx context.Context) ([]actions.NumberSeriesOption, error) {
			return actions.NumberSeriesOptionsOf(ctx, accountID, f.Series...)
		}
	}
	props["documentDefaults"] = func(ctx context.Context) (actions.DocumentDefaults, error) { return f.Defaults(ctx, accountID) }
	props["vatRates"] = func(ctx context.Context) ([]models.VatRate, error) { return actions.FormVatRatesOf(ctx, accountID) }
	if f.Tags {
		props["tags"] = func(ctx context.Context) ([]models.TagRef, error) { return actions.TagsOf(ctx, accountID) }
	}
	if f.BankAccounts {
		props["bankAccounts"] = func(ctx context.Context) ([]actions.BankAccountOption, error) {
			return actions.BankAccountOptionsOf(ctx, accountID, true)
		}
	}
	props["exchangeRate"] = lookups.ExchangeRate(accountID)
	if f.Inventory != "" {
		props["inventorySuggestions"] = inertia.Optional(func(ctx context.Context) ([]actions.InventorySuggestion, error) {
			return actions.InventorySuggestionsOf(ctx, accountID, actions.InventorySuggestionQuery{
				Q: lookups.LineSearch, Context: f.Inventory, Currency: lookups.Currency,
			})
		})
	}
	if f.Discount {
		Calculation(r, props, "discount", actions.DiscountQuery{}, func(ctx context.Context, q actions.DiscountQuery) ([]models.DocumentLine, error) {
			d, err := f.Defaults(ctx, accountID)
			if err != nil {
				return nil, err
			}
			return actions.DiscountLinesOf(ctx, accountID, q, d.ChargesVat)
		})
	}
	return inertia.Render(component, props)
}

func (lookups Lookups) ExchangeRate(accountID int64) *inertia.Prop {
	return inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.ExchangeRateLookup, error) {
		return actions.ExchangeRateFor(ctx, accountID, lookups.RateCurrency, lookups.RateDate)
	}))
}

func Calculation[F, T any](r *web.Request, props inertia.Props, key string, input F, calculate func(context.Context, F) (T, error)) {
	if r.Method != http.MethodPost {
		return
	}
	props[key] = inertia.Optional(apierr.Lookup(func(ctx context.Context) (T, error) {
		if err := r.BindInto(&input); err != nil {
			var zero T
			return zero, documents.ErrDocumentInvalid.WithInputErrors(err)
		}
		return calculate(ctx, input)
	}))
}
