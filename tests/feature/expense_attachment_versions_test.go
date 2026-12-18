package feature_test

import (
	"testing"
)

func TestStaleExpenseSaveAfterAttachment(t *testing.T) {
	for _, source := range []string{"direct", "inbox"} {
		t.Run(source, func(t *testing.T) {
			c, _ := inboxOwner(t)
			b := asseco(t, c)
			e := record(t, c, expenseForm(b.ID, nil))
			path := "/expenses/" + itoa(e.ID)
			version := c.Get(path + "/edit").AssertOK().Prop[string]("editVersion")
			stale := expenseForm(b.ID, map[string]any{"edit_version": version, "attachment_ids": []int64{}, "private_note": "late save"})
			if source == "inbox" {
				file := uploaded(t, c, "receipt.pdf", pdf)
				submit(t, c, "POST", "/inbox/files/"+itoa(file.ID)+"/attachment", map[string]any{"expense_id": e.ID}).AssertFlash("toast.code", "INBOX_FILE_ATTACHED")
			} else {
				attach(c, path+"/attachments", "receipt.pdf", pdf).AssertFlash("toast.code", "ATTACHMENT_ADDED")
			}
			before := attachmentsOf(c, path, "expense")
			if len(before) != 1 {
				t.Fatal(before)
			}
			if c.Get(path + "/edit").AssertOK().Prop[string]("editVersion") == version {
				t.Error("attaching receipt did not invalidate open editor")
			}
			result := submit(t, c.From(path+"/edit"), "PUT", path, stale)
			if after := attachmentsOf(c, path, "expense"); len(after) != 1 || after[0].ID != before[0].ID {
				t.Errorf("stale edit removed receipt: before %v, after %v", before, after)
			}
			assertFlashedError(result, "STALE_EDIT").AssertRedirectBackWithErrors("edit_version")
		})
	}
}
