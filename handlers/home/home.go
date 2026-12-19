package home

import (
	"encoding/json"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/identity"
	"app/models"
	"app/resources"
)

const (
	englishPath = "/"
	czechPath   = "/cs"
	germanPath  = "/de"
)

var locales = map[models.InterfaceLanguage]struct{ og, alternate, hreflang string }{
	models.InterfaceEnglish: {"en_GB", "cs_CZ", "en"},
	models.InterfaceCzech:   {"cs_CZ", "en_GB", "cs"},
	models.InterfaceGerman:  {"de_DE", "en_GB", "de"},
}

type feature struct{ Label, Text string }
type topic struct{ Title, Text string }

type content struct {
	SocialTagline, Login, Register, Questions string
	Assistant                                 struct{ Title, Text, Access, Approval, Optional string }
	Features                                  struct {
		Title, Estimates, Contacts, Inventory, Exports, Companies, Dashboard, Currency string
		Invoices, Reports, Bank, Reminders, Inbox, Recurring                           feature
	}
	Countries struct {
		Title, Text, CZ    string
		Tax, Business, EET topic
	}
	Hosting     struct{ Title, Text, Link string }
	FAQ         map[string]struct{ Question, Answer string }
	Title       string
	Description string
	Hero        struct{ First, Second, Intro string }
}

type Page struct {
	Name     string                   `json:"-"`
	Path     string                   `json:"-"`
	Language models.InterfaceLanguage `json:"language"`
	EN       string                   `json:"en"`
	CS       string                   `json:"cs"`
	DE       string                   `json:"de-DE"`
	Content  content                  `json:"-"`
}

var catalog = []Page{
	landing("home", englishPath, models.InterfaceEnglish),
	landing("home.cs", czechPath, models.InterfaceCzech),
	landing("home.de", germanPath, models.InterfaceGerman),
}

func Pages() []Page { return catalog }

func landing(name, path string, lang models.InterfaceLanguage) Page {
	data, err := resources.Landing.ReadFile("js/i18n/locales/" + locales[lang].hreflang + "/home.json")
	if err != nil {
		panic(err)
	}
	page := Page{Name: name, Path: path, Language: lang, EN: englishPath, CS: czechPath, DE: germanPath}
	if err := json.Unmarshal(data, &page.Content); err != nil {
		panic(err)
	}
	return page
}

func (p Page) Show(r *web.Request) *web.Response {
	open, err := actions.CanSignUp(r, identity.SignUp{})
	if err != nil {
		return web.Fail(err)
	}
	base := strings.TrimRight(config.From(r).App.URL, "/")
	meta := head.Head{
		Title:       p.Content.Title,
		Description: p.Content.Description,
		Canonical:   head.CanonicalURL(base + p.Path),
		Type:        "website",
		SiteName:    "Made & Paid",
		Meta:        map[string]string{"og:locale": locales[p.Language].og, "og:locale:alternate": locales[p.Language].alternate, "og:url": base + p.Path},
		TwitterCard: "summary_large_image",
		Images:      []head.Image{{URL: base + "/social/" + locales[p.Language].hreflang + ".png", Alt: "Made & Paid — " + p.Content.SocialTagline, Width: 1200, Height: 630}},
		Links: []head.Link{
			{Rel: "alternate", Href: base + p.EN, Hreflang: "en"},
			{Rel: "alternate", Href: base + p.CS, Hreflang: "cs"},
			{Rel: "alternate", Href: base + p.DE, Hreflang: "de"},
			{Rel: "alternate", Href: base + p.EN, Hreflang: "x-default"},
		},
	}

	publisher := map[string]string{"@id": base + "/#organization"}
	meta.Schemas = []head.Schema{jsonld.Thing{
		"@type":               "SoftwareApplication",
		"name":                "Made & Paid",
		"applicationCategory": "BusinessApplication",
		"operatingSystem":     "Web",
		"url":                 base + p.Path,
		"description":         p.Content.Description,
		"inLanguage":          locales[p.Language].hreflang,
		"publisher":           publisher,
	}, jsonld.Thing{
		"@type": "WebSite", "@id": base + "/#website", "name": "Made & Paid", "url": base + "/", "inLanguage": []string{"en", "cs", "de"}, "publisher": publisher,
	}, jsonld.Thing{
		"@type": "Organization", "@id": publisher["@id"], "name": "Made & Paid", "url": base + "/", "logo": base + "/favicon.svg", "sameAs": []string{"https://github.com/nezdemkovski/made-and-paid"},
	}}
	inertia.ViewData(r, "canSignUp", open)
	head.Merge(r, meta)
	if r.Header.Get("X-Inertia") == "" {
		landing, err := p.snapshot(r, open)
		if err != nil {
			return web.Fail(err)
		}
		inertia.ViewData(r, "landing", landing)
	}
	return inertia.Render("Home", inertia.Props{"canSignUp": open, "seo": p})
}
