package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestHomeShowsTheProductToGuestsAndOpensTheDashboardForUsers(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("canSignUp", false)
	client.Get("/dashboard").AssertRedirect("/login")
	user := client.Create(factories.User)
	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("canSignUp", false)
	client.ActingAs(&user).Get("/").AssertRedirect("/dashboard")
}
