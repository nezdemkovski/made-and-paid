package cz

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/l10n"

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
	_ VATFilings            = Czechia{}
	_ IncomeTax             = Czechia{}
	_ country.Formats       = Czechia{}
	_ country.Units         = Czechia{}
	_ country.Identities    = Czechia{}
	_ country.PaymentCodes  = Czechia{}
	_ country.LocalCurrency = Czechia{}
)

func Register(r *country.Registry) {
	r.Register(Czechia{})
	r.RegisterReader(FormatISDOC, isdoc.Parse)
}

func (Czechia) Code() string { return code.String() }

func (Czechia) Profile() country.Profile {
	return country.Profile{
		IdentifiedPerson: true,
		Capabilities: country.Capabilities{
			Fiscalization:             FiscalizationEET,
			VATFilings:                true,
			IncomeTax:                 true,
			VATThreshold:              true,
			DailyExchangeRates:        true,
			AutomaticPaymentReference: true,
			DomesticBankLookup:        true,
			PaymentQRCode:             true,
			VATReportingFields:        true,
			RegistrationGuidance:      true,
			LocalInvoiceFormat:        FormatISDOC,
			CompanyRegistry:           true,
		},
		Defaults: country.Defaults{DocumentLanguage: "cs", CashRegisterName: "Pokladna"},
	}
}

func (Czechia) RegistrationIdentity() cbc.Code { return isdoc.IdentityTypeICO }

func (Czechia) PaymentCodes() []country.PaymentCodeWriter {
	return []country.PaymentCodeWriter{{Format: spayd.Format, Encode: spayd.Encode}}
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

func (Czechia) WriteVATFiling(opts country.VATFormOptions[Filer]) (country.File, error) {
	form, ok := map[country.Form]vat.Form{
		country.FormReturn: vat.FormReturn, country.FormControlStatement: vat.FormControlStatement,
		country.FormRecapitulative: vat.FormRecapitulative,
	}[opts.Form]
	if !ok {
		return country.File{}, fmt.Errorf("%w %s", country.ErrUnknownForm, opts.Form)
	}
	data, err := vat.EPO(vat.EPOOptions{
		Form: form, Documents: opts.Documents, Period: opts.Period,
		Taxpayer: opts.Filer.taxpayer(opts.IdentifiedPerson), FiledOn: opts.FiledOn, RcCode: opts.Filer.RcCode,
	})
	if errors.Is(err, vat.ErrUnknownForm) {
		return country.File{}, fmt.Errorf("%w %s", country.ErrUnknownForm, opts.Form)
	}
	if err != nil {
		return country.File{}, fmt.Errorf("cz: %w", err)
	}
	return country.File{ContentType: xmlContentType, Data: data}, nil
}

func (Czechia) EstimateIncomeTax(in country.IncomeTaxInput[IncomeTaxSettings]) (country.IncomeTaxEstimate[EstimateDetails], error) {
	if err := in.Settings.validate(); err != nil {
		return country.IncomeTaxEstimate[EstimateDetails]{}, err
	}
	e, err := incometax.EstimateYear(estimateOptions(in))
	if err != nil {
		return country.IncomeTaxEstimate[EstimateDetails]{}, err
	}
	rows := make([]country.IncomeTaxRow, 0, len(e.Rows))
	for _, r := range e.Rows {
		rows = append(rows, country.IncomeTaxRow(r))
	}
	return country.IncomeTaxEstimate[EstimateDetails]{
		Income: e.Income, Expenses: e.Expenses, Profit: e.Profit, Rows: rows,
		Details: EstimateDetails{SideActivity: e.SideActivity, AppliedFlatRate: e.AppliedFlatRate},
	}, nil
}

func (Czechia) IncomeTaxYear(year int) country.TaxYear[incometax.YearInfo] {
	info := country.TaxYear[incometax.YearInfo]{Years: incometax.Years()}
	if details, ok := incometax.Year(year); ok {
		info.AdvanceMonths, info.Details = incometax.TaxAdvanceMonths(), details
	}
	return info
}

func (c Czechia) Formats() map[country.FormatKey]country.FormatWriter {
	return map[country.FormatKey]country.FormatWriter{FormatISDOC: c.writeISDOC}
}

func (c Czechia) writeISDOC(inv *bill.Invoice, opts country.FormatOptions) (country.File, error) {
	data, err := isdoc.Write(isdoc.Options{Invoice: inv, UUID: opts.UUID, UnitNames: opts.UnitNames, UnitName: c.UnitName, Advances: opts.Advances})
	if err != nil {
		return country.File{}, err
	}
	return country.File{ContentType: xmlContentType, Data: data}, nil
}
