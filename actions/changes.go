package actions

import "go.laravel.com/validation"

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
