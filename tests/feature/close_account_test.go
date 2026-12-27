package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/jobs/cleanup"
	"app/models"
	"app/tests"
)

func TestTheOwnerClosesTheAccountWithEverythingInIt(t *testing.T) {
	client := tests.New(t, databaseSessions, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Rušená firma")
	second := memberOf(client, owner, models.RoleOwner, "Druhá firma")
	member := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(member, models.RoleRead)))
	memberBrowser := client.NewBrowser()
	logIn(t, memberBrowser, member.Email)
	client.AssertDatabaseHas("sessions", db.Values{"user_id": member.ID})
	staying := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(staying, models.RoleWrite)))
	client.Create(factories.Invitation.For(foreignOf(client)).State(factories.Member(staying, models.RoleRead)))
	foreign := memberOf(client, client.Create(factories.User), models.RoleOwner, "Cizí firma")
	foreignContact := client.Create(factories.Contact.For(&foreign))
	as := client.ActingAs(&owner)
	submit(t, as, http.MethodPut, "/settings/current-account", map[string]any{"account_id": account.ID})

	buyer := asseco(t, as)
	issue(t, as, invoiceForm(buyer.ID, nil))
	record(t, as, expenseForm(buyer.ID, nil))
	flowID := newDealFlow(t, as, "Typ 1")
	openDeal(t, as, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID})
	uploaded(t, as, "uctenka.pdf", []byte("%PDF-1.4"))
	paths, err := db.Table("files").WhereEq("account_id", account.ID).Pluck[string](client.Context(), "path")
	if err != nil || len(paths) != 1 {
		t.Fatal(paths, err)
	}
	client.Disk("local").AssertExists(paths[0])
	as.PasswordConfirmed()

	as.Delete("/settings/current-account").AssertRedirect("/settings/accounts").AssertFlash("toast.code", "ACCOUNT_CLOSED").
		AssertCookieExpired("account").AssertProp("accounts.0.id", second.ID).AssertPropCount("accounts", 1)

	client.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
	for _, table := range []string{"memberships", "contacts", "invoices", "expenses", "deals", "files", "events"} {
		client.AssertDatabaseMissing(table, db.Values{"account_id": account.ID})
	}
	client.AssertDatabaseHas("contacts", db.Values{"id": foreignContact.ID})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": second.ID, "user_id": owner.ID})
	client.AssertDatabaseMissing("users", db.Values{"id": member.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": member.ID})
	memberBrowser.Get("/invoices").AssertRedirect("/login")
	client.AssertDatabaseHas("users", db.Values{"id": staying.ID})
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID})
	client.Disk("local").AssertMissing(paths[0])
}

func TestClosingAnAccountRetriesOnlyItsOwnDirectory(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Test")
	logIn(t, client, owner.Email)
	other := foreignOf(client)
	ctx := client.Context()
	queued := queuetest.New(client)
	blocked, err := storage.Path(ctx, "files")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("files", blocked); err != nil {
		t.Fatal(err)
	}
	client.PasswordConfirmed()
	client.Delete("/settings/current-account").AssertRedirect("/login")
	client.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
	retries := queued.Pushed[cleanup.Delete]()
	if len(retries) != 1 || retries[0].Job.Path != "files/"+itoa(account.ID) {
		t.Fatalf("unexpected directory retries: %+v", retries)
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	closed := "files/" + itoa(account.ID) + "/nested/remove.pdf"
	keep := "files/" + itoa(other.ID) + "/stay.pdf"
	for _, path := range []string{closed, keep} {
		if err := storage.Put(ctx, path, pdf); err != nil {
			t.Fatal(err)
		}
	}
	client.Attempt(retries[0].Job).AssertSucceeded()
	client.Attempt(retries[0].Job).AssertSucceeded()
	client.Disk("local").AssertMissing(closed)
	client.Disk("local").AssertContents(keep, string(pdf))
}

func TestClosingNeedsTheConfirmedPasswordAndTheOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	writer := joined(client, account, models.RoleWrite)
	as := client.ActingAs(&owner)

	as.From("/settings").Delete("/settings/current-account").AssertRedirect("/settings/user/confirm-password")
	writer.PasswordConfirmed()
	assertErrorPage(writer.Delete("/settings/current-account"), http.StatusForbidden)

	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID})
}

func foreignOf(client *laraveltest.Client) *models.Account {
	account := memberOf(client, client.Create(factories.User), models.RoleOwner, "Jiná firma")
	return &account
}

