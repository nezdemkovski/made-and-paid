package documents

import (
	"app/models"
	"app/support/tax/country"
)

func SupplyNoteOf(inv models.Invoice) country.SupplyNote {
	taxPoint := inv.IssuedOn
	if inv.TaxableFulfillmentDue != nil {
		taxPoint = *inv.TaxableFulfillmentDue
	}
	treatment, mixed := goodsTreatments(inv.Lines.V)
	return Registry().IssuedSupplyNote(value(inv.Supplier.V.Country), country.VATDocument{
		Kind: country.Issued, Date: taxPoint.String(), PartyCountry: value(inv.Client.V.Country),
		DomesticRC: inv.VATDomesticRC, PartyVatNo: value(inv.Client.V.VatNo), ZeroTreatment: treatment, MixedZeroTreatment: mixed,
		ReverseCharge: inv.TransferredTaxLiability, ReverseChargeCode: value(inv.ReverseChargeCode),
	})
}

func goodsTreatments(lines []models.DocumentLine) (country.VATTreatment, bool) {
	var treatment country.VATTreatment
	for _, line := range lines {
		if line.VatTreatment != models.VatExport && line.VatTreatment != models.VatIntraCommunity {
			continue
		}
		if treatment != "" && treatment != line.VatTreatment {
			return models.VatIntraCommunity, true
		}
		treatment = line.VatTreatment
	}
	return treatment, false
}

var supplyNoteKeys = map[country.SupplyNote]string{
	country.SupplyNoteReverseCharge:     "reverseCharge",
	country.SupplyNoteExemptExportGoods: "exemptExportGoods",
	country.SupplyNoteExemptEUGoods:     "exemptEUGoods",
	country.SupplyNoteTriangulation:     "triangulation",
}

func (t Texts) supplyNote(note country.SupplyNote) string {
	if note == country.SupplyNoteExemptMixedGoods {
		return t.supplyNote(country.SupplyNoteExemptEUGoods) + " " + t.supplyNote(country.SupplyNoteExemptExportGoods)
	}
	key, ok := supplyNoteKeys[note]
	if !ok {
		return ""
	}
	return t.message(key)
}
