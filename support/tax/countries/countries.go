package countries

import (
	"app/support/tax/countries/cz"
	"app/support/tax/countries/de"
	"app/support/tax/country"
)

func Register(r *country.Registry) {
	cz.Register(r)
	de.Register(r)
}
