package vat

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"app/support/tax/country"
)

type TaxpayerType string

const (
	NaturalPerson TaxpayerType = "F"
	LegalPerson   TaxpayerType = "P"
)

const (
	homeState      = "ČESKÁ REPUBLIKA"
	filingPhoneMax = 14
)

var filingTaxOffice = regexp.MustCompile(`^[0-9]{1,3}$`)
var filingTaxID = regexp.MustCompile(`^(?i:CZ)?[0-9]{1,10}$`)
var phoneSeparators = strings.NewReplacer("-", "", "(", "", ")", "")
var streetNumbers = regexp.MustCompile(`^(.*?)\s+(\d+)(?:\s*/\s*(\w+))?$`)

type Taxpayer struct {
	VatNo            string
	Type             TaxpayerType
	Name             string
	FirstName        string
	LastName         string
	Street           string
	City             string
	Zip              string
	Email            string
	Phone            string
	TaxOffice        string
	TaxOfficeBranch  string
	ActivityCode     string
	IdentifiedPerson bool
}

func ValidFilingID(vatNo string) bool {
	return filingTaxID.MatchString(strings.TrimSpace(vatNo))
}

func prepareTaxpayer(t *Taxpayer, form Form) error {
	t.TaxOffice = strings.TrimSpace(t.TaxOffice)
	if !filingTaxOffice.MatchString(t.TaxOffice) {
		return &country.InputError{Location: "filer.taxOffice", Message: "Enter the tax office code in the VAT filing profile."}
	}
	if !ValidFilingID(t.VatNo) {
		return &country.InputError{Location: "filer.vatNo", Message: "Enter the Czech VAT ID in the company details."}
	}
	if form == FormRecapitulative {
		t.Phone, t.Email = "", ""
	} else if utf8.RuneCountInString(t.Phone) > filingPhoneMax {
		t.Phone = phoneSeparators.Replace(strings.Join(strings.Fields(t.Phone), ""))
		if utf8.RuneCountInString(t.Phone) > filingPhoneMax {
			t.Phone = ""
		}
	}
	return nil
}

func splitStreet(street string) (name, number, orientation string) {
	s := strings.TrimSpace(street)
	if m := streetNumbers.FindStringSubmatch(s); m != nil {
		return m[1], m[2], m[3]
	}
	return s, "", ""
}

func (t Taxpayer) fitsFiling() bool {
	street, number, orientation := splitStreet(t.Street)
	if utf8.RuneCountInString(street) > 38 || len(number) > 6 || utf8.RuneCountInString(orientation) > 4 || utf8.RuneCountInString(t.City) > 48 || utf8.RuneCountInString(strings.Join(strings.Fields(t.Zip), "")) > 10 {
		return false
	}
	if t.Type == LegalPerson {
		return utf8.RuneCountInString(t.Name) <= 255
	}
	return utf8.RuneCountInString(t.FirstName) <= 30 && utf8.RuneCountInString(t.LastName) <= 36
}

func vetaP(t Taxpayer) string {
	ulice, pop, orient := splitStreet(t.Street)
	attrs := []attr{{"c_ufo", t.TaxOffice}, {"c_pracufo", t.TaxOfficeBranch}, {"dic", czDic(t.VatNo)}, {"typ_ds", t.Type}}
	if t.Type == LegalPerson {
		attrs = append(attrs, attr{"zkrobchjm", t.Name})
	} else {
		attrs = append(attrs, attr{"jmeno", t.FirstName}, attr{"prijmeni", t.LastName})
	}
	attrs = append(attrs,
		attr{"ulice", ulice}, attr{"c_pop", pop}, attr{"c_orient", orient},
		attr{"naz_obce", t.City}, attr{"psc", strings.Join(strings.Fields(t.Zip), "")},
		attr{"stat", homeState}, attr{"email", t.Email}, attr{"c_telef", t.Phone},
	)
	return el("VetaP", attrs...)
}
