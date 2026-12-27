package actions

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
	"app/support/emails"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

var errTooManyCopies = apierr.New(http.StatusUnprocessableEntity, "EMAIL_COPY_TOO_MANY", "Copies go to at most three addresses").On("email_copy")

type ContactForm struct {
	EditVersion string `json:"edit_version,omitempty"`

	CustomID                  validation.Sometimes[*string]            `json:"custom_id,omitzero"`
	InvoiceEmailFormat        validation.Sometimes[*country.FormatKey] `json:"invoice_email_format,omitzero"`
	FederalRecipient          validation.Sometimes[bool]               `json:"federal_recipient"`
	FederalReferencesRequired validation.Sometimes[bool]               `json:"federal_references_required"`
	PDFConsent                validation.Sometimes[bool]               `json:"pdf_consent"`

	Type                         models.ContactType        `json:"type"`
	Name                         string                    `json:"name"`
	FullName                     *string                   `json:"full_name,omitempty"`
	Email                        *string                   `json:"email,omitempty"`
	EmailCopy                    *string                   `json:"email_copy,omitempty"`
	Phone                        *string                   `json:"phone,omitempty"`
	Web                          *string                   `json:"web,omitempty"`
	Street                       *string                   `json:"street,omitempty"`
	City                         *string                   `json:"city,omitempty"`
	Zip                          *string                   `json:"zip,omitempty"`
	Country                      string                    `json:"country" transform:"uppercase"`
	Identities                   models.Identities         `json:"identities"`
	VatNo                        *string                   `json:"vat_no,omitempty" transform:"uppercase"`
	PaymentReference             *string                   `json:"payment_reference,omitempty"`
	Due                          *int                      `json:"due,omitempty"`
	Currency                     *string                   `json:"currency,omitempty" transform:"uppercase"`
	Language                     *models.Language          `json:"language,omitempty"`
	BankAccount                  *string                   `json:"bank_account,omitempty"`
	IBAN                         *string                   `json:"iban,omitempty" transform:"uppercase"`
	SwiftBIC                     *string                   `json:"swift_bic,omitempty" transform:"uppercase"`
	HasDeliveryAddress           bool                      `json:"has_delivery_address,omitempty"`
	DeliveryName                 *string                   `json:"delivery_name,omitempty"`
	DeliveryStreet               *string                   `json:"delivery_street,omitempty"`
	DeliveryCity                 *string                   `json:"delivery_city,omitempty"`
	DeliveryZip                  *string                   `json:"delivery_zip,omitempty"`
	DeliveryCountry              *string                   `json:"delivery_country,omitempty" transform:"uppercase"`
	PrivateNote                  *string                   `json:"private_note,omitempty"`
	Archived                     bool                      `json:"archived,omitempty"`
	SuggestionEnabled            *bool                     `json:"suggestion_enabled,omitempty"`
	UpdateFromAres               *bool                     `json:"update_from_ares,omitempty"`
	DueReminders                 *bool                     `json:"due_reminders,omitempty"`
	OverdueReminders             *bool                     `json:"overdue_reminders,omitempty"`
	PdfAttachments               *bool                     `json:"pdf_attachments,omitempty"`
	EstimatePdfAttachments       *bool                     `json:"estimate_pdf_attachments,omitempty"`
	WebinvoiceHistory            *models.WebinvoiceHistory `json:"webinvoice_history,omitempty"`
	CustomEmailText              *string                   `json:"custom_email_text,omitempty"`
	ProformaEmailText            *string                   `json:"proforma_email_text,omitempty"`
	DueDateReminderEmailText     *string                   `json:"due_date_reminder_email_text,omitempty"`
	OverdueEmailText             *string                   `json:"overdue_email_text,omitempty"`
	InvoiceFromProformaEmailText *string                   `json:"invoice_from_proforma_email_text,omitempty"`
	ThankYouEmailText            *string                   `json:"thank_you_email_text,omitempty"`
	CustomEstimateEmailText      *string                   `json:"custom_estimate_email_text,omitempty"`
}

func (f *ContactForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, f.RulesFor(r)...), nil
}

