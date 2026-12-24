package vat

import (
	"time"

	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/tax"
)

type RateBand int

const (
	BandNone          RateBand = 0
	BandStandard      RateBand = 1
	BandFirstReduced  RateBand = 2
	BandSecondReduced RateBand = 3
)

var lastDualReducedRateDay = cal.MakeDate(2023, time.December, 31)
var secondReducedRate = num.MakePercentage(10, 2)

const firstSecondReducedRateYear = 2015

type RateStatus int

const (
	RateValid RateStatus = iota
	RateBeforeChange
	RateUnknown
)

func classifyRate(rate num.Percentage, on cal.Date) (RateBand, RateStatus) {
	if !rate.IsPositive() {
		return BandNone, RateValid
	}
	vat := tax.RegimeDefFor(homeCountry).CategoryDef(tax.CategoryVAT)
	if general := rateOn(vat, tax.RateGeneral, on); general != nil && rate.Compare(*general) == 0 {
		return BandStandard, RateValid
	}
	if reduced := rateOn(vat, tax.RateReduced, on); reduced != nil && rate.Compare(*reduced) == 0 {
		return BandFirstReduced, RateValid
	}
	if on.Year < firstSecondReducedRateYear {
		return BandNone, RateUnknown
	}
	if on.Year <= lastDualReducedRateDay.Year {
		if rate.Compare(secondReducedRate) == 0 {
			return BandSecondReduced, RateValid
		}
		return BandNone, RateUnknown
	}
	if previous := rateOn(vat, tax.RateReduced, lastDualReducedRateDay); previous != nil && rate.Compare(*previous) == 0 {
		return BandFirstReduced, RateBeforeChange
	}
	if rate.Compare(secondReducedRate) == 0 {
		return BandSecondReduced, RateBeforeChange
	}
	return BandNone, RateUnknown
}

func rateBand(rate num.Percentage, on cal.Date) RateBand {
	band, _ := classifyRate(rate, on)
	return band
}

func rateOn(vat *tax.CategoryDef, rate cbc.Key, on cal.Date) *num.Percentage {
	value := vat.RateDef(tax.KeyStandard, rate).Value(on, tax.Extensions{})
	if value == nil {
		return nil
	}
	return &value.Percent
}

type datedRate struct {
	date cal.Date
	rate num.Percentage
}

type rateBands map[datedRate]RateBand

func (bands rateBands) lookup(rate num.Percentage, date cal.Date) RateBand {
	key := datedRate{date, rate}
	if band, ok := bands[key]; ok {
		return band
	}
	band := rateBand(rate, date)
	bands[key] = band
	return band
}
