package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGeneratorListsLoadOnlyTheirOwnContactNamesInOneQuery(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, &queries)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Company")
	own := client.Create(factories.Contact.For(&account), func(c *models.Contact) { c.Name = "LocalCustomer" })
	other := client.Create(factories.Contact.For(foreignOf(client)), func(c *models.Contact) { c.Name = "ExternalCustomer" })
	for _, id := range []*int64{&own.ID, &own.ID, &other.ID, nil} {
		client.Create(factories.Generator.For(&account), func(g *models.Generator) { g.ContactID = id })
		client.Create(factories.ExpenseGenerator.For(&account), func(g *models.ExpenseGenerator) { g.ContactID = id })
	}
	for _, path := range []string{"/generators", "/expense-generators"} {
		before := queries.CountFrom("contacts")
		page := client.ActingAs(&user).Get(path).AssertOK().AssertPropCount("generators", 4)
		if n := queries.CountFrom("contacts") - before; n != 1 {
			t.Errorf("%s read contacts %d times", path, n)
		}
		for i, g := range page.Prop[[]struct {
			ContactID *int64 `json:"contact_id"`
		}]("generators") {
			var name any
			if g.ContactID != nil && *g.ContactID == own.ID {
				name = own.Name
			}
			prefix := "generators." + itoa(int64(i))
			page.AssertProp(prefix+".contact_name", name).AssertPropMissing(prefix + ".contact")
		}
	}
	generatorList(client.ActingAs(&user), "?q=localcustomer").AssertPropCount("generators", 2)
	generatorList(client.ActingAs(&user), "?q=externalcustomer").AssertPropCount("generators", 0)
}
