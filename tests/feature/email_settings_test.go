package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/support/smtp/smtptest"
)

func emailSettingsForm(overrides map[string]any) map[string]any {
	form := map[string]any{
		"invoice_pdf_attachments": "disabled", "estimate_pdf_attachments": "disabled", "scheduled_emails_enabled": false,
		"send_emails_since": "06:00", "send_emails_until": "22:00", "due_date_reminders": "disabled", "due_date_reminder_days": 3,
		"overdue_reminders": "disabled", "overdue_reminder_days": 3, "repeated_reminders": false,
		"invoice_from_proforma_email": "manual", "thank_you_email": "manual",
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func saveEmailSettings(t *testing.T, client *laraveltest.Client, overrides map[string]any) *webtest.Response {
	t.Helper()
	return submit(t, client, http.MethodPut, "/settings/emails", emailSettingsForm(overrides)).
		AssertRedirect("/settings/emails").AssertInertia("EmailSettings/Show").AssertFlash("toast.code", "EMAIL_SETTINGS_SAVED")
}

func emailSettingsPage(client *laraveltest.Client) *webtest.Response {
	return client.Get("/settings/emails").AssertOK().AssertInertia("EmailSettings/Show")
}

func smtpForm(stub *smtptest.Server, overrides map[string]any) map[string]any {
	form := map[string]any{
		"smtp_host": stub.Host, "smtp_port": stub.Port, "smtp_secure": false, "smtp_from": "faktury@seznam.cz",
		"smtp_user": "faktury@seznam.cz", "smtp_password": "tajne-heslo", "sender_name": "Faktury",
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func TestANewAccountSendsThroughTheInstanceAndSendsRemindersByHand(t *testing.T) {
	client, account := ownerClient(t)

	emailSettingsPage(client).
		AssertProp("settings.sender", account.Name+" <hello@example.com>").
		AssertProp("settings.own_smtp", false).AssertProp("settings.mailer", "log").
		AssertProp("settings.invoice_pdf_attachments", "disabled").AssertProp("settings.send_emails_since", "06:00").
		AssertProp("settings.manual_kinds", []any{"due_date_reminder", "reminder", "invoice_from_proforma", "thank_you"}).
		AssertProp("templates.5.kind", "thank_you").AssertProp("templates.5.custom_languages", []any{})
	client.Get("/settings/emails/edit").AssertOK().AssertInertia("EmailSettings/Edit").
		AssertProp("sendingTimes.16", "08:00").AssertProp("automationModes", []any{"disabled", "send", "dont_send"})
}

func TestTheSenderAttachmentsAndAutomationAreSaved(t *testing.T) {
	client, _ := ownerClient(t)
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"email": "ucetni@mojefirma.cz"})).AssertRedirect("/settings/company")

	saveEmailSettings(t, client, map[string]any{
		"sender_name": "Jan Novák", "invoice_pdf_attachments": "attach", "thank_you_email": "automatic",
		"scheduled_emails_enabled": true, "send_emails_since": "08:00",
	}).
		AssertProp("settings.sender", "Jan Novák <hello@example.com>").AssertProp("settings.reply_to_address", "ucetni@mojefirma.cz").
		AssertProp("settings.invoice_pdf_attachments", "attach").AssertProp("settings.send_emails_since", "08:00").
		AssertProp("settings.scheduled_emails_enabled", true).
		AssertProp("settings.manual_kinds", []any{"due_date_reminder", "reminder", "invoice_from_proforma"})
}

func TestInvalidEmailSettingsAreRefused(t *testing.T) {
	client, _ := ownerClient(t)

	submit(t, client.From("/settings/emails/edit"), http.MethodPut, "/settings/emails", emailSettingsForm(map[string]any{
		"send_emails_since": "08:15", "reply_to": "neplatny-email", "due_date_reminders": "always", "overdue_reminder_days": 61,
	})).AssertRedirectBackWithErrors("send_emails_since", "reply_to", "due_date_reminders", "overdue_reminder_days")
	emailSettingsPage(client).AssertProp("settings.send_emails_since", "06:00")
}

func TestAnEmailTemplateIsSavedPerLanguageAndResetToTheDefault(t *testing.T) {
	client, account := ownerClient(t)
	page := func(language string) *webtest.Response {
		return client.Get("/settings/email-templates/thank_you/edit?language=" + language).AssertOK().AssertInertia("EmailTemplates/Edit")
	}

	page("en").AssertProp("template.subject", "[Paid] Invoice No. #no#").AssertProp("template.custom", false).
		AssertProp("template.default_subject", "[Paid] Invoice No. #no#")
	submit(t, client, http.MethodPut, "/settings/email-templates/thank_you", map[string]any{"language": "en", "subject": "Thanks for invoice #no#", "body": "Thanks!"}).
		AssertRedirect("/settings/email-templates/thank_you/edit?language=en").AssertFlash("toast.code", "EMAIL_TEMPLATE_SAVED").
		AssertProp("template.subject", "Thanks for invoice #no#").AssertProp("template.custom", true).
		AssertProp("template.default_subject", "[Paid] Invoice No. #no#")
	page("cs").AssertProp("template.subject", "[Zaplacena] Faktura č. #no#").AssertProp("template.custom", false)
	client.Get("/settings/email-templates/thank_you/edit").AssertOK().AssertProp("template.language", "cs")
	emailSettingsPage(client).AssertProp("templates.5.custom_languages", []any{"en"})

	createdAt := client.Now()
	other, otherAccount := strangerWithAccount(client.NewBrowser())
	path := "/settings/email-templates/thank_you"
	submit(t, client, http.MethodPut, path, map[string]any{"language": "cs", "subject": "Děkujeme", "body": "Děkujeme za úhradu."}).
		AssertRedirect(path + "/edit?language=cs")
	submit(t, other, http.MethodPut, path, map[string]any{"language": "en", "subject": "Other company's invoice", "body": "Payment received."}).
		AssertRedirect(path + "/edit?language=en")

	client.Travel(time.Minute)
	submit(t, client, http.MethodPut, path, map[string]any{"language": "en", "subject": "Payment confirmed", "body": "Your invoice has been paid."}).
		AssertRedirect(path+"/edit?language=en").
		AssertProp("template.subject", "Payment confirmed").AssertProp("template.body", "Your invoice has been paid.")
	client.AssertDatabaseHas("email_templates", db.Values{
		"account_id": account.ID, "kind": models.EmailThankYou, "language": "en", "subject": "Payment confirmed",
		"body": "Your invoice has been paid.", "created_at": createdAt, "updated_at": client.Now(),
	})
	page("cs").AssertProp("template.subject", "Děkujeme").AssertProp("template.body", "Děkujeme za úhradu.")
	other.Get(path+"/edit?language=en").AssertOK().
		AssertProp("template.subject", "Other company's invoice").AssertProp("template.body", "Payment received.")

	submit(t, client, http.MethodDelete, "/settings/email-templates/thank_you?language=en", nil).
		AssertRedirect("/settings/email-templates/thank_you/edit?language=en").AssertFlash("toast.code", "EMAIL_TEMPLATE_RESET").
		AssertProp("template.subject", "[Paid] Invoice No. #no#").AssertProp("template.custom", false)
	client.AssertDatabaseMissing("email_templates", db.Values{"account_id": account.ID, "kind": models.EmailThankYou, "language": "en"})
	client.AssertDatabaseHas("email_templates", db.Values{"account_id": otherAccount.ID, "kind": models.EmailThankYou, "language": "en"})
	client.AssertDatabaseCount("email_templates", 2)
}

func TestAnEmailTemplateNeedsAKnownKindASubjectAndABody(t *testing.T) {
	client, _ := ownerClient(t)

	assertErrorPage(client.Get("/settings/email-templates/newsletter/edit"), http.StatusNotFound)
	client.Get("/settings/email-templates/invoice/edit?language=pl").AssertOK().AssertProp("template.language", "cs")
	submit(t, client.From("/settings/email-templates/invoice/edit"), http.MethodPut, "/settings/email-templates/invoice",
		map[string]any{"language": "cs", "subject": "", "body": ""}).AssertRedirectBackWithErrors("subject", "body")
	client.AssertDatabaseCount("email_templates", 0)
}

func TestTheSmtpPresetIsLookedUpByTheAddress(t *testing.T) {
	client, _ := ownerClient(t)
	confirmPassword(t, client)

	client.Get("/settings/smtp/edit?email=Faktury@Seznam.cz").AssertOK().AssertInertia("SmtpSettings/Edit").AssertPropMissing("smtpPreset").
		ReloadOnly("smtpPreset").
		AssertProp("smtpPreset", map[string]any{"smtp_host": "smtp.seznam.cz", "smtp_port": float64(465), "smtp_secure": true, "smtp_user": "faktury@seznam.cz"})
}

func TestOwnSmtpIsVerifiedAndItsPasswordKeptSecret(t *testing.T) {
	client, _ := ownerClient(t)
	confirmPassword(t, client)
	stub := smtptest.Start(t, "tajne-heslo")

	res := submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).
		AssertRedirect("/settings/emails").AssertFlash("toast.code", "SMTP_ENABLED").
		AssertProp("settings.own_smtp", true).AssertPropMissing("settings.smtp_password_set").
		AssertProp("settings.smtp_host", "127.0.0.1").AssertProp("settings.sender", "Faktury <faktury@seznam.cz>")
	edit := client.Get("/settings/smtp/edit").AssertOK().AssertProp("settings.smtp_password_set", true)
	for _, body := range []string{res.Body, edit.Body} {
		if strings.Contains(body, "tajne-heslo") {
			t.Error("a page shows the SMTP password")
		}
	}
	client.AssertDatabaseMissing("email_settings", db.Values{"smtp_password": "tajne-heslo"})

	submit(t, client.From("/settings/smtp/edit"), http.MethodPut, "/settings/smtp", smtpForm(stub, map[string]any{"smtp_password": "spatne", "sender_name": "Rejected"})).
		AssertRedirectBackWithErrors("smtp_password").AssertFlash("error.code", "SMTP_AUTH_FAILED")
	emailSettingsPage(client).AssertProp("settings.own_smtp", true).AssertProp("settings.sender", "Faktury <faktury@seznam.cz>")

	submit(t, client, http.MethodPut, "/settings/smtp", smtpForm(stub, map[string]any{"smtp_password": nil, "sender_name": "Účtárna"})).
		AssertRedirect("/settings/emails").AssertProp("settings.sender", "Účtárna <faktury@seznam.cz>")
	client.Get("/settings/smtp/edit").AssertOK().AssertProp("settings.smtp_password_set", true)
	client.AssertDatabaseMissing("email_settings", db.Values{"smtp_password": "tajne-heslo"})

	submit(t, client, http.MethodDelete, "/settings/smtp", nil).
		AssertRedirect("/settings/emails").AssertFlash("toast.code", "SMTP_DISABLED").AssertProp("settings.own_smtp", false).
		AssertProp("settings.sender", "Účtárna <hello@example.com>")
}

