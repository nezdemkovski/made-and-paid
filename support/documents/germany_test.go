package documents

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/invopop/gobl/org"
	goblde "github.com/invopop/gobl/regimes/de"
	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

func germanInvoice(supplier models.PartySnapshot, chargeVat bool) Calculation {
	issued, _ := date.Parse("2026-12-01")
	due, _ := date.Parse("2026-12-15")
	de, iban := "DE", "DE89370400440532013000"
	supplier.Name, supplier.Country, supplier.City, supplier.Zip, supplier.Street = "Anna Muster", &de, new("Berlin"), new("10115"), new("Hauptstraße 1")
	return Calculation{
		IssuedOn: issued, Number: new("2026-0001"), Currency: "EUR", ExchangeRate: numeric.FromInt(1), Supplier: supplier, Language: models.LanguageGerman,
		Client: &models.PartySnapshot{Name: "Kunde AG", Country: &de, City: new("München"), Zip: new("80331"), Street: new("Ring 2")},
		Type:   models.DocumentTypeInvoice, ChargeVat: chargeVat, VatPriceMode: models.VatPriceWithoutVat, Validate: true,
		Details: &Details{DueOn: &due, PaymentMethod: models.PaymentMethodBank, IBAN: &iban},
		Lines:   []models.DocumentLine{{Name: "Beratung", Quantity: numeric.FromInt(10), UnitPrice: numeric.FromInt(180), VatRate: numeric.FromInt(19)}},
	}
}

func taxNumber(code string) models.Identities {
	return models.Identities{{Type: "de-tax-number", Code: code}}
}

