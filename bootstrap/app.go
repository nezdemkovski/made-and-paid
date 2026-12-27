package bootstrap

import (
	"context"
	"net/url"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/accountaccess"
	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/events"
	"app/handlers/dashboardprops"
	"app/identity"
	"app/jobs"
	"app/lang"
	"app/languages"
	"app/listeners"
	"app/mcpoauth"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/apierr"
	"app/support/smtp"
	"app/support/tax/country"
	"app/workflows"
)

func Options() laravel.Options {
	return WithServices(services.New)
}

func WithServices(build func(*config.Env, *config.Config) (*services.Services, error)) laravel.Options {
	var trustedProxies, trustedHosts []string
	var plausible *plausibleClient

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			trustedProxies = env.List("TRUSTED_PROXIES")
			trustedHosts = env.List("TRUSTED_HOSTS")
			plausible = plausibleClientOf(env, cfg.App.URL)
			cfg.App.Locale, cfg.App.FallbackLocale = string(languages.English), string(languages.English)
			if disk, ok := cfg.Filesystems.Disks["s3"].(config.S3Disk); ok {
				disk.ConnectTimeout = 5 * time.Second
				disk.Timeout = time.Minute
				cfg.Filesystems.Disks["s3"] = disk
			}
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Health:   "/up",
			Channels: routes.Channels,
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TrustedProxies = trustedProxies
			m.Tokens = true
			if len(trustedHosts) > 0 {
				if u, err := url.Parse(cfg.App.URL); err == nil {
					trustedHosts = append(trustedHosts, u.Hostname(), "*."+u.Hostname())
				}
				m.Replace(middleware.TrustHosts{Hosts: trustedHosts})
			}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(web.MiddlewareFunc(interfaceLanguage))
			m.Web.Append(web.MiddlewareFunc(searchVisibility))
			m.API.Append(web.MiddlewareFunc(searchVisibility))
			m.Web.Append(web.MiddlewareFunc(accountaccess.CurrentAccount))
			m.Web.Append(web.MiddlewareFunc(visitFlash))
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			m.Web.Append(web.MiddlewareFunc(encryptPageHistory))
			m.Web.Append(web.MiddlewareFunc(rootView))
			m.Web.Append(broadcastingView(reverbClientOf(cfg)))
			m.Web.Append(analyticsView(plausible))
		},

		Errors: web.Errors{Respond: apierr.RenderAPI},

		Views:        resources.Views,
		Translations: lang.Files,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,

		Register: func(app *laravel.Registrar) error {
			s, err := build(app.Env(), app.Config())
			if err != nil {
				return err
			}
			app.Services(s)
			if s.MCPClients.Len() > 0 {
				routes.MCP(app, mcpoauth.New(app.Config().App, s.MCPClients))
			}
			app.SessionStore(databaseSessions, &quietSessions{})
			app.Mailer(smtp.Mailer, smtp.Transport{Default: s.Smtp})
			return nil
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"status":    r.Session().Get("status"),
		"auth.user": signedIn(r),
		"auth.password_confirmed": inertia.Lazy(func(context.Context) (bool, error) {
			return r.Is("settings", "settings/*") && identity.PasswordConfirmed(r), nil
		}),
		"account": inertia.Lazy(actions.CurrentAccountOf),
		"access": inertia.Lazy(func(ctx context.Context) (*models.Access, error) {
			return models.CurrentAccess(ctx, actions.DashboardPanelsOf(ctx)), nil
		}),
		"today": inertia.Lazy(func(ctx context.Context) (date.Date, error) {
			return models.Today(ctx), nil
		}),
		"connectedAppsEnabled": services.From(r).MCPClients.Len() > 0,
		"minYear":              models.MinYear,
		"maxYear":              models.MaxYear,
		"preferences":          inertia.Lazy(actions.CurrentPreferences),
		"inboxCount":           liveInAccount(r, inertia.Lazy(actions.CurrentInboxCount)),
		"todos":                liveInAccount(r, inertia.Lazy(actions.CurrentTodoBadge)),
		"accounts":             inertia.Lazy(actions.AccountChoices),
		"identityTypes":        country.IdentityTypesByCountry(),
	}
	if r.Is("settings", "settings/*", "todos", "events") && models.CurrentAccountID(r) != 0 {
		if r.Header.Get("X-Inertia") == "" {
			props["workspaceDashboard"] = inertia.Lazy(dashboardprops.Snapshot)
		} else {
			props["workspaceDashboard"] = inertia.Optional(dashboardprops.Snapshot)
		}
	}
	return props, nil
}

func liveInAccount(r *web.Request, p *inertia.Prop) *inertia.Prop {
	if id := models.CurrentAccountID(r); id != 0 {
		return p.Live(events.AccountChanged{AccountID: id})
	}
	return p
}

type userSummary struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func signedIn(r *web.Request) *userSummary {
	user := models.CurrentUser(r)
	if user == nil {
		return nil
	}
	return &userSummary{ID: user.ID, Name: user.Name, Email: user.Email}
}
