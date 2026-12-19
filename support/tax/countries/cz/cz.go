package cz

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"
	"go.laravel.com/date"

	"app/models"
	"app/support/tax/countries/cz/cnb"
	"app/support/tax/countries/cz/incometax"
	"app/support/tax/countries/cz/isdoc"
	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/countries/cz/spayd"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
)

const (
	FiscalizationEET country.FiscalizationProvider = "eet"
	code                                           = l10n.CZ
	FormatISDOC      country.FormatKey             = "isdoc"
	xmlContentType                                 = "application/xml; charset=utf-8"
)

type Czechia struct{}

var (
	_ country.VATFilings                                                       = Czechia{}
	_ country.IncomeTax[models.IncomeTaxRecords, models.IncomeTaxDetails, any] = Czechia{}
	_ country.Formats                                                          = Czechia{}
	_ country.Units                                                            = Czechia{}
	_ country.PaymentCodes                                                     = Czechia{}
	_ country.LocalCurrency                                                    = Czechia{}
	_ country.ExchangeRates                                                    = Czechia{}
	_ country.BankDirectory                                                    = Czechia{}
)

func Register(r *country.Registry) {
	r.Register(Czechia{})
}

func (Czechia) Code() string { return code.String() }

func (Czechia) Profile() country.Profile {
	return country.Profile{
		IdentifiedPerson: true,
		Capabilities: country.Capabilities{
			Fiscalization:             FiscalizationEET,
			VATFilings:                true,
			VATThreshold:              true,
			AutomaticPaymentReference: true,
			PaymentQRCode:             true,
			VATReportingFields:        true,
			RegistrationGuidance:      true,
			CompanyRegistry:           true,
		},
		Defaults:         country.Defaults{DocumentLanguage: "cs", CashRegisterName: "Pokladna"},
		PaymentReference: country.PaymentReference{MaxLength: 10, Pattern: `^\d*$`},
	}
}

func (Czechia) PaymentCodes() []country.PaymentCodeWriter {
	return []country.PaymentCodeWriter{{Format: spayd.Format, Encode: spayd.Encode}}
}

func (Czechia) ExchangeRateOn(ctx context.Context, currency string, day date.Date) (country.ExchangeRate, bool) {
	t, ok := cnb.RateOn(ctx, currency, day)
	return country.ExchangeRate{PublishedOn: t.Date, Rate: t.Rate}, ok
}

func (Czechia) DomesticBankAccount(number string) (country.BankAccount, bool) {
	d := spayd.Details(number)
	if d == nil {
		return country.BankAccount{}, false
	}
	return country.BankAccount(*d), true
}

func (Czechia) LocalTotals(inv *bill.Invoice, to currency.Code) (country.LocalTotals, error) {
	return localcurrency.Totals(inv, to)
}

func (Czechia) LocalSettlement(inv *bill.Invoice, to currency.Code, balance country.VATRow, advances []country.Advance) (country.VATRow, error) {
	return localcurrency.Settlement(inv, to, balance, advances)
}

func (Czechia) VATFilingForms() []country.Form {
	return []country.Form{country.FormReturn, country.FormControlStatement, country.FormRecapitulative}
}

var legalForm = regexp.MustCompile(`(?i)\b(s\.\s?r\.\s?o\.|spol\.|a\.\s?s\.|v\.\s?o\.\s?s\.|k\.\s?s\.|z\.\s?s\.|o\.\s?p\.\s?s\.|z\.\s?ú\.|družstvo|se)\s*$`)

func (Czechia) VATFilingProfileDefaults(name string) country.VATProfileDefaults {
	return country.VATProfileDefaults{
		LegalPerson: legalForm.MatchString(strings.TrimSpace(name)), ReverseChargeCode: "4",
	}
}

func (Czechia) SummarizeVATFilings(in country.VATFilingsInput) country.VATSummary {
	summary := vat.ComputeReturn(in.Documents, vat.Options{IdentifiedPerson: in.IdentifiedPerson}).Summary()
	summary.Forms = []country.Form{country.FormReturn, country.FormControlStatement}
	if len(vat.ComputeRecapitulative(in.Documents)) > 0 {
		summary.Forms = append(summary.Forms, country.FormRecapitulative)
	}
	return summary
}

func (Czechia) WriteVATFiling(opts country.VATFormOptions) (country.File, error) {
	form, ok := map[country.Form]vat.Form{
		country.FormReturn: vat.FormReturn, country.FormControlStatement: vat.FormControlStatement,
		country.FormRecapitulative: vat.FormRecapitulative,
	}[opts.Form]
	if !ok {
		return country.File{}, fmt.Errorf("%w %s", country.ErrUnknownForm, opts.Form)
	}
	data, err := vat.EPO(vat.EPOOptions{
		Form: form, Documents: opts.Documents, Period: opts.Period,
		Taxpayer: taxpayer(opts.Filer, opts.IdentifiedPerson), FiledOn: opts.FiledOn, RcCode: opts.Filer.ReverseChargeCode,
	})
	if errors.Is(err, vat.ErrUnknownForm) {
		return country.File{}, fmt.Errorf("%w %s", country.ErrUnknownForm, opts.Form)
	}
	if err != nil {
		return country.File{}, fmt.Errorf("cz: %w", err)
	}
	return country.File{ContentType: xmlContentType, Data: data}, nil
}

func estimateIncomeTax(in country.IncomeTaxInput[IncomeTaxSettings]) (country.IncomeTaxEstimate[estimateDetails], error) {
	if err := in.Settings.validate(); err != nil {
		return country.IncomeTaxEstimate[estimateDetails]{}, err
	}
	e, err := incometax.EstimateYear(estimateOptions(in))
	if err != nil {
		return country.IncomeTaxEstimate[estimateDetails]{}, err
	}
	rows := make([]country.IncomeTaxRow, 0, len(e.Rows))
	for _, r := range e.Rows {
		rows = append(rows, country.IncomeTaxRow(r))
	}
	return country.IncomeTaxEstimate[estimateDetails]{
		Income: e.Income, Expenses: e.Expenses, Profit: e.Profit, Rows: rows,
		Details: estimateDetails{SideActivity: e.SideActivity, AppliedFlatRate: e.AppliedFlatRate},
	}, nil
}

func (Czechia) IncomeTaxYears() []int { return incometax.Years() }

func incomeTaxYear(year int) country.TaxYear[incometax.YearInfo] {
	info := country.TaxYear[incometax.YearInfo]{Years: incometax.Years()}
	if details, ok := incometax.Year(year); ok {
		info.AdvanceMonths, info.Details = incometax.TaxAdvanceMonths(), details
	}
	return info
}

func (c Czechia) Formats() []country.Format {
	return []country.Format{{
		Key: FormatISDOC, Suffix: ".isdoc", ContentType: xmlContentType, Archive: "isdoc.zip",
		Write: c.writeISDOC, Read: isdoc.Parse,
	}}
}

func (c Czechia) writeISDOC(inv *bill.Invoice, opts country.FormatOptions) (country.File, error) {
	data, err := isdoc.Write(isdoc.Options{Invoice: inv, UUID: opts.UUID, UnitNames: opts.UnitNames, UnitName: c.UnitName, Advances: opts.Advances})
	if err != nil {
		return country.File{}, err
	}
	return country.File{ContentType: xmlContentType, Data: data}, nil
}
