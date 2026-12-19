package cz

import (
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/countries/cz/incometax"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

func (c Czechia) IncomeTaxSchedule(year int) country.TaxYear[models.IncomeTaxSchedule] {
	info := c.IncomeTaxYear(year)
	out := country.TaxYear[models.IncomeTaxSchedule]{Years: info.Years, AdvanceMonths: info.AdvanceMonths}
	d := info.Details
	out.Details.Constants = models.TaxYearConstants{
		MinSocial: fromMoney(d.Minimums.Social), MinSocialBase: fromMoney(d.Minimums.SocialBase),
		MinReducedSocial: fromMoneyPtr(d.Minimums.ReducedSocial), MinReducedSocialBase: fromMoneyPtr(d.Minimums.ReducedSocialBase),
		MinHealth: fromMoney(d.Minimums.Health), BasicDiscount: fromMoney(d.BasicDiscount), SpouseDiscount: fromMoney(d.SpouseDiscount),
		SpouseIncomeLimit: fromMoney(d.SpouseIncomeLimit), ChildBenefits: make([]numeric.Decimal, 0, len(d.ChildBenefits)),
		MortgageCap: fromMoney(d.MortgageCap), MortgageCapAfter2021: fromMoney(d.MortgageCapAfter2021), SavingsCap: fromMoney(d.SavingsCap),
	}
	for _, period := range d.SocialAdvancePeriods {
		out.Details.SocialPrefill = append(out.Details.SocialPrefill, models.SocialPrefill{
			FromMonth: period.FromMonth, Normal: fromMoney(period.Normal), Reduced: fromMoney(period.Reduced),
		})
	}
	for _, b := range d.ChildBenefits {
		out.Details.Constants.ChildBenefits = append(out.Details.Constants.ChildBenefits, fromMoney(b))
	}
	return out
}

func (c Czechia) EstimateIncomeTaxFrom(in country.IncomeTaxInput[models.IncomeTaxRecords]) (country.IncomeTaxEstimate[models.IncomeTaxDetails], error) {
	e, err := c.EstimateIncomeTax(country.IncomeTaxInput[IncomeTaxSettings]{
		Year: in.Year, Months: in.Months, Income: in.Income, Expenses: in.Expenses,
		CurrentIncome: in.CurrentIncome, CurrentExpenses: in.CurrentExpenses, Settings: settingsOf(in.Settings),
	})
	if err != nil {
		return country.IncomeTaxEstimate[models.IncomeTaxDetails]{}, err
	}
	return country.IncomeTaxEstimate[models.IncomeTaxDetails]{
		Income: e.Income, Expenses: e.Expenses, Profit: e.Profit, Rows: e.Rows,
		Details: models.IncomeTaxDetails{SideActivity: e.Details.SideActivity, AppliedFlatRate: e.Details.AppliedFlatRate},
	}, nil
}

func settingsOf(r models.IncomeTaxRecords) IncomeTaxSettings {
	s, y := r.Settings, r.Year
	d := y.Deductions.V
	out := IncomeTaxSettings{
		AccountingType: incometax.AccountingType(s.AccountingType), FlatRate: s.FlatRate,
		ReducedSocialInsurance: y.ReducedSocialInsurance, VoluntarySocialInsurance: y.VoluntarySocialInsurance,
		EmploymentSocialBase: toMoney(y.EmploymentSocialBase), EETOff: y.EETOff,
		ApplyBasicDiscount: y.ApplyBasicDiscount, SpouseMonths: y.SpouseMonths, SpouseHandicappedMonths: y.SpouseHandicappedMonths,
		Deductions: incometax.Deductions{
			Gifts: toMoneys(d.Gifts), Pension: toMoneys(d.Pension), LifeInsurance: toMoneys(d.LifeInsurance),
			LongTermCare: toMoneys(d.LongTermCare), Investment: toMoneys(d.Investment),
			Mortgages: make([]incometax.Mortgage, 0, len(d.Mortgages)),
		},
	}
	if s.FlatTaxBand != nil {
		out.FlatTaxBand = incometax.FlatTaxBand(*s.FlatTaxBand)
	}
	for _, a := range y.Advances.V {
		out.Advances = append(out.Advances, incometax.Advance{
			Month: a.Month, Social: toMoney(a.Social), Health: toMoney(a.Health), IncomeTax: toMoney(a.IncomeTax),
			SideActivity: a.SideActivity, Inactive: a.Inactive, InsuredLeave: a.InsuredLeave,
		})
	}
	for _, m := range d.Mortgages {
		out.Deductions.Mortgages = append(out.Deductions.Mortgages, incometax.Mortgage{
			Amount: toMoney(m.Amount), Months: m.Months, AcquiredAfter2021: m.AcquiredAfter2021,
		})
	}
	for _, c := range y.Children.V {
		out.Children = append(out.Children, incometax.Child(c))
	}
	return out
}

func fromMoney(m decimal.Money) numeric.Decimal { return money.FromAmount(m.Round().Amount) }

func fromMoneyPtr(m *decimal.Money) *numeric.Decimal {
	if m == nil {
		return nil
	}
	d := fromMoney(*m)
	return &d
}

func toMoney(d numeric.Decimal) decimal.Money { return decimal.NewMoney(money.MustAmount(d)) }

func toMoneys(list []numeric.Decimal) []decimal.Money {
	if list == nil {
		return nil
	}
	out := make([]decimal.Money, 0, len(list))
	for _, v := range list {
		out = append(out, toMoney(v))
	}
	return out
}
