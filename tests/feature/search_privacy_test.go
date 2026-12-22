package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/languages"
	"app/models"
	"app/tests"
)

func TestSearchEnginesCanIndexTheLandingPagesButNotAccountScreens(t *testing.T) {
	guest := tests.New(t, laraveltest.Env(map[string]string{"LANDING_ENABLED": "true"}))
	user := guest.Create(factories.User)
	memberOf(guest, user, models.RoleOwner, "Test")
	client := guest.ActingAs(&user)
	paths := []string{"/robots.txt", "/sitemap.xml"}
	for _, l := range languages.Landing() {
		paths = append(paths, l.Landing)
	}
	for _, path := range paths {
		guest.Get(path).AssertOK().AssertHeaderMissing("X-Robots-Tag")
	}
	guest.Get("/login").AssertOK().AssertHeader("X-Robots-Tag", "noindex, nofollow")
	client.Get("/dashboard").AssertOK().AssertHeader("X-Robots-Tag", "noindex, nofollow")
}

func TestSearchEnginesAreExcludedFromSharedInvoicesAndTheirDownloads(t *testing.T) {
	guest := tests.New(t, laraveltest.FakeDisk())
	user := guest.Create(factories.User)
	memberOf(guest, user, models.RoleOwner, "Moje firma")
	client := guest.ActingAs(&user)
	inv := issue(t, client, invoiceForm(asseco(t, client).ID, nil))
	path := "/invoices/" + itoa(inv.ID)
	attach(client, path+"/attachments", "podklady.pdf", pdf)
	file := attachmentsOf(client, path, "invoice")[0]
	url := "/public/invoices/" + tokenOf(t, client, inv.ID)
	httpclienttest.New(client).Respond(gotenbergConvert, httpclienttest.Text("%PDF-1.7 public"))
	for _, suffix := range []string{"", "/html", "/pdf", "/files/" + itoa(file.ID)} {
		guest.Get(url+suffix).AssertOK().AssertHeader("X-Robots-Tag", "noindex, nofollow")
	}
}
