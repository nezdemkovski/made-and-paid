package incometax

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/country"
	"app/support/tax/decimal"
)

type AccountingType string

const (
	FlatTax     AccountingType = "flat_tax"
	FlatRate    AccountingType = "flat_rate"
	SingleEntry AccountingType = "single_entry"
	DoubleEntry AccountingType = "double_entry"
)

const DefaultFlatRate = 60

const (
	monthsInYear         = 12
	monthsPerQuarter     = 3
	childBenefitBands    = 3
	disabilityMultiplier = 2
)

var (
	hundred             = decimal.Int(100)
	minGiftShare        = d("0.02")
	bonusIncomeMultiple = decimal.Int(6)
	minimumBonus        = d("100")
)

func floorHundreds(a num.Amount) num.Amount {
	q := decimal.Div(a, hundred).Rescale(0)
	if decimal.Mul(q, hundred).Compare(a) > 0 {
		q = q.Subtract(num.MakeAmount(1, 0))
	}
	return decimal.Mul(q, hundred).Rescale(0)
}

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

type Mortgage struct {
	Amount            decimal.Money
	Months            int
	AcquiredAfter2021 bool
}

type Deductions struct {
	Gifts         []decimal.Money
	Mortgages     []Mortgage
	Pension       []decimal.Money
	LifeInsurance []decimal.Money
	LongTermCare  []decimal.Money
	Investment    []decimal.Money
}

func sumMoney(lists ...[]decimal.Money) num.Amount {
	s := decimal.Zero()
	for _, l := range lists {
		for _, m := range l {
			s = decimal.Add(s, m.OrZero().Amount)
		}
	}
	return s
}

type loanInterest struct {
	amount num.Amount
	months int
}

func (l loanInterest) add(m Mortgage) loanInterest {
	return loanInterest{decimal.Add(l.amount, m.Amount.OrZero().Amount), max(l.months, min(monthsInYear, max(0, m.Months)))}
}

func prorated(limit num.Amount, months int) num.Amount {
	return decimal.Div(decimal.Mul(limit, decimal.Int(months)), decimal.Int(monthsInYear))
}

func mortgageInterest(list []Mortgage, c Constants) num.Amount {
	recent, older, all := loanInterest{amount: decimal.Zero()}, loanInterest{amount: decimal.Zero()}, loanInterest{amount: decimal.Zero()}
	for _, m := range list {
		if m.AcquiredAfter2021 {
			recent = recent.add(m)
		} else {
			older = older.add(m)
		}
		all = all.add(m)
	}
	allowed := decimal.Min(recent.amount, prorated(c.MortgageCapAfter2021, recent.months))
	left := decimal.Max(decimal.Zero(), decimal.Sub(prorated(c.MortgageCap, all.months), allowed))
	return decimal.Add(allowed, decimal.Min(decimal.Min(older.amount, prorated(c.MortgageCap, older.months)), left))
}

func taxBase(profit num.Amount, dd Deductions, year int) num.Amount {
	c := constants[year]
	gifts := sumMoney(dd.Gifts)
	allowed := decimal.Zero()
	if gifts.Compare(c.GiftMin) >= 0 || gifts.Compare(decimal.Mul(profit, minGiftShare)) > 0 {
		allowed = decimal.Min(gifts, decimal.Mul(profit, c.GiftMaxShare))
	}
	mortgage := mortgageInterest(dd.Mortgages, c)
	savings := decimal.Min(sumMoney(dd.Pension, dd.LifeInsurance, dd.LongTermCare, dd.Investment), c.SavingsCap)
	base := decimal.Max(decimal.Zero(), decimal.Sub(decimal.Sub(decimal.Sub(profit, allowed), mortgage), savings))
	return floorHundreds(base)
}

type Child struct {
	Months      int
	Handicapped bool
}

type Person struct {
	Year                    int
	ApplyBasicDiscount      bool
	SpouseMonths            int
	SpouseHandicappedMonths int
	Children                []Child
}

