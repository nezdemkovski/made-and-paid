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
	taxdocs "app/support/tax/documents"
)

func TestInvalidPartyFields(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	t.Parallel()
	issued, err := date.Parse("2026-02-01")
	if err != nil {
		t.Fatal(err)
	}
	bad := "CZXYZ"
	for _, both := range []bool{false, true} {
		calc := Calculation{
			Regime: "CZ", Currency: "CZK", IssuedOn: issued, Validate: true,
			Supplier: models.PartySnapshot{Name: "Seller", VatNo: &bad},
			Client:   &models.PartySnapshot{Name: "Customer"},
			Lines:    []models.DocumentLine{{Name: "Service", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(100)}},
		}
		if both {
			calc.Client.VatNo = &bad
		}
		_, err := Calculate(ctx, calc)
		var problem *apierr.Error
		if !errors.As(err, &problem) || problem.Code != "DOCUMENT_INVALID" {
			t.Fatalf("expected document validation error, got %v", err)
		}
		fields, ok := problem.Extra["errors"].(map[string][]string)
		if !ok || len(fields["supplier_vat_no"]) == 0 || (len(fields["client_vat_no"]) > 0) != both {
			t.Errorf("errors: %+v", problem.Extra)
		}
		code, hasCode := problem.Extra["fault"]
		if (both && hasCode) || (!both && code != "SUPPLIER_VAT_ID_INVALID") {
			t.Errorf("unexpected fault: %+v", problem.Extra)
		}
	}
}

func TestRejectedDocumentWithoutFieldFaults(t *testing.T) {
	t.Parallel()
	err := refused(&taxdocs.RefusedError{Err: errors.New("missing exchange rate")})
	problem, ok := errors.AsType[*apierr.Error](err)
	if !ok || problem.Code != "DOCUMENT_INVALID" {
		t.Fatalf("rejection %v", err)
	}
	fields, ok := problem.Extra["errors"].(map[string][]string)
	if !ok || len(fields["document"]) != 1 || fields["document"][0] != "missing exchange rate" {
		t.Errorf("errors %v", problem.Extra)
	}
}

func TestGOBLFaultsLandOnTheirFormFields(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ rule, path, field, code string }{
		{"", "customer.tax_id.code", "client_vat_no", "CONTACT_VAT_ID_INVALID"},
		{"", "payment.instructions.credit_transfer.0.iban", "bank_account_id", "BANK_ACCOUNT_INVALID"},
		{"", "lines.1.item.price", "lines", "DOCUMENT_LINES_INVALID"},
		{"", "exchange_rates.0.amount", "exchange_rate", "EXCHANGE_RATE_INVALID"},
		{"", "currency", "exchange_rate", "EXCHANGE_RATE_INVALID"},
		{"", "payment.terms", "document", ""},
		{"GOBL-EU-EN16931-BILL-INVOICE-04", "supplier.addresses", "supplier_address", "SUPPLIER_ADDRESS_REQUIRED"},
		{"GOBL-EU-EN16931-BILL-INVOICE-05", "customer.addresses", "client_address", "CONTACT_ADDRESS_REQUIRED"},
		{"GOBL-EU-EN16931-BILL-INVOICE-07", "payment.terms", "due_on", "DOCUMENT_DUE_DATE_REQUIRED"},
		{"GOBL-EU-EN16931-BILL-INVOICE-09", "customer.name", "document", ""},
		{"", "supplier.addresses", "document", ""},
		{"GOBL-DE-BILL-INVOICE-01", "supplier", "supplier_tax_number", "SUPPLIER_TAX_NUMBER_REQUIRED"},
		{"GOBL-DE-ORG-IDENTITY-01", "supplier.identities.0.code", "supplier_tax_number", "SUPPLIER_TAX_NUMBER_INVALID"},
		{"GOBL-DE-XRECHNUNG-BILL-INVOICE-09", "supplier", "supplier_contact", "SUPPLIER_CONTACT_REQUIRED"},
		{"GOBL-DE-XRECHNUNG-BILL-INVOICE-15", "customer.inboxes", "client_email", "CONTACT_EMAIL_REQUIRED"},
		{"GOBL-DE-XRECHNUNG-BILL-INVOICE-29", "ordering", "order_number", "DOCUMENT_BUYER_REFERENCE_REQUIRED"},
		{"GOBL-DE-XRECHNUNG-BILL-INVOICE-12", "customer.addresses", "client_address", "CONTACT_ADDRESS_REQUIRED"},
		{"GOBL-DE-XRECHNUNG-BILL-INVOICE-27", "delivery.receiver.addresses", "client_address", "CONTACT_ADDRESS_REQUIRED"},
		{"GOBL-DE-XRECHNUNG-BILL-INVOICE-11", "customer", "document", ""},
	} {
		if f := faultOf(tc.rule, tc.path); f.Field != tc.field || f.Code != tc.code {
			t.Errorf("%s %s lands on %s %s", tc.rule, tc.path, f.Field, f.Code)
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

func TestAPathlessFaultIsVisibleAlongsideAnInvalidLine(t *testing.T) {
	t.Parallel()
	_, err := formProblem([]goblFault{mapFault("", []string{"$.doc.lines.0.item.price"}, "invalid price"), mapFault("", nil, "missing document currency")}, blocksAll)
	var problem *apierr.Error
	if !errors.As(err, &problem) {
		t.Fatal(err)
	}
	want := map[string][]string{"lines": {"invalid price"}, "document": {"missing document currency"}}
	if !reflect.DeepEqual(problem.Extra["errors"], want) || problem.Message != "missing document currency" || !reflect.DeepEqual(problem.Extra["faults"], []string{"DOCUMENT_LINES_INVALID", "DOCUMENT_INVALID"}) {
		t.Fatalf("unmapped document fault: %+v", problem.Extra)
	}
}

func TestCorrectionRejectsAnUnusableCurrencyBeforeSelectingItsSign(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	c := Calculation{Currency: "USD", Type: models.DocumentTypeCorrection, Lines: []models.DocumentLine{{Name: "Refund", Quantity: numeric.FromInt(1), UnitPrice: numeric.FromInt(-10)}}}
	if got, err := Calculate(ctx, c); err != nil || got.Total.String() != "-10.00" {
		t.Fatalf("valid correction %+v, %v", got, err)
	}
	c.Currency = "not-a-code"
	got, err := Calculate(ctx, c)
	var problem *apierr.Error
	if !errors.As(err, &problem) || problem.Code != "DOCUMENT_INVALID" || !reflect.DeepEqual(problem.Extra["errors"], map[string][]string{"document": {"currency: missing or invalid"}}) || got.LineSummaries != nil {
		t.Fatalf("invalid currency %+v, %+v", got, problem)
	}
}