func (f *ContactForm) RulesFor(ctx context.Context) []validation.FieldRules {
	if f.Type == "" {
		f.Type = models.ContactCustomer
	}
	if f.Country == "" {
		f.Country = currentCountry(ctx)
	}
	return []validation.FieldRules{
		rule.Field(&f.CustomID, rule.Max(255)),
		rule.Field(&f.Type, rule.In(models.ContactTypes...)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Country, rule.Size(2)),
		rule.Field(&f.VatNo, ValidVatNo(f.Country)),
		rule.Field(&f.IBAN, rule.Func(ValidIBAN)),
		rule.Field(&f.SwiftBIC, rule.Func(ValidBIC)),
		rule.Field(&f.PaymentReference, paymentReferenceLength, paymentReferencePattern),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.EmailCopy, rule.Func(emailCopies)),
		rule.Field(&f.Due, rule.Min(0), rule.Max(365)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.Language, rule.In(models.Languages...)),
		rule.Field(&f.WebinvoiceHistory, rule.In(models.WebinvoiceHistories...)),
	}
}

func emailCopies(_ context.Context, field validation.Field) error {
	_, err := emails.ParseAddresses(field.String(), emails.MaxCopies)
	switch {
	case errors.Is(err, emails.ErrTooManyAddresses):
		return errTooManyCopies
	case err != nil:
		return field.Fail("The :attribute must be email addresses separated by commas.")
	}
	return nil
}

func (f *ContactForm) changes() ContactChanges {
	return ContactChanges{
		Type: sent(f.Type), Name: sent(f.Name), FullName: sent(f.FullName), Email: sent(f.Email),
		InvoiceEmailFormat: f.InvoiceEmailFormat, EmailCopy: sent(f.EmailCopy), Phone: sent(f.Phone), Web: sent(f.Web), Street: sent(f.Street),
		FederalRecipient:          f.FederalRecipient,
		FederalReferencesRequired: f.FederalReferencesRequired,
		PDFConsent:                f.PDFConsent,
		City:                      sent(f.City), Zip: sent(f.Zip), Country: sent(f.Country),
		Identities: sent(f.Identities), VatNo: sent(f.VatNo),
		PaymentReference: sent(f.PaymentReference), Due: sent(f.Due), Currency: sent(f.Currency),
		Language: sent(f.Language), BankAccount: sent(f.BankAccount), IBAN: sent(f.IBAN),
		SwiftBIC: sent(f.SwiftBIC), HasDeliveryAddress: sent(f.HasDeliveryAddress),
		DeliveryName: sent(f.DeliveryName), DeliveryStreet: sent(f.DeliveryStreet),
		DeliveryCity: sent(f.DeliveryCity), DeliveryZip: sent(f.DeliveryZip),
		DeliveryCountry: sent(f.DeliveryCountry), CustomID: f.CustomID, PrivateNote: sent(f.PrivateNote),
		Archived: sent(f.Archived), SuggestionEnabled: sent(f.SuggestionEnabled),
		UpdateFromAres: sent(f.UpdateFromAres), DueReminders: sent(f.DueReminders),
		OverdueReminders: sent(f.OverdueReminders), PdfAttachments: sent(f.PdfAttachments),
		EstimatePdfAttachments: sent(f.EstimatePdfAttachments),
		WebinvoiceHistory:      sent(f.WebinvoiceHistory), CustomEmailText: sent(f.CustomEmailText),
		ProformaEmailText:            sent(f.ProformaEmailText),
		DueDateReminderEmailText:     sent(f.DueDateReminderEmailText),
		OverdueEmailText:             sent(f.OverdueEmailText),
		InvoiceFromProformaEmailText: sent(f.InvoiceFromProformaEmailText),
		ThankYouEmailText:            sent(f.ThankYouEmailText),
		CustomEstimateEmailText:      sent(f.CustomEstimateEmailText),
	}
}