func monthsOf(yearly num.Amount, months int) num.Amount {
	return decimal.Div(decimal.Mul(yearly, decimal.Int(min(monthsInYear, months))), decimal.Int(monthsInYear))
}

func incomeTax(base, receipts num.Amount, p Person, months int) num.Amount {
	if months == 0 {
		return decimal.Zero()
	}
	c := constants[p.Year]
	low := decimal.Min(base, c.HighRateThreshold)
	high := decimal.Max(decimal.Zero(), decimal.Sub(base, c.HighRateThreshold))
	tax := decimal.Ceil(decimal.Add(decimal.Mul(low, c.IncomeTaxRate), decimal.Mul(high, c.IncomeTaxHighRate)))
	discounts := decimal.Zero()
	if p.ApplyBasicDiscount {
		discounts = decimal.Add(discounts, monthsOf(c.BasicDiscount, months))
	}
	discounts = decimal.Add(discounts, monthsOf(c.SpouseDiscount, p.SpouseMonths))
	discounts = decimal.Add(discounts, monthsOf(decimal.Mul(c.SpouseDiscount, decimal.Int(disabilityMultiplier)), p.SpouseHandicappedMonths))
	after := decimal.Max(decimal.Zero(), decimal.Sub(tax, discounts))
	child := decimal.Zero()
	for i, ch := range p.Children {
		amount := c.ChildBenefits[min(i, childBenefitBands-1)]
		if ch.Handicapped {
			amount = decimal.Mul(amount, decimal.Int(disabilityMultiplier))
		}
		child = decimal.Add(child, monthsOf(amount, ch.Months))
	}
	bonus := decimal.Sub(child, after)
	if bonus.IsPositive() && (receipts.Compare(decimal.Mul(c.MinimumWage, bonusIncomeMultiple)) < 0 || bonus.Compare(minimumBonus) < 0) {
		return decimal.Zero()
	}
	return decimal.Sub(after, child).Rescale(decimal.MoneyScale)
}

type Advance struct {
	Month        int
	Social       decimal.Money
	Health       decimal.Money
	IncomeTax    decimal.Money
	SideActivity bool
	Inactive     bool
	InsuredLeave bool
}

type EstimateOptions struct {
	Person
	Months                   int
	AccountingType           AccountingType
	FlatRate                 *int
	FlatTaxBand              FlatTaxBand
	Income                   []decimal.Money
	Expenses                 []decimal.Money
	CurrentIncome            []decimal.Money
	CurrentExpenses          []decimal.Money
	ReducedSocialInsurance   bool
	VoluntarySocialInsurance bool
	EmploymentSocialBase     decimal.Money
	EETOff                   bool
	Advances                 []Advance
	Deductions               Deductions
}

type EstimateRow struct {
	Kind         country.Levy
	Due          decimal.Money
	Paid         decimal.Money
	Balance      decimal.Money
	Difference   decimal.Money
	Underpayment decimal.Money
}

type Estimate struct {
	Income          decimal.Money
	Expenses        decimal.Money
	Profit          decimal.Money
	SideActivity    bool
	Rows            []EstimateRow
	AppliedFlatRate int
}

type advances []Advance

func advancesByMonth(list []Advance) advances {
	out := make(advances, monthsInYear)
	for i := range out {
		out[i] = Advance{Month: i + 1, Social: decimal.ZeroMoney(), Health: decimal.ZeroMoney(), IncomeTax: decimal.ZeroMoney()}
		for _, a := range list {
			if a.Month == i+1 {
				out[i] = a
			}
		}
	}
	return out
}

func (a advances) paid(levy country.Levy, months int) decimal.Money {
	s := decimal.Zero()
	for _, x := range a[:months] {
		s = decimal.Add(s, x.of(levy).OrZero().Amount)
	}
	return decimal.NewMoney(s.Rescale(decimal.MoneyScale))
}

