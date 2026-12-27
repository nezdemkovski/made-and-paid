package actions

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelevent "go.laravel.com/event"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/events"
	"app/models"
	"app/support/apierr"
	"app/support/webhooks"
)

const deliveriesShown = 50

var (
	ErrWebhookNotFound         = apierr.NotFound("WEBHOOK_NOT_FOUND", "Webhook not found")
	ErrWebhookDeliveryNotFound = apierr.NotFound("WEBHOOK_DELIVERY_NOT_FOUND", "Webhook delivery not found")
	errWebhookDeliveryPending  = apierr.Conflict("WEBHOOK_DELIVERY_PENDING", "The delivery is still being sent")
)

type WebhookForm struct {
	URL        string                `json:"url"`
	Active     bool                  `json:"active"`
	AuthHeader *string               `json:"auth_header"`
	Events     []models.WebhookEvent `json:"events"`
}

func (f *WebhookForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, append([]validation.Rule{rule.Required}, webhookURLRules()...)...),
		rule.Field(&f.AuthHeader, webhookAuthHeaderRules()...),
		rule.Field(&f.Events, webhookEventRules()...),
	)
}

type WebhookChanges struct {
	URL        validation.Sometimes[string]                `json:"url"`
	Active     validation.Sometimes[bool]                  `json:"active"`
	AuthHeader validation.Sometimes[*string]               `json:"auth_header"`
	Events     validation.Sometimes[[]models.WebhookEvent] `json:"events"`
}

func (f *WebhookChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, append([]validation.Rule{rule.Required}, webhookURLRules()...)...),
		rule.Field(&f.AuthHeader, webhookAuthHeaderRules()...),
		rule.Field(&f.Events, webhookEventRules()...),
	)
}

func webhookURLRules() []validation.Rule        { return []validation.Rule{rule.URL, rule.Max(2000)} }
func webhookAuthHeaderRules() []validation.Rule { return []validation.Rule{rule.Max(1000)} }
func webhookEventRules() []validation.Rule {
	return []validation.Rule{rule.Each(rule.In(models.WebhookEvents...))}
}

type WebhookSummary struct {
	ID                 int64                          `db:"id" json:"id"`
	URL                string                         `db:"url" json:"url"`
	Active             bool                           `db:"active" json:"active"`
	Events             db.JSON[[]models.WebhookEvent] `db:"events" json:"events"`
	LastDeliveryStatus *models.WebhookDeliveryStatus  `db:"last_delivery_status" json:"last_delivery_status"`
}

type WebhookView struct {
	WebhookSummary
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func WebhooksOf(ctx context.Context, accountID int64) ([]WebhookSummary, error) {
	return webhooksWithStatus(webhookQuery(accountID)).Get[WebhookSummary](ctx)
}

func WebhookPageOf(ctx context.Context, accountID int64, page pagination.Page) (*pagination.Paginator[WebhookView], error) {
	return webhookQuery(accountID).WhereEq("personal_access_token_id", auth.CurrentToken(ctx).ID).Select("created_at", "updated_at").
		PaginateFunc(ctx, page, func(ctx context.Context, hooks *db.Query) ([]WebhookView, error) {
			return webhooksWithStatus(hooks).Get[WebhookView](ctx)
		})
}

func webhookQuery(accountID int64) *db.Query {
	return db.Table("webhooks").Select("id", "account_id", "url", "active", "events").
		WhereEq("account_id", accountID).OrderBy("id")
}

func webhooksWithStatus(hooks *db.Query) *db.Query {
	last := db.Table("webhook_deliveries").Select("status").
		WhereColumn("webhook_id", "=", "webhooks.id").WhereColumn("account_id", "=", "webhooks.account_id").
		OrderByDesc("id").Limit(1)
	return db.TableSub(hooks, "webhooks").Select("webhooks.*").SelectSub(last, "last_delivery_status").OrderBy("id")
}

func ChangeWebhook(ctx context.Context, accountID, id int64, c WebhookChanges) error {
	return updateWebhook(ctx, accountID, id, func(h models.Webhook) WebhookForm {
		f := WebhookForm{URL: h.URL, Active: h.Active, AuthHeader: h.AuthHeader, Events: slices.Clone(h.Events.V)}
		change(&f.URL, c.URL)
		change(&f.Active, c.Active)
		change(&f.AuthHeader, c.AuthHeader)
		change(&f.Events, c.Events)
		return f
	})
}

func CreateWebhook(ctx context.Context, accountID int64, tokenID *int64, f WebhookForm) (models.Webhook, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Webhook, error) {
		h := models.Webhook{AccountID: accountID, PersonalAccessTokenID: tokenID, Secret: crypt.Encrypted[string]{Value: rand.Text()}}
		fillWebhook(&h, f)
		err := model.Create(ctx, &h)
		return h, err
	})
}

