package incometax

import "github.com/invopop/gobl/num"

var rules2025 = Constants{
	AverageWage: d("46557"), SocialMinBaseShare: d("0.35"), SocialReducedShare: ptr(d("0.25")), HealthMinBaseShare: d("0.5"),
	SocialRate: d("0.292"), PensionDiscountRate: d("0.065"), HealthRate: d("0.135"), SocialBaseShare: d("0.55"), HealthBaseShare: d("0.5"),
	SocialMaxBaseMultiple: d("48"), SideActivityThreshold: d("111736"), SideThresholdReduction: d("9312"), SideMinimumBase: d("5122"),
	IncomeTaxRate: d("0.15"), IncomeTaxHighRate: d("0.23"), HighRateThreshold: d("1676052"),
	BasicDiscount: d("30840"), SpouseDiscount: d("24840"), SpouseIncomeLimit: d("68000"),
	ChildBenefits: [3]num.Amount{d("15204"), d("22320"), d("27840")}, FlatRateCaps: flatRateCaps,
	GiftMin: d("1000"), GiftMaxShare: d("0.3"), MortgageCap: d("300000"), MortgageCapAfter2021: d("150000"),
	SavingsCap: d("48000"), MinimumWage: d("20800"), PensionStateSupportThreshold: d("1700"),
	FlatTax: map[FlatTaxBand][3]num.Amount{
		FirstBand: {d("5473"), d("3143"), d("100")}, SecondBand: {d("8191"), d("3591"), d("4963")},
		ThirdBand: {d("12527"), d("5292"), d("9320")},
	},
}