func (f ContactChanges) values(ctx context.Context, country string) (db.Values, error) {
	if !CurrentCapabilities(ctx).SupportsFormat(xinvoice.FormatXRechnung) {
		if f.FederalRecipient.Value {
			return nil, ErrCountryUnsupported.On("federal_recipient")
		}
		if f.FederalReferencesRequired.Value {
			return nil, ErrCountryUnsupported.On("federal_references_required")
		}
		if f.PDFConsent.Value {
			return nil, ErrCountryUnsupported.On("pdf_consent")
		}
	}
	if key := f.InvoiceEmailFormat.Value; key != nil && !emailFormatSupported(CurrentCapabilities(ctx), *key) {
		return nil, ErrCountryUnsupported.On("invoice_email_format")
	}
	v := db.Values{
		"federal_recipient":           f.FederalRecipient,
		"federal_references_required": f.FederalReferencesRequired,
		"pdf_consent":                 f.PDFConsent,
		"invoice_email_format":        f.InvoiceEmailFormat,
		"type":                        f.Type, "name": f.Name, "full_name": f.FullName, "email": f.Email,
		"email_copy": f.EmailCopy, "phone": f.Phone, "web": f.Web, "street": f.Street, "city": f.City,
		"zip": f.Zip, "country": f.Country, "vat_no": f.VatNo,
		"payment_reference": f.PaymentReference, "due": f.Due,
		"currency": f.Currency, "language": f.Language, "bank_account": f.BankAccount, "iban": f.IBAN,
		"swift_bic": f.SwiftBIC, "has_delivery_address": f.HasDeliveryAddress,
		"delivery_name": f.DeliveryName, "delivery_street": f.DeliveryStreet,
		"delivery_city": f.DeliveryCity, "delivery_zip": f.DeliveryZip,
		"delivery_country": f.DeliveryCountry, "custom_id": f.CustomID, "private_note": f.PrivateNote,
		"archived": f.Archived, "suggestion_enabled": f.SuggestionEnabled,
		"due_reminders":     f.DueReminders,
		"overdue_reminders": f.OverdueReminders, "pdf_attachments": f.PdfAttachments,
		"estimate_pdf_attachments": f.EstimatePdfAttachments, "webinvoice_history": f.WebinvoiceHistory,
		"custom_email_text": f.CustomEmailText, "proforma_email_text": f.ProformaEmailText,
		"due_date_reminder_email_text":     f.DueDateReminderEmailText,
		"overdue_email_text":               f.OverdueEmailText,
		"invoice_from_proforma_email_text": f.InvoiceFromProformaEmailText,
		"thank_you_email_text":             f.ThankYouEmailText,
		"custom_estimate_email_text":       f.CustomEstimateEmailText,
	}
	if CurrentCapabilities(ctx).CompanyRegistry && country == currentCountry(ctx) {
		v["update_from_ares"] = f.UpdateFromAres
	} else if ValueOr(f.UpdateFromAres.Value, false) {
		return nil, ErrCountryUnsupported.On("update_from_ares")
	} else if f.Country.Present {
		v["update_from_ares"] = nil
	}
	if f.Identities.Present {
		if err := checkIdentities(country, f.Identities.Value); err != nil {
			return nil, err
		}
		v["identities"] = db.NewJSON(NormalizedIdentities(country, f.Identities.Value))
	}
	if copyTo := f.EmailCopy.Value; copyTo != nil {
		copies, _ := emails.ParseAddresses(*copyTo, emails.MaxCopies)
		v["email_copy"] = nil
		if len(copies) > 0 {
			v["email_copy"] = strings.Join(copies, ", ")
		}
	}
	if f.SuggestionEnabled.Present && f.SuggestionEnabled.Value == nil {
		v["suggestion_enabled"] = true
	}
	return v, nil
}

func StoreContact(ctx context.Context, accountID int64, form ContactForm) (models.Contact, error) {
	values, err := form.changes().values(ctx, form.Country)
	if err != nil {
		return models.Contact{}, err
	}
	now := date.Now(ctx)
	values["account_id"], values["created_at"], values["updated_at"] = accountID, now, now
	var id int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if id, err = db.Table("contacts").InsertGetID(ctx, values); err != nil {
			return err
		}
		return LogEvent(ctx, accountID, models.EventContactCreated, EventRefs{ContactID: &id})
	})
	if err != nil {
		return models.Contact{}, err
	}
	return Find[models.Contact](ctx, accountID, id)
}

func UpdateContact(ctx context.Context, accountID, id int64, form ContactForm) (models.Contact, error) {
	return changeContact(ctx, accountID, id, form.changes(), form.EditVersion)
}

type ContactListQuery struct {
	CustomID string             `json:"custom_id,omitempty"`
	Q        string             `json:"q,omitempty"`
	Type     models.ContactType `json:"type,omitempty"`
	Archived *bool              `json:"archived,omitempty"`
	models.ChangeWindow
}

func (f *ContactListQuery) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.In(models.ContactTypes...)))
}

func ContactsIn(accountID int64, f ContactListQuery) *model.Builder[models.Contact] {
	query := model.Query[models.Contact]().WhereEq("account_id", accountID).Scope(models.ContactListMatching(f.Q))
	if f.Type == models.ContactCustomer || f.Type == models.ContactSupplier {
		query = query.WhereIn("type", []models.ContactType{f.Type, models.ContactBoth})
	}
	return query.
		WhereEqIf(f.CustomID != "", "custom_id", f.CustomID).
		WhereEqIf(f.Archived != nil, "archived", f.Archived).
		Scope(models.ChangedWithin[models.Contact](f.ChangeWindow)).OrderByRaw("lower(name)").OrderBy("id")
}
