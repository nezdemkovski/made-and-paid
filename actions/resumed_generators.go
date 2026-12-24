package actions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

var (
	errInvoiceScheduleFinished = apierr.New(http.StatusUnprocessableEntity, "GENERATOR_FINISHED", "The recurring invoice schedule has finished")
	errInvoiceSchedulePaused   = apierr.New(http.StatusUnprocessableEntity, "GENERATOR_ALREADY_PAUSED", "The recurring invoice schedule is already paused")
	errInvoiceScheduleActive   = apierr.New(http.StatusUnprocessableEntity, "GENERATOR_ALREADY_ACTIVE", "The recurring invoice schedule is already active")
	errResumeInPast            = apierr.BadRequest("NEXT_OCCURRENCE_IN_PAST", "The next issue date must not be in the past").On("next_occurrence_on")
	errResumeStartInPast       = apierr.BadRequest("NEXT_OCCURRENCE_IN_PAST", "The next issue date must not be in the past").On("start_on")
	errResumeAfterEnd          = apierr.BadRequest("END_BEFORE_START", "The end is before the next issue date").On("next_occurrence_on")
	errGeneratorEnded          = apierr.BadRequest("GENERATOR_ENDED", "The recurring expense has ended")
)

type ResumeForm struct {
	NextOccurrenceOn *date.Date `json:"next_occurrence_on,omitempty"`
}

func PauseGenerator(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		g, err := findForUpdate[models.Generator](ctx, accountID, id)
		if err != nil {
			return err
		}
		if !g.Recurring {
			return errNotRecurring
		}
		if g.Finished() {
			return errInvoiceScheduleFinished
		}
		if !g.Active {
			return errInvoiceSchedulePaused
		}
		_, err = model.Query[models.Generator]().WhereEq("id", id).Update(ctx, db.Values{"active": false})
		if err != nil {
			return err
		}
		return generatorWebhook(ctx, accountID, id, models.WebhookRecurringGeneratorPaused)
	})
}

func ResumeGenerator(ctx context.Context, accountID, id int64, f ResumeForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		g, err := findForUpdate[models.Generator](ctx, accountID, id)
		if err != nil {
			return err
		}
		if !g.Recurring {
			return errNotRecurring
		}
		if g.Finished() {
			return errInvoiceScheduleFinished
		}
		if g.Active {
			return errInvoiceScheduleActive
		}
		today := models.Today(ctx)
		next := generatorResumeOn(g, today)
		if f.NextOccurrenceOn != nil {
			if f.NextOccurrenceOn.Before(today) {
				return errResumeInPast
			}
			next = *f.NextOccurrenceOn
		}
		if g.EndOn != nil && next.After(*g.EndOn) {
			return errResumeAfterEnd
		}
		if err := validateGeneratorAsIssued(ctx, accountID, g); err != nil {
			return err
		}
		values := db.Values{"active": true, "next_occurrence_on": next}
		if f.NextOccurrenceOn != nil {
			values["start_on"] = next
		}
		_, err = model.Query[models.Generator]().WhereEq("id", id).Update(ctx, values)
		if err != nil {
			return err
		}
		return generatorWebhook(ctx, accountID, id, models.WebhookRecurringGeneratorCreated)
	})
}

func validateGeneratorAsIssued(ctx context.Context, accountID int64, g models.Generator) error {
	dc, err := documentContextOf(ctx, accountID)
	if err != nil {
		return err
	}
	_, err = buildGeneratorInvoice(ctx, dc, accountID, generatorFormOf(g).invoiceForm(&g), true)
	return err
}

func GeneratorResumeOn(ctx context.Context, g models.Generator) *date.Date {
	if g.State() == nil || *g.State() != models.GeneratorPaused {
		return nil
	}
	next := generatorResumeOn(g, models.Today(ctx))
	return &next
}

func generatorResumeOn(g models.Generator, today date.Date) date.Date {
	next := today
	if g.NextOccurrenceOn != nil {
		next = *g.NextOccurrenceOn
	}
	for next.Before(today) {
		next = generatorSchedule(g).Next(next)
	}
	return next
}

func PauseExpenseGenerator(ctx context.Context, accountID, id int64) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if _, err := Find[models.ExpenseGenerator](ctx, accountID, id); err != nil {
			return err
		}
		_, err := model.Query[models.ExpenseGenerator]().WhereEq("id", id).Update(ctx, db.Values{"active": false})
		return err
	})
}

func ResumeExpenseGenerator(ctx context.Context, accountID, id int64, f ResumeForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		g, err := findForUpdate[models.ExpenseGenerator](ctx, accountID, id)
		if err != nil {
			return err
		}
		if g.Active {
			return nil
		}
		today := models.Today(ctx)
		start, occurrences, next := expenseGeneratorResumeOn(g, today)
		if f.NextOccurrenceOn != nil {
			if f.NextOccurrenceOn.Before(today) {
				return errResumeInPast
			}
			start = *f.NextOccurrenceOn
			occurrences = expenseStartIndex(g, expenseSchedule(g), start)
			if next = nextExpenseOccurrence(expenseSchedule(g), start, g.EndOn, occurrences); next == nil {
				return errResumeAfterEnd
			}
		}
		if next == nil {
			return errGeneratorEnded
		}
		_, err = model.Query[models.ExpenseGenerator]().WhereEq("id", id).Update(ctx, db.Values{
			"active": true, "start_on": start, "occurrences": occurrences, "next_occurrence_on": next,
		})
		return err
	})
}

func ExpenseGeneratorResumeOn(ctx context.Context, g models.ExpenseGenerator) *date.Date {
	if g.Active || g.NextOccurrenceOn == nil {
		return nil
	}
	_, _, next := expenseGeneratorResumeOn(g, models.Today(ctx))
	return next
}

func expenseGeneratorResumeOn(g models.ExpenseGenerator, today date.Date) (date.Date, int, *date.Date) {
	occurrences, next := g.Occurrences, g.NextOccurrenceOn
	for next != nil && next.Before(today) {
		occurrences++
		next = nextExpenseOccurrence(expenseSchedule(g), g.StartOn, g.EndOn, occurrences)
	}
	return g.StartOn, occurrences, next
}
