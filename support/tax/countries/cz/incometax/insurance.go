package incometax

import (
	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type insuranceMonths struct {
	main, side, healthMinimum, worked, pension int
}

func (a advances) insuranceMonths() insuranceMonths {
	var m insuranceMonths
	for _, month := range a {
		if month.Inactive {
			continue
		}
		m.worked++
		if month.PensionDiscount {
			m.pension++
		}
		if !month.InsuredLeave {
			if month.SideActivity {
				m.side++
			} else {
				m.main++
			}
		}
		if month.HealthMinimum == nil || *month.HealthMinimum {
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
	insuredSide := m.side > 0 && (opts.VoluntarySocialInsurance || sideProfit.Compare(threshold) >= 0)
	if insuredSide {
		sideBase = decimal.Mul(sideProfit, c.SocialBaseShare)
		sideMin = decimal.Mul(c.SideMinimumBase, decimal.Int(m.side))
	}
	cap := decimal.Max(decimal.Zero(), decimal.Sub(decimal.Mul(c.AverageWage, c.SocialMaxBaseMultiple), opts.EmploymentSocialBase.OrZero().Amount))
	roundedMain, roundedSide := decimal.Ceil(mainBase), decimal.Ceil(sideBase)

	base := decimal.Max(decimal.Add(roundedMain, roundedSide), decimal.Max(decimal.Add(mainMin, sideMin), decimal.Add(mainMin, roundedSide)))
	if m.main > 0 || insuredSide {
		base = decimal.Max(base, opts.Deductions.ChosenSocialBase.OrZero().Amount)
	}
	base = decimal.Min(base, cap)
	gross := decimal.Ceil(decimal.Mul(base, c.SocialRate))
	discount := decimal.Div(decimal.Mul(decimal.Mul(base, c.PensionDiscountRate), decimal.Int(m.pension)), decimal.Int(m.worked))
	return decimal.Sub(gross, decimal.Ceil(discount))
}

func healthContribution(profit, minimum num.Amount, c Constants, months int) num.Amount {
	base := decimal.Max(decimal.Mul(profit, c.HealthBaseShare), decimal.Mul(minimum, decimal.Int(months)))
	return decimal.Ceil(decimal.Mul(base, c.HealthRate))
}
