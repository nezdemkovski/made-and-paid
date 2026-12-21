package isdoc

import (
	"fmt"
	"slices"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"

	"app/support/tax/countries/cz/localcurrency"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/documents"
)

type amountPair struct{ local, document num.Amount }

func (a amountPair) plus(b amountPair) amountPair {
	return amountPair{decimal.Add(a.local, b.local), decimal.Add(a.document, b.document)}
}

func (a amountPair) minus(b amountPair) amountPair {
	return amountPair{decimal.Sub(a.local, b.local), decimal.Sub(a.document, b.document)}
}

type taxAmounts struct{ base, vat amountPair }

func (a taxAmounts) gross() amountPair { return a.base.plus(a.vat) }

type vatGroup struct {
	percent         num.Percentage
	billed, claimed taxAmounts
}

type deposit struct {
	number, reference string
	percent           *num.Percentage
	base, gross       amountPair
}

type moneyFields struct {
	foreign, reverseSigns bool
	local, document       currency.Code
	convert               func(num.Amount) num.Amount
	groups                []vatGroup
	deposits              []deposit
	rounding, paid        amountPair
}

func (m moneyFields) pair(a num.Amount) amountPair { return amountPair{m.convert(a), a} }

func (m moneyFields) write(w *writer, name string, value amountPair, localFirst bool) {
	format := func(a num.Amount, code currency.Code) string {
		if m.reverseSigns {
			a = a.Negate()
		}
		return money(a, code)
	}
	if m.foreign && !localFirst {
		w.el(name+"Curr", format(value.document, m.document))
	}
	w.el(name, format(value.local, m.local))
	if m.foreign && localFirst {
		w.el(name+"Curr", format(value.document, m.document))
	}
}

func groupFor(groups *[]vatGroup, percent num.Percentage) *vatGroup {
	i := slices.IndexFunc(*groups, func(g vatGroup) bool { return g.percent.Amount().Compare(percent.Amount()) == 0 })
	if i >= 0 {
		return &(*groups)[i]
	}
	*groups = append(*groups, vatGroup{percent: percent})
	return &(*groups)[len(*groups)-1]
}

func localVAT(t *tax.Total) []*tax.RateTotal {
	if t != nil {
		if vat := t.Category(tax.CategoryVAT); vat != nil {
			return vat.Rates
		}
	}
	return nil
}

func documentMoney(inv *bill.Invoice, localCode currency.Code, advances []country.Advance, reverse bool) (moneyFields, error) {
	out := moneyFields{foreign: inv.Currency != localCode, reverseSigns: reverse, local: localCode, document: inv.Currency, convert: func(a num.Amount) num.Amount { return a }}
	t := inv.Totals
	localTotals := country.LocalTotals{Sum: t.Total, Tax: t.Tax, Taxes: t.Taxes}
	if out.foreign {
		var err error
		localTotals, err = localcurrency.Totals(inv, localCode)
		if err != nil {
			return moneyFields{}, err
		}

		if currency.Convert(inv.ExchangeRates, inv.Currency, localCode, decimal.Zero()) == nil {
			return moneyFields{}, fmt.Errorf("isdoc: exchange rate from %s to %s is missing", inv.Currency, localCode)
		}
		out.convert = func(a num.Amount) num.Amount { return *currency.Convert(inv.ExchangeRates, inv.Currency, localCode, a) }
	}
	if t.Rounding != nil {
		out.rounding = out.pair(*t.Rounding)
	}
	localRates := localVAT(localTotals.Taxes)
	net := amountPair{localTotals.Sum, t.Total}
	for i, r := range localVAT(t.Taxes) {
		percent := num.MakePercentage(0, 2)
		if r.Percent != nil {
			percent = *r.Percent
		}
		group := groupFor(&out.groups, percent)
		base := amountPair{localRates[i].Base, r.Base}
		group.billed.base = group.billed.base.plus(base)
		group.billed.vat = group.billed.vat.plus(amountPair{localRates[i].Amount, r.Amount})
		net = net.minus(base)
	}
	if len(out.groups) == 0 || !net.document.IsZero() || !net.local.IsZero() {
		group := groupFor(&out.groups, num.MakePercentage(0, 2))
		group.billed.base = group.billed.base.plus(net)
	}
	for _, advance := range advances {
		if len(advance.Rows) == 0 {
			total := out.pair(advance.Total)
			out.paid = out.paid.plus(total)
			out.deposits = append(out.deposits, deposit{number: advance.Number, reference: advance.Reference, gross: total})
			continue
		}
		remaining := advance.Total
		for i, row := range advance.Rows {
			base, vat := out.pair(row.Base.Amount), out.pair(row.VAT.Amount)
			if out.foreign && i < len(advance.LocalRows) {
				base.local, vat.local = advance.LocalRows[i].Base.Amount, advance.LocalRows[i].VAT.Amount
			}
			g := groupFor(&out.groups, row.Rate)
			g.claimed.base = g.claimed.base.plus(base)
			g.claimed.vat = g.claimed.vat.plus(vat)
			gross := base.plus(vat)
			percent := row.Rate
			out.deposits = append(out.deposits, deposit{advance.Number, advance.Reference, &percent, base, gross})
			remaining = decimal.Sub(remaining, gross.document)
		}

		out.rounding = out.rounding.minus(out.pair(remaining))
	}
	if out.foreign {
		for i := range out.groups {
			g := &out.groups[i]
			if g.claimed.base.document.IsZero() {
				continue
			}
			balance := country.VATRow{
				Rate: g.percent,
				Base: decimal.NewMoney(g.billed.base.minus(g.claimed.base).document),
				VAT:  decimal.NewMoney(g.billed.vat.minus(g.claimed.vat).document),
			}
			local, err := localcurrency.Settlement(inv, localCode, balance, advances)
			if err != nil {
				return moneyFields{}, err
			}
			g.billed.base.local = decimal.Add(g.claimed.base.local, local.Base.Amount)
			g.billed.vat.local = decimal.Add(g.claimed.vat.local, local.VAT.Amount)
		}
	}
	if len(advances) == 0 && inv.Payment != nil {
		for _, record := range inv.Payment.Advances {
			if documents.AdvanceKind(record.Meta[documents.MetaKeyAdvanceKind]) == documents.AdvanceDeposit {
				out.paid = out.paid.plus(out.pair(record.Amount))
			}
		}
	}
	return out, nil
}

