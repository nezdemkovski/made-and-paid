package feature_test

import (
	"testing"

	"go.laravel.com/db"
	random "go.laravel.com/str"
)

func TestStaleEditorPreservesAttachment(t *testing.T) {
	c, _ := inboxOwner(t)
	b := asseco(t, c)
	i := issue(t, c, invoiceForm(b.ID, nil))
	path := "/invoices/" + itoa(i.ID)
	version := c.Get(path + "/edit").AssertOK().Prop[string]("editVersion")
	stale := invoiceForm(b.ID, map[string]any{"edit_version": version, "attachment_ids": []int64{}, "note": "note"})
	attach(c, path+"/attachments", "test.pdf", pdf)
	before := attachmentsOf(c, path, "invoice")
	if len(before) != 1 {
		t.Fatal(before)
	}
	assertFlashedError(submit(t, c.From(path+"/edit"), "PUT", path, stale), "STALE_EDIT").AssertRedirectBackWithErrors("edit_version")
	if after := attachmentsOf(c, path, "invoice"); len(after) != 1 || after[0].ID != before[0].ID {
		t.Fatalf("stale edit removed attachment: %v", after)
	}
	stale["edit_version"] = c.Get(path + "/edit").AssertOK().Prop[string]("editVersion")
	stale["attachment_ids"] = []int64{before[0].ID}
	submit(t, c, "PUT", path, stale).AssertFlash("toast.code", "INVOICE_SAVED").AssertProp("invoice.note", "note")
	if after := attachmentsOf(c, path, "invoice"); len(after) != 1 || after[0].ID != before[0].ID {
		t.Errorf("before %v after %v", before, after)
	}
}

func TestIssuedEstimateStaysIssued(t *testing.T) {
	s := newInvoicesAPI(t)
	e := s.offer(t, nil)
	assertAPIError(s.api.PatchJSON(s.onEstimate(e.ID, ""), map[string]any{"draft": true}), 400, "ESTIMATE_STATE_UNCHANGED")
	s.api.Get(s.onEstimate(e.ID, "")).AssertOK().AssertJSONPath("draft", false)
}

func TestAutosaveReplaysOnlyTheLastWrite(t *testing.T) {
	for _, kind := range draftKinds {
		t.Run(kind.table, func(t *testing.T) {
			c, _ := ownerClient(t)
			b := asseco(t, c)
			first, second := random.UUID(), random.UUID()
			start := kind.form(b.ID, map[string]any{"draft": true, "autosave": true, "autosave_key": first})
			id := draftSaved(t, c, kind, start)
			if got := draftSaved(t, c, kind, start); got != id {
				t.Fatalf("duplicate draft %d, want %d", got, id)
			}
			path := kind.path + "/" + itoa(id)
			edit := path + "/edit"
			c.Get(edit).AssertOK().AssertProp("editVersion", first)
			next := kind.form(b.ID, map[string]any{"draft": true, "autosave": true, "autosave_key": second, "edit_version": first, "note": "Saved"})
			for range 2 {
				submit(t, c.From(edit), "PUT", path, next).AssertRedirect(edit).AssertFlash("draftId", float64(id))
			}
			c.Get(edit).AssertOK().AssertProp("editVersion", second)
			assertFlashedError(submit(t, c.From(kind.path+"/create"), "POST", kind.path, start), "STALE_EDIT")
			next["autosave_key"] = random.UUID()
			next["note"] = "Lost"
			assertFlashedError(submit(t, c.From(edit), "PUT", path, next), "STALE_EDIT")
			c.AssertDatabaseCount(kind.table, 1)
			c.AssertDatabaseHas(kind.table, db.Values{"id": id, "note": "Saved", "draft": true})
			next["edit_version"] = second
			next["draft"], next["autosave"] = false, false
			submit(t, c.From(edit), "PUT", path, next).AssertRedirect(path)
			assertFlashedError(submit(t, c.From(kind.path+"/create"), "POST", kind.path, start), "STALE_EDIT")
			c.AssertDatabaseCount(kind.table, 1)
			c.AssertDatabaseHas(kind.table, db.Values{"id": id, "draft": false})
		})
	}
}