func UpdateWebhook(ctx context.Context, accountID, id int64, f WebhookForm) error {
	return updateWebhook(ctx, accountID, id, func(models.Webhook) WebhookForm { return f })
}

func updateWebhook(ctx context.Context, accountID, id int64, formOf func(models.Webhook) WebhookForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		h, err := findForUpdate[models.Webhook](ctx, accountID, id)
		if err != nil {
			return err
		}
		f := formOf(h)
		if !h.Active || slices.Contains(h.Events.V, models.WebhookInvoiceOverdue) != slices.Contains(f.Events, models.WebhookInvoiceOverdue) || slices.Contains(h.Events.V, models.WebhookExpenseOverdue) != slices.Contains(f.Events, models.WebhookExpenseOverdue) {
			h.OverdueScannedOn = nil
		}
		fillWebhook(&h, f)
		return model.Save(ctx, &h)
	})
}

func DeleteWebhook(ctx context.Context, accountID, id int64) error {
	h, err := Find[models.Webhook](ctx, accountID, id)
	if err != nil {
		return err
	}
	return model.Delete(ctx, &h)
}

func fillWebhook(h *models.Webhook, f WebhookForm) {
	h.URL = strings.TrimSpace(f.URL)
	h.Active = f.Active
	h.AuthHeader = nil
	if f.AuthHeader != nil && strings.TrimSpace(*f.AuthHeader) != "" {
		h.AuthHeader = new(strings.TrimSpace(*f.AuthHeader))
	}
	unique := []models.WebhookEvent{}
	for _, e := range f.Events {
		if !slices.Contains(unique, e) {
			unique = append(unique, e)
		}
	}
	h.Events = db.NewJSON(unique)
}

func WebhookDeliveriesOf(ctx context.Context, accountID, webhookID int64) ([]models.WebhookDelivery, error) {
	return model.Query[models.WebhookDelivery]().WhereEq("account_id", accountID).WhereEq("webhook_id", webhookID).
		OrderByDesc("id").Limit(deliveriesShown).Get(ctx)
}

func RetryWebhookDelivery(ctx context.Context, accountID, webhookID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := activeWebhooks(ctx, accountID).WhereEq("id", webhookID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return apierr.Conflict("WEBHOOK_PAUSED", "Resume the webhook before retrying delivery")
		}
		if err != nil {
			return err
		}
		delivery := func() *model.Builder[models.WebhookDelivery] {
			return model.Query[models.WebhookDelivery]().WhereEq("account_id", accountID).WhereEq("webhook_id", webhookID).WhereEq("id", id)
		}
		updated, err := delivery().WhereIn("status", []models.WebhookDeliveryStatus{models.DeliveryDelivered, models.DeliveryFailed}).
			Update(ctx, db.Values{"status": models.DeliveryPending, "attempts": 0, "next_attempt_at": date.Now(ctx), "error": nil, "response_status": nil, "delivered_at": nil})
		if err != nil {
			return err
		}
		if updated == 0 {
			exists, err := delivery().Exists(ctx)
			switch {
			case err != nil:
				return err
			case exists:
				return errWebhookDeliveryPending
			}
			return ErrWebhookDeliveryNotFound
		}
		return laravelevent.Dispatch(ctx, events.WebhookDeliveryQueued{DeliveryID: id})
	})
}

func enqueueWebhooks(ctx context.Context, accountID int64, name models.EventName, refs EventRefs) error {
	event, ok := webhooks.EventFor(name)
	if !ok {
		return nil
	}
	return queueWebhook(ctx, accountID, event, refs.Detail, func() (any, error) {
		body, err := webhookBody(ctx, accountID, refs)
		if err != nil {
			return nil, err
		}
		if refs.Payment != nil {
			body["payment"] = refs.Payment
		}
		if refs.RemovedPayments != nil {
			body["payments"] = refs.RemovedPayments
		}
		return body, nil
	})
}

