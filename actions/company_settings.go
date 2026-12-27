package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CompanyProfile struct {
	Name string `json:"name"`
	models.Company
	VatPayer      bool   `json:"vat_payer"`
	LocalCurrency string `json:"local_currency"`
}

func CompanyProfileOf(ctx context.Context, accountID int64) (CompanyProfile, error) {
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return CompanyProfile{}, err
	}
	c, err := CompanyOf(ctx, accountID)
	if err != nil {
		return CompanyProfile{}, err
	}
	return CompanyProfile{Name: account.Name, Company: c, VatPayer: c.VatPayer(), LocalCurrency: CountryCurrency(c.Country)}, nil
}

type CompanyForm struct {
	Changed          []string                     `json:"changed_fields,omitempty"`
	Name             string                       `json:"name"`
	FullName         *string                      `json:"full_name,omitempty"`
	Street           *string                      `json:"street,omitempty"`
	City             *string                      `json:"city,omitempty"`
	Zip              *string                      `json:"zip,omitempty"`
	Country          string                       `json:"country" transform:"uppercase"`
	TimeZone         validation.Sometimes[string] `json:"time_zone,omitzero"`
	LocalCurrency    validation.Sometimes[string] `json:"local_currency,omitzero"`
	Identities       models.Identities            `json:"identities,omitempty"`
	VatNo            *string                      `json:"vat_no,omitempty"`
	VatMode          models.VatMode               `json:"vat_mode"`
	RegistrationNote *string                      `json:"registration_note,omitempty"`
	Email            *string                      `json:"email,omitempty"`
	Phone            *string                      `json:"phone,omitempty"`
	Web              *string                      `json:"web,omitempty"`
}

func (f *CompanyForm) Rules() validation.Rules {
	fields := []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Country, rule.Required, rule.In(models.CompanyCountries...)),
		rule.Field(&f.TimeZone, rule.Required, rule.Timezone),
		rule.Field(&f.LocalCurrency, rule.Required, rule.In(CountryCurrency(f.Country))),
		rule.Field(&f.VatMode, rule.Required, rule.In(CompanyVatModes(f.Country)...)),
		rule.Field(&f.Email, rule.Email),
	}
	if CompanyAcceptsVATID(f.Country, f.VatMode) {
		fields = append(fields, rule.Field(&f.VatNo, ValidVatNo(f.Country)))
	}
	return validation.For(f, fields...)
}

func UpdateCompany(ctx context.Context, accountID int64, form CompanyForm) error {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return err
	}
	if company.Country != form.Country {
		return &web.InputError{Fields: validation.Errors{{Field: "country", Messages: []string{lang.Get(ctx, "validation.company_country")}}}}
	}
	if err := checkIdentities(ctx, company.Country, form.Identities); err != nil {
		return err
	}

	vatNo := form.VatNo
	if !CompanyAcceptsVATID(company.Country, form.VatMode) {
		vatNo = nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if form.Changed == nil || slices.Contains(form.Changed, "name") {
			if _, err := model.Query[models.Account]().WhereEq("id", accountID).Update(ctx, db.Values{"name": form.Name}); err != nil {
				return err
			}
		}
		values := db.Values{
			"full_name": form.FullName, "street": form.Street, "city": form.City,
			"zip": form.Zip, "identities": db.NewJSON(NormalizedIdentities(company.Country, form.Identities)),
			"vat_no": vatNo, "vat_mode": form.VatMode, "registration_note": form.RegistrationNote,
			"email": form.Email, "phone": form.Phone, "web": form.Web,
		}
		if form.TimeZone.Present {
			values["time_zone"] = form.TimeZone.Value
		}
		keepChangedSettings(values, form.Changed, "vat_no", "vat_mode")
		if len(values) == 0 {
			return nil
		}
		_, err := model.Query[models.Company]().WhereEq("account_id", accountID).Update(ctx, values)
		return err
	})
}
