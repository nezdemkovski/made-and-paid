package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
)

func TestInboxCapacityAfterRemovingExpenseReceipt(t *testing.T) {
	c, account := inboxOwner(t)
	supplier := asseco(t, c)
	receipt := uploaded(t, c, "receipt.pdf", pdf)
	expense := record(t, c, expenseForm(supplier.ID, map[string]any{"inbox_file_id": receipt.ID}))
	path := "/expenses/" + itoa(expense.ID)
	if _, err := db.Exec(c.Context(), "insert into files(account_id,name,mime_type,size,path,inbox_status,created_at,updated_at) select ?, 'invoice.pdf','application/pdf',1,'receipt-' || n,?,now(),now() from generate_series(1,?) n", account.ID, models.InboxFileNew, actions.InboxMaxFiles); err != nil {
		t.Fatal(err)
	}
	inboxPage(c).AssertProp("limits.remaining_files", 0).AssertProp("inboxCount", actions.InboxMaxFiles)
	version := c.Get(path + "/edit").AssertOK().Prop[string]("editVersion")
	res := submit(t, c.From(path+"/edit"), "PUT", path, expenseForm(supplier.ID, map[string]any{"attachment_ids": []int64{}, "edit_version": version}))
	if count := inboxPage(c).Prop[int]("inboxCount"); count > actions.InboxMaxFiles {
		t.Fatalf("removing receipt expanded inbox to %d files, maximum %d", count, actions.InboxMaxFiles)
	}
	res.AssertRedirectBackWithErrors("file")
	c.AssertDatabaseHas("files", db.Values{"id": receipt.ID, "expense_id": expense.ID})
}

func TestInboxArchiveNamesOnCaseInsensitiveVolumes(t *testing.T) {
	c, _ := inboxOwner(t)
	uploaded(t, c, "Invoice.pdf", []byte("%PDF-first"))
	second := uploaded(t, c, "invoice.pdf", []byte("%PDF-second"))
	uploaded(t, c, "INVOICE-2.PDF", []byte("%PDF-third"))
	files := zipped(t, c.Get("/inbox/archive").AssertOK().Body)
	seen := map[string]bool{}
	for name := range files {
		seen[strings.ToLower(name)] = true
	}
	if len(seen) != 3 || files["Invoice.pdf"] != "%PDF-first" || files[itoa(second.ID)+"-invoice.pdf"] != "%PDF-second" || files["INVOICE-2.PDF"] != "%PDF-third" {
		t.Fatalf("colliding archive entries on case insensitive volumes: %q", files)
	}
}
