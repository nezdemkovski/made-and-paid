package incometax

import "github.com/invopop/gobl/num"

var rules2027 = Constants{
	AverageWage: d("51663"), SocialMinBaseShare: d("0.35"), SocialReducedShare: ptr(d("0.25")), HealthMinBaseShare: d("0.5"),
	SocialRate: d("0.292"), PensionDiscountRate: d("0.065"), HealthRate: d("0.135"), SocialBaseShare: d("0.55"), HealthBaseShare: d("0.5"),
	SocialMaxBaseMultiple: d("48"), SideActivityThreshold: d("123991"), SideThresholdReduction: d("10333"), SideMinimumBase: d("5683"),
	IncomeTaxRate: d("0.15"), IncomeTaxHighRate: d("0.23"), HighRateThreshold: d("1859868"),
	StudentCredit: d("4020"), RegistrationCredit: d("5000"),
	BasicDiscount: d("30840"), SpouseDiscount: d("24840"), SpouseIncomeLimit: d("68000"),
	ChildBenefits: [3]num.Amount{d("15204"), d("22320"), d("27840")}, FlatRateCaps: flatRateCaps,
	GiftMin: d("1000"), GiftMaxShare: d("0.15"), MortgageCap: d("300000"), MortgageCapAfter2021: d("150000"),
	SavingsCap: d("48000"), MinimumWage: d("24900"), PensionStateSupportThreshold: d("1700"),
	EETOffSurcharge: map[FlatTaxBand]num.Amount{FirstBand: d("1400")},
	FlatTax: map[FlatTaxBand][3]num.Amount{
		FirstBand: {d("6073"), d("3488"), d("100")}, SecondBand: {d("8191"), d("3591"), d("4963")},
		ThirdBand: {d("12527"), d("5292"), d("9320")},
	},
}
