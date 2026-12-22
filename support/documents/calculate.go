package documents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	gobltax "github.com/invopop/gobl/tax"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax"
	"app/support/tax/country"
	"app/support/tax/decimal"
	taxdocs "app/support/tax/documents"
	"app/support/tax/regimes"
)

const goblDocPath = "$.doc"

var Registry = sync.OnceValue(tax.NewRegistry)

func exchangeRate(c Calculation) (num.Amount, error) {
	rate, err := money.ToAmount(money.Trim(orOne(c.ExchangeRate)))
	if err != nil {
		return num.Amount{}, fmt.Errorf("documents: exchange rate: %w", err)
	}
	return rate, nil
}

func taxOptions(c Calculation) (taxdocs.Options, error) {
	rate, err := exchangeRate(c)
	if err != nil {
		return taxdocs.Options{}, err
	}
	opts := taxdocs.Options{
		RoundTotal:   c.RoundTotal,
		ExchangeRate: rate,
		Validate:     c.Validate,
		UnitNames:    make([]string, 0, len(c.Lines)),
		UnitKey:      Registry().UnitKey,
	}
	for _, l := range c.Lines {
		opts.UnitNames = append(opts.UnitNames, l.UnitName)
	}
	return opts, nil
}

func orOne(d numeric.Decimal) numeric.Decimal {
	if d.IsZero() {
		return numeric.FromInt(1)
	}
	return d
}

var ErrDocumentInvalid = apierr.New(http.StatusUnprocessableEntity, "DOCUMENT_INVALID", "The document is invalid")

func Calculate(ctx context.Context, c Calculation) (Totals, error) {
	if len(c.Lines) == 0 {
		local := c.Currency
		if country := c.country(); country != "" {
			local = regimes.Currency(country)
		}
		return scaledTotals(Totals{VatRows: []models.VatRow{}, LineSummaries: []models.LineSummary{}}, c.Currency, local)
	}
	inv, err := pricingInvoice(ctx, c)
	if err != nil {
		return Totals{}, err
	}
	opts, err := taxOptions(c)
	if err != nil {
		return Totals{}, err
	}
	if country := c.country(); country != "" {
		opts.LocalCurrency = currency.Code(regimes.Currency(country))
	}
	opts.LocalTotals = Registry().LocalTotals
	calc, err := taxdocs.CalculateOwned(inv, opts)
	if err != nil {
		return Totals{}, refused(err)
	}
	advances, err := taxAdvances(c.Advances)
	if err != nil {
		return Totals{}, err
	}
	after, err := balancesAfterAdvances(calc, advances, opts.LocalCurrency)
	if err != nil {
		return Totals{}, refused(err)
	}
	totals := totalsOf(calc, c.SelfAssessed, after)
	document := string(calc.Invoice.Currency)
	local := document
	if calc.Foreign {
		local = string(opts.LocalCurrency)
	}
	return scaledTotals(totals, document, local)
}

func scaledTotals(totals Totals, document, local string) (Totals, error) {
	for _, group := range []struct {
		code   string
		values []*numeric.Decimal
	}{
		{document, []*numeric.Decimal{&totals.Subtotal, &totals.VatTotal, &totals.Rounding, &totals.Total, &totals.AdvancesTotal, &totals.Payable}},
		{local, []*numeric.Decimal{&totals.SubtotalLocal, &totals.VatTotalLocal, &totals.TotalLocal}},
	} {
		for _, amount := range group.values {
			if !money.FitsCurrency(*amount, group.code) {
				return Totals{}, apierr.New(http.StatusUnprocessableEntity, "DOCUMENT_PRECISION_INVALID", "Document totals must fit the precision of their currency.").On("lines")
			}
			*amount = money.WithPrecision(*amount, group.code)
		}
	}
	return totals, nil
}

type afterAdvances struct {
	doc   []taxdocs.RateRow
	local []taxdocs.RateRow
}

func localVATRates(calc *taxdocs.Calculation) []*gobltax.RateTotal {
	if !calc.Foreign || calc.Local == nil {
		return nil
	}
	if calc.Local.Taxes == nil {
		return nil
	}
	if vat := calc.Local.Taxes.Category(gobltax.CategoryVAT); vat != nil {
		return vat.Rates
	}
	return nil
}

