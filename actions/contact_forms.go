package actions

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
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

	Type                         validation.Sometimes[models.ContactType]        `json:"type,omitzero"`
	Name                         validation.Sometimes[string]                    `json:"name,omitzero"`
	FullName                     validation.Sometimes[*string]                   `json:"full_name,omitzero"`
	Email                        validation.Sometimes[*string]                   `json:"email,omitzero"`
	FederalRecipient             validation.Sometimes[bool]                      `json:"federal_recipient,omitzero"`
	FederalReferencesRequired    validation.Sometimes[bool]                      `json:"federal_references_required,omitzero"`
	PDFConsent                   validation.Sometimes[bool]                      `json:"pdf_consent,omitzero"`
	InvoiceEmailFormat           validation.Sometimes[*country.FormatKey]        `json:"invoice_email_format,omitzero"`
	EmailCopy                    validation.Sometimes[*string]                   `json:"email_copy,omitzero"`
	Phone                        validation.Sometimes[*string]                   `json:"phone,omitzero"`
	Web                          validation.Sometimes[*string]                   `json:"web,omitzero"`
	Street                       validation.Sometimes[*string]                   `json:"street,omitzero"`
	City                         validation.Sometimes[*string]                   `json:"city,omitzero"`
	Zip                          validation.Sometimes[*string]                   `json:"zip,omitzero"`
	Country                      validation.Sometimes[string]                    `json:"country,omitzero" transform:"uppercase"`
	Identities                   validation.Sometimes[models.Identities]         `json:"identities,omitzero"`
	VatNo                        validation.Sometimes[*string]                   `json:"vat_no,omitzero" transform:"uppercase"`
	PaymentReference             validation.Sometimes[*string]                   `json:"payment_reference,omitzero"`
	Due                          validation.Sometimes[*int]                      `json:"due,omitzero"`
	Currency                     validation.Sometimes[*string]                   `json:"currency,omitzero" transform:"uppercase"`
	Language                     validation.Sometimes[*models.Language]          `json:"language,omitzero"`
	BankAccount                  validation.Sometimes[*string]                   `json:"bank_account,omitzero"`
	IBAN                         validation.Sometimes[*string]                   `json:"iban,omitzero" transform:"uppercase"`
	SwiftBIC                     validation.Sometimes[*string]                   `json:"swift_bic,omitzero" transform:"uppercase"`
	HasDeliveryAddress           validation.Sometimes[bool]                      `json:"has_delivery_address,omitzero"`
	DeliveryName                 validation.Sometimes[*string]                   `json:"delivery_name,omitzero"`
	DeliveryStreet               validation.Sometimes[*string]                   `json:"delivery_street,omitzero"`
	DeliveryCity                 validation.Sometimes[*string]                   `json:"delivery_city,omitzero"`
	DeliveryZip                  validation.Sometimes[*string]                   `json:"delivery_zip,omitzero"`
	DeliveryCountry              validation.Sometimes[*string]                   `json:"delivery_country,omitzero" transform:"uppercase"`
	CustomID                     validation.Sometimes[*string]                   `json:"custom_id,omitzero"`
	PrivateNote                  validation.Sometimes[*string]                   `json:"private_note,omitzero"`
	Archived                     validation.Sometimes[bool]                      `json:"archived,omitzero"`
	SuggestionEnabled            validation.Sometimes[*bool]                     `json:"suggestion_enabled,omitzero"`
	UpdateFromAres               validation.Sometimes[*bool]                     `json:"update_from_ares,omitzero"`
	DueReminders                 validation.Sometimes[*bool]                     `json:"due_reminders,omitzero"`
	OverdueReminders             validation.Sometimes[*bool]                     `json:"overdue_reminders,omitzero"`
	PdfAttachments               validation.Sometimes[*bool]                     `json:"pdf_attachments,omitzero"`
	EstimatePdfAttachments       validation.Sometimes[*bool]                     `json:"estimate_pdf_attachments,omitzero"`
	WebinvoiceHistory            validation.Sometimes[*models.WebinvoiceHistory] `json:"webinvoice_history,omitzero"`
	CustomEmailText              validation.Sometimes[*string]                   `json:"custom_email_text,omitzero"`
	ProformaEmailText            validation.Sometimes[*string]                   `json:"proforma_email_text,omitzero"`
	DueDateReminderEmailText     validation.Sometimes[*string]                   `json:"due_date_reminder_email_text,omitzero"`
	OverdueEmailText             validation.Sometimes[*string]                   `json:"overdue_email_text,omitzero"`
	InvoiceFromProformaEmailText validation.Sometimes[*string]                   `json:"invoice_from_proforma_email_text,omitzero"`
	ThankYouEmailText            validation.Sometimes[*string]                   `json:"thank_you_email_text,omitzero"`
	CustomEstimateEmailText      validation.Sometimes[*string]                   `json:"custom_estimate_email_text,omitzero"`
}

