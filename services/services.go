package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/mcpoauth/clients"
	"app/support/caeet"
	"app/support/eet"
	"app/support/gotenberg"
	"app/support/registries"
	"app/support/registries/ares"
	"app/support/smtp"
)

type Services struct {
	OZGReEmailDomain    string
	MCPClients          clients.Registry
	FetchClientMetadata func(context.Context, string) ([]byte, error)
	AllowSignUp         bool
	LandingEnabled      bool
	Registries          map[string]registries.Registry
	Pdf                 gotenberg.Client
	Smtp                *smtp.Server
	Eet                 eet.Client
	CaEet               caeet.Service
}

func New(env *config.Env, cfg *config.Config) (*Services, error) {
	registry, err := mcpClients(env, cfg)
	if err != nil {
		return nil, err
	}
	server, err := smtp.ParseURL(env.String("MAIL_SMTP_URL"))
	if err != nil {
		return nil, err
	}
	return &Services{
		OZGReEmailDomain:    env.String("OZG_RE_EMAIL_DOMAIN"),
		MCPClients:          registry,
		FetchClientMetadata: clients.FetchMetadata,
		AllowSignUp:         env.Bool("ALLOW_SIGNUP"),
		LandingEnabled:      env.Bool("LANDING_ENABLED"),
		Registries:          map[string]registries.Registry{ares.HomeCountry: ares.Registry{}},
		Smtp:                server,
		Eet:                 eet.Service{},
		CaEet:               caeet.New(),
		Pdf: gotenberg.New(gotenberg.Options{
			URL:   env.String("PDF_SERVICE_URL", "http://127.0.0.1:3041"),
			User:  env.String("PDF_SERVICE_USER", "made-and-paid"),
			Token: env.String("PDF_SERVICE_TOKEN"),
		}),
	}, nil
}

func HasSystemMail(ctx context.Context) bool {
	return config.From(ctx).Mail.Mailer != smtp.Mailer || From(ctx).Smtp != nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
