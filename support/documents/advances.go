package documents

import (
	"errors"

	"github.com/invopop/gobl/currency"

	"app/models"
	"app/support/money"
	"app/support/tax/country"
	"app/support/tax/decimal"
	taxdocs "app/support/tax/documents"
)

type afterAdvances struct {
	doc   []taxdocs.RateRow
	local []taxdocs.RateRow
}

func taxAdvances(advances []models.InvoiceAdvance) ([]country.Advance, error) {
	out := make([]country.Advance, 0, len(advances))
	for _, a := range advances {
		total, err := money.ToAmount(a.Total)
		if err != nil {
			return nil, err
		}
		rate, err := money.ToAmount(a.ExchangeRate)
		if err != nil {
			return nil, err
		}
		item := country.Advance{Number: value(a.Number), Reference: value(a.PaymentReference), Total: total, ExchangeRate: rate}
		for _, row := range a.VatRows {
			p, err := money.ToPercentage(row.Rate)
			if err != nil {
				return nil, err
			}
			base, baseErr := money.ToAmount(row.Base)
			vat, vatErr := money.ToAmount(row.Vat)
			baseLocal, baseLocalErr := money.ToAmount(row.BaseLocal)
			vatLocal, vatLocalErr := money.ToAmount(row.VatLocal)
			if err := errors.Join(baseErr, vatErr, baseLocalErr, vatLocalErr); err != nil {
				return nil, err
			}
			item.Rows = append(item.Rows, country.VATRow{Rate: p, Base: decimal.NewMoney(base), VAT: decimal.NewMoney(vat)})
			item.LocalRows = append(item.LocalRows, country.VATRow{Rate: p, Base: decimal.NewMoney(baseLocal), VAT: decimal.NewMoney(vatLocal)})
		}
		out = append(out, item)
	}
	return out, nil
}

func balancesAfterAdvances(calc *taxdocs.Calculation, advances []country.Advance, localCurrency currency.Code) (afterAdvances, error) {
	var deductions []taxdocs.RateRow
	for _, a := range advances {
		for _, r := range a.Rows {
			deductions = append(deductions, taxdocs.RateRow{Percent: r.Rate, Base: r.Base.Amount, VAT: r.VAT.Amount})
		}
	}
	after := afterAdvances{doc: taxdocs.AfterDeductions(calc.Invoice.Currency, calc.VATRates, deductions)}
	if !calc.Foreign || len(after.doc) == 0 {
		return after, nil
	}
	inv := calc.Invoice
	local, ok := country.Capability[country.LocalCurrency](Registry(), inv.GetRegime().String())
	if !ok {
		var rows []taxdocs.RateRow
		for _, a := range advances {
			for _, r := range a.LocalRows {
				rows = append(rows, taxdocs.RateRow{Percent: r.Rate, Base: r.Base.Amount, VAT: r.VAT.Amount})
			}
		}
		after.local = taxdocs.AfterDeductions(localCurrency, localVATRates(calc), rows)
		return after, nil
	}
	for _, r := range after.doc {
		balance := country.VATRow{Rate: r.Percent, Base: decimal.NewMoney(r.Base), VAT: decimal.NewMoney(r.VAT)}
		row, err := local.LocalSettlement(inv, inv.RegimeDef().Currency, balance, advances)
		if err != nil {
			return afterAdvances{}, err
		}
		after.local = append(after.local, taxdocs.RateRow{Percent: row.Rate, Base: row.Base.Amount, VAT: row.VAT.Amount})
	}
	return after, nil
}

func (after afterAdvances) rows() []models.AdvanceVatRow {
	if after.doc == nil {
		return nil
	}
	rows := make([]models.AdvanceVatRow, 0, len(after.doc))
	for _, r := range after.doc {
		row := models.AdvanceVatRow{Rate: money.FromPercentage(r.Percent), Base: money.FromAmount(r.Base), Vat: money.FromAmount(r.VAT), BaseLocal: money.FromAmount(r.Base), VatLocal: money.FromAmount(r.VAT)}
		for _, l := range after.local {
			if l.Percent.Compare(r.Percent) == 0 {
				row.BaseLocal, row.VatLocal = money.FromAmount(l.Base), money.FromAmount(l.VAT)
			}
		}
		rows = append(rows, row)
	}
	return rows
}
