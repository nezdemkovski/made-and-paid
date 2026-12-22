package feature_test

import (
	"encoding/json"
	"encoding/xml"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/languages"
	"app/tests"
)

const searchOrigin = "https://billing.example"

func TestPublicPagesLinkToTheirTranslationsBeforeJavaScriptRuns(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LANDING_ENABLED": "true", "APP_URL": searchOrigin})).WithoutRedirects()
	title := regexp.MustCompile(`<title[^>]*>([^<]+)</title>`)

	for _, page := range []struct{ path, lang, image string }{{"/", "en", "en"}, {"/cs", "cs", "cs"}, {"/de", "de-DE", "de"}} {
		response := client.Get(searchOrigin + page.path + "?utm_source=search").AssertOK().
			AssertSeeHTML(`<html lang="` + page.lang + `"`).
			AssertSeeHTML(`rel="canonical" href="` + searchOrigin + page.path + `"`).
			AssertSeeHTML(`rel="alternate" href="` + searchOrigin + "/" + `" hreflang="en"`).
			AssertSeeHTML(`rel="alternate" href="` + searchOrigin + "/cs" + `" hreflang="cs"`).
			AssertSeeHTML(`rel="alternate" href="` + searchOrigin + "/de" + `" hreflang="de"`).
			AssertSeeHTML(`rel="alternate" href="` + searchOrigin + "/" + `" hreflang="x-default"`)
		image := searchOrigin + "/social/" + page.image + ".png"
		response.AssertSeeHTML(`property="og:image" content="` + image + `"`).AssertSeeHTML(`name="twitter:image" content="` + image + `"`).AssertSeeHTML(`name="twitter:card" content="summary_large_image"`).AssertSeeHTML("<summary").AssertSeeHTML("ISDOC")
		if page.path == "/cs" {
			response.AssertSeeHTML(`property="og:locale" content="cs_CZ"`).AssertSeeHTML(`property="og:locale:alternate" content="en_GB"`)
			match := title.FindStringSubmatch(response.Body)
			if match == nil || !strings.Contains(strings.ToLower(match[1]), "faktur") {
				t.Fatalf("expected Czech invoicing title, got %q", match)
			}
		}
		if page.path == "/de" {
			response.AssertSeeHTML(`property="og:locale" content="de_DE"`).AssertSeeHTML(`property="og:locale:alternate" content="en_GB"`)
			match := title.FindStringSubmatch(response.Body)
			if match == nil || !strings.Contains(strings.ToLower(match[1]), "rechnung") {
				t.Fatalf("expected German invoicing title, got %q", match)
			}
		}
		scripts := regexp.MustCompile(`(?s)<script[^>]*type="application/ld\+json"[^>]*>(.*?)</script>`).FindAllStringSubmatch(response.Body, -1)
		names := map[string]string{}
		for _, script := range scripts {
			var item struct {
				Type string `json:"@type"`
				Name string `json:"name"`
			}
			if err := json.Unmarshal([]byte(script[1]), &item); err != nil {
				t.Fatal(err)
			}
			names[item.Type] = item.Name
		}
		for _, kind := range []string{"SoftwareApplication", "Organization", "WebSite"} {
			if names[kind] != "Made & Paid" {
				t.Errorf("unexpected %s name: %q", kind, names[kind])
			}
		}
	}
}

func TestRobotsDirectsCrawlersToOnlyPublicLandingPages(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LANDING_ENABLED": "true", "APP_URL": searchOrigin})).WithoutRedirects()
	client.Get("/robots.txt").AssertOK().AssertHeaderContains("Content-Type", "text/plain").
		AssertSee("Sitemap: " + searchOrigin + "/sitemap.xml")
	response := client.Get("/sitemap.xml").AssertOK().AssertHeaderContains("Content-Type", "application/xml")
	var index struct {
		XMLName   xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		Locations []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal([]byte(response.Body), &index); err != nil {
		t.Fatal(err)
	}
	var expected []string
	for _, l := range languages.Landing() {
		expected = append(expected, searchOrigin+l.Landing)
	}
	slices.Sort(expected)
	slices.Sort(index.Locations)
	if !slices.Equal(index.Locations, expected) {
		t.Fatalf("sitemap URLs = %v, want %v", index.Locations, expected)
	}
}
