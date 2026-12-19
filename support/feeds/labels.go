package feeds

import (
	"app/lang"

	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/documents"
)

type Locale string

const (
	Czech   Locale = "cs"
	English Locale = "en"
	German  Locale = "de"
)

func (l Locale) Tag() lang.Tag { return lang.Tag(l) }

func (l Locale) IsCzech() bool { return l == Czech }

func (l Locale) IsGerman() bool { return l == German }

func (l Locale) Text(czech, english, german string) string {
	switch l {
	case Czech:
		return czech
	case German:
		return german
	}
	return english
}

func (l Locale) language() models.Language {
	switch l {
	case Czech:
		return models.LanguageCzech
	case German:
		return models.LanguageGerman
	}
	return models.LanguageEnglish
}

type label struct{ czech, english, german string }

func (l Locale) label(text label) string {
	return l.Text(text.czech, text.english, text.german)
}

var eventLabels = map[models.EventName]label{
	models.EventInvoiceCreated:             {"Vystavena", "Issued", "Ausgestellt"},
	models.EventInvoiceCreatedFromTemplate: {"Vystavena ze šablony", "Issued from template", "Ausgestellt aus Vorlage"},
	models.EventInvoiceUpdated:             {"Upravena", "Edited", "Bearbeitet"},
	models.EventInvoiceSent:                {"Označena jako odeslaná", "Marked as sent", "Als versendet markiert"},
	models.EventInvoicePaid:                {"Zaplacena", "Paid", "Bezahlt"},
	models.EventInvoicePaymentAdded:        {"Přijata platba", "Payment received", "Zahlung eingegangen"},
	models.EventInvoicePaymentRemoved:      {"Smazána platba", "Payment deleted", "Zahlung gelöscht"},
	models.EventInvoiceCancelled:           {"Stornována", "Cancelled", "Storniert"},
	models.EventInvoiceUncancelled:         {"Zrušeno storno", "Cancellation undone", "Stornierung rückgängig gemacht"},
	models.EventInvoiceUncollectible:       {"Označena jako nedobytná", "Marked as uncollectible", "Als uneinbringlich markiert"},
	models.EventInvoiceReopened:            {"Znovu otevřena", "Reopened", "Wieder geöffnet"},
	models.EventInvoiceLocked:              {"Faktura uzamčena", "Invoice locked", "Rechnung gesperrt"},
	models.EventInvoiceUnlocked:            {"Faktura odemčena", "Invoice unlocked", "Rechnung entsperrt"},
	models.EventInvoiceDeleted:             {"Faktura smazána", "Invoice deleted", "Rechnung gelöscht"},
	models.EventInvoiceRestored:            {"Faktura obnovena z koše", "Invoice restored from trash", "Rechnung aus dem Papierkorb wiederhergestellt"},
	models.EventExpenseCreated:             {"Vytvořen náklad", "Expense created", "Ausgabe erstellt"},
	models.EventExpensePaid:                {"Náklad zaplacen", "Expense paid", "Ausgabe bezahlt"},
	models.EventExpenseLocked:              {"Náklad uzamčen", "Expense locked", "Ausgabe gesperrt"},
	models.EventExpenseUnlocked:            {"Náklad odemčen", "Expense unlocked", "Ausgabe entsperrt"},
	models.EventExpenseDeleted:             {"Náklad smazán", "Expense deleted", "Ausgabe gelöscht"},
	models.EventExpenseRestored:            {"Náklad obnoven z koše", "Expense restored from trash", "Ausgabe aus dem Papierkorb wiederhergestellt"},
	models.EventExpenseUpdated:             {"Náklad upraven", "Expense edited", "Ausgabe bearbeitet"},
	models.EventExpensePaymentAdded:        {"Zaznamenána částečná platba", "Partial payment recorded", "Teilzahlung erfasst"},
	models.EventExpensePaymentRemoved:      {"Smazána platba nákladu", "Expense payment deleted", "Zahlung zur Ausgabe gelöscht"},
	models.EventExpenseUnpaid:              {"Zrušeno zaplacení nákladu", "Expense payments cancelled", "Zahlungen zur Ausgabe aufgehoben"},
	models.EventExpenseCreatedRecurring:    {"Vytvořen z pravidelného nákladu", "Created from recurring expense", "Erstellt aus wiederkehrender Ausgabe"},
	models.EventBankStatementImported:      {"Importován bankovní výpis", "Bank statement imported", "Kontoauszug importiert"},
	models.EventContactCreated:             {"Vytvořen kontakt", "Contact created", "Kontakt erstellt"},
	models.EventContactUpdated:             {"Upraven kontakt", "Contact updated", "Kontakt aktualisiert"},
	models.EventContactDeleted:             {"Smazán kontakt", "Contact deleted", "Kontakt gelöscht"},
	models.EventInvoiceEmailed:             {"Odeslána emailem", "Sent by email", "Per E-Mail versendet"},
	models.EventInvoiceDueReminderSent:     {"Odeslána připomínka splatnosti", "Due date reminder sent", "Erinnerung an Fälligkeit versendet"},
	models.EventInvoiceReminderSent:        {"Odeslána upomínka", "Overdue reminder sent", "Zahlungserinnerung versendet"},
	models.EventInvoiceThankYouSent:        {"Odesláno poděkování za platbu", "Thank-you email sent", "Dankes-E-Mail versendet"},
	models.EventInvoiceEmailFailed:         {"Email se nepodařilo odeslat", "The email could not be sent", "Die E-Mail konnte nicht versendet werden"},
	models.EventInvoiceRemindersExhausted:  {"Faktura zůstává po poslední upomínce neuhrazená", "Invoice still unpaid after the final reminder", "Rechnung nach der letzten Zahlungserinnerung weiterhin offen"},
	models.EventInvoiceIssuedFromProforma:  {"Vystaven doklad z proformy", "Document issued from the proforma", "Beleg zur Vorauszahlungsrechnung ausgestellt"},
	models.EventInvoiceCorrected:           {"Vystaven opravný daňový doklad", "Corrective tax document issued", "Korrekturrechnung ausgestellt"},
	models.EventEstimateSent:               {"Nabídka odeslána", "Estimate sent", "Angebot als versendet markiert"},
	models.EventEstimateEmailed:            {"Nabídka odeslána emailem", "Estimate emailed", "Angebot per E-Mail versendet"},
	models.EventEstimateOrdered:            {"Objednána", "Ordered", "Bestellt"},
	models.EventEstimateOrderCancelled:     {"Zrušeno objednání", "Order cancelled", "Bestellung aufgehoben"},
	models.EventEstimateRejected:           {"Nabídka zamítnuta", "Estimate rejected", "Angebot abgelehnt"},
	models.EventEstimateRejectionCancelled: {"Zrušeno zamítnutí", "Rejection cancelled", "Ablehnung aufgehoben"},
	models.EventEstimateInvoiced:           {"Nabídka vyfakturována", "Estimate invoiced", "Angebot abgerechnet"},
	models.EventSmtpDisabled:               {"Odesílání přes vlastní SMTP vypnuto: server odmítl přihlašovací údaje", "Sending through your own SMTP turned off: the server rejected the credentials", "Versand über Ihren eigenen SMTP-Server deaktiviert: Der Server hat die Zugangsdaten abgelehnt"},
	models.EventBillingPropagated:          {"Fakturační údaje aktualizovány na vystavených dokladech", "Billing details updated on issued documents", "Rechnungsdaten in ausgestellten Belegen aktualisiert"},
	models.EventEetSaleRecorded:            {"Zaevidováno v EET", "Recorded in EET", "In EET erfasst"},
	models.EventEetSaleRejected:            {"Nezaevidováno v EET", "Not recorded in EET", "Nicht in EET erfasst"},
	models.EventEetSaleCancelled:           {"Stornováno v EET", "Cancelled in EET", "In EET storniert"},
	models.EventEetCertificateRenewed:      {"Obnoven certifikát pro EET", "EET certificate renewed", "EET-Zertifikat erneuert"},
}

