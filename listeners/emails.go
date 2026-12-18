package listeners

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/events"
)

type SendPaymentEmails struct {
	Payment events.InvoicePaid
}

func QueuePaymentEmails(e events.InvoicePaid) SendPaymentEmails {
	return SendPaymentEmails{Payment: e}
}

func (j SendPaymentEmails) ShouldQueue() bool {
	return j.Payment.Paid || j.Payment.FinalInvoiceID != nil || j.Payment.TaxDocumentID != nil
}

func (SendPaymentEmails) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 5 * time.Minute}}
}

func (j SendPaymentEmails) Handle(ctx context.Context) error {
	ctx, err := actions.WithAccountLocation(ctx, j.Payment.AccountID)
	if err != nil {
		return err
	}
	return actions.SendPaymentEmails(ctx, j.Payment)
}

type EmailRecurringInvoice struct {
	AccountID int64
	InvoiceID int64
}

func QueueRecurringInvoiceEmail(e events.RecurringInvoiceIssued) EmailRecurringInvoice {
	return EmailRecurringInvoice{AccountID: e.AccountID, InvoiceID: e.InvoiceID}
}

func (EmailRecurringInvoice) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 5 * time.Minute}}
}

func (j EmailRecurringInvoice) Handle(ctx context.Context) error {
	ctx, err := actions.WithAccountLocation(ctx, j.AccountID)
	if err != nil {
		return err
	}
	return actions.EmailIssuedInvoice(ctx, j.AccountID, j.InvoiceID)
}
