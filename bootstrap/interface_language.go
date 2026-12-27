package bootstrap

import (
	"cmp"

	"go.laravel.com/web"

	"app/actions"
	"app/languages"
)

const shownLanguageKey = "interface_language"

func interfaceLanguage(r *web.Request, next web.Next) *web.Response {
	shown, _ := r.Session().Get(shownLanguageKey).(string)
	sent := r.Header.Get("X-Interface-Language")
	tag := sent
	if tag == "" {
		preferences, err := actions.CurrentPreferences(r)
		if err != nil {
			return web.Fail(err)
		}
		tag = cmp.Or(shown, r.PreferredLocale())
		if preferences != nil && preferences.InterfaceLanguage != nil {
			tag = string(*preferences.InterfaceLanguage)
		}
	}
	match, ok := languages.Match(tag, languages.Interface())
	if !ok {
		return next(r)
	}
	if sent != "" && string(match) != shown {
		r.Session().Put(shownLanguageKey, string(match))
	}
	return next(r.WithContext(languages.In(r, match)))
}
