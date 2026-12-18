package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestExportAndDatabaseJobCommitTogether(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"QUEUE_CONNECTION": "database", "DB_QUEUE_CONNECTION": "", "DB_QUEUE_TABLE": "jobs"}))
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Reports")
	owner := client.ActingAs(&user)
	invoice := issue(t, owner, invoiceForm(asseco(t, owner).ID, nil))
	ctx := client.Context()
	form := actions.ExportForm{
		Kind: models.ExportInvoices, Format: models.ExportPdf,
		ExportFilters: models.ExportFilters{IDs: []int64{invoice.ID}},
	}
	if _, err := db.Exec(ctx, "alter table jobs add constraint refuse_export check (payload not like '%GenerateExport%')"); err != nil {
		t.Fatal(err)
	}
	if _, err := jobs.EnqueueExport(ctx, account.ID, user.ID, form); err == nil {
		t.Fatal("expected queue insertion to fail")
	}
	client.AssertDatabaseCount("exports", 0)
	if _, err := db.Exec(ctx, "alter table jobs drop constraint refuse_export"); err != nil {
		t.Fatal(err)
	}
	export, err := jobs.EnqueueExport(ctx, account.ID, user.ID, form)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("exports", db.Values{"id": export.ID, "status": models.ExportPending})
	n, err := db.Table("jobs").WhereLike("payload", "%GenerateExport%", true).Count(ctx)
	if err != nil || n != 1 {
		t.Fatalf("queued exports = %d, want one: %v", n, err)
	}
}
