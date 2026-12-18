package identity

import (
	"go.laravel.com/config"
	"go.laravel.com/web"
)

func issuer(r *web.Request) string {
	return config.From(r).App.Name
}
