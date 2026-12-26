package jobs

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type DeliverScheduledEmails struct{}

func (DeliverScheduledEmails) Handle(ctx context.Context) error {
	var failures []error
	for m, err := range actions.DueEmails(ctx).LazyByID[models.EmailMessage](ctx, 100, "id") {
		if err != nil {
			return errors.Join(append(failures, err)...)
		}
		if _, err := queue.Dispatch(ctx, DeliverScheduledEmail{AccountID: m.AccountID, MessageID: m.ID}); err != nil {
			failures = append(failures, fmt.Errorf("scheduled email %d: %w", m.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (DeliverScheduledEmails) JobOptions() queue.Options {
	return queue.Options{Timeout: 4 * time.Minute, UniqueFor: 15 * time.Minute}
}

type DeliverScheduledEmail struct {
	AccountID int64
	MessageID int64
}

func (DeliverScheduledEmail) JobOptions() queue.Options {
	return queue.Options{Timeout: 4 * time.Minute, UniqueFor: 15 * time.Minute}
}

func (j DeliverScheduledEmail) UniqueID() string {
	return strconv.FormatInt(j.MessageID, 10)
}

func (j DeliverScheduledEmail) Handle(ctx context.Context) error {
	ctx, err := actions.WithAccountLocation(ctx, j.AccountID)
	if err != nil {
		return err
	}
	err = actions.DeliverEmail(ctx, j.AccountID, j.MessageID)
	if errors.Is(err, actions.ErrOZGReUnconfirmed) {
		return nil
	}
	return err
}
