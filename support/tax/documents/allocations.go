package documents

import (
	"errors"
	"sort"

	"app/support/tax/decimal"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
)

const zeroPercentScale = 3

type RateAmount struct {
	Percent num.Percentage
	Amount  num.Amount
}

type RateRow struct {
	Percent num.Percentage
	Base    num.Amount
	VAT     num.Amount
}

type SplitOptions struct {
	Currency currency.Code
	Amount   num.Amount
	Rates    []RateRow
}

var ErrMixedRateSigns = errors.New("documents: VAT rates with opposite signs")

func SplitPayment(opts SplitOptions) ([]RateAmount, error) {
	cur := opts.Currency.Def()
	amount := cur.Rescale(opts.Amount)
	gross := decimal.Zero()
	type rate struct {
		percent num.Percentage
		total   num.Amount
	}
	var rates []rate
	for _, r := range opts.Rates {
		if total := decimal.Add(r.Base, r.VAT); !total.IsZero() {
			if len(rates) > 0 && total.IsNegative() != rates[0].total.IsNegative() {
				return nil, ErrMixedRateSigns
			}
			rates = append(rates, rate{r.Percent, total})
			gross = decimal.Add(gross, total)
		}
	}
	if len(rates) == 0 {
		return []RateAmount{{Percent: num.MakePercentage(0, 0), Amount: amount}}, nil
	}
	parts := make([]RateAmount, 0, len(rates))
	left := amount.Abs()
	remainingGross := gross.Abs()
	withinGross := left.Compare(remainingGross) <= 0
	for i, r := range rates {
		part := left
		if i < len(rates)-1 {
			part = decimal.ProportionAt(decimal.Share{Amount: amount.Abs(), Part: r.total, Total: gross}, cur.Subunits)
			if withinGross {
				remainingGross = decimal.Sub(remainingGross, r.total.Abs())
				minimum := decimal.Sub(left, remainingGross)
				part = decimal.Max(minimum, decimal.Min(part, r.total.Abs()))
			}
			part = cur.Rescale(decimal.Min(left, part))
		}
		left = decimal.Sub(left, part)
		if amount.IsNegative() {
			part = part.Negate()
		}
		parts = append(parts, RateAmount{Percent: r.percent, Amount: part})
	}
	return parts, nil
}

type DiscountOptions struct {
	Invoice      *bill.Invoice
	ExchangeRate num.Amount
	Percent      num.Percentage
}

func DiscountOwned(opts DiscountOptions) ([]RateAmount, error) {
	inv, err := PrepareOwned(opts.Invoice, Options{ExchangeRate: opts.ExchangeRate})
	if err != nil {
		return nil, err
	}
	bases := []RateAmount{{Percent: num.MakePercentage(0, zeroPercentScale), Amount: inv.Totals.Sum}}
	if vat := vatRates(inv); len(vat) > 0 {
		bases = make([]RateAmount, 0, len(vat))
		for _, r := range vat {
			p := num.MakePercentage(0, zeroPercentScale)
			if r.Percent != nil {
				p = *r.Percent
			}
			bases = append(bases, RateAmount{Percent: p, Amount: r.Base})
		}
	}
	sort.SliceStable(bases, func(i, j int) bool { return bases[i].Percent.Compare(bases[j].Percent) > 0 })
	cur := inv.Currency.Def()
	amounts := []RateAmount{}
	for _, b := range bases {
		amount := cur.Rescale(opts.Percent.Of(b.Amount)).Negate()
		if amount.IsZero() {
			continue
		}
		amounts = append(amounts, RateAmount{Percent: b.Percent, Amount: amount})
	}
	return amounts, nil
}

func AfterDeductions(code currency.Code, rates []*tax.RateTotal, deductions []RateRow) []RateRow {
	if len(deductions) == 0 {
		return nil
	}
	cur := code.Def()
	deducted := &tax.CategoryTotal{Code: tax.CategoryVAT}
	for _, d := range deductions {
		p := d.Percent
		deducted.Rates = append(deducted.Rates, &tax.RateTotal{
			Percent: &p, Base: cur.Rescale(d.Base), Amount: cur.Rescale(d.VAT),
		})
	}
	vat := &tax.CategoryTotal{Code: tax.CategoryVAT}
	for _, r := range rates {
		vat.Rates = append(vat.Rates, &tax.RateTotal{
			Percent: r.Percent, Base: cur.Rescale(r.Base), Amount: cur.Rescale(r.Amount),
		})
	}

	after := (&tax.Total{Categories: []*tax.CategoryTotal{vat}}).
		Merge((&tax.Total{Categories: []*tax.CategoryTotal{deducted}}).Negate()).
		Category(tax.CategoryVAT).Rates
	out := make([]RateRow, 0, len(after))
	for _, r := range after {
		p := num.MakePercentage(0, zeroPercentScale)
		if r.Percent != nil {
			p = *r.Percent
		}
		out = append(out, RateRow{Percent: p, Base: r.Base, VAT: r.Amount})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Percent.Compare(out[j].Percent) > 0 })
	return out
}

func UntaxedAdvance(paid num.Amount, taxed []num.Amount) num.Amount {
	for _, amount := range taxed {
		paid = decimal.Sub(paid, amount)
	}
	return decimal.Max(decimal.Zero(), paid)
}

func CoveringPayment(payable num.Amount, payments []num.Amount) int {
	paid := decimal.Zero()
	for i, amount := range payments {
		paid = decimal.Add(paid, amount)
		if payable.IsNegative() && paid.Compare(payable) <= 0 || !payable.IsNegative() && paid.Compare(payable) >= 0 {
			return i
		}
	}
	return -1
}
