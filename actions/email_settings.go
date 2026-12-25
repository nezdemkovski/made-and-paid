package actions

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/services"
	"app/support/apierr"
	"app/support/emails"
	"app/support/smtp"
	"app/support/tax/countries/de/xinvoice"
)

var (
	errSmtpAuthFailed       = apierr.BadRequest("SMTP_AUTH_FAILED", "The server refused the credentials").On("smtp_password")
	errSmtpConnectionFailed = apierr.BadRequest("SMTP_CONNECTION_FAILED", "Could not connect to the SMTP server").On("smtp_host")
)

type EmailSettingsView struct {
	models.EmailSettings
	OZGReEnabled bool `json:"ozg_re_enabled"`

	OwnSmtp        bool               `json:"own_smtp"`
	SenderAddress  string             `json:"sender_address"`
	Sender         string             `json:"sender"`
	ReplyToAddress *string            `json:"reply_to_address"`
	ManualKinds    []models.EmailKind `json:"manual_kinds"`
	AccountEmail   *string            `json:"account_email"`
	AccountName    string             `json:"account_name"`
	Mailer         string             `json:"mailer"`
}

type EmailSettingsForm struct {
	OZGReAddress validation.Sometimes[*string] `json:"ozg_re_address"`

	SenderName               *string                  `json:"sender_name,omitempty"`
	ReplyTo                  *string                  `json:"reply_to,omitempty"`
	InvoicePdfAttachments    models.PdfAttachmentMode `json:"invoice_pdf_attachments"`
	EstimatePdfAttachments   models.PdfAttachmentMode `json:"estimate_pdf_attachments"`
	ScheduledEmailsEnabled   bool                     `json:"scheduled_emails_enabled"`
	SendEmailsSince          string                   `json:"send_emails_since"`
	SendEmailsUntil          string                   `json:"send_emails_until"`
	DueDateReminders         models.AutomationMode    `json:"due_date_reminders"`
	DueDateReminderDays      int                      `json:"due_date_reminder_days"`
	OverdueReminders         models.AutomationMode    `json:"overdue_reminders"`
	OverdueReminderDays      int                      `json:"overdue_reminder_days"`
	RepeatedReminders        bool                     `json:"repeated_reminders"`
	InvoiceFromProformaEmail models.EmailTrigger      `json:"invoice_from_proforma_email"`
	ThankYouEmail            models.EmailTrigger      `json:"thank_you_email"`
}

func (f *EmailSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SenderName, rule.Max(255)),
		rule.Field(&f.ReplyTo, rule.Email, rule.Max(255)),
		rule.Field(&f.InvoicePdfAttachments, rule.Required, rule.In(models.PdfAttachmentModes...)),
		rule.Field(&f.EstimatePdfAttachments, rule.Required, rule.In(models.PdfAttachmentModes...)),
		rule.Field(&f.SendEmailsSince, rule.Required, rule.Regex(emails.HalfHourPattern)),
		rule.Field(&f.SendEmailsUntil, rule.Required, rule.Regex(emails.HalfHourPattern)),
		rule.Field(&f.DueDateReminders, rule.Required, rule.In(models.AutomationModes...)),
		rule.Field(&f.DueDateReminderDays, rule.Min(0), rule.Max(60)),
		rule.Field(&f.OverdueReminders, rule.Required, rule.In(models.AutomationModes...)),
		rule.Field(&f.OverdueReminderDays, rule.Min(0), rule.Max(60)),
		rule.Field(&f.InvoiceFromProformaEmail, rule.Required, rule.In(models.EmailTriggers...)),
		rule.Field(&f.ThankYouEmail, rule.Required, rule.In(models.EmailTriggers...)),
	)
}

