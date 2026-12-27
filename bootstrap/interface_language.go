package bootstrap

import (
	"go.laravel.com/web"

	"app/languages"
)

func interfaceLanguage(r *web.Request, next web.Next) *web.Response {
	if tag, ok := languages.Match(r.Header.Get("X-Interface-Language"), languages.Interface()); ok {
		return next(r.WithContext(languages.In(r, tag)))
	}
	return next(r)
}
