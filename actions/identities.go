package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/support/tax/country"
)

func registrationKey(countryCode string) string {
	t, _ := country.RegistrationType(countryCode)
	return t.Key
}

var registrationKeys = func() map[string]bool {
	keys := map[string]bool{}
	for _, types := range country.IdentityTypesByCountry() {
		for _, t := range types {
			if t.Role == country.IdentityRegistration {
				keys[t.Key] = true
			}
		}
	}
	return keys
}()

func RegistrationCode(ids models.Identities) string {
	for _, id := range ids {
		if registrationKeys[id.Type] {
			return id.Code
		}
	}
	return ""
}

func withoutSpacesIn(s string) string {
	return strings.Join(strings.Fields(s), "")
}

func NormalizedIdentities(countryCode string, ids models.Identities) models.Identities {
	key := registrationKey(countryCode)
	out := ids.Clean()
	for i := range out {
		if out[i].Type == key {
			out[i].Code = withoutSpacesIn(out[i].Code)
		}
	}
	return out
}

func retypedIdentities(from, to string, ids models.Identities) models.Identities {
	out := models.Identities{}
	for _, id := range ids.Clean() {
		kind, ok := country.RetypedIdentity(from, to, id.Type)
		if ok && out.Code(kind) == "" {
			out = append(out, models.Identity{Type: kind, Code: id.Code})
		}
	}
	return NormalizedIdentities(to, out)
}

func movedIdentities(ctx context.Context, from, to string, ids models.Identities) (models.Identities, error) {
	var failed validation.Errors
	for i, id := range ids {
		if strings.TrimSpace(id.Code) == "" {
			continue
		}
		if _, ok := country.RetypedIdentity(from, to, id.Type); !ok {
			failed = append(failed, validation.FieldError{Field: fmt.Sprintf("identities.%d.type", i), Messages: []string{lang.Get(ctx, "validation.identity_type")}})
		}
	}
	if len(failed) > 0 {
		return nil, &web.InputError{Fields: failed}
	}
	return retypedIdentities(from, to, ids), nil
}

func WithRegistration(countryCode string, ids models.Identities, code string) models.Identities {
	key := registrationKey(countryCode)
	if key == "" {
		return NormalizedIdentities(countryCode, ids)
	}
	out := slices.DeleteFunc(slices.Clone(ids), func(id models.Identity) bool { return id.Type == key })
	out = append(models.Identities{{Type: key, Code: code}}, out...)
	return NormalizedIdentities(countryCode, out)
}

func registrationMatch(countryCode, code string) (models.Identities, bool) {
	key := registrationKey(countryCode)
	code = withoutSpacesIn(code)
	if key == "" || code == "" {
		return nil, false
	}
	return models.Identities{{Type: key, Code: code}}, true
}

func checkIdentities(ctx context.Context, countryCode string, ids models.Identities) error {
	declared := country.IdentityTypes(countryCode)
	var failed validation.Errors
	seen := map[string]bool{}
	for i, id := range ids {
		field := fmt.Sprintf("identities.%d.type", i)
		switch {
		case !slices.ContainsFunc(declared, func(t country.IdentityType) bool { return t.Key == id.Type }):
			failed = append(failed, validation.FieldError{Field: field, Messages: []string{lang.Get(ctx, "validation.identity_type")}})
		case seen[id.Type] && strings.TrimSpace(id.Code) != "":
			failed = append(failed, validation.FieldError{Field: field, Messages: []string{lang.Get(ctx, "validation.identity_once")}})
		}
		if strings.TrimSpace(id.Code) != "" {
			seen[id.Type] = true
		}
		if len(id.Code) > 255 {
			failed = append(failed, validation.FieldError{Field: fmt.Sprintf("identities.%d.code", i), Messages: []string{lang.Get(ctx, "validation.identity_length")}})
		}
	}
	if len(failed) > 0 {
		return &web.InputError{Fields: failed}
	}
	return nil
}

func registrationIndex(countryCode string, ids models.Identities) int {
	key := registrationKey(countryCode)
	return slices.IndexFunc(ids, func(id models.Identity) bool { return id.Type == key && strings.TrimSpace(id.Code) != "" })
}

func otherIdentities(ids models.Identities) models.Identities {
	return slices.DeleteFunc(ids.Clean(), func(id models.Identity) bool { return registrationKeys[id.Type] })
}

func formatIdentities(ids models.Identities) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, id.Type+"="+id.Code)
	}
	return strings.Join(parts, ";")
}

func parseIdentities(s string) (models.Identities, bool) {
	out := models.Identities{}
	for part := range strings.SplitSeq(s, ";") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		kind, code, ok := strings.Cut(part, "=")
		if !ok {
			return nil, false
		}
		out = append(out, models.Identity{Type: strings.TrimSpace(kind), Code: strings.TrimSpace(code)})
	}
	return out, true
}

func receivedIdentities(countryCode string, registration *string) models.Identities {
	if registration == nil {
		return models.Identities{}
	}
	return WithRegistration(countryCode, nil, *registration)
}
