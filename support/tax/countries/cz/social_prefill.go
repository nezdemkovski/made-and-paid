package cz

import (
	"time"

	"go.laravel.com/numeric"

	"app/support/tax/countries/cz/incometax"
)

type socialPrefill struct {
	Normal  numeric.Decimal `json:"normal"`
	Reduced numeric.Decimal `json:"reduced"`
}

func monthlySocialPrefill(periods []incometax.SocialAdvancePeriod) [time.December]socialPrefill {
	var months [time.December]socialPrefill
	for _, period := range periods {
		value := socialPrefill{Normal: period.Normal.Numeric(), Reduced: period.Reduced.Numeric()}
		for i := period.FromMonth - 1; i < len(months); i++ {
			months[i] = value
		}
	}
	return months
}
