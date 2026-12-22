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
	"app/languages"
	"app/resources"
	"app/services"
)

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

type Link struct {
	Tag  languages.Tag
	Name string
	Path string
}

type Page struct {
	Name       string                   `json:"-"`
	Path       string                   `json:"-"`
	Language   languages.Tag            `json:"language"`
	Interface  languages.Tag            `json:"-"`
	Alternates map[languages.Tag]string `json:"alternates"`
	Content    content                  `json:"-"`
	Links      []Link                   `json:"-"`
	locale     string
	alternate  string
}

var catalog = pages()

func Pages() []Page { return catalog }

func pages() []Page {
	landing := languages.Landing()
	links := make([]Link, 0, len(landing))
	alternates := make(map[languages.Tag]string, len(landing))
	for _, l := range landing {
		links = append(links, Link{Tag: l.Tag, Name: l.Name, Path: l.Landing})
		alternates[l.Tag] = l.Landing
	}
	out := make([]Page, 0, len(landing))
	for _, l := range landing {
		name := "home"
		if l.Landing != "/" {
			name += "." + string(l.Tag)
		}
		shown, ok := languages.Match(string(l.Tag), languages.Interface())
		if !ok {
			shown = languages.English
		}
		page := Page{Name: name, Path: l.Landing, Language: l.Tag, Interface: shown, Alternates: alternates, Links: links, locale: ogLocale(l)}
		for _, other := range landing {
			if other.Tag != l.Tag && (page.alternate == "" || other.Tag == languages.English) {
				page.alternate = ogLocale(other)
			}
		}
		data, err := resources.Landing.ReadFile("js/i18n/locales/" + string(l.Tag) + "/home.json")
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(data, &page.Content); err != nil {
			panic(err)
		}
		out = append(out, page)
	}
	return out
}

func ogLocale(l languages.Language) string { return strings.ReplaceAll(l.Intl, "-", "_") }

func (p Page) Show(r *web.Request) *web.Response {
	options := identity.Options{CanSignUp: actions.CanSignUp}
	mode, err := options.Registration(r, identity.SignUp{})
	if err != nil {
		return web.Fail(err)
	}
	if !services.From(r).LandingEnabled {
		if mode == identity.RegistrationSetup {
			return web.RedirectRoute("register")
		}
		return web.RedirectRoute("login")
	}
	open := mode != identity.RegistrationClosed
	base := strings.TrimRight(config.From(r).App.URL, "/")
	meta := head.Head{
		Title:       p.Content.Title,
		Description: p.Content.Description,
		Canonical:   head.CanonicalURL(base + p.Path),
		Type:        "website",
		SiteName:    "Made & Paid",
		Meta:        map[string]string{"og:locale": p.locale, "og:locale:alternate": p.alternate, "og:url": base + p.Path},
		TwitterCard: "summary_large_image",
		Images:      []head.Image{{URL: base + "/social/" + string(p.Language) + ".png", Alt: "Made & Paid — " + p.Content.SocialTagline, Width: 1200, Height: 630}},
	}
	inLanguage := make([]languages.Tag, 0, len(p.Links))
	for _, link := range p.Links {
		meta.Links = append(meta.Links, head.Link{Rel: "alternate", Href: base + link.Path, Hreflang: string(link.Tag)})
		inLanguage = append(inLanguage, link.Tag)
	}
	if fallback, ok := p.Alternates[languages.English]; ok {
		meta.Links = append(meta.Links, head.Link{Rel: "alternate", Href: base + fallback, Hreflang: "x-default"})
	}

	publisher := map[string]string{"@id": base + "/#organization"}
	meta.Schemas = []head.Schema{jsonld.Thing{
		"@type":               "SoftwareApplication",
		"name":                "Made & Paid",
		"applicationCategory": "BusinessApplication",
		"operatingSystem":     "Web",
		"url":                 base + p.Path,
		"description":         p.Content.Description,
		"inLanguage":          p.Language,
		"publisher":           publisher,
	}, jsonld.Thing{
		"@type": "WebSite", "@id": base + "/#website", "name": "Made & Paid", "url": base + "/", "inLanguage": inLanguage, "publisher": publisher,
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
