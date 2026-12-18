package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestCheckingContactDetailsDoesNotCreateOrUpdateTheContact(t *testing.T) {
	client, account := ownerClient(t)
	email := client.WithPrecognition().WithHeader("Precognition-Validate-Only", "email")
	email.PostJSON("/contacts", map[string]string{"email": "invalid"}).
		AssertStatus(422).AssertInvalid("email").AssertValid("name")
	email.PostJSON("/contacts", map[string]string{"email": "contact@example.com", "name": "Draft"}).
		AssertSuccessfulPrecognition()
	client.AssertDatabaseMissing("contacts", db.Values{"account_id": account.ID, "name": "Draft"})

	record := addContact(t, client, map[string]any{"name": "Original"})
	url := "/contacts/" + itoa(record.ID)
	bank := client.WithPrecognition().WithHeader("Precognition-Validate-Only", "iban,swift_bic")
	bank.PutJSON(url, map[string]string{"iban": "invalid", "swift_bic": "short"}).
		AssertStatus(422).AssertInvalid("iban", "swift_bic").AssertValid("name")
	bank.PutJSON(url, map[string]string{"name": "Changed", "iban": "DE89370400440532013000", "swift_bic": "COBADEFFXXX"}).
		AssertSuccessfulPrecognition()
	client.AssertDatabaseHas("contacts", db.Values{"id": record.ID, "name": "Original", "iban": nil, "swift_bic": nil})
	joined(client, account, models.RoleRead).WithPrecognition().PutJSON(url, map[string]string{"email": "invalid"}).AssertForbidden()
}

func TestCheckingTheReplyAddressDoesNotSaveEmailSettings(t *testing.T) {
	client, account := ownerClient(t)
	check := client.WithPrecognition().WithHeader("Precognition-Validate-Only", "reply_to")
	check.PutJSON("/settings/emails", map[string]string{"reply_to": "invalid"}).
		AssertStatus(422).AssertInvalid("reply_to").AssertValid("send_emails_since")
	check.PutJSON("/settings/emails", emailSettingsForm(map[string]any{"reply_to": "reply@example.com"})).
		AssertSuccessfulPrecognition()
	client.AssertDatabaseMissing("email_settings", db.Values{"account_id": account.ID, "reply_to": "reply@example.com"})
}
