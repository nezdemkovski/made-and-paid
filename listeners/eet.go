package listeners

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/events"
)

const eetSendTimeout = time.Minute

type SendEetSale struct {
	SaleID int64
}

func QueueEetSale(e events.EetSaleQueued) SendEetSale {
	return SendEetSale{SaleID: e.SaleID}
}

func (SendEetSale) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: eetSendTimeout}
}

func (j SendEetSale) Handle(ctx context.Context) error {
	return actions.SendEetSale(ctx, j.SaleID)
}
