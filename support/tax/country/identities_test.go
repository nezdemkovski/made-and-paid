package country

import (
	"encoding/json"
	"os"
	"testing"

	"app/languages"
	"app/languages/languagestest"
)

func TestEveryDeclaredIdentityHasALabel(t *testing.T) {
	english := languagestest.Context(t, languages.English)
	data, err := os.ReadFile("../../../resources/js/i18n/locales/en/common.json")
	if err != nil {
		t.Fatal(err)
	}
	var common struct {
		Identities map[string]string `json:"identities"`
	}
	if err := json.Unmarshal(data, &common); err != nil {
		t.Fatal(err)
	}
	for code, types := range IdentityTypesByCountry() {
		for _, kind := range types {
			if !languages.Has(english, "identities."+kind.Key) {
				t.Errorf("%s identity %s has no label in lang/en.json", code, kind.Key)
			}
			if common.Identities[kind.Key] == "" {
				t.Errorf("%s identity %s has no label in the interface's common.json", code, kind.Key)
			}
		}
	}
}

func TestACountryWithoutDeclaredIdentitiesGetsARegistrationNumber(t *testing.T) {
	if kind, ok := RegistrationType("PT"); !ok || kind.Key != "registration" {
		t.Fatalf("PT registration = %+v, %v", kind, ok)
	}
	if kind, _ := RegistrationType("cz"); kind.Key != "cz-ico" || kind.Gobl.Type != "ICO" {
		t.Fatalf("CZ registration = %+v", kind)
	}
}

func TestAnIdentityMapsToAGoblTypeOrAKeyAndScope(t *testing.T) {
	var declared []identityDeclaration
	if err := json.Unmarshal([]byte(`[{"key": "a", "gobl": {"type": "ICO"}}, {"key": "b", "gobl": {"key": "de-tax-number", "scope": "tax"}}, {"key": "c"}]`), &declared); err != nil {
		t.Fatal(err)
	}
	want := []GoblIdentity{{Type: "ICO"}, {Key: "de-tax-number", Scope: "tax"}, {}}
	for i, d := range declared {
		if d.Gobl != want[i] {
			t.Errorf("%s maps to %+v", d.Key, d.Gobl)
		}
	}
}
