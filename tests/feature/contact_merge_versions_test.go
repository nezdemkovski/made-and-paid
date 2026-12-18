package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestRelationshipMergeInvalidatesStaleContactForm(t *testing.T) {
	client, _ := ownerClient(t)
	keep := addContact(t, client, map[string]any{"name": "Supplier"})
	other := addContact(t, client, map[string]any{"name": "Supplier", "city": "Praha"})
	path := "/contacts/" + itoa(keep.ID)
	version := client.Get(path + "/edit").AssertOK().Prop[string]("editVersion")
	submit(t, client, http.MethodPost, path+"/merges", map[string]any{"other_id": other.ID}).AssertFlash("toast.code", "CONTACTS_MERGED")
	city := db.Values{"id": keep.ID, "city": "Praha"}
	client.AssertDatabaseHas("contacts", city)
	submit(t, client.From(path+"/edit"), http.MethodPut, path, map[string]any{"name": "Supplier", "city": nil, "edit_version": version}).AssertRedirectBackWithErrors("edit_version")
	client.AssertDatabaseHas("contacts", city)
	fresh := client.Get(path + "/edit").AssertOK().Prop[string]("editVersion")
	submit(t, client, http.MethodPut, path, map[string]any{"name": "New supplier", "city": "Praha", "edit_version": fresh}).AssertRedirect(path)
	client.AssertDatabaseHas("contacts", db.Values{"id": keep.ID, "name": "New supplier", "city": "Praha"})
}