type SmtpForm struct {
	SmtpHost     string  `json:"smtp_host"`
	SmtpPort     int     `json:"smtp_port"`
	SmtpSecure   bool    `json:"smtp_secure"`
	SmtpDomain   *string `json:"smtp_domain,omitempty"`
	SmtpFrom     string  `json:"smtp_from"`
	SmtpUser     *string `json:"smtp_user,omitempty"`
	SmtpPassword *string `json:"smtp_password,omitempty"`
	SenderName   *string `json:"sender_name,omitempty"`
}

func (f *SmtpForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SmtpHost, rule.Required, rule.Max(255)),
		rule.Field(&f.SmtpPort, rule.Required, rule.Between(1, 65535)),
		rule.Field(&f.SmtpDomain, rule.Max(255)),
		rule.Field(&f.SmtpFrom, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.SmtpUser, rule.Max(255)),
		rule.Field(&f.SmtpPassword, rule.Max(255)),
		rule.Field(&f.SenderName, rule.Max(255)),
	)
}

func EmailSettingsOf(ctx context.Context, accountID int64) (models.EmailSettings, error) {
	row, _, err := model.FirstOrCreate[models.EmailSettings](ctx, db.Values{"account_id": accountID}, nil)
	return row, err
}

func EmailSettingsViewOf(ctx context.Context, accountID int64) (EmailSettingsView, error) {
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return EmailSettingsView{}, err
	}
	from, err := senderOf(ctx, s)
	if err != nil {
		return EmailSettingsView{}, err
	}
	enabled := models.Can(ctx, models.OwnAccount()) && CurrentCapabilities(ctx).SupportsFormat(xinvoice.FormatXRechnung) && ozgDomainConfigured(ctx)
	if !enabled {
		s.OZGReAddress = nil
	}
	return EmailSettingsView{
		OZGReEnabled:  enabled,
		EmailSettings: s, OwnSmtp: s.OwnSmtp(),
		SenderAddress: from.address, Sender: from.display(), ReplyToAddress: from.replyTo, ManualKinds: s.ManualKinds(),
		AccountEmail: from.accountEmail, AccountName: from.accountName, Mailer: config.From(ctx).Mail.Mailer,
	}, nil
}

type SmtpSettingsView struct {
	SmtpHost        *string `json:"smtp_host"`
	SmtpPort        *int    `json:"smtp_port"`
	SmtpSecure      bool    `json:"smtp_secure"`
	SmtpDomain      *string `json:"smtp_domain"`
	SmtpUser        *string `json:"smtp_user"`
	SmtpFrom        *string `json:"smtp_from"`
	SmtpPasswordSet bool    `json:"smtp_password_set"`
	SenderName      *string `json:"sender_name"`
	AccountEmail    *string `json:"account_email"`
	AccountName     string  `json:"account_name"`
}

func SmtpSettingsViewOf(ctx context.Context, accountID int64) (SmtpSettingsView, error) {
	s, err := EmailSettingsViewOf(ctx, accountID)
	if err != nil {
		return SmtpSettingsView{}, err
	}
	return SmtpSettingsView{
		SmtpHost: s.SmtpHost, SmtpPort: s.SmtpPort, SmtpSecure: s.SmtpSecure, SmtpDomain: s.SmtpDomain,
		SmtpUser: s.SmtpUser, SmtpFrom: s.SmtpFrom, SmtpPasswordSet: s.SmtpPassword != nil && s.SmtpPassword.Value != "",
		SenderName: s.SenderName, AccountEmail: s.AccountEmail, AccountName: s.AccountName,
	}, nil
}

