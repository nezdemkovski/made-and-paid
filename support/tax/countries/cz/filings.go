package cz

import (
	"strings"

	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
)

type VATFilings = country.VATFilings[Filer]

type Filer struct {
	LegalPerson     bool
	Name            string
	FullName        string
	VatNo           string
	Street          string
	City            string
	Zip             string
	Email           string
	Phone           string
	TaxOffice       string
	TaxOfficeBranch string
	ActivityCode    string
	RcCode          string
}

func (f Filer) taxpayer(identifiedPerson bool) vat.Taxpayer {
	kind := vat.NaturalPerson
	if f.LegalPerson {
		kind = vat.LegalPerson
	}
	name := f.FullName
	if strings.TrimSpace(name) == "" {
		name = f.Name
	}
	var first, last string
	if parts := strings.Fields(name); len(parts) > 0 {
		first, last = strings.Join(parts[:len(parts)-1], " "), parts[len(parts)-1]
	}
	return vat.Taxpayer{
		VatNo: f.VatNo, Type: kind, Name: f.Name, FirstName: first, LastName: last,
		Street: f.Street, City: f.City, Zip: f.Zip, Email: f.Email, Phone: f.Phone, TaxOffice: f.TaxOffice,
		TaxOfficeBranch: f.TaxOfficeBranch, ActivityCode: f.ActivityCode, IdentifiedPerson: identifiedPerson,
	}
}
