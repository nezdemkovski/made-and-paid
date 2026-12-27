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
	_ country.VATFilings     = Czechia{}
	_ models.IncomeTaxModule = Czechia{}
	_ country.Formats        = Czechia{}
	_ country.Units          = Czechia{}
	_ country.PaymentCodes   = Czechia{}
	_ country.LocalCurrency  = Czechia{}
	_ country.ExchangeRates  = Czechia{}
	_ country.BankDirectory  = Czechia{}
	_ country.SupplyNotes    = Czechia{}
)

func Register(r *country.Registry) {
	r.Register(Czechia{})
}

func (Czechia) Code() string { return code.String() }

func (Czechia) Profile() country.Profile {
	return country.Profile{
		Invoice:          country.InvoiceRules{DomesticReverseChargeBuyerID: true, IssueAdvancesToday: true, UnspecifiedAdvance: true},
		IdentifiedPerson: true,
		Capabilities: country.Capabilities{
			Fiscalization:             FiscalizationEET,
			VATFilings:                true,
			IncomeTax:                 true,
			VATThreshold:              true,
			AutomaticPaymentReference: true,
			PaymentQRCode:             true,
			VATReportingFields:        true,
			RegistrationGuidance:      true,
			CompanyRegistry:           true,
			PaymentAdjustment:         &country.PaymentAdjustment{Currency: "CZK", Limit: "1.99"},
		},
		Defaults:         country.Defaults{DocumentLanguage: "cs", CashRegisterName: "Pokladna"},
		PaymentReference: country.PaymentReference{MaxLength: 10, Pattern: `^\d*$`},
	}
}

func (Czechia) PaymentCodes() []country.PaymentCodeWriter {
	return []country.PaymentCodeWriter{{Format: spayd.Format, Encode: spayd.Encode}}
}

func (Czechia) ExchangeRateSource() string { return "ČNB" }

func (Czechia) ExchangeRateOn(ctx context.Context, currency string, day date.Date) (country.ExchangeRate, error) {
	t, err := cnb.RateOn(ctx, currency, day)
	if errors.Is(err, cnb.ErrNoTable) {
		return country.ExchangeRate{}, country.ErrNoExchangeRate
	}
	return country.ExchangeRate{PublishedOn: t.Date, Rate: t.Rate}, err
}

func (Czechia) DomesticBankAccount(number string, _ date.Date) (country.BankAccount, bool) {
	d := spayd.Details(number)
	if d == nil {
		return country.BankAccount{}, false
	}
	return country.BankAccount{Number: d.Number, IBAN: d.IBAN, BIC: d.BIC, Valid: d.Valid}, true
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

func (Czechia) AssessGoods(f country.GoodsFacts) country.GoodsDecision {
	member := vat.IntraCommunityGoodsBuyer(f.Buyer.String(), f.BuyerVATID, f.On.String())
	return country.GoodsDecision{CrossBorder: f.Treatment(code, member), AllowedDeclaration: country.VATExemptWithoutDeduction}
}

func (Czechia) IssuedSupplyNote(d country.VATDocument) country.SupplyNote {
	switch vat.IssuedEUSupply(d) {
	case vat.SupplyGoods, vat.SupplyTransfer:
		return country.SupplyNoteExemptEUGoods
	case vat.SupplyTriangulation:
		return country.SupplyNoteTriangulation
	default:
		if !d.ReverseCharge {
			return country.SupplyNoteNone
		}
		return country.SupplyNoteReverseCharge
	}
}

func (Czechia) SummarizeVATFilings(in country.VATFilingsInput) country.VATSummary {
	summary := vat.ComputeReturn(in.Documents, vat.Options{IdentifiedPerson: in.IdentifiedPerson, Supplement: in.Supplement, CommissionedCars: in.CommissionedCars, Settlement: in.Settlement, TravellerRefunds: in.TravellerRefunds}).Summary()
	summary.Forms = []country.Form{country.FormReturn}
	if !in.IdentifiedPerson {
		summary.Forms = append(summary.Forms, country.FormControlStatement)
	}
	recapDocs := in.RecapDocuments
	if recapDocs == nil {
		recapDocs = in.Documents
	}
	rows, reviews := vat.RecapitulativeWithReviews(recapDocs)
	summary.RecapReviews = reviews
	if len(rows) > 0 {
		summary.Forms = append(summary.Forms, country.FormRecapitulative)
	}
	return summary
}

var filingForms = map[country.Form]vat.Form{
	country.FormReturn: vat.FormReturn, country.FormControlStatement: vat.FormControlStatement,
	country.FormRecapitulative: vat.FormRecapitulative,
}

func epoOptions(opts country.VATFormOptions) vat.EPOOptions {
	return vat.EPOOptions{
		Supplement: opts.Supplement, CommissionedCars: opts.CommissionedCars, Settlement: opts.Settlement, TravellerRefunds: opts.TravellerRefunds,
		Form: filingForms[opts.Form], Documents: opts.Documents, EarlierDocuments: opts.EarlierDocuments, Period: opts.Period,
		Taxpayer: taxpayer(opts.Filer, opts.IdentifiedPerson), FiledOn: opts.FiledOn, RcCode: opts.Filer.ReverseChargeCode,
	}
}

func (Czechia) VATFilingRestrictions(opts country.VATFormOptions) map[country.Form]country.VATRestriction {
	blocked := epoOptions(opts).Restrictions()
	out := make(map[country.Form]country.VATRestriction, len(blocked))
	for form, kind := range filingForms {
		if reason := blocked[kind]; reason != "" {
			out[form] = reason
		}
	}
	return out
}

func (Czechia) WriteVATFiling(opts country.VATFormOptions) (country.File, error) {
	data, err := vat.EPO(epoOptions(opts))
	if errors.Is(err, vat.ErrUnknownForm) {
		return country.File{}, fmt.Errorf("%w %s", country.ErrUnknownForm, opts.Form)
	}
	if err != nil {
		return country.File{}, fmt.Errorf("cz: %w", err)
	}
	return country.File{ContentType: xmlContentType, Data: data}, nil
}

func estimateIncomeTax(in country.IncomeTaxInput[IncomeTaxSettings]) (country.IncomeTaxEstimate[models.IncomeTaxDetails], error) {
	if err := in.Settings.validate(); err != nil {
		return country.IncomeTaxEstimate[models.IncomeTaxDetails]{}, err
	}
	e, err := incometax.EstimateYear(estimateOptions(in))
	if err != nil {
		return country.IncomeTaxEstimate[models.IncomeTaxDetails]{}, err
	}
	rows := make([]country.IncomeTaxRow, 0, len(e.Rows))
	for _, r := range e.Rows {
		rows = append(rows, country.IncomeTaxRow(r))
	}
	return country.IncomeTaxEstimate[models.IncomeTaxDetails]{
		Income: e.Income, Expenses: e.Expenses, Profit: e.Profit, Rows: rows,
		Details: models.IncomeTaxDetails{SideActivity: e.SideActivity, AppliedFlatRate: e.AppliedFlatRate},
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
		Write: c.writeISDOC, Read: isdoc.Parse, Expenses: true,
	}}
}

func (c Czechia) writeISDOC(inv *bill.Invoice, opts country.FormatOptions) (country.File, error) {
	data, err := isdoc.Write(isdoc.Options{Invoice: inv, UUID: opts.UUID, UnitNames: opts.UnitNames, UnitName: c.UnitName, Advances: opts.Advances})
	if err != nil {
		return country.File{}, err
	}
	return country.File{ContentType: xmlContentType, Data: data}, nil
}