func (l Locale) Money(amount numeric.Decimal, currency string) string {
	return documents.FormatMoney(amount, currency, l.language())
}

func (l Locale) Date(d date.Date) string {
	return documents.FormatDate(d, l.language())
}

func (l Locale) EventText(name models.EventName, detail *string, currency string) string {
	labels, ok := eventLabels[name]
	label := l.label(labels)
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
		text := l.Text("Nespárovaná příchozí platba", "Unmatched incoming payment", "Nicht zugeordnete eingehende Zahlung")
		m := t.Movement
		if m == nil {
			return text
		}
		if m.Amount.Sign() < 0 {
			text = l.Text("Nespárovaná odchozí platba", "Unmatched outgoing payment", "Nicht zugeordnete ausgehende Zahlung")
		}
		text += " " + l.Money(m.Amount, m.Currency)
		if m.Counterparty != "" {
			text += " · " + m.Counterparty
		}
		return text
	case models.TodoExpenseDue:
		return l.Text("Splatnost nákladu ", "Expense ", "Ausgabe ") + t.ExpenseNumber + l.Text(" je ", " is due ", " fällig am ") + due + tail.String()
	case models.TodoInvoiceOverdue:
		return l.Text("Faktura ", "Invoice ", "Rechnung ") + t.InvoiceNumber + l.Text(" zůstává po poslední upomínce neuhrazená", " is still unpaid after the final reminder", " ist nach der letzten Zahlungserinnerung weiterhin offen") + tail.String()
	case models.TodoProformaPaid:
		return l.Text("Záloha ", "Proforma ", "Vorauszahlungsrechnung ") + t.InvoiceNumber + l.Text(" zaplacena", " paid", " bezahlt") + tail.String()
	case models.TodoRecurringExpense:
		if t.CreatedAs == models.RecurringExpenseDraft {
			return l.Text("Nový koncept pravidelného nákladu ", "New draft for recurring expense ", "Neuer Entwurf aus der wiederkehrenden Ausgabe ") + t.ExpenseGeneratorName
		}
		return l.Text("Nový náklad ", "Expense ", "Ausgabe ") + t.ExpenseNumber + l.Text(" podle plánu ", " created on schedule for ", " planmäßig erstellt aus der wiederkehrenden Ausgabe ") + t.ExpenseGeneratorName
	case models.TodoEetSaleRejected:
		return l.Text("Faktura ", "Invoice ", "Rechnung ") + t.InvoiceNumber + l.Text(" nebyla zaevidována v EET", " was not recorded in EET", " wurde nicht in EET erfasst") + tail.String()
	case models.TodoEetSaleUnsent:
		return l.Text("Faktura ", "Invoice ", "Rechnung ") + t.InvoiceNumber + l.Text(" čeká na zaevidování v EET déle než den", " has been waiting for EET registration for over a day", " wartet seit über einem Tag auf die Erfassung in EET")
	case models.TodoEetCertificate:
		return l.Text("Obnova certifikátu EET se nezdařila. Nahrajte nový certifikát.", "EET certificate renewal failed. Upload a new certificate.", "Das EET-Zertifikat konnte nicht erneuert werden. Laden Sie ein neues Zertifikat hoch.")
	case models.TodoDealNextStep:
		return l.Text("Další krok obchodního případu ", "Next step for deal ", "Nächster Schritt im Deal ") + t.DealName + ": " + t.StepName + l.Text(" (termín ", " (due ", " (fällig am ") + due + ")"
	}
	return string(t.Kind)
}