func (a Advance) of(levy country.Levy) decimal.Money {
	switch levy {
	case country.LevySocial:
		return a.Social
	case country.LevyHealth:
		return a.Health
	}
	return a.IncomeTax
}

type insuranceMonths struct {
	main, side, healthMinimum int
}

func (a advances) insuranceMonths() insuranceMonths {
	var m insuranceMonths
	for _, month := range a {
		if month.Inactive {
			continue
		}
		if !month.InsuredLeave {
			if month.SideActivity {
				m.side++
			} else {
				m.main++
			}
		}
		if !month.SideActivity {
			m.healthMinimum++
		}
	}
	return m
}

func socialContribution(profit, minimum num.Amount, c Constants, m insuranceMonths, opts EstimateOptions) num.Amount {
	active := m.main + m.side
	if active == 0 {
		return decimal.Zero()
	}
	sideProfit := decimal.Div(decimal.Mul(profit, decimal.Int(m.side)), decimal.Int(active))
	threshold := decimal.Sub(c.SideActivityThreshold, decimal.Mul(c.SideThresholdReduction, decimal.Int(monthsInYear-m.side)))
	mainBase := decimal.Mul(decimal.Sub(profit, sideProfit), c.SocialBaseShare)
	mainMin := decimal.Mul(minimum, decimal.Int(m.main))
	sideBase, sideMin := decimal.Zero(), decimal.Zero()
	if m.side > 0 && (opts.VoluntarySocialInsurance || sideProfit.Compare(threshold) >= 0) {
		sideBase = decimal.Mul(sideProfit, c.SocialBaseShare)
		sideMin = decimal.Mul(c.SideMinimumBase, decimal.Int(m.side))
	}
	cap := decimal.Max(decimal.Zero(), decimal.Sub(decimal.Mul(c.AverageWage, c.SocialMaxBaseMultiple), opts.EmploymentSocialBase.OrZero().Amount))
	roundedMain, roundedSide := decimal.Ceil(mainBase), decimal.Ceil(sideBase)

	base := decimal.Max(decimal.Add(roundedMain, roundedSide), decimal.Max(decimal.Add(mainMin, sideMin), decimal.Add(mainMin, roundedSide)))
	return decimal.Ceil(decimal.Mul(decimal.Min(base, cap), c.SocialRate))
}

func healthContribution(profit, minimum num.Amount, c Constants, months int) num.Amount {
	base := decimal.Max(decimal.Mul(profit, c.HealthBaseShare), decimal.Mul(minimum, decimal.Int(months)))
	return decimal.Ceil(decimal.Mul(base, c.HealthRate))
}

type earnings struct {
	income   num.Amount
	expenses num.Amount
}

func (e earnings) profit(c Constants, rate int, accounting AccountingType) (num.Amount, num.Amount) {
	expenses := e.expenses
	if accounting == FlatRate {
		expenses = decimal.Div(decimal.Mul(e.income, decimal.Int(rate)), hundred)
		if limit, ok := c.FlatRateCaps[rate]; ok {
			expenses = decimal.Min(expenses, limit)
		}
	}
	return decimal.Max(decimal.Zero(), decimal.Sub(e.income, expenses)), expenses
}

type levyDue struct {
	kind   country.Levy
	due    num.Amount
	annual num.Amount
}

func (a advances) row(l levyDue, months int) EstimateRow {
	p := a.paid(l.kind, months)
	return EstimateRow{
		Kind: l.kind, Due: decimal.NewMoney(l.due.Rescale(decimal.MoneyScale)), Paid: p,
		Balance:      decimal.NewMoney(decimal.Sub(l.due, p.Amount).Rescale(decimal.MoneyScale)),
		Difference:   decimal.NewMoney(decimal.Sub(p.Amount, l.due).Rescale(decimal.MoneyScale)),
		Underpayment: decimal.NewMoney(decimal.Max(decimal.Zero(), decimal.Sub(l.annual, a.paid(l.kind, monthsInYear).Amount)).Rescale(decimal.MoneyScale)),
	}
}

