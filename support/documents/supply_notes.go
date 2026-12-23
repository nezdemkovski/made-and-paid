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
	return Registry().IssuedSupplyNote(value(inv.Supplier.V.Country), country.VATDocument{
		Kind: country.Issued, Date: taxPoint.String(), PartyCountry: value(inv.Client.V.Country),
		ReverseCharge: inv.TransferredTaxLiability, ReverseChargeCode: value(inv.ReverseChargeCode),
	})
}

var supplyNoteKeys = map[country.SupplyNote]string{
	country.SupplyNoteReverseCharge: "reverseCharge",
	country.SupplyNoteExemptEUGoods: "exemptEUGoods",
	country.SupplyNoteTriangulation: "triangulation",
}

func (t Texts) supplyNote(note country.SupplyNote) string {
	key, ok := supplyNoteKeys[note]
	if !ok {
		return ""
	}
	return t.message(key)
}