func (m moneyFields) writeDeposits(w *writer, taxed bool) {
	collection, element := "NonTaxedDeposits", "NonTaxedDeposit"
	if taxed {
		collection, element = "TaxedDeposits", "TaxedDeposit"
	}
	started := false
	for _, d := range m.deposits {
		if (d.percent != nil) != taxed {
			continue
		}
		if !started {
			w.open(collection)
			started = true
		}
		w.open(element)
		w.el("ID", d.number)
		w.el("VariableSymbol", d.reference)
		if taxed {
			m.write(w, "TaxableDepositAmount", d.base, false)
			m.write(w, "TaxInclusiveDepositAmount", d.gross, false)
			w.open("ClassifiedTaxCategory")
			w.el("Percent", d.percent.StringWithoutSymbol())
			w.el("VATCalculationMethod", string(methodFromNet))
			w.close("ClassifiedTaxCategory")
		} else {
			m.write(w, "DepositAmount", d.gross, false)
		}
		w.close(element)
	}
	if started {
		w.close(collection)
	}
}

func (m moneyFields) writeTotals(w *writer) amountPair {
	var billed, claimed taxAmounts
	w.open("TaxTotal")
	for _, g := range m.groups {
		w.open("TaxSubTotal")
		m.write(w, "TaxableAmount", g.billed.base, false)
		m.write(w, "TaxAmount", g.billed.vat, false)
		m.write(w, "TaxInclusiveAmount", g.billed.gross(), false)
		m.write(w, "AlreadyClaimedTaxableAmount", g.claimed.base, false)
		m.write(w, "AlreadyClaimedTaxAmount", g.claimed.vat, false)
		m.write(w, "AlreadyClaimedTaxInclusiveAmount", g.claimed.gross(), false)
		m.write(w, "DifferenceTaxableAmount", g.billed.base.minus(g.claimed.base), false)
		m.write(w, "DifferenceTaxAmount", g.billed.vat.minus(g.claimed.vat), false)
		m.write(w, "DifferenceTaxInclusiveAmount", g.billed.gross().minus(g.claimed.gross()), false)
		w.open("TaxCategory")
		w.el("Percent", g.percent.StringWithoutSymbol())
		w.close("TaxCategory")
		w.close("TaxSubTotal")
		billed.base, billed.vat = billed.base.plus(g.billed.base), billed.vat.plus(g.billed.vat)
		claimed.base, claimed.vat = claimed.base.plus(g.claimed.base), claimed.vat.plus(g.claimed.vat)
	}
	m.write(w, "TaxAmount", billed.vat, false)
	w.close("TaxTotal")

	difference := billed.gross().minus(claimed.gross())
	payable := difference.plus(m.rounding).minus(m.paid)
	w.open("LegalMonetaryTotal")
	m.write(w, "TaxExclusiveAmount", billed.base, true)
	m.write(w, "TaxInclusiveAmount", billed.gross(), true)
	m.write(w, "AlreadyClaimedTaxExclusiveAmount", claimed.base, true)
	m.write(w, "AlreadyClaimedTaxInclusiveAmount", claimed.gross(), true)
	m.write(w, "DifferenceTaxExclusiveAmount", billed.base.minus(claimed.base), true)
	m.write(w, "DifferenceTaxInclusiveAmount", difference, true)
	m.write(w, "PayableRoundingAmount", m.rounding, true)
	m.write(w, "PaidDepositsAmount", m.paid, true)
	m.write(w, "PayableAmount", payable, true)
	w.close("LegalMonetaryTotal")
	return payable
}
