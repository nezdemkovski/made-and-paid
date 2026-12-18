package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLoginEmailChangeCannotOverwriteAPendingInvitation(t *testing.T) {
	c := tests.New(t)
	mailtest.New(c)
	owner := c.Create(factories.User)
	a := memberOf(c, owner, models.RoleOwner, "Team")
	memberOf(c, owner, models.RoleOwner, "Other")
	as := c.ActingAs(&owner)
	const address = "invited@example.cz"
	submit(t, as, http.MethodPost, "/settings/members", map[string]any{"email": address, "role": "read", "sections": []string{"invoices"}}).AssertRedirect("/settings/members")
	submit(t, as.From("/settings/user"), http.MethodPut, "/settings/user/credentials", map[string]any{"email": address, "current_password": factoryPassword}).AssertInvalid("email")
	c.AssertDatabaseHas("users", db.Values{"id": owner.ID, "email": owner.Email})
	c.AssertDatabaseHas("memberships", db.Values{"account_id": a.ID, "email": address, "user_id": nil})
	c.AssertDatabaseMissing("memberships", db.Values{"email": address, "user_id": owner.ID})
}

func TestOwnershipConfirmationRejectsAnInitiatorWhoLostOwnership(t *testing.T) {
	c, owner, a, emails := transferring(t)
	recipient := c.Create(factories.User)
	requestTransfer(t, c.ActingAs(&owner), recipient.Email)
	current, next := transferTokens(t, emails, owner.Email, recipient.Email)
	if _, err := actions.ConfirmTransfer(c.Context(), current, "", ""); err != nil {
		t.Fatal(err)
	}
	replacement := c.Create(factories.User)
	if _, err := db.Table("memberships").WhereEq("account_id", a.ID).WhereEq("user_id", owner.ID).Update(c.Context(), db.Values{"user_id": replacement.ID, "email": replacement.Email}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ConfirmTransfer(c.Context(), next, "", ""); !hasErrorCode(err, "OWNERSHIP_TRANSFER_NOT_FOUND") {
		t.Fatalf("confirmation after owner changed: %v", err)
	}
	c.AssertDatabaseHas("memberships", db.Values{"account_id": a.ID, "user_id": replacement.ID, "role": "owner"})
}

func TestAccountCreationAndTransferShareTheLastOwnershipSlot(t *testing.T) {
	c, owner := committedClient(t)
	mailtest.New(c)
	recipient := c.Create(factories.User)
	removeCommittedRow(t, c, "users", recipient.ID)
	for i := 1; i < actions.MaxOwnAccounts; i++ {
		a := memberOf(c, recipient, models.RoleOwner, fmt.Sprintf("Existing %d", i))
		removeCommittedRow(t, c, "accounts", a.ID)
	}
	a := memberOf(c, owner, models.RoleOwner, "Transfer")
	removeCommittedRow(t, c, "accounts", a.ID)
	ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
	defer cancel()
	r, err := actions.RequestTransfer(ctx, a.ID, owner, recipient.Email)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ConfirmTransfer(ctx, path.Base(r.OwnerURL), "", ""); err != nil {
		t.Fatal(err)
	}
	var created models.Account
	err = overlappingWrites(t, ctx, func(ctx context.Context) error {
		var err error
		created, err = actions.CreateOwnAccount(ctx, recipient, actions.AccountProfile{Name: "Fifth", Country: factories.SampleCountry, VatMode: models.VatModeNonPayer})
		return err
	}, func(ctx context.Context) error {
		_, err := actions.ConfirmTransfer(ctx, path.Base(r.NewURL), "", "")
		return err
	})
	removeCommittedRow(t, c, "accounts", created.ID)
	if !hasErrorCode(err, "ACCOUNT_LIMIT") {
		t.Fatalf("got %v, want ACCOUNT_LIMIT", err)
	}
	c.AssertDatabaseHas("memberships", db.Values{"account_id": a.ID, "role": "owner", "user_id": owner.ID})
}
