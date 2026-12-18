package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
)

func TestPagingWithIdenticalNames(t *testing.T) {
	s := newInvAPISession(t)
	const size = 41
	people := s.guest.CreateMany(size, factories.Contact.For(&s.account), func(c *models.Contact) { c.Name = "Mirror" })
	items := s.guest.CreateMany(size, factories.InventoryItem.For(&s.account), func(i *models.InventoryItem) { i.Name = "Mirror" })
	apiContact(s.apiOwner, "Elsewhere")
	s.guest.Create(factories.InventoryItem.For(&s.account), func(i *models.InventoryItem) { i.Name = "Elsewhere" })
	for _, tc := range []struct {
		resource string
		id       func(int) int64
	}{
		{"contacts", func(i int) int64 { return people[i].ID }},
		{"inventory-items", func(i int) int64 { return items[i].ID }},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			path := s.base + "/" + tc.resource
			first := s.api.Get(path+"?q=Mirror").AssertOK().AssertJSONPath("total", float64(size)).AssertJSONCount("data", size-1)
			for i := range size - 1 {
				first.AssertJSONPath("data."+itoa(int64(i))+".id", float64(tc.id(i)))
			}
			link := first.JSON[struct {
				Next string `json:"next_page_url"`
			}]().Next
			next, err := url.Parse(link)
			if err != nil || next.Query().Get("q") != "Mirror" || next.Query().Get("page") != "2" {
				t.Fatalf("invalid next link %q", link)
			}
			s.api.Get(next.RequestURI()).AssertOK().AssertJSONCount("data", 1).
				AssertJSONPath("data.0.id", float64(tc.id(size-1))).AssertJSONPath("next_page_url", nil)
		})
	}
}
