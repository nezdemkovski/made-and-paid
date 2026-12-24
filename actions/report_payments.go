package actions

import (
	"context"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/db"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

func (e entryRow) paymentVAT(unit currency.Code) decimal.Money {
	if e.AfterAdvances == nil || len(e.AfterAdvances.V) == 0 {
		return decimal.NewMoney(decimal.MustParse(e.DocumentVAT))
	}
	amounts := make([]decimal.Money, len(e.AfterAdvances.V))
	for i, r := range e.AfterAdvances.V {
		amounts[i] = r.Vat.In(unit)
	}
	return reports.Sum(amounts)
}

func (e entryRow) selfAssessedCost(unit currency.Code) reports.PaymentCost {
	if e.SelfAssessedCost == nil || e.DocumentTotal == nil {
		return reports.PaymentCost{}
	}
	return reports.PaymentCost{
		Cost:          decimal.NewMoney(decimal.MustParse(*e.SelfAssessedCost)).In(unit),
		DocumentTotal: decimal.MustParse(*e.DocumentTotal),
	}
}

func paymentEntries(ctx context.Context, q *db.Query, scope reportquery.Scope, vat models.ReportVat, kind reports.EntryKind) ([]reports.Entry, error) {
	k, alias := invoicePaymentKind, "i"
	if kind == reports.EntryExpense {
		k, alias = expensePaymentKind, "e"
	}
	q = q.Join(k.payments+" as p", "p."+k.documentID, "=", alias+".id")
	if vat == models.ReportWithVat {
		return entriesOf(ctx, kind, scope.GrossPayments(q))
	}
	entries := []reports.Entry{}
	unit := reportCurrency(ctx)
	rows := scope.NetPayments(q, kind, vat).Cursor[entryRow](ctx)
	for row, err := range rows {
		if err != nil {
			return nil, err
		}
		entry := row.entry(kind, unit)
		previous := decimal.NewMoney(decimal.MustParse(row.Previous)).In(unit)
		input := reports.LocalPaymentInput{
			Amount:      entry.Amount,
			Previous:    previous,
			DocumentVAT: row.paymentVAT(unit),
		}
		if row.AdvanceTotal != nil {
			original := currency.Code(row.OriginalCurrency)
			input.AdvanceTotal = new(decimal.NewMoney(decimal.MustParse(*row.AdvanceTotal)).In(original))
			input.DocumentVAT = decimal.NewMoney(decimal.MustParse(row.OriginalVAT)).In(original)
			input.Previous = decimal.NewMoney(decimal.MustParse(row.OriginalPrevious)).In(original)
			input.OriginalAmount = new(decimal.NewMoney(decimal.MustParse(row.OriginalAmount)).In(original))
		}
		split := reports.SplitLocalPayment(input)
		entry.Amount = split.Net.Plus(row.selfAssessedCost(unit).ShareAfter(previous.Amount, entry.Amount.Amount))
		if row.IncomeTaxCost != nil {
			cost := reports.PaymentCost{Cost: decimal.NewMoney(decimal.MustParse(*row.IncomeTaxCost)).In(unit), DocumentTotal: decimal.MustParse(row.OriginalTotal)}
			entry.Amount = cost.ShareAfter(decimal.MustParse(row.OriginalPrevious), decimal.MustParse(row.OriginalAmount))
		}
		if vat == models.ReportVatOnly {
			entry.Amount = split.VAT
		}
		if scope.Group != reportquery.Individual {
			entries = reports.AppendByDateOwned(entries, entry)
		} else {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}
