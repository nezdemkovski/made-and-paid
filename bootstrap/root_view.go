package bootstrap

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/support/money"
)

var appThemes = map[string]models.AppTheme{
	"Light": models.AppThemeLight,
	"Dark":  models.AppThemeDark,
	"Auto":  models.AppThemeAuto,
}

var currencyDigits = func() map[string]int32 {
	digits := make(map[string]int32)
	for _, code := range models.Currencies {
		if places := money.Precision(code); places != 2 {
			digits[code] = places
		}
	}
	return digits
}()

func rootView(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("X-Inertia") == "" {
		inertia.ViewData(r, "appThemes", appThemes)
		inertia.ViewData(r, "currencyDigits", currencyDigits)
	}
	return next(r)
}
