package registries

import (
	"errors"
	"regexp"
	"strings"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/tax"
)

var (
	ErrVatNoInvalid = errors.New("registries: invalid VAT number")
	vatNoSeparators = strings.NewReplacer(" ", "", ".", "", "-", "")
	countryPrefix   = regexp.MustCompile(`^[A-Z]{2}`)
)

func ParseVatNo(country, vatNo string) (*tax.Identity, error) {
	tin := strings.ToUpper(vatNoSeparators.Replace(strings.TrimSpace(vatNo)))
	if !countryPrefix.MatchString(tin) {
		tin = strings.ToUpper(country) + tin
	}
	id, err := tax.ParseIdentity(tin)
	if err != nil {
		return nil, errors.Join(ErrVatNoInvalid, err)
	}
	if id.Code == cbc.CodeEmpty {
		return nil, ErrVatNoInvalid
	}
	return id, nil
}

func viesCountry(id *tax.Identity) string {
	if r := tax.RegimeDefFor(l10n.Code(id.Country)); r != nil {
		return r.Country.String()
	}
	return id.Country.String()
}