func TestClosingTheOnlyAccountDeletesTheLoginAndSignsOut(t *testing.T) {
	client := tests.New(t, databaseSessions, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Jediná firma")
	foreign := memberOf(client, client.Create(factories.User), models.RoleOwner, "Cizí firma")
	foreignContact := client.Create(factories.Contact.For(&foreign))
	browser := client.NewBrowser()
	logIn(t, browser, owner.Email)
	client.AssertDatabaseHas("sessions", db.Values{"user_id": owner.ID})
	browser.PasswordConfirmed()

	browser.Delete("/settings/current-account").AssertRedirect("/login").AssertFlash("toast.code", "ACCOUNT_CLOSED").
		AssertCookieExpired("account").AssertGuest()

	client.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
	client.AssertDatabaseMissing("users", db.Values{"id": owner.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": owner.ID})
	client.AssertDatabaseHas("contacts", db.Values{"id": foreignContact.ID})
	submit(t, client.NewBrowser().From("/login"), http.MethodPost, "/login", credentials(owner.Email)).AssertInvalid("password").AssertGuest()
}

func TestClosingTheDefaultAccountSignsOutButKeepsTheOtherAccounts(t *testing.T) {
	client := tests.New(t, databaseSessions, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	first := client.Create(factories.Account)
	client.Create(factories.Invitation.For(&first).State(factories.Member(owner, models.RoleOwner)), func(m *models.Membership) { m.IsDefault = true })
	second := memberOf(client, owner, models.RoleOwner, "Druhá firma")
	browser := client.NewBrowser()
	logIn(t, browser, owner.Email)
	client.AssertDatabaseHas("sessions", db.Values{"user_id": owner.ID})
	submit(t, browser, http.MethodPut, "/settings/current-account", map[string]any{"account_id": first.ID})
	browser.PasswordConfirmed()

	browser.Delete("/settings/current-account").AssertRedirect("/login").AssertGuest()

	client.AssertDatabaseMissing("accounts", db.Values{"id": first.ID})
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": owner.ID})
	logIn(t, browser, owner.Email)
	if left := accountsOf(browser); len(left) != 1 || left[0].ID != second.ID {
		t.Fatalf("accounts left %+v", left)
	}
}

func TestConcurrentAccountClosureAndMemberRemovalDeleteTheLastLogin(t *testing.T) {
	client, member := committedClient(t)
	owner := client.Create(factories.User)
	removeCommittedRow(t, client, "users", owner.ID)
	account := memberOf(client, owner, models.RoleOwner, "Closing")
	removeCommittedRow(t, client, "accounts", account.ID)
	client.Create(factories.Invitation.For(&account).State(factories.Member(member, models.RoleRead)))
	other := client.Create(factories.User)
	removeCommittedRow(t, client, "users", other.ID)
	kept := memberOf(client, other, models.RoleOwner, "Staying")
	removeCommittedRow(t, client, "accounts", kept.ID)
	m := client.Create(factories.Invitation.For(&kept).State(factories.Member(member, models.RoleRead)))
	closing := client.NewBrowser().ActingAs(&owner)
	closing.PasswordConfirmed()
	removing := client.NewBrowser().ActingAs(&other)
	contendForRow(t, client, "users", member.ID, func() {
		closing.WithoutRedirects().Delete("/settings/current-account").AssertRedirect("/login")
	}, func() {
		removing.WithoutRedirects().Delete("/settings/members/" + itoa(m.ID)).AssertRedirect("/settings/members")
	})
	client.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
	client.AssertDatabaseMissing("memberships", db.Values{"user_id": member.ID})
	client.AssertDatabaseMissing("users", db.Values{"id": member.ID})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID})
}

func TestOwnershipHandoffDuringAccountClosure(t *testing.T) {
	for _, closeFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("closeFirst=%t", closeFirst), func(t *testing.T) {
			c, owner := committedClient(t)
			mailtest.New(c)
			account := memberOf(c, owner, models.RoleOwner, "Team")
			removeCommittedRow(t, c, "accounts", account.ID)
			recipient := c.Create(factories.User)
			removeCommittedRow(t, c, "users", recipient.ID)
			ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
			defer cancel()
			req, err := actions.RequestTransfer(ctx, account.ID, owner, recipient.Email)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := actions.ConfirmTransfer(ctx, path.Base(req.OwnerURL), "", ""); err != nil {
				t.Fatal(err)
			}
			confirm := func(ctx context.Context) error {
				_, err := actions.ConfirmTransfer(ctx, path.Base(req.NewURL), "", "")
				return err
			}
			if closeFirst {
				err = overlappingWrites(t, ctx, func(ctx context.Context) error {
					_, err := actions.CloseAccount(ctx, account.ID, owner.ID)
					return err
				}, confirm)
				if !errors.Is(err, actions.ErrTransferNotFound) {
					t.Fatalf("transfer after closure: %v", err)
				}
				c.AssertDatabaseMissing("accounts", db.Values{"id": account.ID})
				c.AssertDatabaseMissing("memberships", db.Values{"account_id": account.ID})
				return
			}
			closing := c.NewBrowser().ActingAs(&owner)
			closing.PasswordConfirmed().Get("/dashboard").AssertOK()
			err = overlappingWrites(t, ctx, confirm, func(ctx context.Context) error {
				res := closing.WithoutRedirects().Delete("/settings/current-account")
				if res.Status != http.StatusNotFound {
					return fmt.Errorf("account closure returned %d", res.Status)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			c.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "user_id": recipient.ID, "role": "owner"})
			c.AssertDatabaseHas("accounts", db.Values{"id": account.ID})
		})
	}
}
