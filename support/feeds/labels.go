package feeds

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/documents"
)

type Locale string

const (
	Czech   Locale = "cs-cz"
	English Locale = "en"
)

func (l Locale) IsCzech() bool { return l == Czech }

func (l Locale) Text(czech, english string) string {
	if l.IsCzech() {
		return czech
	}
	return english
}

func (l Locale) language() models.Language {
	if l.IsCzech() {
		return models.LanguageCzech
	}
	return models.LanguageEnglish
}

type label struct{ czech, english string }

var eventLabels = map[models.EventName]label{
	models.EventInvoiceCreated:             {"Vystavena", "Issued"},
	models.EventInvoiceCreatedFromTemplate: {"Vystavena ze šablony", "Issued from template"},
	models.EventInvoiceUpdated:             {"Upravena", "Edited"},
	models.EventInvoiceSent:                {"Označena jako odeslaná", "Marked as sent"},
	models.EventInvoicePaid:                {"Zaplacena", "Paid"},
	models.EventInvoicePaymentAdded:        {"Přijata platba", "Payment received"},
	models.EventInvoicePaymentRemoved:      {"Smazána platba", "Payment deleted"},
	models.EventInvoiceCancelled:           {"Stornována", "Cancelled"},
	models.EventInvoiceUncancelled:         {"Zrušeno storno", "Cancellation undone"},
	models.EventInvoiceUncollectible:       {"Označena jako nedobytná", "Marked as uncollectible"},
	models.EventInvoiceReopened:            {"Znovu otevřena", "Reopened"},
	models.EventInvoiceLocked:              {"Faktura uzamčena", "Invoice locked"},
	models.EventInvoiceUnlocked:            {"Faktura odemčena", "Invoice unlocked"},
	models.EventInvoiceDeleted:             {"Faktura smazána", "Invoice deleted"},
	models.EventInvoiceRestored:            {"Faktura obnovena z koše", "Invoice restored from trash"},
	models.EventExpenseCreated:             {"Vytvořen náklad", "Expense created"},
	models.EventExpensePaid:                {"Náklad zaplacen", "Expense paid"},
	models.EventExpenseLocked:              {"Náklad uzamčen", "Expense locked"},
	models.EventExpenseUnlocked:            {"Náklad odemčen", "Expense unlocked"},
	models.EventExpenseDeleted:             {"Náklad smazán", "Expense deleted"},
	models.EventExpenseRestored:            {"Náklad obnoven z koše", "Expense restored from trash"},
	models.EventExpenseUpdated:             {"Náklad upraven", "Expense edited"},
	models.EventExpensePaymentAdded:        {"Zaznamenána částečná platba", "Partial payment recorded"},
	models.EventExpensePaymentRemoved:      {"Smazána platba nákladu", "Expense payment deleted"},
	models.EventExpenseUnpaid:              {"Zrušeno zaplacení nákladu", "Expense payments cancelled"},
	models.EventExpenseCreatedRecurring:    {"Vytvořen z pravidelného nákladu", "Created from recurring expense"},
	models.EventBankStatementImported:      {"Importován bankovní výpis", "Bank statement imported"},
	models.EventContactCreated:             {"Vytvořen kontakt", "Contact created"},
	models.EventContactUpdated:             {"Upraven kontakt", "Contact updated"},
	models.EventContactDeleted:             {"Smazán kontakt", "Contact deleted"},
	models.EventInvoiceEmailed:             {"Odeslána emailem", "Sent by email"},
	models.EventInvoiceDueReminderSent:     {"Odeslána připomínka splatnosti", "Due date reminder sent"},
	models.EventInvoiceReminderSent:        {"Odeslána upomínka", "Overdue reminder sent"},
	models.EventInvoiceThankYouSent:        {"Odesláno poděkování za platbu", "Thank-you email sent"},
	models.EventInvoiceEmailFailed:         {"Email se nepodařilo odeslat", "The email could not be sent"},
	models.EventInvoiceRemindersExhausted:  {"Faktura zůstává po poslední upomínce neuhrazená", "Invoice still unpaid after the final reminder"},
	models.EventInvoiceIssuedFromProforma:  {"Vystaven doklad z proformy", "Document issued from the proforma"},
	models.EventInvoiceCorrected:           {"Vystaven opravný daňový doklad", "Corrective tax document issued"},
	models.EventEstimateSent:               {"Nabídka odeslána", "Estimate sent"},
	models.EventEstimateEmailed:            {"Nabídka odeslána emailem", "Estimate emailed"},
	models.EventEstimateOrdered:            {"Objednána", "Ordered"},
	models.EventEstimateOrderCancelled:     {"Zrušeno objednání", "Order cancelled"},
	models.EventEstimateRejected:           {"Nabídka zamítnuta", "Estimate rejected"},
	models.EventEstimateRejectionCancelled: {"Zrušeno zamítnutí", "Rejection cancelled"},
	models.EventEstimateInvoiced:           {"Nabídka vyfakturována", "Estimate invoiced"},
	models.EventSmtpDisabled:               {"Odesílání přes vlastní SMTP vypnuto: server odmítl přihlašovací údaje", "Sending through your own SMTP turned off: the server rejected the credentials"},
	models.EventBillingPropagated:          {"Fakturační údaje aktualizovány na vystavených dokladech", "Billing details updated on issued documents"},
	models.EventEetSaleRecorded:            {"Zaevidováno v EET", "Recorded in EET"},
	models.EventEetSaleRejected:            {"Nezaevidováno v EET", "Not recorded in EET"},
	models.EventEetSaleCancelled:           {"Stornováno v EET", "Cancelled in EET"},
	models.EventEetCertificateRenewed:      {"Obnoven certifikát pro EET", "EET certificate renewed"},
}

