package documents

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

func TestGermanPrintKeepsTheSupplyDateWhenItMatchesIssueOrFallsEarlier(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := germanSale()
	inv := models.Invoice{DocumentType: models.DocumentTypeInvoice, Currency: c.Currency, IssuedOn: c.IssuedOn, DueOn: c.IssuedOn}
	inv.Supplier.V = c.Supplier
	inv.Client.V = *c.Client
	inv.Lines.V = c.Lines
	earlier, _ := date.Parse("2026-11-30")
	for _, language := range languages.Documents() {
		inv.Language = models.Language(language)
		for _, tc := range []struct {
			day  *date.Date
			want date.Date
		}{{nil, c.IssuedOn}, {&earlier, earlier}} {
			inv.TaxableFulfillmentDue = tc.day
			page, err := NewInvoicePage(ctx, PageInput{Invoice: inv, LocalCurrency: "EUR"})
			want := FormatDate(tc.want, inv.Language)
			if err != nil || page.Raw.TaxableOn != want || !slices.Contains(page.Dates, Field{Label: lang.Get(languages.In(ctx, language), "documents.taxableOn"), Value: want, Wide: true}) {
				t.Fatalf("%s dates %v, error %v", language, page.Dates, err)
			}
		}
	}
}

func germanCorrection(original date.Date) Calculation {
	c := germanInvoice(models.PartySnapshot{VatNo: new("DE111111125"), VatPayer: true, VatMode: models.VatModeVatPayer, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}, true)
	c.Client.Email = new("kunde@example.org")
	c.Details.OrderNumber = new("PO-1")
	c.Details.TaxPointDate = &original
	c.Type = models.DocumentTypeCorrection
	c.Corrects = &Corrected{Number: new("2026-ORIGINAL"), IssuedOn: original, Reason: new("Price")}
	return c
}

func TestGermanCreditAndDebitNotesKeepTheOriginalAndRoundTripTheAdjustmentSign(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	original, _ := date.Parse("2026-11-18")
	inv := models.Invoice{DocumentType: models.DocumentTypeCorrection, Currency: "EUR", IssuedOn: germanSale().IssuedOn}
	inv.Supplier.V = germanSale().Supplier
	inv.Client.V = *germanSale().Client
	inv.Lines.V = germanSale().Lines
	for _, language := range languages.Documents() {
		inv.Language = models.Language(language)
		page, err := NewInvoicePage(ctx, PageInput{Invoice: inv, LocalCurrency: "EUR", Corrects: &Corrected{Number: new("2026-ORIGINAL"), IssuedOn: original}})
		want := Field{Label: lang.Get(languages.In(ctx, language), "documents.invoice"), Value: "2026-ORIGINAL (" + FormatDate(original, inv.Language) + ")"}
		if err != nil || !slices.Contains(page.PaymentRest, want) || !slices.Contains(page.Payment, want) {
			t.Fatalf("missing original for %s: %v %v", language, page.Payment, err)
		}
	}
	for _, tc := range []struct {
		credit                     bool
		code, quantity, total, vat string
	}{
		{true, "381", "-10", "-2142.00", "-342.00"},
		{false, "383", "10", "2142.00", "342.00"},
	} {
		for _, key := range []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD} {
			c := germanCorrection(original)
			if tc.credit {
				c.Lines[0].UnitPrice = c.Lines[0].UnitPrice.Neg()
			}
			f, err := Export(ctx, c, key)
			if err != nil {
				t.Fatalf("%s %s: %v", tc.code, key, err)
			}
			for _, part := range []string{"TypeCode>" + tc.code + "<", ">2026-ORIGINAL<", ">2142.00<", ">342.00<", ">180.00<"} {
				if !strings.Contains(string(f.Data), part) {
					t.Errorf("%s %s missing %s", key, tc.code, part)
				}
			}
			imp, ok := xinvoice.Read(f.Data)
			if !ok || imp.Total == nil || imp.Total.String() != tc.total || imp.VatTotal == nil || imp.VatTotal.String() != tc.vat || len(imp.Lines) != 1 || imp.Lines[0].Quantity.String() != tc.quantity {
				t.Errorf("wrong import %s %s %+v", key, tc.code, imp)
			}
			if ok && (imp.TaxableFulfillmentDue == nil || imp.TaxableFulfillmentDue.String() != original.String()) {
				t.Errorf("%s %s delivery date %v", key, tc.code, imp.TaxableFulfillmentDue)
			}
		}
	}
}

