package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type documentContext struct {
	company  models.Company
	settings models.DocumentSettings
	local    string
}

func documentContextOf(ctx context.Context, accountID int64) (documentContext, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return documentContext{}, err
	}
	settings, err := DocumentSettingsOf(ctx, accountID)
	if err != nil {
		return documentContext{}, err
	}
	return documentContext{company: company, settings: settings, local: CountryCurrency(company.Country)}, nil
}

func SupplierOf(ctx context.Context, accountID int64) (models.PartySnapshot, error) {
	c, err := CompanyOf(ctx, accountID)
	if err != nil {
		return models.PartySnapshot{}, err
	}
	return supplierOfCompany(ctx, c)
}

func supplierOfCompany(ctx context.Context, c models.Company) (models.PartySnapshot, error) {
	account, err := model.Find[models.Account](ctx, c.AccountID)
	if err != nil {
		return models.PartySnapshot{}, err
	}
	country := c.Country
	return models.PartySnapshot{
		Name: account.Name, Street: c.Street, City: c.City, Zip: c.Zip, Country: &country,
		Identities: c.Identities.V.Clean(), VatNo: c.VatNo, Email: c.Email, Phone: c.Phone, Web: c.Web,
		FullName: c.FullName, VatPayer: c.VatPayer(), VatMode: c.VatMode,
		SmallBusiness: c.VatMode == models.VatModeNonPayer && CapabilitiesFor(country).SmallBusinessExemption,
	}, nil
}

type ClientAddress struct {
	Name    validation.Sometimes[string]  `json:"name,omitzero"`
	Street  validation.Sometimes[*string] `json:"street,omitzero"`
	City    validation.Sometimes[*string] `json:"city,omitzero"`
	Zip     validation.Sometimes[*string] `json:"zip,omitzero"`
	Country validation.Sometimes[*string] `json:"country,omitzero" transform:"uppercase"`
}

func (a *ClientAddress) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.Name, rule.Required, rule.Max(255)), rule.Field(&a.Street, rule.Max(255)), rule.Field(&a.City, rule.Max(255)), rule.Field(&a.Zip, rule.Max(32)), rule.Field(&a.Country, rule.Required, rule.Size(2)))
}

func (a *ClientAddress) apply(client *models.PartySnapshot) {
	if a == nil {
		return
	}
	change(&client.Name, a.Name)
	change(&client.Street, a.Street)
	change(&client.City, a.City)
	change(&client.Zip, a.Zip)
	from := ValueOr(client.Country, "")
	change(&client.Country, a.Country)
	if to := ValueOr(client.Country, ""); a.Country.Present && to != from {
		client.Identities = retypedIdentities(from, to, client.Identities)
	}
}

func ClientOf(c models.Contact) models.PartySnapshot {
	country := c.Country
	return models.PartySnapshot{
		Name: c.Name, Street: c.Street, City: c.City, Zip: c.Zip, Country: &country,
		Identities: c.Identities.V.Clean(), VatNo: c.VatNo,
		Email: c.Email, Phone: c.Phone, Web: c.Web, FullName: c.FullName,
	}
}
