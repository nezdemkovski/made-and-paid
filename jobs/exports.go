package jobs

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
	"app/support/dispatch"
)

func EnqueueExport(ctx context.Context, accountID, userID int64, form actions.ExportForm) (models.Export, error) {
	prefs, err := actions.PreferencesOf(ctx, userID)
	if err != nil {
		return models.Export{}, err
	}
	ctx = actions.WithNoticeLanguage(ctx, prefs.Language)
	today := models.Today(ctx)
	var e models.Export
	enqueue := func(ctx context.Context) error {
		var err error
		e, err = actions.RequestExport(ctx, accountID, &userID, form, today)
		if err != nil {
			return err
		}
		return dispatch.Job(ctx, GenerateExport{ExportID: e.ID, Today: today, Language: prefs.Language})
	}
	if dispatch.UsesDatabase(ctx) {
		err := db.Transaction(ctx, enqueue)
		return e, err
	}
	err = enqueue(ctx)
	if err != nil && e.ID != 0 {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return e, errors.Join(err, actions.FailPendingExport(cleanup, e.ID))
	}
	return e, err
}

type GenerateExport struct {
	ExportID int64
	Today    date.Date
	Language models.Language
}

func (GenerateExport) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{15 * time.Second, time.Minute}, Timeout: 10 * time.Minute}
}

func (j GenerateExport) Handle(ctx context.Context) error {
	return actions.GeneratePendingExport(actions.WithNoticeLanguage(ctx, j.Language), j.ExportID, j.Today)
}

func (j GenerateExport) Failed(ctx context.Context, _ error) error {
	return actions.FailPendingExport(ctx, j.ExportID)
}
