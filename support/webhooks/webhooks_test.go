package webhooks

import (
	"testing"
	"time"

	"app/models"
)

func TestEventsMapToTheirWebhookEventNames(t *testing.T) {
	for name, want := range map[models.EventName]models.WebhookEvent{
		models.EventInvoicePaid:                models.WebhookInvoicePaid,
		models.EventExpenseCreated:             models.WebhookExpenseCreated,
		models.EventInvoiceDeleted:             models.WebhookInvoiceRemoved,
		models.EventExpenseDeleted:             models.WebhookExpenseRemoved,
		models.EventInvoiceUncancelled:         models.WebhookInvoiceCancellationRemoved,
		models.EventInvoiceEmailed:             models.WebhookInvoiceSent,
		models.EventInvoiceCreatedFromTemplate: models.WebhookInvoiceCreated,
		models.EventInvoiceReopened:            models.WebhookInvoiceUncollectibleRemoved,
		models.EventExpenseUnpaid:              models.WebhookExpensePaymentRemoved,
		models.EventContactCreated:             models.WebhookSubjectCreated,
	} {
		if got, ok := EventFor(name); !ok || got != want {
			t.Errorf("%s: %q, %v; want %q", name, got, ok, want)
		}
	}
}

func TestEventsWithoutAWebhookAreIgnored(t *testing.T) {
	for _, name := range []models.EventName{models.EventEstimateSent, models.EventBankStatementImported, "something_else"} {
		if got, ok := EventFor(name); ok {
			t.Errorf("%s became %q", name, got)
		}
	}
}

func TestRetriesBackOffAsTheTypeScriptDispatcher(t *testing.T) {
	want := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 12 * time.Hour}
	for attempts, d := range want {
		if got := RetryAfter(attempts + 1); got != d {
			t.Errorf("after attempt %d: %s, want %s", attempts+1, got, d)
		}
	}
}

func TestTheSignatureIsAnHmacOfTheBody(t *testing.T) {
	if got := Sign("key", []byte("The quick brown fox jumps over the lazy dog")); got != "sha256=f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8" {
		t.Errorf("signature %s", got)
	}
}
