package models

import (
	"strings"

	"go.laravel.com/numeric"
)

type VatRate struct{ numeric.Decimal }

func NewVatRate(d numeric.Decimal) VatRate { return VatRate{d} }

func (r VatRate) MarshalJSON() ([]byte, error) { return []byte(r.plain()), nil }

func (r VatRate) Percent() numeric.Decimal { return numeric.MustParse(r.plain()) }

func (r VatRate) plain() string {
	s := r.String()
	if strings.Contains(s, ".") {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	}
	return s
}