func UpdateEmailSettings(ctx context.Context, accountID int64, f EmailSettingsForm) error {
	if f.OZGReAddress.Present {
		if err := auth.Authorize(ctx, models.OwnAccount()); err != nil {
			return err
		}
		if !CurrentCapabilities(ctx).SupportsFormat(xinvoice.FormatXRechnung) {
			return ErrCountryUnsupported.On("ozg_re_address")
		}
		f.OZGReAddress.Value = blankToNil(f.OZGReAddress.Value)
		if address := f.OZGReAddress.Value; address != nil && !ValidOZGReAddress(ctx, *address) {
			return apierr.BadRequest("OZG_RE_ADDRESS_INVALID", "Enter the address assigned by OZG-RE").On("ozg_re_address")
		}
	}
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &s, db.Values{
		"ozg_re_address": f.OZGReAddress,
		"sender_name":    blankToNil(f.SenderName), "reply_to": blankToNil(f.ReplyTo),
		"invoice_pdf_attachments": f.InvoicePdfAttachments, "estimate_pdf_attachments": f.EstimatePdfAttachments,
		"scheduled_emails_enabled": f.ScheduledEmailsEnabled, "send_emails_since": f.SendEmailsSince,
		"send_emails_until": f.SendEmailsUntil, "due_date_reminders": f.DueDateReminders,
		"due_date_reminder_days": f.DueDateReminderDays, "overdue_reminders": f.OverdueReminders,
		"overdue_reminder_days": f.OverdueReminderDays, "repeated_reminders": f.RepeatedReminders,
		"invoice_from_proforma_email": f.InvoiceFromProformaEmail, "thank_you_email": f.ThankYouEmail,
	})
}

func SetSmtp(ctx context.Context, accountID int64, f SmtpForm) error {
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return err
	}
	password := ""
	if s.SmtpPassword != nil {
		password = s.SmtpPassword.Value
	}
	if f.SmtpPassword != nil && *f.SmtpPassword != "" {
		password = *f.SmtpPassword
	}
	server := smtp.Server{Host: f.SmtpHost, Port: f.SmtpPort, Secure: f.SmtpSecure, User: ValueOr(f.SmtpUser, ""), Password: password, Domain: ValueOr(f.SmtpDomain, "")}
	if err := smtp.Verify(ctx, server); err != nil {
		if smtp.IsAuthFailure(err) {
			return errSmtpAuthFailed
		}
		return errSmtpConnectionFailed.With("reason", err.Error())
	}
	values := db.Values{
		"smtp_host": f.SmtpHost, "smtp_port": f.SmtpPort, "smtp_secure": f.SmtpSecure, "smtp_domain": blankToNil(f.SmtpDomain),
		"smtp_from": f.SmtpFrom, "smtp_user": blankToNil(f.SmtpUser), "sender_name": blankToNil(f.SenderName), "smtp_enabled": true,
	}
	if password != "" {
		values["smtp_password"] = password
	}
	return model.Update(ctx, &s, values)
}

func DisableSmtp(ctx context.Context, accountID int64) error {
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &s, db.Values{"smtp_enabled": false})
}

type EmailTemplateView struct {
	Kind           models.EmailKind `json:"kind"`
	Language       models.Language  `json:"language"`
	Subject        string           `json:"subject"`
	Body           string           `json:"body"`
	Custom         bool             `json:"custom"`
	DefaultSubject string           `json:"default_subject"`
	DefaultBody    string           `json:"default_body"`
}

type EmailTemplateForm struct {
	Language models.Language `json:"language"`
	Subject  string          `json:"subject"`
	Body     string          `json:"body"`
}

func (f *EmailTemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Language, rule.Required, rule.In(models.Languages...)),
		rule.Field(&f.Subject, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
	)
}

type EmailTemplateSummary struct {
	Kind            models.EmailKind  `json:"kind"`
	CustomLanguages []models.Language `json:"custom_languages"`
}

func EmailTemplateLanguage(ctx context.Context, accountID int64, requested models.Language) (models.Language, error) {
	if slices.Contains(models.Languages, requested) {
		return requested, nil
	}
	d, err := DocumentSettingsOf(ctx, accountID)
	return d.Language, err
}

