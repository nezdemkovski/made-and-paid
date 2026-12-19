package models

import "strings"

type Identity struct {
	Type string `json:"type"`
	Code string `json:"code"`
}

type Identities []Identity

func (ids Identities) Code(kind string) string {
	for _, id := range ids {
		if id.Type == kind {
			return id.Code
		}
	}
	return ""
}

func (ids Identities) Clean() Identities {
	out := Identities{}
	for _, id := range ids {
		if code := strings.TrimSpace(id.Code); code != "" && id.Type != "" {
			out = append(out, Identity{Type: id.Type, Code: code})
		}
	}
	return out
}