func totalsOf(calc *taxdocs.Calculation, selfAssessed bool, after afterAdvances) Totals {
	t := calc.Invoice.Totals
	local := localVATRates(calc)
	rows := make([]models.VatRow, 0, len(calc.VATRates))
	for i, r := range calc.VATRates {
		row := models.VatRow{
			Rate: percent(r.Percent), Base: money.FromAmount(r.Base), Vat: money.FromAmount(r.Amount), Total: money.FromAmount(calc.RateTotals[i]),
			BaseLocal: money.FromAmount(r.Base), VatLocal: money.FromAmount(r.Amount),
		}
		if l := matching(local, r); l != nil {
			row.BaseLocal, row.VatLocal = money.FromAmount(l.Base), money.FromAmount(l.Amount)
		}
		rows = append(rows, row)
	}
	summaries := make([]models.LineSummary, 0, len(calc.Invoice.Lines))
	for i, l := range calc.Invoice.Lines {
		s := models.LineSummary{Amount: decp(l.Sum)}
		if i < len(calc.Lines) {
			s.Base, s.NetUnitPrice, s.WithVat = money.FromAmount(calc.Lines[i].Sum), money.FromAmount(calc.Lines[i].Price), money.FromAmount(calc.Lines[i].Total)
		}
		summaries = append(summaries, s)
	}
	totals := Totals{
		Subtotal: money.FromAmount(t.Total), VatTotal: money.FromAmount(t.Tax), Total: money.FromAmount(t.Total),
		VatRows: rows, LineSummaries: summaries, Payable: money.FromAmount(t.Total),
		SubtotalLocal: money.FromAmount(t.Total), VatTotalLocal: money.FromAmount(t.Tax), TotalLocal: money.FromAmount(t.Total),
	}
	if calc.Local != nil {
		totals.SubtotalLocal, totals.VatTotalLocal, totals.TotalLocal = money.FromAmount(calc.Local.Sum), money.FromAmount(calc.Local.Tax), money.FromAmount(calc.Local.Sum)
	}
	if selfAssessed {
		return totals
	}
	totals.Rounding = decp(t.Rounding)
	totals.Total = money.FromAmount(t.Payable)
	totals.TotalLocal = money.FromAmount(t.Payable)
	if calc.Local != nil {
		totals.TotalLocal = money.FromAmount(calc.Local.Payable)
	}
	totals.AdvancesTotal = decp(t.Advances)
	totals.Payable = money.FromAmount(t.Payable)
	if t.Due != nil {
		totals.Payable = money.FromAmount(*t.Due)
	}
	if after.doc != nil {
		totals.VatRowsAfterAdvances = make([]models.AdvanceVatRow, 0, len(after.doc))
		for _, r := range after.doc {
			row := models.AdvanceVatRow{Rate: money.FromPercentage(r.Percent), Base: money.FromAmount(r.Base), Vat: money.FromAmount(r.VAT), BaseLocal: money.FromAmount(r.Base), VatLocal: money.FromAmount(r.VAT)}
			for _, l := range after.local {
				if l.Percent.Compare(r.Percent) == 0 {
					row.BaseLocal, row.VatLocal = money.FromAmount(l.Base), money.FromAmount(l.VAT)
				}
			}
			totals.VatRowsAfterAdvances = append(totals.VatRowsAfterAdvances, row)
		}
	}
	return totals
}

func matching(rates []*gobltax.RateTotal, r *gobltax.RateTotal) *gobltax.RateTotal {
	for _, l := range rates {
		if l.Matches(r) {
			return l
		}
	}
	return nil
}

func taxAdvances(advances []models.InvoiceAdvance) ([]country.Advance, error) {
	out := make([]country.Advance, 0, len(advances))
	for _, a := range advances {
		total, err := money.ToAmount(a.Total)
		if err != nil {
			return nil, err
		}
		rate, err := money.ToAmount(a.ExchangeRate)
		if err != nil {
			return nil, err
		}
		item := country.Advance{Number: value(a.Number), Reference: value(a.PaymentReference), Total: total, ExchangeRate: rate}
		for _, row := range a.VatRows {
			p, err := money.ToPercentage(row.Rate)
			if err != nil {
				return nil, err
			}
			base, baseErr := money.ToAmount(row.Base)
			vat, vatErr := money.ToAmount(row.Vat)
			baseLocal, baseLocalErr := money.ToAmount(row.BaseLocal)
			vatLocal, vatLocalErr := money.ToAmount(row.VatLocal)
			if err := errors.Join(baseErr, vatErr, baseLocalErr, vatLocalErr); err != nil {
				return nil, err
			}
			item.Rows = append(item.Rows, country.VATRow{Rate: p, Base: decimal.NewMoney(base), VAT: decimal.NewMoney(vat)})
			item.LocalRows = append(item.LocalRows, country.VATRow{Rate: p, Base: decimal.NewMoney(baseLocal), VAT: decimal.NewMoney(vatLocal)})
		}
		out = append(out, item)
	}
	return out, nil
}

