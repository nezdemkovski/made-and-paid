package apierr

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/languages"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Field   string
	Extra   map[string]any
}

type LookupFailure struct {
	Error  Problem `json:"error"`
	Errors any     `json:"errors,omitempty"`
}

type Problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func (e *Error) StatusCode() int { return e.Status }

func (e *Error) Problem(ctx context.Context) Problem { return e.problem(ctx, e.Code) }

func (e *Error) problem(ctx context.Context, code string) Problem {
	message := e.Message
	if key := "errors." + code; languages.Has(ctx, key) {
		message = lang.Get(ctx, key)
	}
	return Problem{Code: code, Message: message}
}

func (e *Error) JSON(r *web.Request) *web.Response {
	message := e.Message
	if r.HasSession() {
		message = e.Problem(r).Message
	}
	body := map[string]any{"message": message}
	if e.Code != "" {
		body["code"] = e.Code
	}
	maps.Copy(body, e.Extra)
	if e.Field != "" {
		body["errors"] = map[string][]string{e.Field: {message}}
	}
	return web.JSON(body).WithStatus(e.Status)
}

func (e *Error) Respond(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return e.JSON(r)
	}
	if r.Method == http.MethodGet || e.Status == http.StatusForbidden || e.Status == http.StatusNotFound || e.Status >= http.StatusInternalServerError {
		return nil
	}
	if e.Field != "" {
		e.Flash(r)
		return web.Back().WithError(e.Field, e.Problem(r).Message).WithInput().WithStatus(http.StatusSeeOther)
	}
	if fault, ok := e.Extra["fault"].(string); ok {
		inertia.Flash(r, "error", e.problem(r, fault))
		return web.Back().WithInput().WithStatus(http.StatusSeeOther)
	}
	if fields := e.FieldErrors(); len(fields) > 0 {
		return web.Back().WithErrors(&web.InputError{Fields: fields}).WithInput().WithStatus(http.StatusSeeOther)
	}
	e.Flash(r)
	return web.Back().WithStatus(http.StatusSeeOther)
}

func (e *Error) Flash(r *web.Request) { inertia.Flash(r, "error", e.Problem(r)) }

func (e *Error) FieldErrors() validation.Errors {
	fields, _ := e.Extra["errors"].(map[string][]string)
	out := make(validation.Errors, 0, len(fields))
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		out = append(out, validation.FieldError{Field: field, Messages: fields[field]})
	}
	return out
}

func (e *Error) With(key string, value any) *Error {
	extra := maps.Clone(e.Extra)
	if extra == nil {
		extra = map[string]any{}
	}
	extra[key] = value
	c := *e
	c.Extra = extra
	return &c
}

func (e *Error) WithInputErrors(err error) error {
	invalid, ok := errors.AsType[*web.InputError](err)
	if !ok {
		return err
	}
	fields := map[string][]string{}
	for _, f := range invalid.Fields {
		fields[f.Field] = f.Messages
	}
	return e.With("errors", fields)
}

func (e *Error) On(field string) *Error {
	c := *e
	c.Field = field
	return &c
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func NotFound(code, message string) *Error {
	return New(http.StatusNotFound, code, cmp.Or(message, "Not found"))
}

func BadRequest(code, message string) *Error {
	return New(http.StatusBadRequest, code, cmp.Or(message, "Bad request"))
}

func Conflict(code, message string) *Error {
	return New(http.StatusConflict, code, cmp.Or(message, "Conflict"))
}

func Lookup[T any](find func(ctx context.Context) (T, error)) func(ctx context.Context) (any, error) {
	return func(ctx context.Context) (any, error) {
		found, err := find(ctx)
		if e, ok := errors.AsType[*Error](err); ok {
			return LookupFailure{Error: e.Problem(ctx), Errors: e.Extra["errors"]}, nil
		}
		if err != nil {
			return nil, err
		}
		return found, nil
	}
}

func IsForeignKeyViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "23001")
}