func TestAGermanSupplierIssuesWithoutATaxNumberButCannotExportAnEInvoice(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := germanInvoice(models.PartySnapshot{Identities: taxNumber("2181508150"), VatMode: models.VatModeNonPayer}, false)
	result, err := Calculate(ctx, c)
	if err != nil || result.Total.Cmp(numeric.FromInt(1800)) != 0 {
		t.Fatalf("total %s, error %v", result.Total, err)
	}
	inv, err := toGobl(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if id := inv.Supplier.Identities; len(id) != 1 || id[0].Key != goblde.IdentityKeyTaxNumber || id[0].Code != "2181508150" || id[0].Scope != org.IdentityScopeTax {
		t.Errorf("supplier identities %+v", id)
	}
	c.Supplier.Identities = nil
	if result, err := Calculate(ctx, c); err != nil || result.Total.Cmp(numeric.FromInt(1800)) != 0 {
		t.Errorf("refused to issue without a tax number or VAT ID: %s %v", result.Total, err)
	}
	var problem *apierr.Error
	for _, format := range []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD} {
		complete := germanInvoice(models.PartySnapshot{VatMode: models.VatModeNonPayer, FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example")}, false)
		complete.Client.Email, complete.Details.OrderNumber = new("buchhaltung@kunde.example"), new("PO-1")
		if _, err := Export(ctx, complete, format); !errors.As(err, &problem) || problem.Extra["fault"] != "SUPPLIER_TAX_NUMBER_REQUIRED" {
			t.Errorf("exported %s without a tax number or VAT ID: %v", format, err)
		}
	}
	badBuyer := c
	badBuyer.Client = &models.PartySnapshot{Name: "Kunde AG", Country: c.Client.Country, City: c.Client.City, Zip: c.Client.Zip, Street: c.Client.Street, VatNo: new("DE123")}
	_, err = Calculate(ctx, badBuyer)
	if !errors.As(err, &problem) || problem.Extra["fault"] != "CONTACT_VAT_ID_INVALID" || problem.Extra["faults"] != nil && slices.Contains(problem.Extra["faults"].([]string), "SUPPLIER_TAX_NUMBER_REQUIRED") {
		t.Errorf("a refusal to issue names the missing tax number: %v %v", err, problem.Extra)
	}
	c.Supplier.Identities = taxNumber("123")
	_, err = Calculate(ctx, c)
	if !errors.As(err, &problem) || problem.Extra["fault"] != "SUPPLIER_TAX_NUMBER_INVALID" {
		t.Errorf("issued with a malformed tax number: %v", err)
	}
	c.Supplier.Identities = nil
	c.Supplier.VatNo = new("DE111111125")
	if _, err := Calculate(ctx, c); err != nil {
		t.Errorf("issued with the VAT ID alone: %v", err)
	}
	c.Supplier.VatNo, c.Validate = nil, false
	if _, err := Calculate(ctx, c); err != nil {
		t.Errorf("a draft without either number: %v", err)
	}
}

func TestASmallBusinessInvoiceExportsAsExemptUnderSection19(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := germanInvoice(models.PartySnapshot{Identities: taxNumber("21/815/08150"), VatMode: models.VatModeNonPayer, SmallBusiness: true}, false)
	file, err := Export(ctx, c, xinvoice.FormatZUGFeRD)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(file.Data)
	for _, want := range []string{
		"<ram:CategoryCode>E</ram:CategoryCode>", "<ram:ExemptionReason>Steuerfrei als Kleinunternehmer gemäß § 19 UStG.</ram:ExemptionReason>",
		`<ram:ID schemeID="FC">21/815/08150</ram:ID>`, "<ram:DuePayableAmount>1800.00</ram:DuePayableAmount>",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %s in %.6000s", want, xml)
		}
	}
	english := c
	english.Language = models.LanguageEnglish
	if file, err := Export(ctx, english, xinvoice.FormatZUGFeRD); err != nil || !strings.Contains(string(file.Data), "<ram:ExemptionReason>VAT exempt under the small business scheme (§ 19 UStG).</ram:ExemptionReason>") {
		t.Errorf("an English invoice states the exemption in another language: %v", err)
	}
	if meta := smallBusinessMeta(ctx, Calculation{Regime: "AT", Language: models.LanguageEnglish, Supplier: models.PartySnapshot{SmallBusiness: true}}); meta[country.MetaSmallBusiness] != "VAT exempt under the small business scheme." {
		t.Errorf("a small business outside Germany states %q", meta[country.MetaSmallBusiness])
	}
	issuedBefore := c
	issuedBefore.Supplier.SmallBusiness = false
	if file, err := Export(ctx, issuedBefore, xinvoice.FormatZUGFeRD); err != nil || strings.Contains(string(file.Data), "§ 19") {
		t.Errorf("an invoice issued without the exemption states it: %v", err)
	}
	c.Supplier.VatMode, c.Supplier.VatPayer, c.ChargeVat, c.Supplier.VatNo, c.Supplier.SmallBusiness = models.VatModeVatPayer, true, true, new("DE111111125"), false
	file, err = Export(ctx, c, xinvoice.FormatZUGFeRD)
	if err != nil || strings.Contains(string(file.Data), "§ 19") || !strings.Contains(string(file.Data), "<ram:DuePayableAmount>2142.00</ram:DuePayableAmount>") {
		t.Errorf("a VAT payer's invoice: %v %.6000s", err, file.Data)
	}
}

func TestAnXRechnungCarriesTheContactsAndTheBuyerReference(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	valid := func() Calculation {
		c := germanInvoice(models.PartySnapshot{
			Identities: taxNumber("21/815/08150"), VatMode: models.VatModeNonPayer, SmallBusiness: true,
			FullName: new("Anna Muster"), Phone: new("+49 30 1234567"), Email: new("anna@muster.example"),
		}, false)
		c.Client.Email = new("buchhaltung@kunde.example")
		c.Details.OrderNumber = new("991-12345-67")
		return c
	}
	file, err := Export(ctx, valid(), xinvoice.FormatXRechnung)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(file.Data)
	for _, want := range []string{
		"<cbc:BuyerReference>991-12345-67</cbc:BuyerReference>",
		`<cbc:EndpointID schemeID="EM">anna@muster.example</cbc:EndpointID>`,
		`<cbc:EndpointID schemeID="EM">buchhaltung@kunde.example</cbc:EndpointID>`,
		"<cbc:Name>Anna Muster</cbc:Name>", "<cbc:Telephone>+49 30 1234567</cbc:Telephone>",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %s in %.8000s", want, xml)
		}
	}
	sellerID := "<cac:PartyIdentification><cbc:ID>21/815/08150</cbc:ID></cac:PartyIdentification>"
	if !strings.Contains(strings.Join(strings.Fields(xml), ""), sellerID) {
		t.Error("a seller without a VAT ID is not identified by the tax number (BR-CO-26)")
	}
	withVAT := valid()
	withVAT.Supplier.VatNo, withVAT.Supplier.VatMode, withVAT.Supplier.VatPayer, withVAT.ChargeVat = new("DE111111125"), models.VatModeVatPayer, true, true
	if file, err := Export(ctx, withVAT, xinvoice.FormatXRechnung); err != nil || strings.Contains(strings.Join(strings.Fields(string(file.Data)), ""), sellerID) {
		t.Errorf("a VAT payer's tax number became the seller identifier: %v", err)
	}
	mixed := valid()
	mixed.Details.OrderNumber, mixed.Client = nil, nil
	_, err = Export(ctx, mixed, xinvoice.FormatXRechnung)
	var refusal *apierr.Error
	if !errors.As(err, &refusal) || !slices.Equal(refusal.Extra["faults"].([]string), []string{"DOCUMENT_BUYER_REFERENCE_REQUIRED", "DOCUMENT_INVALID"}) ||
		!strings.Contains(refusal.Message, "customer is required") || strings.Contains(refusal.Message, "BR-DE-15") {
		t.Errorf("a refusal mixing named and unnamed rules: %v", err)
	}
	for code, change := range map[string]func(*Calculation){
		"SUPPLIER_CONTACT_REQUIRED":         func(c *Calculation) { c.Supplier.Phone = nil },
		"CONTACT_EMAIL_REQUIRED":            func(c *Calculation) { c.Client.Email = nil },
		"DOCUMENT_BUYER_REFERENCE_REQUIRED": func(c *Calculation) { c.Details.OrderNumber = nil },
	} {
		c := valid()
		change(&c)
		_, err := Export(ctx, c, xinvoice.FormatXRechnung)
		var problem *apierr.Error
		if !errors.As(err, &problem) || problem.Extra["fault"] != code {
			t.Errorf("%s: %v", code, err)
		}
	}
}

func TestMissingSupplierIDExplainsTheVATAlternativeOnlyForTheRightIssuer(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	if TaxNumberDueContext("DE", models.VatModeVatPayer) != "vat_id" || TaxNumberDueContext("CZ", models.VatModeVatPayer) != "" {
		t.Fatal("VAT ID guidance must follow the issuer")
	}
	if issuable(errors.New("failed to validate invoice")) {
		t.Fatal("unexpected validation errors must prevent issue")
	}
	c := germanInvoice(models.PartySnapshot{VatMode: models.VatModeVatPayer, VatPayer: true}, true)
	_, err := Export(ctx, c, xinvoice.FormatZUGFeRD)
	var problem *apierr.Error
	if !errors.As(err, &problem) || problem.Extra["context"] != "vat_id" || problem.Extra["fault"] != "SUPPLIER_TAX_NUMBER_REQUIRED" {
		t.Fatalf("missing VAT ID guidance: %+v", problem)
	}
}
