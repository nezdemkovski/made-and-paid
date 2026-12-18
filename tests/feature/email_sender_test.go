package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/mails"
)

func TestWithoutItsOwnSmtpAnAccountSendsFromTheInstanceWithItsAddressInReplyTo(t *testing.T) {
	client, account := ownerClient(t)
	emails := mailtest.New(client)
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"email": "ucetni@mojefirma.cz"}); err != nil {
		t.Fatal(err)
	}
	inv := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))

	emailInvoice(t, client, inv.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(inv.ID))), "EMAIL_SENT")
	emails.AssertSent(func(m mails.Document, email *mail.Email) bool {
		return email.From.Email == "hello@example.com" && email.From.Name == account.Name &&
			len(email.ReplyTo) == 1 && email.ReplyTo[0].Email == "ucetni@mojefirma.cz" && m.Smtp == nil
	})

	saveEmailSettings(t, client, map[string]any{"sender_name": "Fakturace", "reply_to": "odpovedi@mojefirma.cz"}).
		AssertProp("settings.sender", "Fakturace <hello@example.com>").AssertProp("settings.reply_to_address", "odpovedi@mojefirma.cz")
	second := issue(t, client, invoiceForm(emailedCustomer(t, client).ID, nil))
	emailInvoice(t, client, second.ID, draftForm(emailDraftOf(client, "/invoices/"+itoa(second.ID))), "EMAIL_SENT")
	emails.AssertSent(func(_ mails.Document, email *mail.Email) bool {
		return email.From.Email == "hello@example.com" && email.From.Name == "Fakturace" &&
			len(email.ReplyTo) == 1 && email.ReplyTo[0].Email == "odpovedi@mojefirma.cz"
	})
}
