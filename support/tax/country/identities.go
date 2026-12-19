package country

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/invopop/gobl/cbc"
)

type IdentityRole string

const IdentityRegistration IdentityRole = "registration"

type GoblIdentity struct {
	Type  cbc.Code `json:"type,omitempty"`
	Key   cbc.Key  `json:"key,omitempty"`
	Scope cbc.Key  `json:"scope,omitempty"`
}

type IdentityType struct {
	Key  string       `json:"key"`
	Role IdentityRole `json:"role,omitempty"`
	Gobl GoblIdentity `json:"-"`
}

type identityDeclaration struct {
	IdentityType
	Gobl GoblIdentity `json:"gobl"`
}

const anyCountry = "*"

//go:embed identities.json
var identitiesJSON []byte

var identityTypes = loadIdentityTypes()

func loadIdentityTypes() map[string][]IdentityType {
	var declared map[string][]identityDeclaration
	if err := json.Unmarshal(identitiesJSON, &declared); err != nil {
		panic("country: identities.json: " + err.Error())
	}
	out := map[string][]IdentityType{}
	for country, types := range declared {
		for _, d := range types {
			t := d.IdentityType
			t.Gobl = d.Gobl
			out[country] = append(out[country], t)
		}
	}
	if len(out[anyCountry]) == 0 {
		panic("country: identities.json lacks the default \"*\" list")
	}
	return out
}

func IdentityTypes(country string) []IdentityType {
	if types, ok := identityTypes[strings.ToUpper(country)]; ok {
		return types
	}
	return identityTypes[anyCountry]
}

func IdentityTypesByCountry() map[string][]IdentityType { return identityTypes }

func RegistrationType(country string) (IdentityType, bool) {
	for _, t := range IdentityTypes(country) {
		if t.Role == IdentityRegistration {
			return t, true
		}
	}
	return IdentityType{}, false
}
