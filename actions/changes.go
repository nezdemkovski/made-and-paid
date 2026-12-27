package actions

import (
	"context"
	"reflect"

	"go.laravel.com/validation"
)

type notNull struct{}

func (notNull) Validate(_ context.Context, field validation.Field) error {
	if field.Present && field.Value == nil {
		return &validation.Failure{Rule: "required"}
	}
	return nil
}

func (notNull) Implicit() bool { return true }

func overStored[T any](form, stored T) T {
	from, to := reflect.ValueOf(form), reflect.ValueOf(&stored).Elem()
	for i := range from.NumField() {
		if field := from.Field(i); !field.IsZero() {
			to.Field(i).Set(field)
		}
	}
	return stored
}

func change[T any](field *T, sent validation.Sometimes[T]) {
	if v, ok := sent.Get(); ok {
		*field = v
	}
}

func changeSent[T any](field *validation.Sometimes[T], sent validation.Sometimes[T]) {
	if sent.Present {
		*field = sent
	}
}

func orStored[T any](field validation.Sometimes[T], stored T) T {
	if v, ok := field.Get(); ok {
		return v
	}
	return stored
}
