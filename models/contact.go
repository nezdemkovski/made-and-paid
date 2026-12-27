package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/support/tax/country"
)

type ContactType string

const (
	ContactCustomer ContactType = "customer"
	ContactSupplier ContactType = "supplier"
	ContactBoth     ContactType = "both"
)

var ContactTypes = []ContactType{ContactCustomer, ContactSupplier, ContactBoth}

type Contact struct {
	model.Model

	EditVersion                  uuid.UUID           `json:"-" db:",default"`
	LegalForm                    *string             `json:"legal_form"`
	ID                           int64               `json:"id"`
	AccountID                    int64               `json:"-"`
	Type                         ContactType         `json:"type"`
	Name                         string              `json:"name"`
	FullName                     *string             `json:"full_name"`
	Email                        *string             `json:"email"`
	FederalRecipient             bool                `json:"federal_recipient"`
	FederalReferencesRequired    bool                `json:"federal_references_required"`
	PDFConsent                   bool                `json:"pdf_consent"`
	InvoiceEmailFormat           *country.FormatKey  `json:"invoice_email_format"`
	EmailCopy                    *string             `json:"email_copy"`
	Phone                        *string             `json:"phone"`
	Web                          *string             `json:"web"`
	Street                       *string             `json:"street"`
	City                         *string             `json:"city"`
	Zip                          *string             `json:"zip"`
	Country                      string              `json:"country"`
	Identities                   db.JSON[Identities] `json:"identities"`
	VatNo                        *string             `json:"vat_no"`
	PaymentReference             *string             `json:"payment_reference"`
	Due                          *int                `json:"due"`
	Currency                     *string             `json:"currency"`
	Language                     *Language           `json:"language"`
	BankAccount                  *string             `json:"bank_account"`
	IBAN                         *string             `json:"iban" db:"iban"`
	SwiftBIC                     *string             `json:"swift_bic" db:"swift_bic"`
	HasDeliveryAddress           bool                `json:"has_delivery_address"`
	DeliveryName                 *string             `json:"delivery_name"`
	DeliveryStreet               *string             `json:"delivery_street"`
	DeliveryCity                 *string             `json:"delivery_city"`
	DeliveryZip                  *string             `json:"delivery_zip"`
	DeliveryCountry              *string             `json:"delivery_country"`
	CustomID                     *string             `json:"custom_id"`
	PrivateNote                  *string             `json:"private_note"`
	Archived                     bool                `json:"archived"`
	SuggestionEnabled            bool                `json:"suggestion_enabled"`
	UpdateFromAres               *bool               `json:"update_from_ares"`
	DueReminders                 *bool               `json:"due_reminders"`
	OverdueReminders             *bool               `json:"overdue_reminders"`
	PdfAttachments               *bool               `json:"pdf_attachments"`
	EstimatePdfAttachments       *bool               `json:"estimate_pdf_attachments"`
	WebinvoiceHistory            *WebinvoiceHistory  `json:"webinvoice_history"`
	CustomEmailText              *string             `json:"custom_email_text"`
	ProformaEmailText            *string             `json:"proforma_email_text"`
	DueDateReminderEmailText     *string             `json:"due_date_reminder_email_text"`
	OverdueEmailText             *string             `json:"overdue_email_text"`
	InvoiceFromProformaEmailText *string             `json:"invoice_from_proforma_email_text"`
	ThankYouEmailText            *string             `json:"thank_you_email_text"`
	CustomEstimateEmailText      *string             `json:"custom_estimate_email_text"`
	CreatedAt                    time.Time           `json:"created_at"`
	UpdatedAt                    time.Time           `json:"updated_at"`

	Account         *Account    `json:"-" model:"belongs_to"`
	Invoices        []Invoice   `json:"-" model:"has_many"`
	InvoicesCount   *int        `json:"invoice_count,omitzero" model:"count"`
	Expenses        []Expense   `json:"-" model:"has_many"`
	ExpensesCount   *int        `json:"expense_count,omitzero" model:"count"`
	Generators      []Generator `json:"-" model:"has_many"`
	GeneratorsCount *int        `json:"recurring_count,omitzero" model:"count"`
}

var contactSearchColumns = []string{"name", "full_name", "email", "vat_no"}

func ContactsMatching(term string) func(*model.Builder[Contact]) *model.Builder[Contact] {
	return contactsMatching(term, contactSearchColumns)
}

func ContactListMatching(term string) func(*model.Builder[Contact]) *model.Builder[Contact] {
	return contactsMatching(term, append(contactSearchColumns, "email_copy", "private_note"))
}

func contactsMatching(term string, columns []string) func(*model.Builder[Contact]) *model.Builder[Contact] {
	return func(q *model.Builder[Contact]) *model.Builder[Contact] {
		if term == "" {
			return q
		}
		pattern := Containing(term)
		return q.WhereGroup(func(g *model.Builder[Contact]) *model.Builder[Contact] {
			g = g.WhereRaw(IdentityCodeLike("identities"), pattern)
			for _, column := range columns {
				g = g.OrWhereLike(column, pattern, false)
			}
			return g
		})
	}
}
