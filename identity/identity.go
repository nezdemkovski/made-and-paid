package identity

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

const (
	MinPasswordLength = 10
	confirmationTTL   = 15 * time.Minute
	pendingLoginTTL   = 5 * time.Minute
	attemptsPerMinute = 10
)

type Options struct {
	InvitationRoute string
	CanSignUp       func(ctx context.Context, form SignUp) (bool, error)
	DeletingUser    func(ctx context.Context, userID int64) error
	ChangedEmail    func(ctx context.Context, userID int64, email string) error
	SavedProfile    func(r *web.Request, userID int64) error
}

func Routes(route *routing.Router, opts Options) {
	throttle := middleware.ThrottlePerMinute(attemptsPerMinute)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", showSignUp(opts)).Name("register")
		route.Post("/register", signUp(opts)).Middleware(throttle).Name("register.store")
		route.Get("/login", showLogin(opts)).Name("login")
		route.Post("/login", logIn).Middleware(throttle.WithBucket("identity.login")).Name("login.store")
		route.Get("/two-factor-challenge", showChallenge).Name("two-factor.login")
		route.Post("/two-factor-challenge", challenge).Middleware(throttle.WithBucket("identity.two-factor")).Name("two-factor.login.store")
		route.Get("/forgot-password", showForgotPassword).Name("password.request")
		route.Post("/forgot-password", sendResetLink).Middleware(throttle).Name("password.email")
		route.Get("/reset-password/{token}", showReset).Name("password.reset")
		route.Post("/reset-password", resetPassword).Middleware(throttle).Name("password.update")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", logOut).Name("logout")
		route.Prefix("/settings").Group(func(route *routing.Router) {
			route.Get("/user", ShowUser).Name("user.show")
			route.Put("/user/profile", updateProfile(opts)).Name("user.profile.update")
			route.Delete("/user", deleteUser(opts)).Middleware(ConfirmedPassword{}).Name("user.destroy")
			route.Put("/user/credentials", updateCredentials(opts)).Name("user.credentials.update")
			route.Get("/user/confirm-password", showConfirmPassword).Name("password.confirm")
			route.Post("/user/confirm-password", confirmPassword).Middleware(throttle).Name("password.confirm.store")
			route.Get("/user/sessions", listSessions).Name("user.sessions.index")
			route.Delete("/user/sessions", endOtherSessions).Name("user.sessions.destroy-others")
			route.Delete("/user/sessions/{session}", endSession).Name("user.sessions.destroy")
			route.Get("/user/events", listEvents).Name("user.events.index")
			route.Get("/user/two-factor", showTwoFactor).Name("user.two-factor.show")
			route.Post("/user/two-factor", enableTwoFactor).Name("user.two-factor.store")
			route.Post("/user/two-factor/confirm", confirmTwoFactor).Name("user.two-factor.confirm")
			route.Delete("/user/two-factor", disableTwoFactor).Name("user.two-factor.destroy")
			route.Post("/user/two-factor/recovery-codes", regenerateRecoveryCodes).Middleware(ConfirmedPassword{}).Name("user.two-factor.recovery-codes")
		})
	})
}

func redirectHome(r *web.Request) *web.Response {
	for _, name := range []string{"dashboard", "home"} {
		if urls.Has(r, name) {
			return auth.RedirectIntendedRoute(name)
		}
	}
	return auth.RedirectIntended(urls.To(r, "/"))
}
