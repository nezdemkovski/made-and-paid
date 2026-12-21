package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestAssistantIndexUsesTheInstallationOriginForBothLanguages(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LANDING_ENABLED": "true", "APP_URL": "https://billing.example"})).WithoutRedirects()
	client.Get("/llms.txt").AssertOK().
		AssertHeaderContains("Content-Type", "text/plain").
		AssertSee("](https://billing.example/)").
		AssertSee("](https://billing.example/cs)")
}
