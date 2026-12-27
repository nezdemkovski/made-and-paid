package actions

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

const (
	maxOverdueReminders = 3
	reminderGapDays     = 7
)

func SendAllReminders(ctx context.Context, on *date.Date) (int, error) {
	pages := model.Query[models.EmailSettings]().Select("account_id").
		WhereRaw("(due_date_reminders <> ? or overdue_reminders <> ?)", models.AutomationDisabled, models.AutomationDisabled).
		ChunkByID[models.EmailSettings](ctx, sweepPageSize, "account_id")
	return eachAccountPage(ctx, pages, func(s models.EmailSettings) (int64, string) {
		return s.AccountID, fmt.Sprintf("reminders of account %d", s.AccountID)
	},
		func(ctx context.Context, s models.EmailSettings) (int, error) {
			return SendReminders(ctx, s.AccountID, dayOf(ctx, on))
		})
}

func reminderInvoices(s models.EmailSettings, kind models.EmailKind, today date.Date) *db.Query {
	issued := db.Table("invoices as i").
		LeftJoinOn("contacts as c", func(q *db.Query) *db.Query {
			return q.WhereColumn("c.id", "=", "i.contact_id").WhereColumn("c.account_id", "=", "i.account_id")
		}).
		WhereEq("i.account_id", s.AccountID).WhereRaw(liveInvoice).
		WhereRaw("c.federal_recipient is not true or i.supplier->>'country' is distinct from ? or i.document_type = ?", l10n.DE.String(), models.DocumentTypeProforma)
	if kind == models.EmailDueDateReminder {
		return issued.WhereEq("i.status", models.InvoiceSent).
			WhereRaw("coalesce(c.due_reminders, ?)", s.DueDateReminders == models.AutomationSend).
			WhereBetween("i.due_on", today, today.AddDays(s.DueDateReminderDays))
	}
	return issued.WhereRaw("coalesce(c.overdue_reminders, ?)", s.OverdueReminders == models.AutomationSend).
		WhereIn("i.status", models.UnpaidInvoiceStatuses).WhereLe("i.due_on", today.AddDays(-s.OverdueReminderDays))
}

func SendReminders(ctx context.Context, accountID int64, today date.Date) (int, error) {
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return 0, err
	}
	messages := db.Table("email_messages").WhereEq("account_id", accountID).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereIn("status", models.LiveEmailStatuses).OrWhereEq("automatic", true)
		})
	sent := 0
	var failures []error
	send := func(i models.Invoice, kind models.EmailKind, previousID int64) {
		delivered, err := sendAutomatic(ctx, i, kind, &previousID)
		if err != nil {
			failures = append(failures, fmt.Errorf("automatic %s email of invoice %d: %w", kind, i.ID, err))
		} else if delivered {
			sent++
		}
	}
	if s.DueDateReminders != models.AutomationDisabled {
		previous := messages.WhereEq("kind", models.EmailDueDateReminder).WhereColumn("invoice_id", "=", "i.id")
		upcoming := reminderInvoices(s, models.EmailDueDateReminder, today).Select("i.*").
			WhereNotExists(previous)
		for i, err := range upcoming.LazyByID[models.Invoice](ctx, sweepPageSize, "i.id") {
			if err != nil {
				return sent, err
			}
			send(i, models.EmailDueDateReminder, 0)
		}
	}
	if s.OverdueReminders == models.AutomationDisabled {
		return sent, errors.Join(failures...)
	}
	q := reminderInvoices(s, models.EmailReminder, today).Select("i.*")
	previous := messages.WhereEq("kind", models.EmailReminder)
	if s.RepeatedReminders {
		history := previous.Select("invoice_id").
			SelectRaw("count(*) filter (where status = ?) as reminders, max(id) as previous_id, max(created_at) as latest, bool_or(status = ?) as pending", models.EmailSent, models.EmailScheduled).
			GroupBy("invoice_id")
		exhausted := db.Table("events").WhereColumn("invoice_id", "=", "i.id").WhereEq("account_id", accountID).
			WhereEq("name", models.EventInvoiceRemindersExhausted).WhereGe("r.reminders", maxOverdueReminders)
		cutoff := today.AddDays(1 - reminderGapDays).In(models.AccountLocation(ctx))
		q = q.LeftJoinSub(history, "r", "r.invoice_id", "=", "i.id").SelectRaw("coalesce(r.reminders, 0) as reminders, coalesce(r.previous_id, 0) as previous_id").
			WhereRaw("(r.latest is null or (not r.pending and r.latest < ?))", cutoff).WhereNotExists(exhausted)
	} else {
		q = q.SelectRaw("0 as reminders, 0 as previous_id").WhereNotExists(previous.WhereColumn("invoice_id", "=", "i.id"))
	}
	type overdueInvoice struct {
		models.Invoice
		Reminders  int
		PreviousID int64
	}
	for i, err := range q.LazyByID[overdueInvoice](ctx, sweepPageSize, "i.id") {
		if err != nil {
			return sent, err
		}
		if i.Reminders >= maxOverdueReminders {
			if err := remindersExhausted(ctx, i.Invoice, q); err != nil {
				return sent, err
			}
		} else {
			send(i.Invoice, models.EmailReminder, i.PreviousID)
		}
	}
	return sent, errors.Join(failures...)
}

func DueEmails(ctx context.Context) *db.Query {
	return model.Query[models.EmailMessage]().Select("id", "account_id").WhereEq("status", models.EmailScheduled).
		WhereRaw("not ("+ozgReUnconfirmed+")").
		WhereRaw(`(scheduled_for <= ? or (scheduled_for is null and exists
        (select 1 from mail_deliveries where email_message_id = email_messages.id and accepted_at is not null)))`, date.Now(ctx))
}

