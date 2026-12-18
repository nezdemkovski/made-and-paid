package registries

import (
	"context"
	"time"

	"go.laravel.com/httpclient"
)

type VIESResult string

const (
	Valid       VIESResult = "valid"
	Invalid     VIESResult = "invalid"
	Unavailable VIESResult = "unavailable"
)

var VIESResults = []VIESResult{Valid, Invalid, Unavailable}

type VIESCheck struct {
	VatNo  string     `json:"vat_no"`
	Result VIESResult `json:"result"`
}

const viesURL = "https://ec.europa.eu/taxation_customs/vies/rest-api/check-vat-number"

type viesAnswer struct {
	Valid     *bool  `json:"valid"`
	UserError string `json:"userError"`
}

func CheckVIES(ctx context.Context, vatNo string) VIESResult {
	id, err := ParseVatNo("", vatNo)
	if err != nil {
		return Invalid
	}
	res, err := httpclient.Timeout(8*time.Second).AcceptJSON().
		JSON(map[string]string{"countryCode": viesCountry(id), "vatNumber": id.Code.String()}).
		Post(ctx, viesURL)
	if err != nil || !res.Successful() {
		return Unavailable
	}
	answer, err := res.JSON[viesAnswer]()
	switch {
	case err != nil || answer.Valid == nil:
		return Unavailable
	case *answer.Valid:
		return Valid
	case answer.UserError != "" && answer.UserError != "VALID" && answer.UserError != "INVALID":
		return Unavailable
	}
	return Invalid
}