func activeWebhooks(ctx context.Context, accountID int64) *model.Builder[models.Webhook] {
	token := db.Table("personal_access_tokens").Select("id").
		WhereColumn("id", "=", "webhooks.personal_access_token_id").
		WhereGt("expires_at", date.Now(ctx))
	return model.Query[models.Webhook]().WhereEq("account_id", accountID).WhereEq("active", true).
		WhereGroup(func(q *model.Builder[models.Webhook]) *model.Builder[models.Webhook] {
			return q.WhereNull("personal_access_token_id").OrWhereGroup(func(q *model.Builder[models.Webhook]) *model.Builder[models.Webhook] {
				return q.WhereExists(token)
			})
		})
}

func queueWebhook(ctx context.Context, accountID int64, event models.WebhookEvent, detail *string, snapshot func() (any, error)) error {
	hooks, err := activeWebhooks(ctx, accountID).WhereJSONContains("events", event).OrderBy("id").Get(ctx)
	if err != nil || len(hooks) == 0 {
		return err
	}
	body, err := snapshot()
	if err != nil {
		return err
	}
	return dispatchWebhooks(ctx, accountID, hooks, event, detail, body)
}

func dispatchWebhooks(ctx context.Context, accountID int64, hooks []models.Webhook, event models.WebhookEvent, detail *string, body any) error {
	now := date.Now(ctx)
	for _, h := range hooks {
		payload := map[string]any{"webhook_id": h.ID, "event_name": event, "created_at": now.UTC().Format(time.RFC3339Nano), "body": body}
		if detail != nil {
			payload["detail"] = *detail
		}
		d := models.WebhookDelivery{
			AccountID: accountID, WebhookID: h.ID, Event: event, Payload: db.NewJSON(payload), Status: models.DeliveryPending,
			NextAttemptAt: &now, CreatedAt: now,
		}
		if err := model.Create(ctx, &d); err != nil {
			return err
		}
		if err := laravelevent.Dispatch(ctx, events.WebhookDeliveryQueued{DeliveryID: d.ID}); err != nil {
			return err
		}
	}
	return nil
}

func webhookBody(ctx context.Context, accountID int64, refs EventRefs) (map[string]any, error) {
	switch {
	case refs.InvoiceID != nil:
		i, err := Find[models.Invoice](ctx, accountID, *refs.InvoiceID)
		if err != nil {
			return nil, err
		}
		return invoiceWebhookBody(ctx, i)
	case refs.ExpenseID != nil:
		e, err := Find[models.Expense](ctx, accountID, *refs.ExpenseID)
		if err != nil {
			return nil, err
		}
		return expenseWebhookBody(ctx, e)
	case refs.ContactID != nil:
		c, err := Find[models.Contact](ctx, accountID, *refs.ContactID)
		if err != nil {
			return nil, err
		}
		link, err := urls.Route(ctx, "contacts.show", "contact", c.ID)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"id": c.ID, "name": c.Name, "identities": c.Identities.V.Clean(), "vat_no": c.VatNo, "email": c.Email,
			"street": c.Street, "city": c.City, "zip": c.Zip, "country": c.Country, "html_url": link,
			"updated_at": c.UpdatedAt.UTC().Format(time.RFC3339Nano),
		}, nil
	}
	return map[string]any{}, nil
}

func invoiceWebhookBody(ctx context.Context, i models.Invoice) (map[string]any, error) {
	link, err := urls.Route(ctx, "invoices.show", "invoice", i.ID)
	if err != nil {
		return nil, err
	}
	var public *string
	if i.Number != nil {
		link, err := PublicInvoiceURL(ctx, i)
		if err != nil {
			return nil, err
		}
		public = &link
	}
	return map[string]any{
		"id": i.ID, "document_type": i.DocumentType, "number": i.Number, "payment_reference": i.PaymentReference, "status": i.Status,
		"issued_on": i.IssuedOn, "taxable_fulfillment_due": i.TaxableFulfillmentDue, "due_on": i.DueOn, "paid_on": i.PaidOn,
		"currency": i.Currency, "subtotal": i.Subtotal, "total": i.Total, "paid_amount": i.PaidAmount, "subject_id": i.ContactID,
		"client_name": i.Client.V.Name, "locked": i.LockedAt != nil, "deleted": i.DeletedAt != nil, "html_url": link,
		"public_html_url": public, "updated_at": i.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}, nil
}

