package languagestest

import (
	"context"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/lang"
	"app/languages"
)

func Context(t testing.TB, tag languages.Tag) context.Context {
	t.Helper()
	app := laraveltest.New(t, laravel.Options{Env: config.NewEnv(map[string]string{"APP_ENV": "testing"}), Translations: lang.Files})
	return languages.In(app.Context(), tag)
}
