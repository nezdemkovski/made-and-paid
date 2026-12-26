package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/database/migrations"
)

func TestEmailMigrationIdentifiesOnlyLegacyPDFs(t *testing.T) {
	client, _ := ownerClient(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "create temporary table email_messages(id int, attach_pdf boolean, attachment_format text) on commit drop"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "insert into email_messages values(1,true,''),(2,false,''),(3,true,'xrechnung')"); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(migrations.All, func(m db.Migration) bool { return m.Name == "2026_12_24_000031_approved_email_content" })
	if err := migrations.All[i].Run(ctx); err != nil {
		t.Fatal(err)
	}
	for id, format := range map[int]string{1: "pdf", 2: "", 3: "xrechnung"} {
		client.AssertDatabaseHas("email_messages", db.Values{"id": id, "attachment_format": format, "approved_content_hash": ""})
	}
}