func TestInvalidOrUnreachableSmtpSettingsAreRefused(t *testing.T) {
	client, _ := ownerClient(t)
	confirmPassword(t, client)
	stub := smtptest.Start(t, "tajne-heslo")
	from := client.From("/settings/smtp/edit")

	submit(t, from, http.MethodPut, "/settings/smtp", smtpForm(stub, map[string]any{"smtp_port": 1})).
		AssertRedirectBackWithErrors("smtp_host").AssertFlash("error.code", "SMTP_CONNECTION_FAILED")
	submit(t, from, http.MethodPut, "/settings/smtp", smtpForm(stub, map[string]any{"smtp_host": "", "smtp_from": "x", "smtp_port": 70000})).
		AssertRedirectBackWithErrors("smtp_host", "smtp_from", "smtp_port")
	emailSettingsPage(client).AssertProp("settings.own_smtp", false).AssertProp("settings.smtp_host", nil)
}

func TestOnlyTheOwnerSetsUpSmtpAndTheSettingsSectionChangesEmails(t *testing.T) {
	client, account := ownerClient(t)
	stub := smtptest.Start(t, "tajne-heslo")
	writer := joined(client, account, models.RoleWrite)
	reader := joined(client, account, models.RoleRead)

	writer.Get("/settings/emails").AssertOK()
	saveEmailSettings(t, writer, map[string]any{"sender_name": "Kolega"})
	writer.Get("/settings/smtp/edit").AssertForbidden()
	submit(t, writer, http.MethodPut, "/settings/smtp", smtpForm(stub, nil)).AssertForbidden()
	submit(t, reader, http.MethodPut, "/settings/emails", emailSettingsForm(map[string]any{"sender_name": "Čtenář"})).AssertForbidden()
	submit(t, reader, http.MethodPut, "/settings/email-templates/invoice", map[string]any{"language": "cs", "subject": "S", "body": "B"}).AssertForbidden()
	emailSettingsPage(client).AssertProp("settings.sender_name", "Kolega").AssertProp("settings.own_smtp", false)
	client.AssertDatabaseCount("email_templates", 0)
}

