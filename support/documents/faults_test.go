package documents

import (
	"errors"
	"reflect"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/apierr"
)

func TestGOBLFaultsLandOnTheirFormFields(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ rule, path, field, code string }{
		{"", "customer.tax_id.code", "client_vat_no", "CONTACT_VAT_ID_INVALID"},
		{"", "payment.instructions.credit_transfer.0.iban", "bank_account_id", "BANK_ACCOUNT_INVALID"},
		{"", "payment.terms", "document", ""},
		{"GOBL-EU-EN16931-BILL-INVOICE-04", "supplier.addresses", "supplier_address", "SUPPLIER_ADDRESS_REQUIRED"},
		{"GOBL-EU-EN16931-BILL-INVOICE-05", "customer.addresses", "client_address", "CONTACT_ADDRESS_REQUIRED"},
		{"GOBL-EU-EN16931-BILL-INVOICE-07", "payment.terms", "due_on", "DOCUMENT_DUE_DATE_REQUIRED"},
		{"GOBL-EU-EN16931-BILL-INVOICE-09", "customer.name", "document", ""},
		{"", "supplier.addresses", "document", ""},
	} {
		if field, code := faultOf(tc.rule, tc.path); field != tc.field || code != tc.code {
			t.Errorf("%s %s lands on %s %s", tc.rule, tc.path, field, code)
		}
	}
}

func TestARefusedEInvoiceNamesKnownFaultsAndKeepsTheRest(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, err := date.Parse("2026-11-20")
	if err != nil {
		t.Fatal(err)
	}
	c := Calculation{
		Regime: "CZ", Currency: "CZK", Number: new("2026-42"), IssuedOn: issued,
		Supplier: models.PartySnapshot{Name: "Seller", Country: new("CZ")}, Client: &models.PartySnapshot{Name: "Buyer", Country: new("CZ")},
		Lines: []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(30)}},
	}
	_, err = Export(ctx, c, "peppol-ubl")
	var refusal *apierr.Error
	if !errors.As(err, &refusal) || refusal.Code != ErrDocumentInvalid.Code {
		t.Fatalf("refusal %v", err)
	}
	if got := refusal.Extra["faults"]; !reflect.DeepEqual(got, []string{"SUPPLIER_ADDRESS_REQUIRED", "CONTACT_ADDRESS_REQUIRED", "DOCUMENT_INVALID"}) {
		t.Errorf("faults %v", got)
	}
	if refusal.Message != "payment details are required when amount is due (BR-CO-25)" {
		t.Errorf("message %q", refusal.Message)
	}
	if _, single := refusal.Extra["fault"]; single {
		t.Error("a mixed refusal names a single fault")
	}
}
