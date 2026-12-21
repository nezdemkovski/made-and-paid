package cz

import (
	"strings"

	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
)

func taxpayer(f country.Filer, identifiedPerson bool) vat.Taxpayer {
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

func (Czechia) ValidVATFilingID(vatNo string) bool { return vat.ValidFilingID(vatNo) }

func (Czechia) VATFilingIssues(d country.VATDocument) []country.VATIssue {
	issues := vat.Issues(d)
	out := make([]country.VATIssue, len(issues))
	for i, issue := range issues {
		out[i] = country.VATIssue{Code: string(issue), Omitted: issue.Omits()}
	}
	return out
}