func (f *ContactForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomID, rule.Max(255)),
		rule.Field(&f.Type, rule.Required, rule.In(models.ContactTypes...)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Country, rule.Required, rule.Regex(`^[A-Z]{2}$`)),
		rule.Field(&f.VatNo, rule.When(f.Country.Present, ValidVatNo(f.Country.Value))),
		rule.Field(&f.IBAN, rule.Func(ValidIBAN)),
		rule.Field(&f.SwiftBIC, rule.Func(ValidBIC)),
		rule.Field(&f.PaymentReference, paymentReferenceLength, paymentReferencePattern),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.EmailCopy, rule.Func(emailCopies)),
		rule.Field(&f.Due, rule.Min(0), rule.Max(365)),
		rule.Field(&f.Currency, rule.Func(ValidCurrency)),
		rule.Field(&f.Language, rule.In(models.Languages...)),
		rule.Field(&f.WebinvoiceHistory, rule.In(models.WebinvoiceHistories...)),
	)
}

func (f *ContactForm) validateNew(ctx context.Context, invalid map[jsontext.Pointer]validation.Failure) error {
	f.Name.Present = true
	f.Type = sent(cmp.Or(f.Type.Value, models.ContactCustomer))
	f.Country = sent(cmp.Or(f.Country.Value, currentCountry(ctx)))
	failed, err := (validation.Validator{}).Validate(ctx, validation.Input{Target: f, Invalid: invalid})
	if err == nil && len(failed) > 0 {
		return &web.InputError{Fields: failed}
	}
	return err
}

func emailCopies(_ context.Context, field validation.Field) error {
	_, err := emails.ParseAddresses(field.String(), emails.MaxCopies)
	switch {
	case errors.Is(err, emails.ErrTooManyAddresses):
		return errTooManyCopies
	case err != nil:
		return field.Fail("validation.email_list")
	}
	return nil
}

func (f ContactForm) values(ctx context.Context, country string) (db.Values, error) {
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
		if err := checkIdentities(ctx, country, f.Identities.Value); err != nil {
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
	if err := form.validateNew(ctx, nil); err != nil {
		return models.Contact{}, err
	}
	id, err := db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		return insertContact(ctx, accountID, form)
	})
	if err != nil {
		return models.Contact{}, err
	}
	return Find[models.Contact](ctx, accountID, id)
}

func insertContact(ctx context.Context, accountID int64, form ContactForm) (int64, error) {
	values, err := form.values(ctx, form.Country.Value)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	values["account_id"], values["created_at"], values["updated_at"] = accountID, now, now
	id, err := db.Table("contacts").InsertGetID(ctx, values)
	if err != nil {
		return 0, err
	}
	return id, LogEvent(ctx, accountID, models.EventContactCreated, EventRefs{ContactID: &id})
}

func UpdateContact(ctx context.Context, accountID, id int64, form ContactForm) (models.Contact, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Contact, error) {
		contact, err := findForUpdate[models.Contact](ctx, accountID, id)
		if err != nil {
			return models.Contact{}, err
		}
		if err := checkEditVersion(form.EditVersion, contact.EditVersion); err != nil {
			return models.Contact{}, err
		}
		country := orStored(form.Country, contact.Country)
		if form.Country.Present != form.VatNo.Present {
			failed, err := validation.Validate(ctx, &ContactForm{Country: sent(country), VatNo: sent(orStored(form.VatNo, contact.VatNo))})
			if err != nil {
				return models.Contact{}, err
			}
			if len(failed) != 0 {
				return models.Contact{}, &web.InputError{Fields: failed}
			}
		}
		if form.Country.Present && !form.Identities.Present {
			moved, err := movedIdentities(ctx, contact.Country, country, contact.Identities.V)
			if err != nil {
				return models.Contact{}, err
			}
			form.Identities = sent(moved)
		}
		if form.Email.Present && !form.PDFConsent.Present && ValueOr(form.Email.Value, "") != ValueOr(contact.Email, "") {
			form.PDFConsent = sent(false)
		}
		values, err := form.values(ctx, country)
		if err != nil {
			return models.Contact{}, err
		}
		values["edit_version"] = nextEditVersion(false, "")
		if err := model.Update(ctx, &contact, values); err != nil {
			return models.Contact{}, err
		}
		return contact, LogEvent(ctx, accountID, models.EventContactUpdated, EventRefs{ContactID: &id})
	})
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
