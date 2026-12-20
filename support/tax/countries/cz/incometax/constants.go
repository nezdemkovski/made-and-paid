package incometax

import (
	"sort"

	"github.com/invopop/gobl/num"

	"app/support/tax/decimal"
)

type FlatTaxBand string

const (
	FirstBand  FlatTaxBand = "first"
	SecondBand FlatTaxBand = "second"
	ThirdBand  FlatTaxBand = "third"
)

type SocialAdvanceStep struct {
	FromMonth int
	Normal    *num.Amount
}

type Constants struct {
	AverageWage                  num.Amount
	SocialMinBaseShare           num.Amount
	SocialReducedShare           *num.Amount
	HealthMinBaseShare           num.Amount
	SocialRate                   num.Amount
	HealthRate                   num.Amount
	SocialBaseShare              num.Amount
	HealthBaseShare              num.Amount
	SocialMaxBaseMultiple        num.Amount
	SideActivityThreshold        num.Amount
	SideThresholdReduction       num.Amount
	SideMinimumBase              num.Amount
	IncomeTaxRate                num.Amount
	IncomeTaxHighRate            num.Amount
	HighRateThreshold            num.Amount
	BasicDiscount                num.Amount
	SpouseDiscount               num.Amount
	SpouseIncomeLimit            num.Amount
	ChildBenefits                [3]num.Amount
	FlatRateCaps                 map[int]num.Amount
	GiftMin                      num.Amount
	GiftMaxShare                 num.Amount
	MortgageCap                  num.Amount
	MortgageCapAfter2021         num.Amount
	SavingsCap                   num.Amount
	FlatTax                      map[FlatTaxBand][3]num.Amount
	EETOffSurcharge              map[FlatTaxBand]num.Amount
	SocialAdvanceSchedule        []SocialAdvanceStep
	MinimumWage                  num.Amount
	PensionStateSupportThreshold num.Amount
}

var d = decimal.MustParse

var flatRateCaps = map[int]num.Amount{80: d("1600000"), 60: d("1200000"), 40: d("800000"), 30: d("600000")}

var constants = map[int]Constants{
	2025: {
		AverageWage: d("46557"), SocialMinBaseShare: d("0.35"), SocialReducedShare: ptr(d("0.25")), HealthMinBaseShare: d("0.5"),
		SocialRate: d("0.292"), HealthRate: d("0.135"), SocialBaseShare: d("0.55"), HealthBaseShare: d("0.5"),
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
	},
	2026: {
		AverageWage: d("48967"), SocialMinBaseShare: d("0.35"), SocialReducedShare: ptr(d("0.25")), HealthMinBaseShare: d("0.5"),
		SocialRate: d("0.292"), HealthRate: d("0.135"), SocialBaseShare: d("0.55"), HealthBaseShare: d("0.5"),
		SocialMaxBaseMultiple: d("48"), SideActivityThreshold: d("117521"), SideThresholdReduction: d("9794"), SideMinimumBase: d("5387"),
		IncomeTaxRate: d("0.15"), IncomeTaxHighRate: d("0.23"), HighRateThreshold: d("1762812"),
		BasicDiscount: d("30840"), SpouseDiscount: d("24840"), SpouseIncomeLimit: d("68000"),
		ChildBenefits: [3]num.Amount{d("15204"), d("22320"), d("27840")}, FlatRateCaps: flatRateCaps,
		GiftMin: d("1000"), GiftMaxShare: d("0.3"), MortgageCap: d("300000"), MortgageCapAfter2021: d("150000"),
		SavingsCap: d("48000"), MinimumWage: d("22400"), PensionStateSupportThreshold: d("1700"),
		SocialAdvanceSchedule: []SocialAdvanceStep{{FromMonth: 1, Normal: ptr(d("5720"))}, {FromMonth: 7}},
		FlatTax: map[FlatTaxBand][3]num.Amount{
			FirstBand: {d("5756"), d("3306"), d("100")}, SecondBand: {d("8191"), d("3591"), d("4963")},
			ThirdBand: {d("12527"), d("5292"), d("9320")},
		},
	},
	2027: {
		AverageWage: d("51663"), SocialMinBaseShare: d("0.35"), SocialReducedShare: ptr(d("0.25")), HealthMinBaseShare: d("0.5"),
		SocialRate: d("0.292"), HealthRate: d("0.135"), SocialBaseShare: d("0.55"), HealthBaseShare: d("0.5"),
		SocialMaxBaseMultiple: d("48"), SideActivityThreshold: d("123991"), SideThresholdReduction: d("10333"), SideMinimumBase: d("5683"),
		IncomeTaxRate: d("0.15"), IncomeTaxHighRate: d("0.23"), HighRateThreshold: d("1859868"),
		BasicDiscount: d("30840"), SpouseDiscount: d("24840"), SpouseIncomeLimit: d("68000"),
		ChildBenefits: [3]num.Amount{d("15204"), d("22320"), d("27840")}, FlatRateCaps: flatRateCaps,
		GiftMin: d("1000"), GiftMaxShare: d("0.15"), MortgageCap: d("300000"), MortgageCapAfter2021: d("150000"),
		SavingsCap: d("48000"), MinimumWage: d("24900"), PensionStateSupportThreshold: d("1700"),
		EETOffSurcharge: map[FlatTaxBand]num.Amount{FirstBand: d("1400")},
		FlatTax: map[FlatTaxBand][3]num.Amount{
			FirstBand: {d("6073"), d("3488"), d("100")}, SecondBand: {d("8191"), d("3591"), d("4963")},
			ThirdBand: {d("12527"), d("5292"), d("9320")},
		},
	},
}

func ptr[T any](v T) *T { return &v }

func Years() []int {
	years := make([]int, 0, len(constants))
	for y := range constants {
		years = append(years, y)
	}
	sort.Ints(years)
	return years
}

func Supported(year int) bool {
	_, ok := constants[year]
	return ok
}
