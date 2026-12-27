package identity

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/identity/internal/useragent"
	"app/models"
	"app/support/apierr"
	"app/support/toast"
)

const sessionsTable = "sessions"
const sessionsPerPage = 6

type Device struct {
	ID           string    `json:"id"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	Device       *string   `json:"device" db:"-"`
	Current      bool      `json:"current" db:"-"`
}

func describeDevice(d Device) Device {
	if d.UserAgent != nil {
		if name := useragent.Describe(*d.UserAgent); name != "" {
			d.Device = &name
		}
	}
	return d
}

func listSessions(r *web.Request) *web.Response {
	query := db.Table(sessionsTable).
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", r.User[models.User]().ID).
		Where("last_activity", ">=", date.Now(r).Add(-config.From(r).Session.Lifetime))
	id := r.Session().ID()
	here, err := query.WhereEq("id", id).Get[Device](r)
	if err != nil {
		return web.Fail(err)
	}
	var current *Device
	if len(here) > 0 {
		here[0] = describeDevice(here[0])
		here[0].Current = true
		current = &here[0]
	}
	others, err := query.WhereNe("id", id).
		OrderByDesc("last_activity").
		OrderByDesc("id").
		Paginate[Device](r, r.Page(sessionsPerPage))
	if err != nil {
		return web.Fail(err)
	}
	if others.CurrentPage() > others.LastPage() {
		return web.RedirectRoute("user.sessions.index", "page", others.LastPage())
	}
	return inertia.Render("User/Sessions", inertia.Props{"currentSession": current, "sessions": others.Map(describeDevice)})
}

func endSession(r *web.Request) *web.Response {
	id := r.PathValue("session")
	if id == r.Session().ID() {
		return web.Invalid("session", lang.Get(r, "validation.current_session"))
	}
	if err := revokeSession(r, id); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "SESSION_ENDED")
	if page := r.Page(sessionsPerPage).Number; page > 1 {
		return web.RedirectRoute("user.sessions.index", "page", page)
	}
	return web.RedirectRoute("user.sessions.index")
}

func endOtherSessions(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if err := rotateRememberToken(r, user); err != nil {
		return web.Fail(err)
	}
	r.Session().DestroyOtherSessions(user.AuthIdentifier())
	toast.Flash(r, "OTHER_SESSIONS_ENDED")
	return web.RedirectRoute("user.sessions.index")
}

func revokeSession(r *web.Request, id string) error {
	user := r.User[models.User]()
	return db.Transaction(r, func(ctx context.Context) error {
		ended, err := db.Table(sessionsTable).WhereEq("user_id", user.ID).WhereEq("id", id).Delete(ctx)
		if err != nil {
			return err
		}
		if ended == 0 {
			return apierr.NotFound("SESSION_NOT_FOUND", "Session not found")
		}
		return rotateRememberToken(ctx, user)
	})
}

func rotateRememberToken(ctx context.Context, user *models.User) error {
	token := rand.Text() + rand.Text()
	if generation, _, ok := strings.Cut(user.AuthRememberToken(), ":"); ok {
		token = generation + ":" + token
	}
	return auth.ModelUsers[models.User]{}.UpdateRememberToken(ctx, user, token)
}
