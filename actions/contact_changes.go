package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/tax/country"
)

type ContactChanges struct {
	Type                         validation.Sometimes[models.ContactType]        `json:"type"`
	Name                         validation.Sometimes[string]                    `json:"name"`
	FullName                     validation.Sometimes[*string]                   `json:"full_name"`
	Email                        validation.Sometimes[*string]                   `json:"email"`
	FederalRecipient             validation.Sometimes[bool]                      `json:"federal_recipient"`
	FederalReferencesRequired    validation.Sometimes[bool]                      `json:"federal_references_required"`
	PDFConsent                   validation.Sometimes[bool]                      `json:"pdf_consent"`
	InvoiceEmailFormat           validation.Sometimes[*country.FormatKey]        `json:"invoice_email_format"`
	EmailCopy                    validation.Sometimes[*string]                   `json:"email_copy"`
	Phone                        validation.Sometimes[*string]                   `json:"phone"`
	Web                          validation.Sometimes[*string]                   `json:"web"`
	Street                       validation.Sometimes[*string]                   `json:"street"`
	City                         validation.Sometimes[*string]                   `json:"city"`
	Zip                          validation.Sometimes[*string]                   `json:"zip"`
	Country                      validation.Sometimes[string]                    `json:"country" transform:"uppercase"`
	Identities                   validation.Sometimes[models.Identities]         `json:"identities"`
	VatNo                        validation.Sometimes[*string]                   `json:"vat_no" transform:"uppercase"`
	PaymentReference             validation.Sometimes[*string]                   `json:"payment_reference"`
	Due                          validation.Sometimes[*int]                      `json:"due"`
	Currency                     validation.Sometimes[*string]                   `json:"currency" transform:"uppercase"`
	Language                     validation.Sometimes[*models.Language]          `json:"language"`
	BankAccount                  validation.Sometimes[*string]                   `json:"bank_account"`
	IBAN                         validation.Sometimes[*string]                   `json:"iban" transform:"uppercase"`
	SwiftBIC                     validation.Sometimes[*string]                   `json:"swift_bic" transform:"uppercase"`
	HasDeliveryAddress           validation.Sometimes[bool]                      `json:"has_delivery_address"`
	DeliveryName                 validation.Sometimes[*string]                   `json:"delivery_name"`
	DeliveryStreet               validation.Sometimes[*string]                   `json:"delivery_street"`
	DeliveryCity                 validation.Sometimes[*string]                   `json:"delivery_city"`
	DeliveryZip                  validation.Sometimes[*string]                   `json:"delivery_zip"`
	DeliveryCountry              validation.Sometimes[*string]                   `json:"delivery_country" transform:"uppercase"`
	CustomID                     validation.Sometimes[*string]                   `json:"custom_id"`
	PrivateNote                  validation.Sometimes[*string]                   `json:"private_note"`
	Archived                     validation.Sometimes[bool]                      `json:"archived"`
	SuggestionEnabled            validation.Sometimes[*bool]                     `json:"suggestion_enabled"`
	UpdateFromAres               validation.Sometimes[*bool]                     `json:"update_from_ares"`
	DueReminders                 validation.Sometimes[*bool]                     `json:"due_reminders"`
	OverdueReminders             validation.Sometimes[*bool]                     `json:"overdue_reminders"`
	PdfAttachments               validation.Sometimes[*bool]                     `json:"pdf_attachments"`
	EstimatePdfAttachments       validation.Sometimes[*bool]                     `json:"estimate_pdf_attachments"`
	WebinvoiceHistory            validation.Sometimes[*models.WebinvoiceHistory] `json:"webinvoice_history"`
	CustomEmailText              validation.Sometimes[*string]                   `json:"custom_email_text"`
	ProformaEmailText            validation.Sometimes[*string]                   `json:"proforma_email_text"`
	DueDateReminderEmailText     validation.Sometimes[*string]                   `json:"due_date_reminder_email_text"`
	OverdueEmailText             validation.Sometimes[*string]                   `json:"overdue_email_text"`
	InvoiceFromProformaEmailText validation.Sometimes[*string]                   `json:"invoice_from_proforma_email_text"`
	ThankYouEmailText            validation.Sometimes[*string]                   `json:"thank_you_email_text"`
	CustomEstimateEmailText      validation.Sometimes[*string]                   `json:"custom_estimate_email_text"`
}

func (f *ContactChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomID, rule.Max(255)),
		rule.Field(&f.Type, rule.Required, rule.In(models.ContactTypes...)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Country, rule.Required, rule.Size(2)),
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

func ChangeContact(ctx context.Context, accountID, id int64, changes ContactChanges) (models.Contact, error) {
	return changeContact(ctx, accountID, id, changes, "")
}

func changeContact(ctx context.Context, accountID, id int64, changes ContactChanges, version string) (models.Contact, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Contact, error) {
		contact, err := findForUpdate[models.Contact](ctx, accountID, id)
		if err != nil {
			return models.Contact{}, err
		}
		if err := checkEditVersion(version, contact.EditVersion); err != nil {
			return models.Contact{}, err
		}
		country := orStored(changes.Country, contact.Country)
		if changes.Country.Present != changes.VatNo.Present {
			form := ContactForm{Country: country, VatNo: orStored(changes.VatNo, contact.VatNo)}
			failed, err := validation.Validate(ctx, &form, rule.Field(&form.VatNo, ValidVatNo(form.Country)))
			if err != nil {
				return models.Contact{}, err
			}
			if len(failed) != 0 {
				return models.Contact{}, &web.InputError{Fields: failed}
			}
		}
		if changes.Country.Present && !changes.Identities.Present {
			moved, err := movedIdentities(ctx, contact.Country, country, contact.Identities.V)
			if err != nil {
				return models.Contact{}, err
			}
			changes.Identities = validation.Sometimes[models.Identities]{Present: true, Value: moved}
		}
		if changes.Email.Present && !changes.PDFConsent.Present && ValueOr(changes.Email.Value, "") != ValueOr(contact.Email, "") {
			changes.PDFConsent = sent(false)
		}
		values, err := changes.values(ctx, country)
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
