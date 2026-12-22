package feature

import (
	"strings"
	"testing"

	"go.laravel.com/mail"

	"app/languages"
	"app/mails"
	"app/models"
	"app/support/notifications"
	"app/tests"
)

func renderedText(t *testing.T, language languages.Tag, mailable mail.Mailable) (string, string) {
	t.Helper()
	email, err := mail.Render(languages.In(tests.New(t).Context(), language), mailable)
	if err != nil {
		t.Fatal(err)
	}
	return email.Subject, email.Text
}

func TestTheDigestMailListsItsSections(t *testing.T) {
	subject, text := renderedText(t, "cs", mails.NotificationDigest{Account: "Moje firma", Day: "02. 12. 2026", Sections: []notifications.Section{
		{Group: models.NotifyExpenseDueDateReminder, Title: "Splatnost nákladu", Lines: []string{"N1", "N2"}},
		{Group: models.NotifyInvoiceOverdue, Title: "Faktura zůstává po poslední upomínce neuhrazená", Lines: []string{"2026-0001"}},
	}})
	want := "Dobré ráno,\n\ntady je souhrn upozornění z účtu Moje firma za 02. 12. 2026.\n\nSplatnost nákladu (2)\n- N1\n- N2\n\n" +
		"Faktura zůstává po poslední upomínce neuhrazená (1)\n- 2026-0001\n\nVšechna upozornění: http"
	if subject != "Souhrn upozornění – Moje firma" || !strings.HasPrefix(text, want) || !strings.HasSuffix(text, "/settings/notifications") {
		t.Errorf("%q\n%s", subject, text)
	}
}

func TestTheMonthlySummaryMailSeparatesTheAccounts(t *testing.T) {
	subject, text := renderedText(t, "cs", mails.MonthlySummary{Period: "leden 2026", Accounts: []mails.AccountMonth{
		{Name: "Moje firma", Income: "1 000,00 Kč", Expenses: "250,00 Kč", Result: "750,00 Kč"},
		{Name: "Druhá", Income: "0,00 Kč", Expenses: "0,00 Kč", Result: "0,00 Kč"},
	}})
	want := "tady je váš přehled za leden 2026.\n\nMoje firma\n- Vystaveno: 1 000,00 Kč\n- Náklady: 250,00 Kč\n- Výsledek: 750,00 Kč\n\n" +
		"Druhá\n- Vystaveno: 0,00 Kč\n- Náklady: 0,00 Kč\n- Výsledek: 0,00 Kč\n\nStatistiky: http"
	if subject != "Měsíční souhrn za leden 2026" || !strings.Contains(text, want) || !strings.HasSuffix(text, "/settings/user#user-personal") {
		t.Errorf("%q\n%s", subject, text)
	}
}

func TestGermanReadersGetGermanNoticeMails(t *testing.T) {
	for _, tc := range []struct {
		language      languages.Tag
		message       mail.Mailable
		subject, body string
	}{
		{"de", mails.Invitation{Account: "Studio", URL: "https://billing.example/invitations/sample"}, "Einladung zu Studio", "Guten Tag,\n\nSie wurden zu Studio eingeladen."},
		{"de", mails.NotificationDigest{Account: "Studio", Day: "02.12.2026"}, "Benachrichtigungen – Studio", "für Studio vom 02.12.2026."},
		{"de", mails.MonthlySummary{Period: "Januar 2026", Accounts: []mails.AccountMonth{{Name: "Studio", Income: "1.000,00 €"}}}, "Monatsübersicht für Januar 2026", "- In Rechnung gestellt: 1.000,00 €"},
		{"de", mails.OwnershipOffer{Account: "Studio", From: "Sam"}, "Inhaberschaft übernehmen: Studio", "Sam möchte Ihnen die Inhaberschaft von Studio übertragen."},
		{"de", mails.OwnershipRequest{Account: "Studio", NewOwner: "Sam"}, "Inhaberwechsel bestätigen: Studio", "Neuer Inhaber soll Sam werden."},
		{"de", mails.EetCertificateWarning{Account: "Studio"}, "EET-Zertifikat konnte nicht erneuert werden – Studio", "das EET-Zertifikat für Studio ist bis"},
	} {
		subject, body := renderedText(t, tc.language, tc.message)
		if subject != tc.subject || !strings.Contains(body, tc.body) {
			t.Errorf("%T: %q, %q", tc.message, subject, body)
		}
	}
}

func TestNoticeMailDefaultsToEnglish(t *testing.T) {
	for _, tc := range []struct {
		language      languages.Tag
		message       mail.Mailable
		subject, body string
	}{
		{"", mails.Invitation{Account: "Studio", URL: "https://billing.example/invitations/sample"}, "Invitation to Studio", "You’ve been invited to join Studio."},
		{"", mails.NotificationDigest{Account: "Studio"}, "Notifications – Studio", "Good morning,"},
		{"", mails.MonthlySummary{Period: "January"}, "Monthly summary for January", "Here’s your summary for January."},
		{"fr", mails.OwnershipOffer{Account: "Studio", From: "Sam"}, "Accept ownership of Studio", "Sam invited you to take ownership of Studio."},
		{"", mails.OwnershipRequest{Account: "Studio", NewOwner: "Sam"}, "Confirm ownership transfer for Studio", "You requested a transfer of Studio to Sam."},
		{"", mails.EetCertificateWarning{Account: "Studio"}, "EET certificate renewal failed – Studio", "The EET certificate for Studio expires"},
	} {
		subject, body := renderedText(t, tc.language, tc.message)
		if subject != tc.subject || !strings.Contains(body, tc.body) {
			t.Errorf("%T: %q, %q", tc.message, subject, body)
		}
	}
}
