package ares

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/httpclient"

	"app/models"
	"app/support/registries"
	"app/support/tax/country"
)

const (
	baseURL     = "https://ares.gov.cz/ekonomicke-subjekty-v-be/rest/ekonomicke-subjekty"
	timeout     = 8 * time.Second
	maxResults  = 10
	HomeCountry = string(l10n.CZ)
)

var icoPattern = regexp.MustCompile(`^\d{6,8}$`)

type Registry struct{}

var _ registries.Registry = Registry{}

type subject struct {
	LegalForm     *string `json:"pravniForma"`
	ICO           string  `json:"ico"`
	ObchodniJmeno string  `json:"obchodniJmeno"`
	DIC           *string `json:"dic"`
	Sidlo         address `json:"sidlo"`
}

type address struct {
	NazevObce              string `json:"nazevObce"`
	NazevCastiObce         string `json:"nazevCastiObce"`
	NazevUlice             string `json:"nazevUlice"`
	CisloDomovni           int    `json:"cisloDomovni"`
	CisloOrientacni        int    `json:"cisloOrientacni"`
	CisloOrientacniPismeno string `json:"cisloOrientacniPismeno"`
	PSC                    int    `json:"psc"`
	KodStatu               string `json:"kodStatu"`
}

type found struct {
	EkonomickeSubjekty []subject `json:"ekonomickeSubjekty"`
}

func ico(value string) (string, bool) {
	clean := strings.ReplaceAll(value, " ", "")
	if !icoPattern.MatchString(clean) {
		return "", false
	}
	return fmt.Sprintf("%08s", clean), true
}

func identities(countryCode, code string) models.Identities {
	t, ok := country.RegistrationType(countryCode)
	if !ok || code == "" {
		return models.Identities{}
	}
	return models.Identities{{Type: t.Key, Code: code}}
}

func client() *httpclient.Client {
	return httpclient.Timeout(timeout).AcceptJSON()
}

func (Registry) Search(ctx context.Context, query string) ([]registries.RegistrySuggestion, error) {
	if len([]rune(query)) < 2 {
		return []registries.RegistrySuggestion{}, nil
	}
	body := map[string]any{"obchodniJmeno": query, "pocet": maxResults}
	if number, ok := ico(query); ok {
		body = map[string]any{"ico": []string{number}, "pocet": maxResults}
	}
	res, err := client().JSON(body).Post(ctx, baseURL+"/vyhledat")
	if err != nil {
		return nil, registries.ErrUnavailable
	}
	if res.Status == http.StatusBadRequest || res.Status == http.StatusNotFound {
		return []registries.RegistrySuggestion{}, nil
	}
	if !res.Successful() {
		return nil, registries.ErrUnavailable
	}
	data, err := res.JSON[found]()
	if err != nil {
		return nil, registries.ErrUnavailable
	}
	suggestions := make([]registries.RegistrySuggestion, 0, len(data.EkonomickeSubjekty))
	for _, s := range data.EkonomickeSubjekty {
		a := s.Sidlo.parts()
		suggestions = append(suggestions, registries.RegistrySuggestion{Name: s.ObchodniJmeno, Registration: s.ICO, Address: a.line()})
	}
	return suggestions, nil
}

func (Registry) Lookup(ctx context.Context, registration string) (registries.RegistryCompany, error) {
	number, ok := ico(registration)
	if !ok {
		return registries.RegistryCompany{}, registries.ErrInvalidID
	}
	res, err := client().Get(ctx, baseURL+"/"+number)
	if err != nil {
		return registries.RegistryCompany{}, registries.ErrUnavailable
	}
	if res.Status == http.StatusNotFound {
		return registries.RegistryCompany{}, registries.ErrNotFound
	}
	if !res.Successful() {
		return registries.RegistryCompany{}, registries.ErrUnavailable
	}
	s, err := res.JSON[subject]()
	if err != nil {
		return registries.RegistryCompany{}, registries.ErrUnavailable
	}
	a := s.Sidlo.parts()
	country := s.Sidlo.KodStatu
	if country == "" {
		country = HomeCountry
	}
	return registries.RegistryCompany{
		LegalForm:  s.LegalForm,
		Name:       s.ObchodniJmeno,
		Street:     a.street,
		City:       a.city,
		Zip:        a.zip,
		Country:    country,
		Identities: identities(country, s.ICO),
		VatNo:      s.DIC,

		VatPayer: s.DIC != nil && *s.DIC != "",
	}, nil
}

type parts struct {
	street, city, zip *string
}

func (p parts) line() string {
	var place []string
	for _, v := range []*string{p.zip, p.city} {
		if v != nil {
			place = append(place, *v)
		}
	}
	var line []string
	if p.street != nil {
		line = append(line, *p.street)
	}
	if len(place) > 0 {
		line = append(line, strings.Join(place, " "))
	}
	return strings.Join(line, ", ")
}

func (a address) parts() parts {
	var house []string
	if a.CisloDomovni != 0 {
		house = append(house, strconv.Itoa(a.CisloDomovni))
	}
	if a.CisloOrientacni != 0 {
		house = append(house, strconv.Itoa(a.CisloOrientacni)+a.CisloOrientacniPismeno)
	}
	streetName := firstOf(a.NazevUlice, a.NazevCastiObce, a.NazevObce)
	street := strings.TrimSpace(streetName + " " + strings.Join(house, "/"))

	city := a.NazevObce
	if a.NazevObce != "" && a.NazevCastiObce != "" && a.NazevCastiObce != a.NazevObce {
		city = a.NazevObce + " - " + a.NazevCastiObce
	}
	zip := ""
	if a.PSC != 0 {
		zip = strconv.Itoa(a.PSC)
		if len(zip) == 5 {
			zip = zip[:3] + " " + zip[3:]
		}
	}
	return parts{street: optional(street), city: optional(city), zip: optional(zip)}
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
