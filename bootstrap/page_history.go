package bootstrap

import (
	"net"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func encryptPageHistory(r *web.Request, next web.Next) *web.Response {
	inertia.EncryptHistory(r, browserCanEncrypt(r))
	return next(r)
}

func browserCanEncrypt(r *web.Request) bool {
	host := r.Hostname()
	return r.IsSecure() || host == "localhost" || strings.HasSuffix(host, ".localhost") || net.ParseIP(host).IsLoopback()
}
