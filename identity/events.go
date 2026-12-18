package identity

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type EventKind string

const (
	UserCreated       EventKind = "user_created"
	SignedIn          EventKind = "signed_in"
	EmailChanged      EventKind = "email_changed"
	PasswordChanged   EventKind = "password_changed"
	PasswordReset     EventKind = "password_reset"
	TwoFactorEnabled  EventKind = "two_factor_enabled"
	TwoFactorDisabled EventKind = "two_factor_disabled"
)

const eventsPerPage = 10

type Event struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Kind      EventKind `json:"kind"`
	Detail    *string   `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

func (Event) TableName() string { return "user_events" }

func Record(ctx context.Context, userID int64, kind EventKind, detail string) error {
	event := Event{UserID: userID, Kind: kind, CreatedAt: date.Now(ctx)}
	if detail != "" {
		event.Detail = &detail
	}
	return model.Create(ctx, &event)
}

func listEvents(r *web.Request) *web.Response {
	events, err := model.Query[Event]().
		WhereEq("user_id", r.User[models.User]().ID).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(eventsPerPage))
	if err != nil {
		return web.Fail(err)
	}
	if events.CurrentPage() > events.LastPage() {
		return web.RedirectRoute("user.events.index", "page", events.LastPage())
	}
	return inertia.Render("User/Events", inertia.Props{"events": events})
}
