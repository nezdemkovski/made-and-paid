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
	PensionDiscountRate          num.Amount
	StudentCredit                num.Amount
	RegistrationCredit           num.Amount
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
	2025: rules2025,
	2026: rules2026,
	2027: rules2027,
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
