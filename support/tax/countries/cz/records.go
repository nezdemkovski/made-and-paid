package cz

import (
	"time"

	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/countries/cz/incometax"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

type yearConstants struct {
	MinSocial            numeric.Decimal   `json:"min_social"`
	MinSocialBase        numeric.Decimal   `json:"min_social_base"`
	MinReducedSocial     *numeric.Decimal  `json:"min_reduced_social"`
	MinReducedSocialBase *numeric.Decimal  `json:"min_reduced_social_base"`
	MinHealth            numeric.Decimal   `json:"min_health"`
	BasicDiscount        numeric.Decimal   `json:"basic_discount"`
	SpouseDiscount       numeric.Decimal   `json:"spouse_discount"`
	SpouseIncomeLimit    numeric.Decimal   `json:"spouse_income_limit"`
	ChildBenefits        []numeric.Decimal `json:"child_benefits"`
	MortgageCap          numeric.Decimal   `json:"mortgage_cap"`
	MortgageCapAfter2021 numeric.Decimal   `json:"mortgage_cap_after_2021"`
	SavingsCap           numeric.Decimal   `json:"savings_cap"`
	PensionThreshold     numeric.Decimal   `json:"pension_threshold"`
	ChildBonusIncome     numeric.Decimal   `json:"child_bonus_income"`
}

type healthPrefill struct {
	WithMinimum    numeric.Decimal  `json:"with_minimum"`
	WithoutMinimum *numeric.Decimal `json:"without_minimum"`
}

type yearDetails struct {
	Constants          yearConstants                `json:"constants"`
	SocialPrefill      [time.December]socialPrefill `json:"social_prefill"`
	HealthPrefill      healthPrefill                `json:"health_prefill"`
	EETOffBands        []incometax.FlatTaxBand      `json:"eet_off_bands"`
	StudentCredit      bool                         `json:"student_credit"`
	RegistrationCredit bool                         `json:"registration_credit"`
}

func (Czechia) IncomeTaxYear(year int) country.TaxYear[any] {
	info := incomeTaxYear(year)
	out := country.TaxYear[any]{Years: info.Years, AdvanceMonths: info.AdvanceMonths}
	if info.AdvanceMonths == nil {
		return out
	}
	d := info.Details
	details := yearDetails{Constants: yearConstants{
		MinSocial: d.Minimums.Social.Numeric(), MinSocialBase: d.Minimums.SocialBase.Numeric(),
		MinReducedSocial: decimal.NumericOf(d.Minimums.ReducedSocial), MinReducedSocialBase: decimal.NumericOf(d.Minimums.ReducedSocialBase),
		MinHealth: d.Minimums.Health.Numeric(), BasicDiscount: d.BasicDiscount.Numeric(), SpouseDiscount: d.SpouseDiscount.Numeric(),
		SpouseIncomeLimit: d.SpouseIncomeLimit.Numeric(), ChildBenefits: make([]numeric.Decimal, 0, len(d.ChildBenefits)),
		MortgageCap: d.MortgageCap.Numeric(), MortgageCapAfter2021: d.MortgageCapAfter2021.Numeric(), SavingsCap: d.SavingsCap.Numeric(),
		PensionThreshold: d.PensionThreshold.Numeric(), ChildBonusIncome: d.ChildBonusIncome.Numeric(),
	}, SocialPrefill: monthlySocialPrefill(d.SocialAdvancePeriods), HealthPrefill: healthPrefill{WithMinimum: d.Minimums.Health.Numeric()},
		EETOffBands: append([]incometax.FlatTaxBand{}, d.EETOffBands...), StudentCredit: d.StudentCredit, RegistrationCredit: d.RegistrationCredit}
	if year < 2026 {
		details.HealthPrefill.WithoutMinimum = &details.HealthPrefill.WithMinimum
	}
	for _, b := range d.ChildBenefits {
		details.Constants.ChildBenefits = append(details.Constants.ChildBenefits, b.Numeric())
	}
	out.Details = details
	return out
}

func (Czechia) EstimateIncomeTax(in country.IncomeTaxInput[models.IncomeTaxRecords]) (country.IncomeTaxEstimate[models.IncomeTaxDetails], error) {
	e, err := estimateIncomeTax(country.IncomeTaxInput[IncomeTaxSettings]{
		Year: in.Year, Months: in.Months, Income: in.Income, Expenses: in.Expenses,
		CurrentIncome: in.CurrentIncome, CurrentExpenses: in.CurrentExpenses, Settings: settingsOf(in.Settings),
	})
	if err != nil {
		return country.IncomeTaxEstimate[models.IncomeTaxDetails]{}, err
	}
	return e, nil
}

func settingsOf(r models.IncomeTaxRecords) IncomeTaxSettings {
	s, y := r.Settings, r.Year
	d := y.Deductions.V
	out := IncomeTaxSettings{
		AccountingType: incometax.AccountingType(s.AccountingType), FlatRate: s.FlatRate,
		ReducedSocialInsurance: y.ReducedSocialInsurance, VoluntarySocialInsurance: y.VoluntarySocialInsurance,
		EmploymentSocialBase: decimal.FromNumeric(y.EmploymentSocialBase), EETOff: y.EETOff,
		ApplyBasicDiscount: y.ApplyBasicDiscount, SpouseMonths: y.SpouseMonths, SpouseHandicappedMonths: y.SpouseHandicappedMonths,
		Deductions: incometax.Deductions{
			AdjustmentMonth:    d.AdjustmentMonth,
			ChosenSocialBase:   decimal.FromNumeric(d.ChosenSocialBase),
			FXIncomeAdjustment: decimal.FromNumeric(d.FXIncomeAdjustment), FXExpenseAdjustment: decimal.FromNumeric(d.FXExpenseAdjustment),
			EmploymentIncome: decimal.FromNumeric(d.EmploymentIncome), OtherBase: decimal.FromNumeric(d.OtherBase), AccrualAdjustment: decimal.FromNumeric(d.AccrualAdjustment), ExpenseAdjustment: decimal.FromNumeric(d.ExpenseAdjustment),
			StudentMonths: d.StudentMonths, Preschool: fromNumerics(d.Preschool), RegistrationCredit: d.RegistrationCredit,
			Gifts: fromNumerics(d.Gifts), Pension: fromNumerics(d.Pension), LifeInsurance: fromNumerics(d.LifeInsurance),
			LongTermCare: fromNumerics(d.LongTermCare), Investment: fromNumerics(d.Investment),
			Mortgages: make([]incometax.Mortgage, 0, len(d.Mortgages)),
		},
	}
	if s.FlatTaxBand != nil {
		out.FlatTaxBand = incometax.FlatTaxBand(*s.FlatTaxBand)
	}
	for _, share := range d.RateShares {
		out.Deductions.RateShares = append(out.Deductions.RateShares, incometax.RateShare{Rate: share.Rate, Receipts: decimal.FromNumeric(share.Receipts)})
	}
	for _, a := range y.Advances.V {
		out.Advances = append(out.Advances, incometax.Advance{
			Month: a.Month, Social: decimal.FromNumeric(a.Social), Health: decimal.FromNumeric(a.Health), IncomeTax: decimal.FromNumeric(a.IncomeTax),
			SideActivity: a.SideActivity, Inactive: a.Inactive, InsuredLeave: a.InsuredLeave, HealthMinimum: a.HealthMinimum, PensionDiscount: a.PensionDiscount, OutsideFlatTax: a.OutsideFlatTax,
		})
	}
	for _, m := range d.Mortgages {
		out.Deductions.Mortgages = append(out.Deductions.Mortgages, incometax.Mortgage{
			Amount: decimal.FromNumeric(m.Amount), Months: m.Months, AcquiredAfter2021: m.AcquiredAfter2021, PaidMonths: m.PaidMonths,
		})
	}
	for _, c := range y.Children.V {
		out.Children = append(out.Children, incometax.Child(c))
	}
	return out
}

func fromNumerics(list []numeric.Decimal) []decimal.Money {
	if list == nil {
		return nil
	}
	out := make([]decimal.Money, 0, len(list))
	for _, v := range list {
		out = append(out, decimal.FromNumeric(v))
	}
	return out
}
