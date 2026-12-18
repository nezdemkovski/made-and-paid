package listeners

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/actions"
	"app/identity"
	"app/models"
)

var All = []laravel.Listener{
	laravel.ListenAtDispatch(CreateAccountOrJoin),
	laravel.ListenAtDispatch(OpenCashRegister),
	dispatchJob(QueuePaymentEmails),
	dispatchJob(QueueRecurringInvoiceEmail),
	dispatchJob(QueueWebhookDelivery),
	laravel.ListenQueued(QueueEetSale),
}

func CreateAccountOrJoin(ctx context.Context, e identity.UserRegistered) error {
	if e.Invitation == "" {
		return actions.CreateAccount(ctx, e)
	}
	accepted, err := actions.AcceptInvitation(ctx, e.Invitation, e.UserID, e.Email)
	if err != nil {
		return err
	}
	if !accepted {
		return actions.ErrInvitationNotFound
	}
	return nil
}

func OpenCashRegister(ctx context.Context, e model.Created[models.Company]) error {
	return actions.OpenCashRegister(ctx, e.Model)
}
