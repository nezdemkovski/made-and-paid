package actions

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const (
	sweepPageSize     = 100
	horizonNext30Days = "next_30_days"
	horizonRestOfYear = "rest_of_year"
	horizonYear       = "year"
)

func issuedOnCreationDay(ctx context.Context, createdAt time.Time, on date.Date) bool {
	return on == date.Of(createdAt.In(models.AccountLocation(ctx)))
}

type horizons struct {
	next30Days date.Date
	restOfYear date.Date
	year       date.Date
}

type dueGenerator struct {
	ID        int64 `db:"id"`
	AccountID int64 `db:"account_id"`
}

func dayOf(ctx context.Context, on *date.Date) date.Date {
	if on != nil {
		return *on
	}
	return models.Today(ctx)
}

func runDueGenerators(ctx context.Context, due *db.Query, label string, on *date.Date, run func(ctx context.Context, id int64, today date.Date) (int, error)) (int, error) {

	latest := date.TodayIn(ctx, time.UTC).AddDays(1)
	if on != nil {
		latest = *on
	}
	pages := due.Select("id", "account_id").WhereLe("next_occurrence_on", latest).ChunkByID[dueGenerator](ctx, sweepPageSize, "id")
	return eachAccountPage(ctx, pages, func(g dueGenerator) (int64, string) { return g.AccountID, fmt.Sprintf("%s %d", label, g.ID) },
		func(ctx context.Context, g dueGenerator) (int, error) { return run(ctx, g.ID, dayOf(ctx, on)) })
}

func eachAccountPage[T any](ctx context.Context, pages iter.Seq2[[]T, error], of func(T) (int64, string), run func(context.Context, T) (int, error)) (int, error) {
	done := 0
	var failures []error
	for items, err := range pages {
		if err != nil {
			return done, errors.Join(append(failures, err)...)
		}
		n, err := eachAccount(ctx, items, of, run)
		done += n
		if err != nil {
			failures = append(failures, err)
		}
	}
	return done, errors.Join(failures...)
}

func eachAccount[T any](ctx context.Context, items []T, of func(T) (accountID int64, label string), run func(ctx context.Context, item T) (int, error)) (int, error) {
	done := 0
	var errs []error
	accounts := map[int64]context.Context{}
	for _, item := range items {
		accountID, label := of(item)
		accountCtx, ok := accounts[accountID]
		if !ok {
			var err error
			if accountCtx, err = WithAccountLocation(ctx, accountID); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", label, err))
				continue
			}
			accounts[accountID] = accountCtx
		}
		n, err := run(accountCtx, item)
		done += n
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", label, err))
		}
	}
	return done, errors.Join(errs...)
}

func horizonsOf(today date.Date) horizons {
	return horizons{
		next30Days: today.AddDays(29),
		restOfYear: date.Date{Year: today.Year, Month: 12, Day: 31},
		year:       today.AddMonths(12).AddDays(-1),
	}
}

func occurrencesUntil(first, until date.Date, end *date.Date, next func(date.Date) date.Date) []date.Date {
	var dates []date.Date
	for d := first; !d.After(until) && (end == nil || !d.After(*end)); d = next(d) {
		dates = append(dates, d)
	}
	return dates
}

func (h horizons) count(dates []date.Date) map[string]int {
	per := map[string]int{}
	for _, d := range dates {
		if !d.After(h.next30Days) {
			per[horizonNext30Days]++
		}
		if !d.After(h.restOfYear) {
			per[horizonRestOfYear]++
		}
		per[horizonYear]++
		per[d.Format("2006-01")]++
	}
	return per
}
