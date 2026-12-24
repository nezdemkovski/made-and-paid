package vat

import (
	"slices"

	"app/support/tax/country"
)

const (
	MixedTreatments    country.VATRestriction = "mixedTreatments"
	MixedCoefficients  country.VATRestriction = "mixedCoefficients"
	FilerDetails       country.VATRestriction = "filerDetails"
	MonthlyOnly        country.VATRestriction = "monthlyOnly"
	PayersOnly         country.VATRestriction = "payersOnly"
	MissingSupplyCode  country.VATRestriction = "missingSupplyCode"
	MissingCustomerVAT country.VATRestriction = "missingCustomerVAT"
	IdentifiedGoods    country.VATRestriction = "identifiedGoods"
)

func euSale(d Document) bool {
	return d.Kind == Issued && placeOf(d) == EU && (d.ReverseCharge || classifiedZeroLine(d) == LineDodZb)
}

func (opts EPOOptions) Restrictions() map[Form]country.VATRestriction {
	blocked := make(map[Form]country.VATRestriction)
	if ConflictingCoefficients(opts.Documents) {
		blocked[FormReturn] = MixedCoefficients
	}
	if MixedZeroTreatments(opts.Documents) {
		blocked[FormReturn] = MixedTreatments
		blocked[FormRecapitulative] = MixedTreatments
	}
	if !opts.Taxpayer.fitsFiling() {
		if blocked[FormReturn] == "" {
			blocked[FormReturn] = FilerDetails
		}
		blocked[FormControlStatement], blocked[FormRecapitulative] = FilerDetails, FilerDetails
		return blocked
	}
	quarterly := opts.Period.Quarter != 0
	identified := opts.Taxpayer.IdentifiedPerson
	if identified {
		blocked[FormControlStatement] = PayersOnly
		if quarterly {
			blocked[FormReturn] = MonthlyOnly
			blocked[FormRecapitulative] = MonthlyOnly
		}
	} else if quarterly && opts.Taxpayer.Type == LegalPerson {
		blocked[FormControlStatement] = MonthlyOnly
	}
	if quarterly && (MixedZeroTreatments(opts.EarlierDocuments) || slices.ContainsFunc(opts.EarlierDocuments, func(d Document) bool { return euSale(d) && euSupplyCode(d) != SupplyServices })) {
		blocked[FormRecapitulative] = MonthlyOnly
	}
	for _, d := range opts.Documents {
		if !euSale(d) {
			continue
		}
		code := euSupplyCode(d)
		if code == SupplyUnspecified {
			blocked[FormRecapitulative] = MissingSupplyCode
			blocked[FormReturn] = MissingSupplyCode
			break
		}
		if identified && (code == SupplyGoods || code == SupplyTransfer) {
			blocked[FormRecapitulative] = IdentifiedGoods
			blocked[FormReturn] = IdentifiedGoods
			break
		}
		if quarterly && code != SupplyServices {
			blocked[FormRecapitulative] = MonthlyOnly
		}
		if _, number := splitVatNo(d); number == "" {
			blocked[FormRecapitulative] = MissingCustomerVAT
		}
	}
	return blocked
}

func MixedZeroTreatments(docs []Document) bool {
	return slices.ContainsFunc(docs, func(d Document) bool { return d.Kind == Issued && !d.ReverseCharge && d.MixedZeroTreatment })
}

func ConflictingCoefficients(docs []Document) bool {
	var coefficient *int
	for _, d := range docs {
		if c := d.VATCoefficient; c != nil && !Omitted(d) {
			if coefficient != nil && *coefficient != *c {
				return true
			}
			coefficient = c
		}
	}
	return false
}