func expenseWebhookBody(ctx context.Context, e models.Expense) (map[string]any, error) {
	link, err := urls.Route(ctx, "expenses.show", "expense", e.ID)
	if err != nil {
		return nil, err
	}
	var supplier *string
	if e.Supplier != nil {
		supplier = &e.Supplier.V.Name
	}
	return map[string]any{
		"id": e.ID, "number": e.Number, "original_number": e.OriginalNumber, "payment_reference": e.PaymentReference, "status": e.Status,
		"issued_on": e.IssuedOn, "due_on": e.DueOn, "paid_on": e.PaidOn, "currency": e.Currency, "subtotal": e.Subtotal,
		"total": e.Total, "subject_id": e.ContactID, "supplier_name": supplier, "locked": e.LockedAt != nil,
		"deleted": e.DeletedAt != nil, "html_url": link, "updated_at": e.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}, nil
}

func DeliverWebhook(ctx context.Context, id int64) error {
	lock := cache.Use("database").Lock(fmt.Sprintf("webhook-delivery:%d", id), 2*webhooks.Timeout)
	_, err := lock.Run(ctx, func(ctx context.Context) error { return sendWebhook(ctx, id, lock) })
	return err
}

func sendWebhook(ctx context.Context, id int64, lock *cache.AtomicLock) error {
	ctx = db.Writer(ctx)
	d, err := model.Query[models.WebhookDelivery]().WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || d.Status != models.DeliveryPending {
		return err
	}
	h, err := activeWebhooks(ctx, d.AccountID).WhereEq("id", d.WebhookID).First(ctx)
	if db.IsNotFound(err) {
		return FailPendingWebhookDelivery(ctx, id)
	}
	if err != nil {
		return err
	}
	raw, err := json.Marshal(d.Payload.V)
	if err != nil {
		return err
	}
	headers := map[string]string{
		"User-Agent":             webhooks.UserAgent,
		"Idempotency-Key":        d.IdempotencyKey.String(),
		webhooks.SignatureHeader: webhooks.Sign(h.Secret.Value, raw),
	}
	if h.AuthHeader != nil {
		headers["Authorization"] = *h.AuthHeader
	}
	if d.Attempts >= webhooks.MaxAttempts {
		return FailPendingWebhookDelivery(ctx, id)
	}
	pending := model.Query[models.WebhookDelivery]().WhereEq("id", id).WhereEq("status", models.DeliveryPending)
	attempts := d.Attempts + 1
	claimed, err := pending.WhereEq("attempts", d.Attempts).Update(ctx, db.Values{"attempts": attempts, "next_attempt_at": nil})
	if err != nil || claimed == 0 {
		return err
	}
	var status *int
	var failure *string
	res, sendErr := httpclient.Timeout(webhooks.Timeout).CheckRedirect(noRedirects).Headers(headers).
		Body(raw, "application/json").Post(ctx, h.URL)
	switch {
	case sendErr != nil:
		failure = new(sendErr.Error())
	case !res.Successful():
		status, failure = &res.Status, new(fmt.Sprintf("HTTP %d", res.Status))
	default:
		status = &res.Status
	}
	now := date.Now(ctx)
	values := db.Values{"response_status": status, "error": failure, "next_attempt_at": nil}
	switch {
	case failure == nil:
		values["status"], values["delivered_at"] = models.DeliveryDelivered, now
	case attempts >= webhooks.MaxAttempts:
		values["status"] = models.DeliveryFailed
	default:
		values["next_attempt_at"] = now.Add(webhooks.RetryAfter(attempts))
	}
	owned, err := lock.IsOwned(ctx)
	if err == nil && !owned {
		return fmt.Errorf("webhook delivery %d: lock expired", id)
	}
	if err != nil {
		return err
	}
	changed, err := pending.WhereEq("attempts", attempts).Update(ctx, values)
	if err != nil || changed == 0 {
		return err
	}
	if err := announceChange(ctx, d.AccountID); err != nil {
		return err
	}
	if values["next_attempt_at"] != nil {
		return fmt.Errorf("webhook delivery %d: %s", d.ID, *failure)
	}
	return nil
}

func noRedirects(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

const deliveryRetention = 60 * 24 * time.Hour

func PurgeWebhookDeliveries(ctx context.Context) error {
	_, err := model.Query[models.WebhookDelivery]().WhereIn("status", []models.WebhookDeliveryStatus{models.DeliveryDelivered, models.DeliveryFailed}).WhereLe("created_at", date.Now(ctx).Add(-deliveryRetention)).Delete(ctx)
	return err
}

func FailPendingWebhookDelivery(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		d, err := model.Query[models.WebhookDelivery]().WhereEq("id", id).WhereEq("status", models.DeliveryPending).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &d, db.Values{"status": models.DeliveryFailed, "next_attempt_at": nil}); err != nil {
			return err
		}
		return announceChange(ctx, d.AccountID)
	})
}
