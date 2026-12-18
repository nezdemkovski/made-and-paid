package actions

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/str"

	"app/support/apierr"
)

var errStaleEdit = apierr.Conflict("STALE_EDIT", "This record changed in another tab. Your edits are still here. Open the latest version before saving.").On("edit_version")

func checkEditVersion(expected string, current uuid.UUID) error {
	if expected != "" && expected != current.String() {
		return errStaleEdit
	}
	return nil
}

func nextEditVersion(autosave bool, key string) string {
	if autosave && key != "" {
		return key
	}
	return str.UUID7()
}

func startDraft(ctx context.Context, table string, accountID int64, key string, values db.Values) (int64, error) {
	if key == "" {
		return 0, nil
	}
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?))", fmt.Sprintf("draft:%s:%d:%s", table, accountID, key)); err != nil {
		return 0, err
	}
	rows, err := db.Table(table).WhereEq("account_id", accountID).WhereEq("draft_key", key).Select("id", "edit_version", "draft").LockForUpdate().Get[struct {
		ID          int64
		EditVersion uuid.UUID
		Draft       bool
	}](ctx)
	if err != nil {
		return 0, err
	}
	if len(rows) > 0 {
		if !rows[0].Draft || rows[0].EditVersion.String() != key {
			return 0, errStaleEdit
		}
		return rows[0].ID, nil
	}
	values["draft_key"], values["edit_version"] = key, key
	return 0, nil
}
