package identity

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/apierr"
)

const (
	confirmedAt   = "identity.password_confirmed_at"
	confirmReturn = "identity.confirm_return"
)

type PasswordConfirmation struct {
	Password string `json:"password"`
}

type ConfirmPassword struct {
	Password string `json:"password"`
	Return   string `json:"return,omitempty"`
}

type ConfirmPasswordQuery struct {
	Return string `json:"return,omitempty"`
}

func (f *PasswordConfirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword.Message("The provided password was incorrect.")))
}

func showConfirmPassword(r *web.Request) *web.Response {
	q, err := r.Query[ConfirmPasswordQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if localPath(q.Return) != nil {
		r.Session().Put(confirmReturn, q.Return)
	}
	back := r.Session().ValueOr(confirmReturn, "")
	var path string
	if destination := localPath(back); destination != nil {
		path = destination.Path
	}
	return inertia.Render("Auth/ConfirmPassword", inertia.Props{"returnPath": path})
}

func confirmPassword(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}
	putTime(r, confirmedAt)
	back, _ := r.Session().Pull[string](confirmReturn)
	if localPath(form.Return) != nil {
		back = form.Return
	}
	if localPath(back) != nil {
		return web.Redirect(back)
	}
	return redirectHome(r)
}

func PasswordConfirmed(r *web.Request) bool {
	return within(r, confirmedAt, confirmationTTL)
}

func localPath(path string) *url.URL {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return nil
	}
	u, err := url.Parse(path)
	if err != nil || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "\\") {
		return nil
	}
	return u
}

func confirmationReturn(r *web.Request) string {
	if r.Method == http.MethodGet {
		return r.URL.RequestURI()
	}
	back := r.Referer()
	if strings.HasPrefix(back, "/") {
		return back
	}
	ref, err := url.Parse(back)
	if err != nil || !ref.IsAbs() || ref.User != nil {
		return ""
	}
	current, err := url.Parse(r.FullURL())
	if err != nil || ref.Scheme != current.Scheme || !strings.EqualFold(ref.Host, current.Host) {
		return ""
	}
	return ref.RequestURI()
}

type ConfirmedPassword struct{}

func (ConfirmedPassword) Handle(r *web.Request, next web.Next) *web.Response {
	if PasswordConfirmed(r) {
		return next(r)
	}
	if r.ExpectsJSON() {
		return web.Fail(apierr.New(http.StatusLocked, "PASSWORD_CONFIRMATION_REQUIRED", "Confirm your password first"))
	}
	back := confirmationReturn(r)
	if localPath(back) != nil {
		r.Session().Put(confirmReturn, back)
	} else {
		r.Session().Forget(confirmReturn)
	}
	return web.RedirectRoute("password.confirm")
}

func putTime(r *web.Request, key string) {
	r.Session().Put(key, strconv.FormatInt(date.Now(r).Unix(), 10))
}

func within(r *web.Request, key string, ttl time.Duration) bool {
	raw := r.Session().ValueOr(key, "")
	at, err := strconv.ParseInt(raw, 10, 64)
	return err == nil && date.Now(r).Sub(time.Unix(at, 0)) <= ttl
}
