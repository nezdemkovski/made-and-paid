package incometax

import (
	"maps"
	"slices"

	"app/support/tax/decimal"
)

type MinimumAdvances struct {
	SocialBase        decimal.Money
	Social            decimal.Money
	ReducedSocialBase *decimal.Money
	ReducedSocial     *decimal.Money
	HealthBase        decimal.Money
	Health            decimal.Money
}

func minimums(year int) MinimumAdvances {
	c := constants[year]
	social := decimal.Ceil(decimal.Mul(c.AverageWage, c.SocialMinBaseShare))
	health := decimal.Mul(c.AverageWage, c.HealthMinBaseShare)
	m := MinimumAdvances{
		SocialBase: decimal.NewMoney(social), Social: decimal.NewMoney(decimal.Ceil(decimal.Mul(social, c.SocialRate))),
		HealthBase: decimal.NewMoney(health), Health: decimal.NewMoney(decimal.Ceil(decimal.Mul(health, c.HealthRate))),
	}
	if c.SocialReducedShare != nil {
		reduced := decimal.Ceil(decimal.Mul(c.AverageWage, *c.SocialReducedShare))
		base, advance := decimal.NewMoney(reduced), decimal.NewMoney(decimal.Ceil(decimal.Mul(reduced, c.SocialRate)))
		m.ReducedSocialBase, m.ReducedSocial = &base, &advance
	}
	return m
}

type SocialAdvancePeriod struct {
	FromMonth int
	Normal    decimal.Money
	Reduced   decimal.Money
}

func socialAdvancePeriods(c Constants, minimum MinimumAdvances) []SocialAdvancePeriod {
	reduced := minimum.Social
	if minimum.ReducedSocial != nil {
		reduced = *minimum.ReducedSocial
	}
	steps := c.SocialAdvanceSchedule
	if len(steps) == 0 {
		steps = []SocialAdvanceStep{{FromMonth: 1}}
	}
	periods := make([]SocialAdvancePeriod, 0, len(steps))
	for _, step := range steps {
		normal := minimum.Social
		if step.Normal != nil {
			normal = decimal.NewMoney(*step.Normal)
		}
		periods = append(periods, SocialAdvancePeriod{step.FromMonth, normal, reduced})
	}
	return periods
}

type YearInfo struct {
	EETOffBands          []FlatTaxBand
	StudentCredit        bool
	RegistrationCredit   bool
	SocialAdvancePeriods []SocialAdvancePeriod
	Minimums             MinimumAdvances
	BasicDiscount        decimal.Money
	SpouseDiscount       decimal.Money
	SpouseIncomeLimit    decimal.Money
	ChildBenefits        []decimal.Money
	MortgageCap          decimal.Money
	MortgageCapAfter2021 decimal.Money
	SavingsCap           decimal.Money
	PensionThreshold     decimal.Money
	ChildBonusIncome     decimal.Money
}

func Year(year int) (YearInfo, bool) {
	c, ok := constants[year]
	if !ok {
		return YearInfo{}, false
	}
	info := YearInfo{
		EETOffBands:   slices.Sorted(maps.Keys(c.EETOffSurcharge)),
		StudentCredit: c.StudentCredit.IsPositive(), RegistrationCredit: c.RegistrationCredit.IsPositive(),
		Minimums: minimums(year), BasicDiscount: decimal.NewMoney(c.BasicDiscount), SpouseDiscount: decimal.NewMoney(c.SpouseDiscount),
		SpouseIncomeLimit: decimal.NewMoney(c.SpouseIncomeLimit), MortgageCap: decimal.NewMoney(c.MortgageCap),
		MortgageCapAfter2021: decimal.NewMoney(c.MortgageCapAfter2021), SavingsCap: decimal.NewMoney(c.SavingsCap),
		PensionThreshold: decimal.NewMoney(c.PensionStateSupportThreshold), ChildBonusIncome: decimal.NewMoney(decimal.Mul(c.MinimumWage, bonusIncomeMultiple)),
	}
	info.SocialAdvancePeriods = socialAdvancePeriods(c, info.Minimums)
	for _, b := range c.ChildBenefits {
		info.ChildBenefits = append(info.ChildBenefits, decimal.NewMoney(b))
	}
	return info, true
}

func TaxAdvanceMonths() []int {
	months := make([]int, 0, monthsInYear/monthsPerQuarter)
	for m := monthsPerQuarter; m <= monthsInYear; m += monthsPerQuarter {
		months = append(months, m)
	}
	return months
}
