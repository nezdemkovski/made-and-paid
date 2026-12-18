package feature_test

import (
	"testing"

	"go.laravel.com/db"
)

func TestCSVExchangeContactFields(t *testing.T) {
	source, _ := ownerClient(t)
	addContact(t, source, map[string]any{
		"name": "Design, č. 01", "country": "CZ", "street": "Place 42", "city": "Ústí", "zip": "00123",
		"registration_no": "00122334", "vat_no": "CZ24680133", "bank_account": "000123/0800", "iban": "CZ6508000000192000145399",
		"web": "https://example.test", "payment_reference": "00001234", "full_name": "Lída Smith", "phone": "+420 123 456 789",
		"email": "sender@example.test", "email_copy": "a@example.test, b@example.test", "private_note": "Line one, \"quoted\"\nLine two",
		"type": "supplier", "due": 0, "language": "cz", "currency": "EUR",
	})
	addContact(t, source, map[string]any{"name": "X", "type": "customer", "due": 14, "language": "en"})
	addContact(t, source, map[string]any{"name": "Studio", "type": "both", "due": 365, "language": "cz"})
	csv := source.Get("/contact-exports/csv").AssertOK().Body
	dest, account := strangerWithAccount(source)
	importCsv(dest, "/contact-imports/create", "/contact-imports", "comma", csv).AssertRedirect("/contacts")
	dest.AssertDatabaseHas("contacts", db.Values{
		"account_id": account.ID, "name": "Design, č. 01", "type": "supplier", "due": 0, "zip": "00123", "payment_reference": "00001234",
		"private_note": "Line one, \"quoted\"\nLine two", "email_copy": "a@example.test, b@example.test",
	})
	dest.AssertDatabaseHas("contacts", db.Values{"account_id": account.ID, "name": "X", "language": "en", "due": 14})
	dest.AssertDatabaseHas("contacts", db.Values{"account_id": account.ID, "name": "Studio", "type": "both", "due": 365})
	if got := dest.Get("/contact-exports/csv").AssertOK().Body; got != csv {
		t.Fatalf("contact export changed after import: %q, want %q", got, csv)
	}
}