func EmailTemplateOf(ctx context.Context, accountID int64, kind models.EmailKind, language models.Language) (EmailTemplateView, error) {
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return EmailTemplateView{}, err
	}
	fallback := emails.DefaultTemplate(ctx, kind, language, account.Name)
	v := EmailTemplateView{Kind: kind, Language: language, Subject: fallback.Subject, Body: fallback.Body, DefaultSubject: fallback.Subject, DefaultBody: fallback.Body}
	t, err := model.Query[models.EmailTemplate]().WhereEq("account_id", accountID).WhereEq("kind", kind).WhereEq("language", language).First(ctx)
	if db.IsNotFound(err) {
		return v, nil
	}
	if err != nil {
		return EmailTemplateView{}, err
	}
	v.Subject, v.Body, v.Custom = t.Subject, t.Body, true
	return v, nil
}

func EmailTemplatesOf(ctx context.Context, accountID int64) ([]EmailTemplateSummary, error) {
	saved, err := model.Query[models.EmailTemplate]().WhereEq("account_id", accountID).OrderBy("language").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]EmailTemplateSummary, 0, len(models.EmailKinds))
	for _, kind := range models.EmailKinds {
		s := EmailTemplateSummary{Kind: kind, CustomLanguages: []models.Language{}}
		for _, t := range saved {
			if t.Kind == kind {
				s.CustomLanguages = append(s.CustomLanguages, t.Language)
			}
		}
		out = append(out, s)
	}
	return out, nil
}

func SaveEmailTemplate(ctx context.Context, accountID int64, kind models.EmailKind, f EmailTemplateForm) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `insert into email_templates (account_id, kind, language, subject, body, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, ?) on conflict (account_id, kind, language) do update set subject = excluded.subject,
		body = excluded.body, updated_at = excluded.updated_at`, accountID, kind, f.Language, f.Subject, f.Body, now, now)
	return err
}

func ResetEmailTemplate(ctx context.Context, accountID int64, kind models.EmailKind, language models.Language) error {
	_, err := model.Query[models.EmailTemplate]().WhereEq("account_id", accountID).WhereEq("kind", kind).WhereEq("language", language).Delete(ctx)
	return err
}

type sender struct {
	address      string
	name         string
	replyTo      *string
	accountName  string
	accountEmail *string
}

func (s sender) display() string {
	if s.name == "" {
		return s.address
	}
	return s.name + " <" + s.address + ">"
}

func senderOf(ctx context.Context, s models.EmailSettings) (sender, error) {
	account, err := model.Find[models.Account](ctx, s.AccountID)
	if err != nil {
		return sender{}, err
	}
	company, err := CompanyOf(ctx, s.AccountID)
	if err != nil {
		return sender{}, err
	}
	out := sender{name: account.Name, accountName: account.Name, accountEmail: company.Email, replyTo: company.Email}
	if v := ValueOr(s.SenderName, ""); v != "" {
		out.name = v
	}
	out.name = strings.ReplaceAll(out.name, `"`, "")
	out.address = config.From(ctx).Mail.FromAddress
	if s.OwnSmtp() {
		out.address = cmp.Or(ValueOr(s.SmtpFrom, ""), ValueOr(s.SmtpUser, ""), ValueOr(company.Email, ""), out.address)
	}
	if v := ValueOr(s.ReplyTo, ""); v != "" {
		out.replyTo = &v
	}
	return out, nil
}

func blankToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	v := strings.TrimSpace(*s)
	return &v
}

var (
	ozgDomain  = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,63}$`)
	ozgMailbox = regexp.MustCompile(`^[a-zA-Z0-9_+-]+(\.[a-zA-Z0-9_+-]+)*$`)
)

func ozgDomainConfigured(ctx context.Context) bool {
	domain := services.From(ctx).OZGReEmailDomain
	return len(domain) <= 253 && ozgDomain.MatchString(domain)
}

func ValidOZGReAddress(ctx context.Context, address string) bool {
	local, domain, ok := strings.Cut(address, "@")
	return ok && len(address) <= 254 && len(local) <= 64 && ozgMailbox.MatchString(local) && ozgDomainConfigured(ctx) && ozgDomain.MatchString(domain) && strings.EqualFold(domain, services.From(ctx).OZGReEmailDomain)
}
