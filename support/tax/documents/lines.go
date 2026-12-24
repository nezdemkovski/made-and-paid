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
	var gross GrossLines
	lines := make([]NetLine, 0, len(net.Lines))
	for i, l := range net.Lines {
		line := NetLine{
			Price: *l.Item.Price,
			Sum:   *l.Sum,
			Total: lineTotal(inv, lineVersions{entered: inv.Lines[i], net: l}),
		}
		if vat := l.Taxes.Get(tax.CategoryVAT); net != inv && vat != nil && vat.Percent != nil {
			line.Sum, line.Total = gross.Add(vat, line.Total, inv.Currency.Def().Rescale)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

type grossGroup struct {
	rate                     tax.RateTotal
	document, converted, vat num.Amount
}

type GrossLines []grossGroup

func (lines *GrossLines) Add(vat *tax.Combo, amount num.Amount, convert func(num.Amount) num.Amount) (num.Amount, num.Amount) {
	group := tax.RateTotal{Country: vat.Country, Ext: vat.Ext, Percent: vat.Percent}
	i := 0
	for i < len(*lines) && !(*lines)[i].rate.Matches(&group) {
		i++
	}
	if i == len(*lines) {
		*lines = append(*lines, grossGroup{rate: group})
	}
	r := &(*lines)[i]
	r.document = decimal.Add(r.document, amount)
	after := convert(r.document)
	taxDue := decimal.IncludedVAT(after, *vat.Percent)
	gross := decimal.Sub(after, r.converted)
	base := decimal.Sub(gross, decimal.Sub(taxDue, r.vat))
	r.converted, r.vat = after, taxDue
	return base, gross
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
