package bootstrap

import (
	"net/netip"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func encryptPageHistory(r *web.Request, next web.Next) *web.Response {
	inertia.EncryptHistory(r, browserCanEncrypt(r))
	return next(r)
}

func browserCanEncrypt(r *web.Request) bool {
	if r.IsSecure() {
		return true
	}
	host := strings.ToLower(r.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}
