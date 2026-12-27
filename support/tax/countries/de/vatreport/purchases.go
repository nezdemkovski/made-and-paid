package vatreport

import (
	"maps"
	"slices"
	"strings"

	"github.com/invopop/gobl/num"
	"go.laravel.com/date"

	"app/models"
	"app/support/money"
	"app/support/tax/countries/de/accounting"
	"app/support/tax/decimal"
)

func (a *aggregate) AddPurchase(e models.Expense, payments []Receipt) {
	on := supplyDate(e.IssuedOn, e.TaxableFulfillmentDue)
	if e.EUPurchase == models.EUGoods {
		on = goodsDate(on, e.IssuedOn)
		payments = nil
	} else if !e.TransferredTaxLiability && e.ReceivedOn != nil && on.Before(*e.ReceivedOn) {
		on = *e.ReceivedOn
	}
	if !a.period.contains(on) && !(e.EUPurchase == models.EUService && slices.ContainsFunc(payments, func(p Receipt) bool { return p.PaidOn.Before(on) && a.period.contains(p.PaidOn) })) {
		return
	}
	if a.period.SmallBusiness && e.VatPayer {
		a.issue(ReviewStatus)
	}
	if a.period.SmallBusiness && !e.TransferredTaxLiability {
		return
	}
	s := Source{ID: e.ID, Kind: Expense, Number: str(e.Number)}.withLines(e.Lines.V, nil)
	tax := money.MustAmount(e.VatTotalLocal)
	share := 100
	if e.VATDeductionPercent != nil {
		share = *e.VATDeductionPercent
	}
	if e.TransferredTaxLiability && e.EUPurchase != models.EUUnclassified && len(e.VatRows.V) > 0 {
		if !e.VatPayer || a.period.SmallBusiness {
			share = 0
		}
		if e.VATDeductionPercent == nil && e.VatPayer && !a.period.SmallBusiness {
			a.issue(ReviewPurchase)
		}
		input := InputAcquisition
		if e.EUPurchase == models.EUService {
			input = InputService
		}
		taxByDate := make(map[date.Date]num.Amount)
		for _, r := range e.VatRows.V {
			base, tax := money.MustAmount(r.BaseLocal), money.MustAmount(r.VatLocal)
			rate := money.MustAmount(r.Rate)
			box := Acquisition
			switch {
			case rate.Compare(decimal.Int(7)) == 0:
				box = ReducedAcquisition
			case rate.Compare(decimal.Int(19)) != 0:
				a.issue(ReviewPurchase)
				a.add(s, on, Review, base, tax)
				continue
			}
			if e.EUPurchase == models.EUService {
				box = ReceivedService
			}
			a.recognize(on, r, money.MustAmount(e.Total), payments, e.Currency, e.ExchangeRate, false, Expense, func(day date.Date, b, t num.Amount) {
				a.add(s.withLines(e.Lines.V, &r.Rate), day, box, b, t)
				taxByDate[day] = decimal.Add(taxByDate[day], t)
			})
		}
		if share > 0 {
			a.deduct(s, input, taxByDate, share)
		}
		return
	}
	supplier := ""
	if e.Supplier != nil {
		supplier = str(e.Supplier.V.Country)
	}
	if e.TransferredTaxLiability || !tax.IsZero() && !e.VatPayer || !accounting.DomesticInputVAT(supplier, tax) {
		a.issue(ReviewPurchase)
		a.add(s, on, Review, money.MustAmount(e.SubtotalLocal), tax)
		return
	}
	if tax.IsZero() {
		return
	}
	if e.ReceivedOn == nil || e.VATDeductionPercent == nil {
		a.issue(ReviewPurchase)
	}
	a.add(s, on, Input, decimal.Zero(), percent(tax, share))
}

func (a *aggregate) deduct(s Source, box Box, taxByDate map[date.Date]num.Amount, share int) {
	dates := slices.SortedFunc(maps.Keys(taxByDate), func(x, y date.Date) int { return strings.Compare(x.String(), y.String()) })
	total, previous := decimal.Zero(), decimal.Zero()
	for _, day := range dates {
		total = decimal.Add(total, taxByDate[day])
		next := percent(total, share)
		a.add(s, day, box, decimal.Zero(), decimal.Sub(next, previous))
		previous = next
	}
}