func TestGermanCorrectionWithZeroGrossKeepsVATAndQuantitySigns(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	original, _ := date.Parse("2026-11-18")
	for _, key := range []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD} {
		c := germanCorrection(original)
		c.Lines = []models.DocumentLine{
			{Name: "Return", Quantity: numeric.FromInt(-1), UnitPrice: numeric.FromInt(107), VatRate: numeric.FromInt(19)},
			{Name: "Replacement", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(119), VatRate: numeric.FromInt(7)},
		}
		f, err := Export(ctx, c, key)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		imp, ok := xinvoice.Read(f.Data)
		if !ok || imp.Total == nil || imp.VatTotal == nil || len(imp.Lines) != 2 {
			t.Fatalf("%s incomplete import %+v", key, imp)
		}
		if imp.Total.String() != "0.00" || imp.VatTotal.String() != "-12.00" || imp.Lines[0].Quantity.String() != "-1" || imp.Lines[1].Quantity.String() != "1" {
			t.Errorf("%s gross=%s VAT=%s quantities=%s,%s", key, imp.Total, imp.VatTotal, imp.Lines[0].Quantity, imp.Lines[1].Quantity)
		}
	}
}

func TestGermanLowValueWarningPolicyDoesNotWeakenStructuredRequirements(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	for _, gross := range []string{"249.99", "250.00", "250.01"} {
		for _, payer := range []bool{false, true} {
			supplier := models.PartySnapshot{Identities: taxNumber("21/815/08150"), VatMode: models.VatModeNonPayer, SmallBusiness: !payer, VatPayer: payer, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}
			if payer {
				supplier.VatMode = models.VatModeVatPayer
			}
			c := germanInvoice(supplier, payer)
			c.Client.Email = new("kunde@example.org")
			c.Details.OrderNumber = new("PO-1")
			c.VatPriceMode = models.VatPriceFromTotalWithVat
			c.Lines[0].Quantity = numeric.FromInt(1)
			c.Lines[0].UnitPrice = numeric.MustParse(gross)
			for _, key := range []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD} {
				if _, err := Export(ctx, c, key); err != nil {
					t.Fatalf("%s %s baseline %v", gross, key, err)
				}
				missing := c
				missing.Supplier.Identities = nil
				total, err := Calculate(ctx, missing)
				if err != nil || total.Total.String() != gross {
					t.Fatalf("%s ordinary total %s err %v", gross, total.Total, err)
				}
				_, err = Export(ctx, missing, key)
				var problem *apierr.Error
				if !errors.As(err, &problem) || problem.Extra["fault"] != "SUPPLIER_TAX_NUMBER_REQUIRED" {
					t.Errorf("%s %s missing ID err %v", gross, key, err)
				}
			}
		}
	}
}

func TestGermanBlankRoutingReferenceCannotPassAsABuyerReference(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := germanInvoice(models.PartySnapshot{Identities: taxNumber("21/815/08150"), VatMode: models.VatModeNonPayer, SmallBusiness: true, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}, false)
	c.Client.Email = new("kunde@example.org")
	c.Details.OrderNumber = new("  991-12345-67  ")
	file, err := Export(ctx, c, xinvoice.FormatXRechnung)
	if err != nil || !strings.Contains(string(file.Data), "<cbc:BuyerReference>991-12345-67</cbc:BuyerReference>") {
		t.Errorf("padded reference: %v", err)
	}
	c.Details.OrderNumber = new("   ")
	_, err = Export(ctx, c, xinvoice.FormatXRechnung)
	var problem *apierr.Error
	if !errors.As(err, &problem) || problem.Extra["fault"] != "DOCUMENT_BUYER_REFERENCE_REQUIRED" {
		t.Errorf("blank reference: %v", err)
	}
}

func TestGermanStructuredInvoicesRequireSeparateDestinationsForExportAndIntraCommunityLines(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := germanInvoice(models.PartySnapshot{VatNo: new("DE111111125"), VatPayer: true, VatMode: models.VatModeVatPayer, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}, true)
	c.Client.Country, c.Client.VatNo, c.Client.Email = new("AT"), new("ATU12345675"), new("kunde@example.org")
	c.Client.City, c.Client.Zip = new("Wien"), new("1010")
	c.Details.OrderNumber = new("PO-1")
	a, b := germanSale().Lines[0], germanSale().Lines[0]
	a.VatTreatment, b.VatTreatment = models.VatExport, models.VatIntraCommunity
	for _, key := range Registry().Profile("DE").Capabilities.InvoiceFormats {
		c.Lines = []models.DocumentLine{b}
		single, err := Export(ctx, c, key)
		if err != nil {
			t.Fatalf("%s baseline: %v", key, err)
		}
		if key != xinvoice.FormatZUGFeRD && !strings.Contains(string(single.Data), "<cac:DeliveryLocation>") {
			t.Errorf("%s missing delivery location on intra-Community line", key)
		}
		for _, lines := range [][]models.DocumentLine{{a, b}, {b, a}} {
			c.Lines = lines
			file, err := Export(ctx, c, key)
			var problem *apierr.Error
			if len(file.Data) != 0 || !errors.As(err, &problem) || problem.Extra["fault"] != "DOCUMENT_SPLIT_EXPORT_REQUIRED" {
				t.Errorf("%s mixed destinations: %v", key, err)
			}
		}
	}
}