func balancesAfterAdvances(calc *taxdocs.Calculation, advances []country.Advance, localCurrency currency.Code) (afterAdvances, error) {
	var deductions []taxdocs.RateRow
	for _, a := range advances {
		for _, r := range a.Rows {
			deductions = append(deductions, taxdocs.RateRow{Percent: r.Rate, Base: r.Base.Amount, VAT: r.VAT.Amount})
		}
	}
	after := afterAdvances{doc: taxdocs.AfterDeductions(calc.Invoice.Currency, calc.VATRates, deductions)}
	if !calc.Foreign || len(after.doc) == 0 {
		return after, nil
	}
	inv := calc.Invoice
	local, ok := country.Capability[country.LocalCurrency](Registry(), inv.GetRegime().String())
	if !ok {
		var rows []taxdocs.RateRow
		for _, a := range advances {
			for _, r := range a.LocalRows {
				rows = append(rows, taxdocs.RateRow{Percent: r.Rate, Base: r.Base.Amount, VAT: r.VAT.Amount})
			}
		}
		after.local = taxdocs.AfterDeductions(localCurrency, localVATRates(calc), rows)
		return after, nil
	}
	for _, r := range after.doc {
		balance := country.VATRow{Rate: r.Percent, Base: decimal.NewMoney(r.Base), VAT: decimal.NewMoney(r.VAT)}
		row, err := local.LocalSettlement(inv, inv.RegimeDef().Currency, balance, advances)
		if err != nil {
			return afterAdvances{}, err
		}
		after.local = append(after.local, taxdocs.RateRow{Percent: row.Rate, Base: row.Base.Amount, VAT: row.VAT.Amount})
	}
	return after, nil
}

func decp(a *num.Amount) numeric.Decimal {
	if a == nil {
		return numeric.Decimal{}
	}
	return money.FromAmount(*a)
}

func percent(p *num.Percentage) numeric.Decimal {
	if p == nil {
		return numeric.Decimal{}
	}
	return money.FromPercentage(*p)
}

type faultTarget struct{ field, code string }

var faultRules = map[string]faultTarget{
	"GOBL-EU-EN16931-BILL-INVOICE-04": {"supplier_address", "SUPPLIER_ADDRESS_REQUIRED"},
	"GOBL-EU-EN16931-BILL-INVOICE-05": {"client_address", "CONTACT_ADDRESS_REQUIRED"},
	"GOBL-EU-EN16931-BILL-INVOICE-07": {"due_on", "DOCUMENT_DUE_DATE_REQUIRED"},
}

var faultFields = []struct {
	path  *regexp.Regexp
	field string
	code  string
}{
	{regexp.MustCompile(`^supplier\.tax_id`), "supplier_vat_no", "SUPPLIER_VAT_ID_INVALID"},
	{regexp.MustCompile(`^customer\.tax_id`), "client_vat_no", "CONTACT_VAT_ID_INVALID"},
	{regexp.MustCompile(`^lines`), "lines", "DOCUMENT_LINES_INVALID"},
	{regexp.MustCompile(`^currency|^exchange_rates`), "exchange_rate", "EXCHANGE_RATE_INVALID"},
	{regexp.MustCompile(`^payment\.instructions`), "bank_account_id", "BANK_ACCOUNT_INVALID"},
}

func faultOf(rule, path string) (field, code string) {
	if f, ok := faultRules[rule]; ok {
		return f.field, f.code
	}
	for _, f := range faultFields {
		if f.path.MatchString(path) {
			return f.field, f.code
		}
	}
	return "document", ""
}

func refused(err error) error {
	var r *taxdocs.RefusedError
	if !errors.As(err, &r) {
		return err
	}
	var ge *gobl.Error
	if !errors.As(r.Err, &ge) || ge.Faults() == nil {
		return ErrDocumentInvalid.With("errors", map[string][]string{"document": {r.Err.Error()}})
	}
	fields := map[string][]string{}
	codes := map[string]bool{}
	var known, messages, unmapped []string
	for _, f := range ge.Faults().List() {
		paths := f.Paths()
		if len(paths) == 0 {
			paths = []string{""}
		}
		for _, p := range paths {
			field, code := faultOf(string(f.Code()), strings.TrimPrefix(strings.TrimPrefix(p, goblDocPath), "."))
			fields[field] = append(fields[field], f.Message())
			codes[code] = true
			if code != "" && !slices.Contains(known, code) {
				known = append(known, code)
			}
			if code == "" && !slices.Contains(unmapped, f.Message()) {
				unmapped = append(unmapped, f.Message())
			}
		}
		messages = append(messages, f.Message())
	}
	e := ErrDocumentInvalid.With("errors", fields)
	if codes[""] && len(known) > 0 {
		known = append(known, ErrDocumentInvalid.Code)
		messages = unmapped
	}
	if len(known) > 0 {
		e = e.With("faults", known)
	}
	if len(codes) == 1 && !codes[""] {
		for code := range codes {
			e = e.With("fault", code)
		}
	}
	e.Message = strings.Join(messages, "; ")
	return e
}
