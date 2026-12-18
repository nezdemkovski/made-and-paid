package feature_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func as(role models.Role, sections ...models.Section) context.Context {
	return models.WithMembership(context.Background(), models.Membership{Role: role, Sections: db.NewJSON(sections)})
}

var all = []models.Section{models.SectionInvoices, models.SectionExpenses, models.SectionReports, models.SectionContacts, models.SectionSettings}

func TestAccountPoliciesFollowRoleAndSectionAccess(t *testing.T) {
	t.Parallel()
	user := &models.User{}
	for _, tc := range []struct {
		name   string
		ctx    context.Context
		view   []models.Section
		change []models.Section
		owner  bool
	}{
		{name: "the owner may do anything", ctx: as(models.RoleOwner), view: all, change: all, owner: true},
		{name: "a write member writes its sections", ctx: as(models.RoleWrite, all...), view: all, change: all},
		{name: "a section switched off is hidden even for reading", ctx: as(models.RoleWrite, models.SectionInvoices),
			view: []models.Section{models.SectionInvoices, models.SectionContacts, models.SectionSettings}, change: []models.Section{models.SectionInvoices, models.SectionContacts, models.SectionSettings}},
		{name: "a read member only reads, contacts and settings included", ctx: as(models.RoleRead, all...), view: all},
		{name: "the accountant reads everything and changes nothing", ctx: as(models.RoleAccountant), view: all},
		{name: "no account, nothing", ctx: context.Background()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			for _, s := range all {
				if got := models.ViewSection(s)(tc.ctx, user) == nil; got != slices.Contains(tc.view, s) {
					t.Errorf("view %s: %v", s, got)
				}
				if got := models.ChangeSection(s)(tc.ctx, user) == nil; got != slices.Contains(tc.change, s) {
					t.Errorf("change %s: %v", s, got)
				}
			}
			if got := models.OwnAccount()(tc.ctx, user) == nil; got != tc.owner {
				t.Errorf("owner: %v", got)
			}
		})
	}
}
