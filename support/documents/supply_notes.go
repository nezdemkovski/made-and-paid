package documents

import (
	"context"

	"go.laravel.com/lang"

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
	country.SupplyNoteReverseCharge:     "documents.reverseCharge",
	country.SupplyNoteExemptExportGoods: "documents.exemptExportGoods",
	country.SupplyNoteExemptEUGoods:     "documents.exemptEUGoods",
	country.SupplyNoteTriangulation:     "documents.triangulation",
}

func supplyNote(ctx context.Context, note country.SupplyNote) string {
	if note == country.SupplyNoteExemptMixedGoods {
		return supplyNote(ctx, country.SupplyNoteExemptEUGoods) + " " + supplyNote(ctx, country.SupplyNoteExemptExportGoods)
	}
	key, ok := supplyNoteKeys[note]
	if !ok {
		return ""
	}
	return lang.Get(ctx, key)
}
