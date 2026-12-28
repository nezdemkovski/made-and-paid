package vatreport

import (
	"time"

	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

func (a *aggregate) AddSale(i models.Invoice, payments []Receipt) {
	on := supplyDate(i.IssuedOn, i.TaxableFulfillmentDue)
	if a.period.SmallBusiness {
		if i.Supplier.V.VatPayer {
			if a.period.contains(on) || a.period.contains(i.IssuedOn) {
				a.issue(ReviewStatus)
			}
			for _, p := range payments {
				if a.period.contains(p.PaidOn) {
					a.issue(ReviewStatus)
					break
				}
			}
		}
		return
	}
	if i.DocumentType == models.DocumentTypeCorrection {
		on = i.IssuedOn
		if a.period.contains(on) && !a.period.Cash {
			a.issue(ReviewPeriod)
		}
	}
	total := decimal.Sub(money.MustAmount(i.Total), money.MustAmount(i.AdvancesTotal))
	source := Source{ID: i.ID, Kind: Invoice, Number: str(i.Number), VATID: str(i.Client.V.VatNo)}
	rows := a.settlementBands(i, on, total)
	taxDoc := i.DocumentType == models.DocumentTypeTaxDocument
	proforma := i.DocumentType == models.DocumentTypeProforma
	if taxDoc {
		payments = []Receipt{{InvoiceID: i.ID, PaidOn: on, Amount: total}}
	}
	if !a.period.Worksheet {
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
			p.InvoiceID = i.ID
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
	if a.period.Cash && i.DocumentType == models.DocumentTypeCorrection && i.Total.IsZero() {
		if a.period.contains(on) {
			a.issue(ReviewPeriod)
			for _, row := range rows {
				a.add(source.withLines(i.Lines.V, &row.Rate), on, Review, money.MustAmount(row.BaseLocal), money.MustAmount(row.VatLocal))
			}
		}
		return
	}
	if !proforma && !taxDoc {
		zero := decimal.Zero()
		for _, row := range i.VatRows.V {
			if i.TransferredTaxLiability || row.Rate.IsZero() {
				zero = decimal.Add(zero, money.MustAmount(row.BaseLocal))
			}
		}
		if !zero.IsZero() {
			a.zero(i, source, on, zero)
		}
	}
	for _, r := range rows {
		base, tax := money.MustAmount(r.BaseLocal), money.MustAmount(r.VatLocal)
		if base.IsZero() && tax.IsZero() {
			continue
		}
		if i.TransferredTaxLiability || r.Rate.IsZero() {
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
		refund := i.DocumentType == models.DocumentTypeCorrection && total.IsNegative()
		a.recognize(on, r, total, payments, i.Currency, i.ExchangeRate, a.period.Cash || proforma || refund, Invoice, func(day date.Date, b, t num.Amount) {
			if proforma {
				a.issue(ReviewReceipts)
			}
			if i.DocumentType == models.DocumentTypeCorrection {
				a.issue(ReviewPeriod)
			}
			a.add(source, day, box, b, t)
		})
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

type monthlyConversion struct {
	foreign num.Amount
	euros   num.Amount
}

func (c *monthlyConversion) add(part, quote num.Amount) num.Amount {
	c.foreign = decimal.Add(c.foreign, part)
	next := convert(c.foreign, quote)
	delta := decimal.Sub(next, c.euros)
	c.euros = next
	return delta
}

func (a *aggregate) recognize(on date.Date, row models.VatRow, total num.Amount, payments []Receipt, currency string, rate numeric.Decimal, cash bool, kind SourceKind, emit func(date.Date, num.Amount, num.Amount)) {
	base, tax := money.MustAmount(row.BaseLocal), money.MustAmount(row.VatLocal)
	foreign := currency != "" && currency != "EUR"
	if foreign {
		base, tax = money.MustAmount(row.Base), money.MustAmount(row.Vat)
	}
	var month date.Date
	var monthlyBase, monthlyTax monthlyConversion
	processedBase, processedTax, paid := decimal.Zero(), decimal.Zero(), decimal.Zero()
	for _, p := range payments {
		if !cash && !p.PaidOn.Before(on) {
			continue
		}
		paid = decimal.Add(paid, p.Amount)
		nextBase, nextTax := fraction(base, paid, total), fraction(tax, paid, total)
		part, vat := decimal.Sub(nextBase, processedBase), decimal.Sub(nextTax, processedTax)
		processedBase, processedTax = nextBase, nextTax
		priorInput := kind == Expense && p.PaidOn.Before(date.Date{Year: a.period.Year, Month: time.Month(a.period.Month), Day: 1})
		if !priorInput && !a.period.contains(p.PaidOn) {
			continue
		}
		if total.IsZero() || paid.Abs().Compare(total.Abs()) > 0 {
			a.issue(ReviewReceipts)
		}
		if foreign {
			quote, ok := a.period.Quotes[MonthlyRate{Month: date.Date{Year: p.PaidOn.Year, Month: p.PaidOn.Month, Day: 1}, Currency: currency}]
			if !ok {
				a.issue(ReviewRate)
				continue
			}
			if month.Year != p.PaidOn.Year || month.Month != p.PaidOn.Month {
				month = p.PaidOn
				monthlyBase, monthlyTax = monthlyConversion{}, monthlyConversion{}
			}
			part = monthlyBase.add(part, quote)
			vat = monthlyTax.add(vat, quote)
		}
		emit(p.PaidOn, part, vat)
	}
	if cash || !a.period.contains(on) {
		return
	}
	b, t := decimal.Sub(base, processedBase), decimal.Sub(tax, processedTax)
	if foreign && paid.IsZero() {
		b, t = money.MustAmount(row.BaseLocal), money.MustAmount(row.VatLocal)
	}
	if b.IsZero() && t.IsZero() {
		return
	}
	if foreign && !paid.IsZero() {
		if rate.IsZero() {
			a.issue(ReviewRate)
			return
		}
		b, t = atSupplyRate(b, rate), atSupplyRate(t, rate)
	}
	emit(on, b, t)
}

func convert(amount, quote num.Amount) num.Amount {
	return decimal.Proportion(decimal.Share{Amount: amount, Part: decimal.Int(1), Total: quote})
}

func supplyValue(amount, rate numeric.Decimal) numeric.Decimal {
	return money.FromAmount(atSupplyRate(money.MustAmount(amount), rate))
}

func atSupplyRate(amount num.Amount, rate numeric.Decimal) num.Amount {
	return decimal.Proportion(decimal.Share{Amount: amount, Part: money.MustAmount(rate), Total: decimal.Int(1)})
}

func (a *aggregate) settlementBands(i models.Invoice, on date.Date, total num.Amount) []models.VatRow {
	rows := i.VatRows.V
	if i.VatRowsAfterAdvances != nil {
		rows = nil
		for _, r := range i.VatRowsAfterAdvances.V {
			row := models.VatRow{Rate: r.Rate, Base: r.Base, Vat: r.Vat, BaseLocal: r.BaseLocal, VatLocal: r.VatLocal}
			if a.period.Worksheet && i.Currency != "EUR" && !i.ExchangeRate.IsZero() {
				row.BaseLocal = supplyValue(r.Base, i.ExchangeRate)
				row.VatLocal = supplyValue(r.Vat, i.ExchangeRate)
			}
			rows = append(rows, row)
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
			rows[j].Base = money.FromAmount(fraction(money.MustAmount(row.Base), total, gross))
			rows[j].Vat = money.FromAmount(fraction(money.MustAmount(row.Vat), total, gross))
			rows[j].BaseLocal = money.FromAmount(fraction(money.MustAmount(row.BaseLocal), total, gross))
			rows[j].VatLocal = money.FromAmount(fraction(money.MustAmount(row.VatLocal), total, gross))
		}
	}
	return rows
}
