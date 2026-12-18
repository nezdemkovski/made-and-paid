package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

func TestOwnershipPreservesRecipientDefaultAccount(t *testing.T) {
	c, owner, account, emails := transferring(t)
	recipient := c.Create(factories.User)
	memberOf(c, recipient, models.RoleOwner, "Other")
	c.Create(factories.Invitation.For(&account).State(factories.Member(recipient, models.RoleRead)))
	browser := c.NewBrowser()
	logIn(t, browser, recipient.Email)
	submit(t, browser, http.MethodPut, "/settings/current-account", map[string]any{"account_id": account.ID, "default": true}).AssertRedirect("/dashboard")
	defaults := db.Values{"account_id": account.ID, "user_id": recipient.ID, "is_default": true}
	c.AssertDatabaseHas("memberships", defaults)
	requestTransfer(t, c.ActingAs(&owner), recipient.Email)
	currentToken, next := transferTokens(t, emails, owner.Email, recipient.Email)
	guest := c.NewBrowser()
	for _, token := range []string{currentToken, next} {
		submit(t, guest, http.MethodPost, "/public/ownership-transfers/"+token+"/confirmations", map[string]any{}).AssertRedirect("/public/ownership-transfers/" + token)
	}
	c.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "user_id": recipient.ID, "role": "owner"})
	c.AssertDatabaseHas("memberships", defaults)
	count, err := db.Table("memberships").WhereEq("user_id", recipient.ID).WhereEq("is_default", true).Count(c.Context())
	if err != nil || count != 1 {
		t.Fatalf("defaults %d, error %v", count, err)
	}
	fresh := c.NewBrowser()
	logIn(t, fresh, recipient.Email)
	if got := current(t, fresh); got.ID != account.ID || !got.Default {
		t.Fatalf("fresh login opened %+v, want account %d as default", got, account.ID)
	}
}
