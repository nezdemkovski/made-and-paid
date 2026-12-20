package accounts

import (
	"strconv"

	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type NewAccount struct {
	Name          string            `json:"name"`
	Street        *string           `json:"street,omitempty"`
	City          *string           `json:"city,omitempty"`
	Zip           *string           `json:"zip,omitempty"`
	Country       string            `json:"country" transform:"uppercase"`
	TimeZone      string            `json:"time_zone,omitempty"`
	LocalCurrency string            `json:"local_currency,omitempty" transform:"uppercase"`
	Identities    models.Identities `json:"identities,omitempty"`
	VatNo         *string           `json:"vat_no,omitempty"`
	VatMode       models.VatMode    `json:"vat_mode,omitempty"`
}

func (f *NewAccount) Rules() validation.Rules {
	fields := []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.TimeZone, rule.Timezone),
		rule.Field(&f.LocalCurrency, rule.When(models.CompanyDefaults[f.Country].ConfirmCurrency, rule.Required), rule.In(models.CompanyDefaults[f.Country].LocalCurrency)),
		rule.Field(&f.Country, rule.Required, rule.In(models.CompanyCountries...)),
		rule.Field(&f.VatMode, rule.In(actions.CompanyVatModes(f.Country)...)),
	}
	if f.VatMode != "" && f.VatMode != models.VatModeNonPayer {
		fields = append(fields, rule.Field(&f.VatNo, actions.ValidVatNo(f.Country)))
	}
	return validation.For(f, fields...)
}

func Index(*web.Request) *web.Response {
	return inertia.Render("Accounts/Index", inertia.Props{
		"vatModes":        models.DefaultVatModes,
		"countryVatModes": actions.CountryVatModes(), "smallBusinessCountries": actions.SmallBusinessCountries(),
		"countryDefaults": models.CompanyDefaults, "countries": models.CompanyCountries,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewAccount]()
	if err != nil {
		return web.Fail(err)
	}
	if form.VatMode == "" {
		form.VatMode = models.VatModeNonPayer
	}

	account, err := actions.CreateOwnAccount(r, *models.CurrentUser(r), actions.AccountProfile{
		Name: form.Name, Street: form.Street, City: form.City, Zip: form.Zip, Country: form.Country, TimeZone: form.TimeZone,
		Identities: form.Identities, VatNo: form.VatNo, VatMode: form.VatMode,
	})
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "ACCOUNT_CREATED")
	return web.RedirectRoute("dashboard").
		WithCookie(cookie.New(models.AccountCookie, strconv.FormatInt(account.ID, 10), models.AccountCookieLifetime))
}