func EstimateYear(opts EstimateOptions) (Estimate, error) {
	c, ok := constants[opts.Year]
	if !ok {
		return Estimate{}, &country.InputError{Location: "year", Value: opts.Year, Message: "no income tax schedule for this year"}
	}
	mins := minimums(opts.Year)
	adv := advancesByMonth(opts.Advances)
	months := min(monthsInYear, max(0, opts.Months))
	activity := adv.insuranceMonths()
	annual := earnings{income: sumMoney(opts.Income), expenses: sumMoney(opts.Expenses)}
	current := annual
	if opts.CurrentIncome != nil {
		current.income = sumMoney(opts.CurrentIncome)
	}
	if opts.CurrentExpenses != nil {
		current.expenses = sumMoney(opts.CurrentExpenses)
	}
	rate := DefaultFlatRate
	if opts.FlatRate != nil {
		rate = *opts.FlatRate
	}
	out := Estimate{AppliedFlatRate: rate}

	if opts.AccountingType == FlatTax {
		band := opts.FlatTaxBand
		if band == "" {
			band = FirstBand
		}
		parts := c.FlatTax[band]
		if surcharge, ok := c.EETOffSurcharge[band]; ok && opts.EETOff {
			parts[2] = decimal.Add(parts[2], surcharge)
		}
		out.Income = decimal.NewMoney(current.income.Rescale(decimal.MoneyScale))
		out.Expenses, out.Profit = decimal.ZeroMoney(), out.Income
		out.Rows = []EstimateRow{}
		for i, levy := range []country.Levy{country.LevySocial, country.LevyHealth, country.LevyIncomeTax} {
			out.Rows = append(out.Rows, adv.row(levyDue{
				kind: levy, due: decimal.Mul(parts[i], decimal.Int(months)), annual: decimal.Mul(parts[i], decimal.Int(monthsInYear)),
			}, months))
		}
		return out, nil
	}

	profit, _ := annual.profit(c, rate, opts.AccountingType)
	currentProfit, expenses := current.profit(c, rate, opts.AccountingType)
	currentActivity := adv[:months].insuranceMonths()

	minSocialBase := mins.SocialBase.Amount
	if opts.ReducedSocialInsurance && mins.ReducedSocialBase != nil {
		minSocialBase = mins.ReducedSocialBase.Amount
	}
	socialDue := socialContribution(currentProfit, minSocialBase, c, currentActivity, opts)
	socialAnnual := socialContribution(profit, minSocialBase, c, activity, opts)
	healthDue := healthContribution(currentProfit, mins.HealthBase.Amount, c, currentActivity.healthMinimum)
	healthAnnual := healthContribution(profit, mins.HealthBase.Amount, c, activity.healthMinimum)
	taxDue := incomeTax(taxBase(currentProfit, opts.Deductions, opts.Year), annual.income, opts.Person, months)
	taxAnnual := incomeTax(taxBase(profit, opts.Deductions, opts.Year), annual.income, opts.Person, monthsInYear)
	out.Income = decimal.NewMoney(current.income.Rescale(decimal.MoneyScale))
	out.Expenses = decimal.NewMoney(expenses.Rescale(decimal.MoneyScale))
	out.Profit = decimal.NewMoney(currentProfit.Rescale(decimal.MoneyScale))
	out.SideActivity = activity.side > 0 && activity.main == 0
	out.Rows = []EstimateRow{
		adv.row(levyDue{kind: country.LevySocial, due: socialDue, annual: socialAnnual}, months),
		adv.row(levyDue{kind: country.LevyHealth, due: healthDue, annual: healthAnnual}, months),
		adv.row(levyDue{kind: country.LevyIncomeTax, due: taxDue, annual: taxAnnual}, months),
	}
	return out, nil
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
