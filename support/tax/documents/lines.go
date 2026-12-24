package documents

import (
	"encoding/json"
	"fmt"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/decimal"
)

type NetLine struct {
	Price num.Amount
	Sum   num.Amount
	Total num.Amount
}

func NetLines(inv *bill.Invoice) ([]NetLine, error) {
	net, err := withoutIncludedTaxes(inv)
	if err != nil {
		return nil, &RefusedError{Err: err}
	}
	lines := make([]NetLine, 0, len(net.Lines))
	for i, l := range net.Lines {
		line := NetLine{
			Price: *l.Item.Price,
			Sum:   *l.Sum,
			Total: lineTotal(inv, lineVersions{entered: inv.Lines[i], net: l}),
		}
		if vat := l.Taxes.Get(tax.CategoryVAT); net != inv && vat != nil && vat.Percent != nil {
			line.Sum = grossLineBase(inv, line.Total, *vat.Percent)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func grossLineBase(inv *bill.Invoice, total num.Amount, rate num.Percentage) num.Amount {
	cur := inv.Currency.Def()
	return cur.Rescale(decimal.Div(total, decimal.Add(decimal.Int(1), rate.Base())))
}

type lineVersions struct {
	entered *bill.Line
	net     *bill.Line
}

func lineTotal(inv *bill.Invoice, l lineVersions) num.Amount {
	cur := inv.Currency.Def()
	if inv.Tax != nil && inv.Tax.PricesInclude != "" {
		return cur.Rescale(*l.entered.Sum)
	}
	total := *l.net.Sum
	if vat := l.net.Taxes.Get(tax.CategoryVAT); vat != nil && vat.Percent != nil {
		total = decimal.Add(total, decimal.Mul(total, vat.Percent.Base()))
	}
	return cur.Rescale(total)
}

func withoutIncludedTaxes(inv *bill.Invoice) (*bill.Invoice, error) {
	if inv.Tax == nil || inv.Tax.PricesInclude == "" {
		return inv, nil
	}
	data, err := json.Marshal(inv)
	if err != nil {
		return nil, fmt.Errorf("copy invoice: %w", err)
	}
	cp := new(bill.Invoice)
	if err := json.Unmarshal(data, cp); err != nil {
		return nil, fmt.Errorf("copy invoice: %w", err)
	}
	if err := cp.RemoveIncludedTaxes(); err != nil {
		return nil, err
	}
	return cp, nil
}
