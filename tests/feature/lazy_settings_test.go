package feature_test

import (
	"context"
	"sync"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestConcurrentFirstReadsOfSettingsCreateOneRow(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	ctx := client.Context()

	reads := []struct {
		table string
		key   db.Values
		read  func(context.Context) error
	}{
		{"appearances", db.Values{"account_id": account.ID}, func(ctx context.Context) error {
			_, err := actions.AppearanceOf(ctx, account.ID)
			return err
		}},
		{"email_settings", db.Values{"account_id": account.ID}, func(ctx context.Context) error {
			_, err := actions.EmailSettingsOf(ctx, account.ID)
			return err
		}},
		{"report_settings", db.Values{"account_id": account.ID}, func(ctx context.Context) error {
			_, err := actions.ReportSettingsOf(ctx, account.ID)
			return err
		}},
		{"tax_settings", db.Values{"account_id": account.ID}, func(ctx context.Context) error {
			_, err := actions.TaxSettingsOf(ctx, account.ID)
			return err
		}},
		{"document_settings", db.Values{"account_id": account.ID}, func(ctx context.Context) error {
			_, err := actions.DocumentSettingsOf(ctx, account.ID)
			return err
		}},
		{"user_preferences", db.Values{"user_id": user.ID}, func(ctx context.Context) error {
			_, err := actions.PreferencesOf(ctx, user.ID)
			return err
		}},
	}
	for _, r := range reads {
		t.Run(r.table, func(t *testing.T) {
			rows := func() *db.Query {
				q := db.Table(r.table)
				for column, value := range r.key {
					q = q.WhereEq(column, value)
				}
				return q
			}
			if n, err := rows().Count(ctx); err != nil || n != 0 {
				t.Fatalf("%s starts with %d rows (%v)", r.table, n, err)
			}

			var wg sync.WaitGroup
			errs := make([]error, 8)
			for i := range errs {
				wg.Go(func() { errs[i] = r.read(db.Concurrent(ctx)) })
			}
			wg.Wait()
			for _, err := range errs {
				if err != nil {
					t.Errorf("a first read failed: %v", err)
				}
			}
			if n, err := rows().Count(ctx); err != nil || n != 1 {
				t.Errorf("%s has %d rows (%v), want 1", r.table, n, err)
			}
		})
	}
}
