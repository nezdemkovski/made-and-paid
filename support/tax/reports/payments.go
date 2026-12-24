package reports

import (
	"app/support/tax/decimal"

	"github.com/invopop/gobl/num"
)

type LocalPaymentInput struct {
	Amount         decimal.Money
	Previous       decimal.Money
	DocumentVAT    decimal.Money
	AdvanceTotal   *decimal.Money
	OriginalAmount *decimal.Money
}

type PaymentSplit struct {
	Net decimal.Money
	VAT decimal.Money
}

func SplitLocalPayment(d LocalPaymentInput) PaymentSplit {
	if d.AdvanceTotal != nil && d.AdvanceTotal.IsPositive() {
		original := d.Amount
		if d.OriginalAmount != nil {
			original = *d.OriginalAmount
		}
		amount := func(paid decimal.Money) num.Amount {
			part := decimal.Min(d.AdvanceTotal.Amount, decimal.Max(decimal.Zero(), paid.Amount))
			return decimal.ProportionAt(decimal.Share{Amount: d.DocumentVAT.Amount, Part: part, Total: d.AdvanceTotal.Amount}, original.Scale())
		}
		vat := d.Amount
		vat.Amount = decimal.Sub(amount(d.Previous.Plus(original)), amount(d.Previous))
		if d.OriginalAmount != nil {
			vat.Amount = decimal.ProportionAt(decimal.Share{Amount: d.Amount.Amount, Part: vat.Amount, Total: original.Amount}, d.Amount.Scale())
		}
		return PaymentSplit{Net: d.Amount.Minus(vat), VAT: vat}
	}
	low, high := decimal.Zero(), d.DocumentVAT.Amount
	if high.IsNegative() {
		low, high = high, low
	}
	cover := func(paid num.Amount) num.Amount { return decimal.Min(high, decimal.Max(low, paid)) }
	vat := d.Amount
	vat.Amount = decimal.Sub(cover(decimal.Add(d.Previous.Amount, d.Amount.Amount)), cover(d.Previous.Amount))
	return PaymentSplit{Net: d.Amount.Minus(vat), VAT: vat}
}

func AppendByDateOwned(entries []Entry, entry Entry) []Entry {
	if n := len(entries); n > 0 && entries[n-1].Date == entry.Date {
		entries[n-1].Amount = entries[n-1].Amount.Plus(entry.Amount)
		return entries
	}
	return append(entries, entry)
}
