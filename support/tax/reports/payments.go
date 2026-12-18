package reports

import "app/support/tax/decimal"

type LocalPaymentInput struct {
	Amount      decimal.Money
	Previous    decimal.Money
	DocumentVAT decimal.Money
}

type PaymentSplit struct {
	Net decimal.Money
	VAT decimal.Money
}

func SplitLocalPayment(d LocalPaymentInput) PaymentSplit {
	remaining := decimal.Max(decimal.Zero(), decimal.Sub(d.DocumentVAT.Amount.Abs(), d.Previous.Amount.Abs()))
	part := decimal.Min(d.Amount.Amount.Abs(), remaining)
	if d.Amount.IsNegative() {
		part = part.Negate()
	}
	vat := d.Amount
	vat.Amount = part
	return PaymentSplit{Net: d.Amount.Minus(vat), VAT: vat}
}

func AppendByDateOwned(entries []Entry, entry Entry) []Entry {
	if n := len(entries); n > 0 && entries[n-1].Date == entry.Date {
		entries[n-1].Amount = entries[n-1].Amount.Plus(entry.Amount)
		return entries
	}
	return append(entries, entry)
}
