package feature_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestInvitationAcceptanceDuringRemoval(t *testing.T) {
	for _, closeAccount := range []bool{false, true} {
		t.Run(fmt.Sprintf("closeAccount=%t", closeAccount), func(t *testing.T) {
			c, owner := committedClient(t)
			mailtest.New(c)
			account := memberOf(c, owner, models.RoleOwner, "Team")
			removeCommittedRow(t, c, "accounts", account.ID)
			recipient := c.Create(factories.User)
			removeCommittedRow(t, c, "users", recipient.ID)
			ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
			defer cancel()
			inv, err := actions.InviteMember(ctx, account.ID, recipient.Email, models.RoleRead, []models.Section{models.SectionInvoices})
			if err != nil {
				t.Fatal(err)
			}
			err = overlappingWrites(t, ctx, func(ctx context.Context) error {
				ok, err := actions.AcceptInvitation(ctx, inv.Token, recipient.ID, recipient.Email)
				if err == nil && !ok {
					return fmt.Errorf("invitation not accepted")
				}
				return err
			}, func(ctx context.Context) error {
				if closeAccount {
					_, err := actions.CloseAccount(ctx, account.ID, owner.ID)
					return err
				}
				return actions.RemoveMember(ctx, account.ID, inv.MembershipID)
			})
			if err != nil {
				t.Fatal(err)
			}
			c.AssertDatabaseMissing("memberships", db.Values{"id": inv.MembershipID})
			exists, err := db.Table("users").WhereEq("id", recipient.ID).Exists(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if exists {
				t.Errorf("login %d remained after removal of its only membership", recipient.ID)
			}
		})
	}
}