func TestAnotherAccountsEmailSettingsStayTheirOwn(t *testing.T) {
	client, _ := ownerClient(t)
	other := stranger(client)
	saveEmailSettings(t, other, map[string]any{"sender_name": "Cizí"})
	const edit = "/settings/email-templates/invoice/edit?language=cs"
	submit(t, other, http.MethodPut, "/settings/email-templates/invoice", map[string]any{"language": "cs", "subject": "Cizí #no#", "body": "B"}).
		AssertRedirect(edit).AssertProp("template.subject", "Cizí #no#")

	saveEmailSettings(t, client, map[string]any{"sender_name": "Moje"})
	submit(t, client, http.MethodPut, "/settings/email-templates/invoice", map[string]any{"language": "cs", "subject": "Moje #no#", "body": "B"}).
		AssertRedirect(edit).AssertProp("template.subject", "Moje #no#")
	submit(t, client, http.MethodDelete, "/settings/email-templates/invoice?language=cs", nil).
		AssertRedirect(edit).AssertProp("template.custom", false)

	emailSettingsPage(other).AssertProp("settings.sender_name", "Cizí")
	other.Get(edit).AssertOK().AssertProp("template.subject", "Cizí #no#")
}

func TestOnlyGermanOwnerCanChangePortalMailboxAndSettingsEditsPreserveIt(t *testing.T) {
	client, account := ownerClient(t, laraveltest.Env(map[string]string{"OZG_RE_EMAIL_DOMAIN": "ozg.example"}))
	companyIn(t, client, account, "DE")
	const address = "seller@ozg.example"
	const field = "ozg_re_address"
	const path = "/settings/emails"
	saveEmailSettings(t, client, map[string]any{field: address}).AssertProp("settings.ozg_re_address", address).AssertProp("settings.ozg_re_enabled", true)
	writer := joined(client, account, models.RoleWrite)
	emailSettingsPage(writer).AssertPropMissing("settings.ozg_re_address").AssertProp("settings.ozg_re_enabled", false)
	submit(t, writer, http.MethodPut, path, emailSettingsForm(map[string]any{field: nil})).AssertForbidden()
	saveEmailSettings(t, writer, map[string]any{"sender_name": "Berlin"})
	emailSettingsPage(stranger(client)).AssertPropMissing("settings.ozg_re_address")
	for _, bad := range []string{"seller@ozg.example.evil.example", "seller@sub.ozg.example", "seller@ozg.example,second@ozg.example", "seller@ozg.example\r\nBcc: other@ozg.example", "Name <seller@ozg.example>", "seller@ozg.example;second@evil.example"} {
		submit(t, client.From(path+"/edit"), http.MethodPut, path, emailSettingsForm(map[string]any{field: bad})).AssertRedirectBackWithErrors(field).AssertFlash("error.code", "OZG_RE_ADDRESS_INVALID")
		client.AssertDatabaseHas("email_settings", db.Values{"account_id": account.ID, field: address, "sender_name": "Berlin"})
	}
	saveEmailSettings(t, client, map[string]any{field: nil}).AssertPropMissing("settings.ozg_re_address")
	client.AssertDatabaseHas("email_settings", db.Values{"account_id": account.ID, field: nil})
}

func TestPortalMailboxRequiresGermanCompanyAndConfiguredDomain(t *testing.T) {
	for _, tc := range []struct{ country, domain, code string }{
		{"CZ", "ozg.example", "COUNTRY_UNSUPPORTED"}, {"US", "ozg.example", "COUNTRY_UNSUPPORTED"}, {"DE", "", "OZG_RE_ADDRESS_INVALID"}, {"DE", "*.example", "OZG_RE_ADDRESS_INVALID"},
	} {
		t.Run(tc.country+tc.domain, func(t *testing.T) {
			client, account := ownerClient(t, laraveltest.Env(map[string]string{"OZG_RE_EMAIL_DOMAIN": tc.domain}))
			companyIn(t, client, account, tc.country)
			emailSettingsPage(client).AssertProp("settings.ozg_re_enabled", false)
			submit(t, client.From("/settings/emails/edit"), http.MethodPut, "/settings/emails", emailSettingsForm(map[string]any{"ozg_re_address": "seller@ozg.example"})).AssertRedirectBackWithErrors("ozg_re_address").AssertFlash("error.code", tc.code)
			client.AssertDatabaseHas("email_settings", db.Values{"account_id": account.ID, "ozg_re_address": nil})
		})
	}
}
