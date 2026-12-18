package documents

import "testing"

func TestGOBLFaultsLandOnTheirFormFields(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ path, field, code string }{
		{"customer.tax_id.code", "client_vat_no", "CONTACT_VAT_ID_INVALID"},
		{"payment.instructions.credit_transfer.0.iban", "bank_account_id", "BANK_ACCOUNT_INVALID"},
		{"payment.terms", "document", ""},
	} {
		if field, code := faultOf(tc.path); field != tc.field || code != tc.code {
			t.Errorf("%s lands on %s %s", tc.path, field, code)
		}
	}
}
