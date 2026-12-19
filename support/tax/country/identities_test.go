package country

import (
	"encoding/json"
	"os"
	"testing"

	"app/lang"
)

func TestEveryDeclaredIdentityHasALabel(t *testing.T) {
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
			if !lang.English.Has("identities." + kind.Key) {
				t.Errorf("%s identity %s has no label in lang/en/identities.json", code, kind.Key)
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
