package main

import (
	"strconv"

	railway "github.com/railwayapp/railway-go-sdk"
)

const region = "europe-west4-drams3a"

// Railway defines the production project applied by the Railway config workflow.
func Railway(ctx railway.Context) railway.Project {
	const productionEnvironment = "e7d3adf5-9934-4179-bd85-bff1c1723d1a"
	replicas := map[string]any{region: 1}
	data := railway.Volume("postgres-data", map[string]any{"region": region, "sizeMB": 5120})
	postgres := railway.ServiceNamed("postgres", railway.ServiceConfig{
		"source":       railway.Image("ghcr.io/railwayapp-templates/postgres-ssl:18"),
		"replicas":     replicas,
		"volumeMounts": map[string]any{"/var/lib/postgresql/data": data},
		"env": map[string]any{
			"PGDATA":                              "/var/lib/postgresql/data/pgdata",
			"POSTGRES_DB":                         "made_and_paid_laravel",
			"POSTGRES_USER":                       "made_and_paid",
			"POSTGRES_PASSWORD":                   railway.Shared("DB_PASSWORD"),
			"PGDATABASE":                          "${{POSTGRES_DB}}",
			"PGUSER":                              "${{POSTGRES_USER}}",
			"PGPASSWORD":                          "${{POSTGRES_PASSWORD}}",
			"PGHOST":                              "${{RAILWAY_PRIVATE_DOMAIN}}",
			"PGPORT":                              "5432",
			"DATABASE_URL":                        "postgresql://${{PGUSER}}:${{PGPASSWORD}}@${{PGHOST}}:${{PGPORT}}/${{PGDATABASE}}?sslmode=require",
			"RAILWAY_DEPLOYMENT_DRAINING_SECONDS": railway.Preserve(),
			"SSL_CERT_DAYS":                       railway.Preserve(),
			"WAL_ARCHIVE_BUCKET":                  railway.Preserve(),
			"WAL_ARCHIVE_ENDPOINT":                railway.Preserve(),
			"WAL_ARCHIVE_KEY":                     railway.Preserve(),
			"WAL_ARCHIVE_PATH":                    railway.Preserve(),
			"WAL_ARCHIVE_REGION":                  railway.Preserve(),
			"WAL_ARCHIVE_SECRET":                  railway.Preserve(),
		},
	})
	redis := railway.Redis("redis", map[string]any{"region": region, "image": "redis:8.2"})
	files := railway.Bucket("files", map[string]any{"region": "ams"})
	pitr := railway.Bucket("Postgres-PITR", map[string]any{"region": "ams"})
	pdf := railway.ServiceNamed("gotenberg", railway.ServiceConfig{
		"source":      railway.Image("gotenberg/gotenberg:9.14.0-chromium"),
		"replicas":    replicas,
		"healthcheck": "/health",
		"start":       "gotenberg --api-enable-basic-auth --chromium-disable-javascript '--chromium-deny-list=^(?!data:|about:blank|file:///tmp/).*' --chromium-deny-private-ips --chromium-deny-public-ips --chromium-auto-start --webhook-disable --api-body-limit=20MB",
		"env": map[string]any{
			"PORT":                              "3000",
			"GOTENBERG_API_BASIC_AUTH_USERNAME": "made-and-paid",
			"GOTENBERG_API_BASIC_AUTH_PASSWORD": railway.Shared("PDF_SERVICE_TOKEN"),
		},
	})
	// Deploy the same image and commands as the homelab Helm release.
	image := railway.Image("ghcr.io/nezdemkovski/made-and-paid:latest")
	env := map[string]any{
		"APP_NAME":                    "Made & Paid",
		"APP_ENV":                     "production",
		"APP_DEBUG":                   "false",
		"APP_URL":                     "https://madeandpaid.app",
		"APP_KEY":                     railway.Shared("APP_KEY"),
		"ALLOW_SIGNUP":                "false",
		"SERVER_PORT":                 "8000",
		"PORT":                        "8000",
		"SESSION_DRIVER":              "database",
		"SESSION_SECURE_COOKIE":       "true",
		"CACHE_STORE":                 "redis",
		"REDIS_URL":                   redis.Env("REDIS_URL"),
		"QUEUE_CONNECTION":            "database",
		"MAIL_MAILER":                 "smtp",
		"MAIL_SMTP_URL":               railway.Shared("MAIL_SMTP_URL"),
		"MAIL_FROM_ADDRESS":           "no-reply@nezdemkovski.cloud",
		"MAIL_FROM_NAME":              "Made & Paid",
		"FILESYSTEM_DISK":             "s3",
		"AWS_ENDPOINT":                files.Env("ENDPOINT"),
		"AWS_BUCKET":                  files.Env("BUCKET"),
		"AWS_DEFAULT_REGION":          files.Env("REGION"),
		"AWS_ACCESS_KEY_ID":           files.Env("ACCESS_KEY_ID"),
		"AWS_SECRET_ACCESS_KEY":       files.Env("SECRET_ACCESS_KEY"),
		"AWS_USE_PATH_STYLE_ENDPOINT": "false",
		"DATABASE_URL":                postgres.Env("DATABASE_URL"),
		"PDF_SERVICE_URL":             "http://gotenberg.railway.internal:3000",
		"PDF_SERVICE_USER":            "made-and-paid",
		"PDF_SERVICE_TOKEN":           railway.Shared("PDF_SERVICE_TOKEN"),
		"BROADCAST_CONNECTION":        "reverb",
		"REVERB_APP_ID":               "made-and-paid",
		"REVERB_APP_KEY":              railway.Shared("REVERB_APP_KEY"),
		"REVERB_APP_SECRET":           railway.Shared("REVERB_APP_SECRET"),
		"REVERB_PORT":                 "443",
		"REVERB_SCHEME":               "https",
	}
	reverb := railway.ServiceNamed("reverb", railway.ServiceConfig{
		"source":      image,
		"replicas":    replicas,
		"healthcheck": "/up",
		"start":       "/app/app reverb:start",
		"env": with(env, map[string]any{
			"PORT":               "8080",
			"REVERB_SERVER_HOST": "0.0.0.0",
			"REVERB_SERVER_PORT": "8080",
		}),
	})
	env = with(env, map[string]any{"REVERB_HOST": reverb.Env("RAILWAY_PUBLIC_DOMAIN")})
	production := ctx.EnvironmentID == productionEnvironment
	webEnv := map[string]any{"TRUSTED_PROXIES": "*", "ALLOW_SIGNUP": strconv.FormatBool(production)}
	if production {
		webEnv["LANDING_ENABLED"] = "true"
		webEnv["PLAUSIBLE_URL"] = "https://analytics.nezdemkovski.cloud"
	}
	web := railway.ServiceNamed("web", railway.ServiceConfig{
		"source":      image,
		"replicas":    replicas,
		"healthcheck": "/up",
		"preDeploy":   "/app/app migrate --force",
		"env":         with(env, webEnv),
	})
	worker := railway.ServiceNamed("worker", railway.ServiceConfig{
		"source":   image,
		"replicas": replicas,
		"start":    "/app/app queue:work --concurrency=4",
		"env":      env,
	})
	scheduler := railway.ServiceNamed("scheduler", railway.ServiceConfig{
		"source":   image,
		"replicas": replicas,
		"start":    "/app/app schedule:work",
		"env":      env,
	})
	return railway.ProjectNamed("made-and-paid", []any{data, postgres, redis, files, pitr, pdf, web, worker, scheduler, reverb})
}

func with(base, extra map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(extra))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}
