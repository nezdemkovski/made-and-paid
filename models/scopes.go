package models

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func Issued[T any](q *model.Builder[T]) *model.Builder[T] {
	return q.WhereEq("draft", false).WhereNull("deleted_at")
}

func Trashed[T any](q *model.Builder[T]) *model.Builder[T] {
	return q.WhereNotNull("deleted_at").OrderByDesc("deleted_at").OrderByDesc("id")
}

func OverdueExpenses(today date.Date) func(*model.Builder[Expense]) *model.Builder[Expense] {
	return func(q *model.Builder[Expense]) *model.Builder[Expense] {
		return q.WhereEq("status", ExpenseOpen).WhereLt("due_on", today)
	}
}

func Containing(term string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(term) + "%"
}

type ChangeWindow struct {
	Since        *time.Time `json:"since,omitempty"`
	Until        *time.Time `json:"until,omitempty"`
	UpdatedSince *time.Time `json:"updated_since,omitempty"`
	UpdatedUntil *time.Time `json:"updated_until,omitempty"`
}

func ChangedWithin[T any](w ChangeWindow) func(*model.Builder[T]) *model.Builder[T] {
	return func(q *model.Builder[T]) *model.Builder[T] {
		return within(q, w)
	}
}

func RowsChangedWithin(w ChangeWindow) func(*db.Query) *db.Query {
	return func(q *db.Query) *db.Query {
		return within(q, w)
	}
}

type rangeQuery[Q any] interface {
	WhereGe(column string, value any) Q
	WhereLe(column string, value any) Q
}

func within[Q rangeQuery[Q]](q Q, w ChangeWindow) Q {
	if w.Since != nil {
		q = q.WhereGe("created_at", *w.Since)
	}
	if w.Until != nil {
		q = q.WhereLe("created_at", *w.Until)
	}
	if w.UpdatedSince != nil {
		q = q.WhereGe("updated_at", *w.UpdatedSince)
	}
	if w.UpdatedUntil != nil {
		q = q.WhereLe("updated_at", *w.UpdatedUntil)
	}
	return q
}
