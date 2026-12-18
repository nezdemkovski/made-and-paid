package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func committedClient(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	isolated := tests.New(t)
	opts := bootstrap.Options()
	cfg := *config.From(isolated.Context())
	opts.Config = &cfg
	client := laraveltest.New(t, opts, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	removeCommittedRow(t, client, "users", user.ID)
	return client, user
}

func removeCommittedRow(t *testing.T, client *laraveltest.Client, table string, id int64) {
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(client.Context()), 5*time.Second)
		defer cancel()
		if _, err := db.Table(table).WhereEq("id", id).Delete(ctx); err != nil {
			t.Error(err)
		}
	})
}

func contendForRow(t *testing.T, client *laraveltest.Client, table string, id int64, contenders ...func()) {
	t.Helper()
	var wg sync.WaitGroup
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if _, err := db.Table(table).WhereEq("id", id).Select("id").LockForUpdate().First[int64](ctx); err != nil {
			return err
		}
		for i, run := range contenders {
			wg.Go(run)
			deadline := time.Now().Add(5 * time.Second)
			for {
				waiting, err := db.SelectOne[int](ctx, `with recursive blocked(pid) as (
					select pg_backend_pid() union
					select l.pid from pg_locks l join blocked b on b.pid = any(pg_blocking_pids(l.pid)) where not l.granted
				) select count(*) - 1 from blocked`)
				if err != nil {
					return err
				}
				if waiting == i+1 {
					break
				}
				if time.Now().After(deadline) {
					return fmt.Errorf("%s: %d connections blocked, expected %d", table, waiting, i+1)
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		return nil
	})
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentAttachmentClaimsAndPurgeKeepTheFirstOwner(t *testing.T) {
	client, user := committedClient(t)
	account := memberOf(client, user, models.RoleOwner, "Files")
	removeCommittedRow(t, client, "accounts", account.ID)
	owner := client.ActingAs(&user)
	buyer := asseco(t, owner)
	invoice := issue(t, owner, invoiceForm(buyer.ID, nil))
	estimate := offer(t, owner, estimateForm(buyer.ID, nil))
	file := uploadFile(t, owner, "/invoices/create", "receipt.pdf", pdf)
	stored := storedFile(t, owner, file.ID)
	client.TravelTo(stored.CreatedAt.Add(48 * time.Hour))
	other := client.NewBrowser().ActingAs(&user)
	attachments := map[string]any{"attachment_ids": []int64{file.ID}}
	var first, second *webtest.Response
	contendForRow(t, client, "files", file.ID, func() {
		first = submit(t, owner.WithoutRedirects(), http.MethodPatch, "/invoices/"+itoa(invoice.ID), invoiceForm(buyer.ID, attachments))
	}, func() {
		second = submit(t, other.WithoutRedirects(), http.MethodPatch, "/estimates/"+itoa(estimate.ID), estimateForm(buyer.ID, attachments))
	}, func() {
		client.Attempt(jobs.PurgeOrphanFiles{}).AssertSucceeded()
	})
	first.AssertRedirect("/invoices/" + itoa(invoice.ID))
	second.AssertInvalid("attachment_ids")
	client.AssertDatabaseHas("files", db.Values{"id": file.ID, "invoice_id": invoice.ID, "estimate_id": nil})
	client.Disk("local").AssertContents(stored.Path, string(pdf))
}

func TestTwoConnectionsCannotRedeemTheSameRecoveryCode(t *testing.T) {
	client, user := committedClient(t)
	keys, _ := enableTwoFactor(t, client, user)
	var responses [2]*webtest.Response
	attempt := func(i int) func() {
		browser := client.NewBrowser().WithoutRedirects()
		submit(t, browser, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
		return func() {
			responses[i] = submit(t, browser, http.MethodPost, "/two-factor-challenge", map[string]any{"recovery_code": keys.RecoveryCodes[0]})
		}
	}
	contendForRow(t, client, "users", user.ID, attempt(0), attempt(1))
	responses[0].AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	responses[1].AssertInvalid("recovery_code").AssertGuest()
	if !slices.Equal(reload(t, client, user).TwoFactorRecoveryCodes.Value, keys.RecoveryCodes[1:]) {
		t.Fatal("expected only the redeemed code to be removed")
	}
}
