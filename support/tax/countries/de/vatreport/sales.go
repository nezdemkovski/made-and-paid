package vatreport

import (
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"

	"app/models"
	"app/support/money"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

func (a *aggregate) sale(i models.Invoice, payments []Receipt) {
	on := supplyDate(i.IssuedOn, i.TaxableFulfillmentDue)
	if i.DocumentType == models.DocumentTypeCorrection {
		on = i.IssuedOn
		if a.period.contains(on) && !a.period.Cash {
			a.issue(ReviewPeriod)
		}
	}
	total := decimal.Sub(money.MustAmount(i.Total), money.MustAmount(i.AdvancesTotal))
	source := Source{ID: i.ID, Kind: Invoice, Number: str(i.Number), VATID: str(i.Client.V.VatNo)}
	rows := i.VatRows.V
	if i.VatRowsAfterAdvances != nil {
		rows = nil
		for _, r := range i.VatRowsAfterAdvances.V {
			rows = append(rows, models.VatRow{Rate: r.Rate, BaseLocal: r.BaseLocal, VatLocal: r.VatLocal})
		}
	}
	untaxed := decimal.Zero()
	for _, advance := range i.Advances.V {
		if len(advance.VatRows) == 0 {
			untaxed = decimal.Add(untaxed, money.MustAmount(advance.Total))
		}
	}
	if !untaxed.IsZero() {
		if a.period.contains(on) {
			a.issue(ReviewReceipts)
		}
		rows = append([]models.VatRow(nil), rows...)
		gross := decimal.Add(total, untaxed)
		for j, row := range rows {
			rows[j].BaseLocal = money.FromAmount(fraction(money.MustAmount(row.BaseLocal), total, gross))
			rows[j].VatLocal = money.FromAmount(fraction(money.MustAmount(row.VatLocal), total, gross))
		}
	}
	taxDoc := i.DocumentType == models.DocumentTypeTaxDocument
	proforma := i.DocumentType == models.DocumentTypeProforma
	if taxDoc {
		payments = []Receipt{{InvoiceID: i.ID, PaidOn: on, Amount: total}}
	}
	if !a.period.Payer {
		if i.VATTurnoverClass != nil && *i.VATTurnoverClass != reports.TurnoverIncluded || i.TransferredTaxLiability && str(i.Client.V.Country) != l10n.DE.String() {
			return
		}
		base := decimal.Zero()
		for _, r := range rows {
			base = decimal.Add(base, money.MustAmount(r.BaseLocal))
		}
		if len(rows) == 0 && i.VatRowsAfterAdvances == nil {
			base = money.MustAmount(i.SubtotalLocal)
		}

		allocate(base, total, payments, func(p Receipt, part num.Amount) {
			if !a.period.AsOf.IsZero() && p.PaidOn.After(a.period.AsOf) {
				return
			}
			p.Amount = part
			a.receipts = append(a.receipts, p)
		})
		return
	}
	if !i.Supplier.V.VatPayer {
		if a.period.contains(on) && !proforma {
			a.issue(ReviewSupply)
			a.add(source, on, Review, money.MustAmount(i.SubtotalLocal), decimal.Zero())
		}
		return
	}
	zero := decimal.Zero()
	for _, r := range rows {
		base, tax := money.MustAmount(r.BaseLocal), money.MustAmount(r.VatLocal)
		if base.IsZero() && tax.IsZero() {
			continue
		}
		if i.TransferredTaxLiability || r.Rate.IsZero() {
			zero = decimal.Add(zero, base)
			continue
		}
		source = source.withLines(i.Lines.V, &r.Rate)
		box := Review
		rate := money.MustAmount(r.Rate)
		switch {
		case rate.Compare(decimal.Int(19)) == 0:
			box = Standard
		case rate.Compare(decimal.Int(7)) == 0:
			box = Reduced
		}
		if box == Review && a.period.contains(on) {
			a.issue(ReviewSupply)
		}
		if taxDoc {
			a.add(source, on, box, base, tax)
			continue
		}
		processedBase, processedTax := decimal.Zero(), decimal.Zero()
		cumulative := decimal.Zero()
		for _, p := range payments {
			if !a.period.Cash && !proforma && !p.PaidOn.Before(on) {
				continue
			}
			cumulative = decimal.Add(cumulative, p.Amount)
			if a.period.contains(p.PaidOn) && a.period.Cash && i.DocumentType == models.DocumentTypeCorrection {
				a.issue(ReviewPeriod)
			}
			if a.period.contains(p.PaidOn) && (total.IsZero() || cumulative.Abs().Compare(total.Abs()) > 0 || proforma) {
				a.issue(ReviewReceipts)
			}
			nextBase, nextTax := fraction(base, cumulative, total), fraction(tax, cumulative, total)
			a.add(source, p.PaidOn, box, decimal.Sub(nextBase, processedBase), decimal.Sub(nextTax, processedTax))
			processedBase, processedTax = nextBase, nextTax
		}
		if !a.period.Cash && !proforma {
			a.add(source, on, box, decimal.Sub(base, processedBase), decimal.Sub(tax, processedTax))
		}
	}
	if !proforma && !zero.IsZero() {
		source.Position, source.Positions = 0, nil
		a.zero(i, source, on, zero)
	}
}

func fraction(value, paid, total num.Amount) num.Amount {
	if total.IsZero() {
		return decimal.Zero()
	}
	if paid.Abs().Compare(total.Abs()) > 0 {
		paid = total
	}
	return decimal.Proportion(decimal.Share{Amount: value, Part: paid, Total: total})
}

func allocate(base, total num.Amount, payments []Receipt, emit func(Receipt, num.Amount)) {
	previous, paid := decimal.Zero(), decimal.Zero()
	for _, p := range payments {
		paid = decimal.Add(paid, p.Amount)
		next := fraction(base, paid, total)
		emit(p, decimal.Sub(next, previous))
		previous = next
	}
}
