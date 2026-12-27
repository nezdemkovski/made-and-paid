package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type DocumentSettingsForm struct {
	Changed                      []string                                        `json:"changed_fields,omitempty"`
	RegistryUpdates              validation.Sometimes[models.RegistryUpdateMode] `json:"registry_updates,omitzero"`
	Due                          int                                             `json:"due"`
	PaymentMethod                models.PaymentMethod                            `json:"payment_method"`
	CustomPaymentMethod          *string                                         `json:"custom_payment_method,omitempty"`
	UnitName                     *string                                         `json:"unit_name,omitempty"`
	Language                     models.Language                                 `json:"language"`
	Currency                     string                                          `json:"currency" transform:"uppercase"`
	RoundTotal                   bool                                            `json:"round_total"`
	InvoiceNote                  *string                                         `json:"invoice_note,omitempty"`
	FooterNote                   *string                                         `json:"footer_note,omitempty"`
	DefaultVatRate               models.VatRate                                  `json:"default_vat_rate"`
	VatPriceMode                 models.VatPriceMode                             `json:"vat_price_mode"`
	AutosetBankAccountByCurrency bool                                            `json:"autoset_bank_account_by_currency"`
}

func (f *DocumentSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RegistryUpdates, rule.Required, rule.In(models.RegistryUpdateModes...)),
		rule.Field(&f.Due, rule.Min(0), rule.Max(365)),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In(models.PaymentMethods...)),
		rule.Field(&f.Language, rule.Required, rule.In(models.Languages...)),
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
		rule.Field(&f.VatPriceMode, rule.Required, rule.In(models.VatPriceModes...)),
	)
}

func DocumentVatRates(ctx context.Context, country string) []models.VatRate {
	return append(VatRates(ctx, country), models.NewVatRate(numeric.FromInt(0)))
}

func SaveDocumentSettings(ctx context.Context, accountID int64, f DocumentSettingsForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		company, err := CompanyOf(ctx, accountID)
		if err != nil {
			return err
		}
		if f.DefaultVatRate.Percent().Scale() > 6 {
			return &web.InputError{Fields: validation.Errors{{Field: "default_vat_rate", Messages: []string{lang.Get(ctx, "validation.vat_precision")}}}}
		}
		rates := DocumentVatRates(ctx, company.Country)
		valid := f.DefaultVatRate.Sign() >= 0 && f.DefaultVatRate.Cmp(numeric.FromInt(100)) <= 0
		if len(rates) > 1 {
			valid = slices.ContainsFunc(rates, func(rate models.VatRate) bool { return rate.Equal(f.DefaultVatRate.Decimal) })
		}
		if !valid {
			return &web.InputError{Fields: validation.Errors{{Field: "default_vat_rate", Messages: []string{lang.Get(ctx, "validation.no_vat_rate")}}}}
		}
		if _, err := DocumentSettingsOf(ctx, accountID); err != nil {
			return err
		}
		values := db.Values{
			"due": f.Due, "payment_method": f.PaymentMethod, "custom_payment_method": f.CustomPaymentMethod,
			"unit_name": f.UnitName, "language": f.Language, "currency": f.Currency,
			"round_total": f.RoundTotal, "invoice_note": f.InvoiceNote, "footer_note": f.FooterNote,
			"default_vat_rate": f.DefaultVatRate, "vat_price_mode": f.VatPriceMode,
			"autoset_bank_account_by_currency": f.AutosetBankAccountByCurrency,
		}
		if CapabilitiesFor(company.Country).CompanyRegistry {
			values["registry_updates"] = f.RegistryUpdates
		} else if f.RegistryUpdates.Present && f.RegistryUpdates.Value != models.RegistryUpdatesDisabled {
			return ErrCountryUnsupported.On("registry_updates")
		}
		keepChangedSettings(values, f.Changed, "payment_method", "custom_payment_method")
		if len(values) == 0 {
			return nil
		}
		_, err = model.Query[models.DocumentSettings]().WhereEq("account_id", accountID).Update(ctx, values)
		return err
	})
}

func keepChangedSettings(values db.Values, changed []string, group ...string) {
	if changed == nil {
		return
	}
	grouped := slices.ContainsFunc(group, func(key string) bool { return slices.Contains(changed, key) })
	for key := range values {
		if !slices.Contains(changed, key) && !(grouped && slices.Contains(group, key)) {
			delete(values, key)
		}
	}
}
