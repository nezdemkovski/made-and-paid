package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestQueuedExpenseExportKeepsItsLanguageOnRetry(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk(), laraveltest.Queue("database"), laraveltest.Env(map[string]string{"APP_LOCALE": "en"}))
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Reports")
	owner := client.ActingAs(&user)
	preferCzechNotices(t, owner)

	expense := record(t, owner, expenseForm(asseco(t, owner).ID, nil))
	page := "/expenses/" + itoa(expense.ID)
	attach(owner, page+"/attachments", "receipt.pdf", pdf).AssertRedirect(page)
	ctx := client.Context()
	if _, err := db.Table("expenses").WhereEq("id", expense.ID).Update(ctx, db.Values{"number": nil}); err != nil {
		t.Fatal(err)
	}

	export := requestedExport(t, owner, map[string]any{"kind": "expenses", "format": "zip", "ids": []int64{expense.ID}})
	if _, err := db.Exec(ctx, "alter table exports add constraint refuse_ready_export check (status <> 'ready')"); err != nil {
		t.Fatal(err)
	}
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseHas("exports", db.Values{"id": export.ID, "status": models.ExportPending, "file_id": nil})
	client.AssertDatabaseHas("jobs", db.Values{"attempts": 1})

	submit(t, owner.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "language": "de"}).
		AssertRedirect("/settings/interface")
	if _, err := db.Exec(ctx, "alter table exports drop constraint refuse_ready_export"); err != nil {
		t.Fatal(err)
	}
	client.Travel(time.Minute)
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseCount("jobs", 0)
	files := zipped(t, downloaded(owner, export))
	if len(files) != 1 || files["naklad/receipt.pdf"] != string(pdf) {
		t.Fatalf("want Czech archive path with the original receipt, got %q", files)
	}
}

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
	exportJobs := db.Table("jobs").WhereLike("payload", "%GenerateExport%", true)
	if n, err := exportJobs.Count(ctx); err != nil || n != 0 {
		t.Fatalf("queued exports after rollback = %d, want zero: %v", n, err)
	}
	if _, err := db.Exec(ctx, "alter table jobs drop constraint refuse_export"); err != nil {
		t.Fatal(err)
	}
	export, err := jobs.EnqueueExport(ctx, account.ID, user.ID, form)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("exports", db.Values{"id": export.ID, "status": models.ExportPending})
	n, err := exportJobs.Count(ctx)
	if err != nil || n != 1 {
		t.Fatalf("queued exports = %d, want one: %v", n, err)
	}
}
