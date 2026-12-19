package feeds

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

func plain(s string) string { return strings.ReplaceAll(s, " ", " ") }

func TestEveryEventHasALabelInEveryLanguage(t *testing.T) {
	if len(models.EventNames) != len(eventLabels) {
		t.Fatalf("%d event names listed", len(models.EventNames))
	}
	for _, name := range models.EventNames {
		if eventLabels[name].czech == "" || eventLabels[name].english == "" || eventLabels[name].german == "" {
			t.Errorf("no label for %s", name)
		}
	}
}

func TestAReceivedPaymentShowsItsAmountInBrackets(t *testing.T) {
	amount := "5000"
	if got := plain(Czech.EventText(models.EventInvoicePaymentAdded, &amount, "CZK")); got != "Přijata platba (5 000,00 Kč)" {
		t.Errorf("payment: %q", got)
	}
	if got := plain(Czech.EventText(models.EventInvoicePaymentAdded, &amount, "EUR")); got != "Přijata platba (5 000,00 €)" {
		t.Errorf("payment in euros: %q", got)
	}
	if got := plain(Czech.EventText(models.EventExpensePaymentAdded, &amount, "CZK")); got != "Zaznamenána částečná platba 5 000,00 Kč" {
		t.Errorf("expense payment: %q", got)
	}
	if got := Czech.EventText(models.EventInvoiceLocked, nil, "CZK"); got != "Faktura uzamčena" {
		t.Errorf("locked: %q", got)
	}
	template := "Hosting"
	if got := Czech.EventText(models.EventInvoiceCreatedFromTemplate, &template, "CZK"); got != "Vystavena ze šablony Hosting" {
		t.Errorf("template: %q", got)
	}
}

func TestTodosReadAsOnTheNotificationsPage(t *testing.T) {
	due := date.Of(time.Date(2026, time.December, 3, 0, 0, 0, 0, time.UTC))
	if got := Czech.TodoText(Todo{Kind: models.TodoExpenseDue, ExpenseNumber: "N2026-0001", DueOn: &due}); got != "Splatnost nákladu N2026-0001 je 03. 12. 2026" {
		t.Errorf("expense due: %q", got)
	}
	outgoing := Czech.TodoText(Todo{Kind: models.TodoUnpairedPayment, Movement: &Movement{Amount: numeric.MustParse("-120"), Currency: "CZK", Counterparty: "Dodavatel"}})
	if plain(outgoing) != "Nespárovaná odchozí platba -120,00 Kč · Dodavatel" {
		t.Errorf("unpaired: %q", outgoing)
	}
	amount := numeric.MustParse("1500")
	overdue := Czech.TodoText(Todo{Kind: models.TodoInvoiceOverdue, InvoiceNumber: "2026-0001", DueOn: &due, Counterparty: "Asseco", Amount: &amount, Currency: "EUR"})
	if plain(overdue) != "Faktura 2026-0001 zůstává po poslední upomínce neuhrazená · Asseco · 1 500,00 €" {
		t.Errorf("overdue: %q", overdue)
	}
	if got := Czech.TodoText(Todo{Kind: models.TodoRecurringExpense, CreatedAs: models.RecurringExpenseDraft, ExpenseGeneratorName: "Nájem"}); got != "Nový koncept pravidelného nákladu Nájem" {
		t.Errorf("recurring: %q", got)
	}
}

func TestGermanReadersGetGermanLabelsAmountsAndDates(t *testing.T) {
	amount := "5000"
	if got := plain(German.EventText(models.EventInvoicePaymentAdded, &amount, "EUR")); got != "Zahlung eingegangen (5.000,00 €)" {
		t.Errorf("payment: %q", got)
	}
	template := "Hosting"
	if got := German.EventText(models.EventInvoiceCreatedFromTemplate, &template, "EUR"); got != "Ausgestellt aus Vorlage Hosting" {
		t.Errorf("template: %q", got)
	}
	due := date.Of(time.Date(2026, time.December, 3, 0, 0, 0, 0, time.UTC))
	if got := German.TodoText(Todo{Kind: models.TodoExpenseDue, ExpenseNumber: "A-2026-1", DueOn: &due}); got != "Ausgabe A-2026-1 fällig am 03.12.2026" {
		t.Errorf("expense due: %q", got)
	}
	total := numeric.MustParse("1500")
	overdue := German.TodoText(Todo{Kind: models.TodoInvoiceOverdue, InvoiceNumber: "RE-2026-1", Counterparty: "Müller GmbH", Amount: &total, Currency: "EUR"})
	if plain(overdue) != "Rechnung RE-2026-1 ist nach der letzten Zahlungserinnerung weiterhin offen · Müller GmbH · 1.500,00 €" {
		t.Errorf("overdue: %q", overdue)
	}
	rss, err := German.RSS("https://app.test/", "Letzte Ereignisse", nil)
	if err != nil || !strings.Contains(rss, "<language>de</language>") {
		t.Errorf("feed: %v %s", err, rss)
	}
}

func TestTheFeedEscapesItsText(t *testing.T) {
	at := time.Date(2026, time.December, 3, 8, 30, 0, 0, time.UTC)
	xml, err := Czech.RSS("https://app.test/", "Poslední události", []Item{{Title: "A & B", Description: "<b>", Link: "https://app.test/x?a=1&b=2", GUID: "g", At: at}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`, `<rss version="2.0">`, "<title>Made &amp; Paid</title>",
		"<title>A &amp; B</title>", "<description>&lt;b&gt;</description>", "a=1&amp;b=2", `<guid isPermaLink="false">g</guid>`,
		"<pubDate>Thu, 03 Dec 2026 08:30:00 GMT</pubDate>", "<language>cs-cz</language>",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("missing %q in\n%s", want, xml)
		}
	}
}

func TestNotificationsAndFeedDefaultToEnglish(t *testing.T) {
	t.Parallel()
	for _, locale := range []Locale{"", "fr"} {
		if locale.EventText(models.EventInvoicePaid, nil, "") != "Paid" || locale.Money(numeric.FromInt(1), "EUR") != "€1.00" {
			t.Errorf("unexpected labels for %q", locale)
		}
		rss, err := locale.RSS("https://example.com", "Events", nil)
		if err != nil || !strings.Contains(rss, "<language>en</language>") {
			t.Errorf("locale %q: %v %s", locale, err, rss)
		}
	}
}
