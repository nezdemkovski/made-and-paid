package actions

import (
	"context"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/tax/decimal"
)

type TravellerRefundForm struct {
	Month  int              `json:"month"`
	Amount *numeric.Decimal `json:"amount"`
}

func (f *TravellerRefundForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Month, rule.Between(1, monthsInVat)), rule.Field(&f.Amount, rule.Required, rule.Min(0), rule.Max(99_999_999_999_999), rule.DecimalBetween(0, 2)))
}

func SaveTravellerRefunds(ctx context.Context, accountID int64, year int, f TravellerRefundForm) error {
	filings, company, err := vatFilings(ctx, accountID)
	if err != nil {
		return err
	}
	period, err := ParseVatPeriod(year, strconv.Itoa(f.Month)+"m")
	if err != nil || !company.VatPayer() || period.From > models.Today(ctx).String() {
		return errVatPeriodInvalid.On("month")
	}
	docs, err := vatDocuments(ctx, accountID, period.From, period.To)
	if err != nil {
		return err
	}
	eligible, _ := eligibleVATDocuments(filings, docs)
	if filingInput(eligible, false).IdentifiedPerson {
		return errVatPeriodInvalid.On("month")
	}
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		_, err := db.Table("vat_traveller_refunds").Upsert(ctx, []db.Values{{"account_id": accountID, "year": year, "month": f.Month, "amount": *f.Amount}}, []string{"account_id", "year", "month"}, []string{"amount"})
		return err
	})
}

type monthlyTravellerRefunds [monthsInVat]decimal.Money

func travellerRefundsOf(ctx context.Context, accountID int64, year int) (monthlyTravellerRefunds, error) {
	var refunds monthlyTravellerRefunds
	rows, err := db.Select[struct {
		Month  int             `db:"month"`
		Amount numeric.Decimal `db:"amount"`
	}](ctx, "select month,amount from vat_traveller_refunds where account_id=? and year=?", accountID, year)
	if err != nil {
		return refunds, err
	}
	for _, row := range rows {
		refunds[row.Month-1] = decimal.FromNumeric(row.Amount)
	}
	return refunds, nil
}

func (refunds monthlyTravellerRefunds) forPeriod(p VatPeriod) decimal.Money {
	if p.Month != nil {
		return refunds[*p.Month-1].OrZero()
	}
	end := *p.Quarter * 3
	sum := decimal.ZeroMoney()
	for _, amount := range refunds[end-3 : end] {
		sum = sum.Plus(amount.OrZero())
	}
	return sum
}
