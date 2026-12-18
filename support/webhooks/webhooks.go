package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"app/models"
)

const (
	MaxAttempts     = 6
	SignatureHeader = "X-Webhook-Signature"
	UserAgent       = "Fakturace-Webhooks/1.0"
	Timeout         = 10 * time.Second
)

var Backoff = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 12 * time.Hour}

var renamed = map[models.EventName]models.WebhookEvent{
	models.EventInvoiceEmailed:             models.WebhookInvoiceSent,
	models.EventInvoiceCreatedFromTemplate: models.WebhookInvoiceCreated,

	models.EventInvoiceReopened: models.WebhookInvoiceUncollectibleRemoved,
	models.EventExpenseUnpaid:   models.WebhookExpensePaymentRemoved,
	models.EventContactCreated:  models.WebhookSubjectCreated,
	models.EventContactUpdated:  models.WebhookSubjectUpdated,
	models.EventContactDeleted:  models.WebhookSubjectRemoved,
}

func EventFor(name models.EventName) (models.WebhookEvent, bool) {
	if event, ok := renamed[name]; ok {
		return event, true
	}
	candidate := string(name)
	if base, ok := strings.CutSuffix(candidate, "_deleted"); ok {
		candidate = base + "_removed"
	}
	if base, ok := strings.CutSuffix(candidate, "_uncancelled"); ok {
		candidate = base + "_cancellation_removed"
	}
	event := models.WebhookEvent(candidate)
	return event, slices.Contains(models.WebhookEvents, event)
}

func RetryAfter(attempts int) time.Duration {
	return Backoff[min(attempts, len(Backoff))-1]
}

func Sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