func (l Locale) Money(amount numeric.Decimal, currency string) string {
	return documents.FormatMoney(amount, currency, l.language())
}

func (l Locale) Date(d date.Date) string {
	return documents.FormatDate(d, l.language())
}

func (l Locale) EventText(name models.EventName, detail *string, currency string) string {
	labels, ok := eventLabels[name]
	label := l.Text(labels.czech, labels.english)
	if !ok {
		label = string(name)
	}
	if detail == nil || *detail == "" {
		return label
	}
	switch name {
	case models.EventInvoicePaymentAdded:
		if amount, err := numeric.Parse(*detail); err == nil {
			return label + " (" + l.Money(amount, currency) + ")"
		}
	case models.EventExpensePaymentAdded:
		if amount, err := numeric.Parse(*detail); err == nil {
			return label + " " + l.Money(amount, currency)
		}
	case models.EventInvoiceCreatedFromTemplate, models.EventExpenseCreatedRecurring:
		return label + " " + *detail
	}
	return label
}

type Movement struct {
	Amount           numeric.Decimal
	Currency         string
	Counterparty     string
	PaidOn           date.Date
	PaymentReference string
}

type Todo struct {
	Kind                 models.TodoKind
	CreatedAs            models.RecurringExpenseResult
	InvoiceNumber        string
	ExpenseNumber        string
	Counterparty         string
	DueOn                *date.Date
	Amount               *numeric.Decimal
	Currency             string
	ExpenseGeneratorName string
	DealName             string
	StepName             string
	Movement             *Movement
}

func (l Locale) TodoText(t Todo) string {
	var tail strings.Builder
	if t.Counterparty != "" {
		tail.WriteString(" · " + t.Counterparty)
	}
	if t.Amount != nil && t.Currency != "" {
		tail.WriteString(" · " + l.Money(*t.Amount, t.Currency))
	}
	due := ""
	if t.DueOn != nil {
		due = l.Date(*t.DueOn)
	}
	switch t.Kind {
	case models.TodoUnpairedPayment:
		text := l.Text("Nespárovaná příchozí platba", "Unmatched incoming payment")
		m := t.Movement
		if m == nil {
			return text
		}
		if m.Amount.Sign() < 0 {
			text = l.Text("Nespárovaná odchozí platba", "Unmatched outgoing payment")
		}
		text += " " + l.Money(m.Amount, m.Currency)
		if m.Counterparty != "" {
			text += " · " + m.Counterparty
		}
		return text
	case models.TodoExpenseDue:
		return l.Text("Splatnost nákladu ", "Expense ") + t.ExpenseNumber + l.Text(" je ", " is due ") + due + tail.String()
	case models.TodoInvoiceOverdue:
		return l.Text("Faktura ", "Invoice ") + t.InvoiceNumber + l.Text(" zůstává po poslední upomínce neuhrazená", " is still unpaid after the final reminder") + tail.String()
	case models.TodoProformaPaid:
		return l.Text("Záloha ", "Proforma ") + t.InvoiceNumber + l.Text(" zaplacena", " paid") + tail.String()
	case models.TodoRecurringExpense:
		if t.CreatedAs == models.RecurringExpenseDraft {
			return l.Text("Nový koncept pravidelného nákladu ", "New draft for recurring expense ") + t.ExpenseGeneratorName
		}
		return l.Text("Nový náklad ", "Expense ") + t.ExpenseNumber + l.Text(" podle plánu ", " created on schedule for ") + t.ExpenseGeneratorName
	case models.TodoEetSaleRejected:
		return l.Text("Faktura ", "Invoice ") + t.InvoiceNumber + l.Text(" nebyla zaevidována v EET", " was not recorded in EET") + tail.String()
	case models.TodoEetSaleUnsent:
		return l.Text("Faktura ", "Invoice ") + t.InvoiceNumber + l.Text(" čeká na zaevidování v EET déle než den", " has been waiting for EET registration for over a day")
	case models.TodoEetCertificate:
		return l.Text("Obnova certifikátu EET se nezdařila. Nahrajte nový certifikát.", "EET certificate renewal failed. Upload a new certificate.")
	case models.TodoDealNextStep:
		return l.Text("Další krok obchodního případu ", "Next step for deal ") + t.DealName + ": " + t.StepName + l.Text(" (termín ", " (due ") + due + ")"
	}
	return string(t.Kind)
}