func SendPaymentEmails(ctx context.Context, e events.InvoicePaid) error {
	s, err := EmailSettingsOf(ctx, e.AccountID)
	if err != nil {
		return err
	}
	i, err := Find[models.Invoice](ctx, e.AccountID, e.InvoiceID)
	if err != nil {
		return err
	}
	if i.DocumentType == models.DocumentTypeInvoice && i.Status == models.InvoicePaid && wanted(e.ThankYou, s.ThankYouEmail) {
		exists, err := model.Query[models.InvoicePayment]().WhereEq("invoice_id", i.ID).WhereEq("id", e.PaymentID).Exists(ctx)
		if err != nil || !exists {
			return err
		}
		if _, err := sendAutomatic(ctx, i, models.EmailThankYou, &e.PaymentID); err != nil {
			return err
		}
	}
	if e.FinalInvoiceID != nil && wanted(e.InvoiceFromProforma, s.InvoiceFromProformaEmail) {
		if err := sendAutomaticByID(ctx, e.AccountID, *e.FinalInvoiceID, models.EmailInvoiceFromProforma); err != nil {
			return err
		}
	}
	if e.TaxDocumentID != nil && e.TaxDocument != nil && *e.TaxDocument {
		return sendAutomaticByID(ctx, e.AccountID, *e.TaxDocumentID, models.EmailTaxDocument)
	}
	return nil
}

func automaticEmailDue(ctx context.Context, m models.EmailMessage, s models.EmailSettings) (bool, error) {
	if !m.Automatic || m.ScheduledFor == nil || m.InvoiceID == nil {
		return true, nil
	}
	switch m.Kind {
	case models.EmailDueDateReminder, models.EmailReminder:
		if m.Kind == models.EmailDueDateReminder && s.DueDateReminders == models.AutomationDisabled ||
			m.Kind == models.EmailReminder && s.OverdueReminders == models.AutomationDisabled {
			return false, nil
		}
		return reminderInvoices(s, m.Kind, models.Today(ctx)).WhereEq("i.id", *m.InvoiceID).Exists(ctx)
	case models.EmailThankYou:
		return db.Table("invoices as i").WhereEq("i.account_id", m.AccountID).WhereEq("i.id", *m.InvoiceID).
			WhereRaw(liveInvoice).WhereEq("i.status", models.InvoicePaid).WhereExists(db.Table("invoice_payments").
			WhereColumn("invoice_id", "=", "i.id").WhereEq("id", m.SourceID)).Exists(ctx)
	}
	return true, nil
}

func EmailIssuedInvoice(ctx context.Context, accountID, invoiceID int64) error {
	i, err := Find[models.Invoice](ctx, accountID, invoiceID)
	if err != nil {
		return err
	}
	_, err = sendAutomatic(ctx, i, models.DocumentEmailKind(i.DocumentType), &i.ID)
	return err
}

func wanted(chosen *bool, trigger models.EmailTrigger) bool {
	if chosen != nil {
		return *chosen
	}
	return trigger == models.EmailAutomatic
}

func sendAutomaticByID(ctx context.Context, accountID, id int64, kind models.EmailKind) error {
	i, err := Find[models.Invoice](ctx, accountID, id)
	if errors.Is(err, ErrInvoiceNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = sendAutomatic(ctx, i, kind, &i.ID)
	return err
}

func sendAutomatic(ctx context.Context, i models.Invoice, kind models.EmailKind, sourceID *int64) (bool, error) {
	if i.Status == models.InvoiceCancelled || i.Draft || i.DeletedAt != nil {
		return false, nil
	}
	draft, err := emailDraft(ctx, i.AccountID, kind, i.Language, i.ContactID, i.Client.V.Email, germanInvoiceDelivery(i))
	if err != nil || draft.To == "" {
		return false, err
	}
	form := MessageForm{}.over(draft)
	message, err := sendInvoiceEmail(ctx, i, form, emailSource{automatic: true, id: sourceID})
	return message.Status == models.EmailSent, err
}

func remindersExhausted(ctx context.Context, i models.Invoice, candidates *db.Query) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := findForUpdate[models.Invoice](ctx, i.AccountID, i.ID); err != nil {
			return err
		}
		eligible, err := candidates.WhereEq("i.id", i.ID).WhereGe("r.reminders", maxOverdueReminders).Exists(ctx)
		if err != nil || !eligible {
			return err
		}
		if err := invoiceEvent(ctx, i, models.EventInvoiceRemindersExhausted, nil); err != nil {
			return err
		}
		return raiseTodo(ctx, i.AccountID, models.TodoInvoiceOverdue, "invoice-reminders:"+strconv.FormatInt(i.ID, 10), todoRefs{invoiceID: &i.ID})
	})
}

type PaymentEmailDefaults struct {
	ThankYou            bool `json:"thank_you"`
	InvoiceFromProforma bool `json:"invoice_from_proforma"`
	TaxDocument         bool `json:"tax_document"`
}

func PaymentEmailDefaultsOf(ctx context.Context, accountID int64) (PaymentEmailDefaults, error) {
	s, err := EmailSettingsOf(ctx, accountID)
	if err != nil {
		return PaymentEmailDefaults{}, err
	}
	return PaymentEmailDefaults{
		ThankYou:            wanted(nil, s.ThankYouEmail),
		InvoiceFromProforma: wanted(nil, s.InvoiceFromProformaEmail),
		TaxDocument:         false,
	}, nil
}
