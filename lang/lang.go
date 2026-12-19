package lang

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

type Tag string

const English Tag = "en"

type Format struct {
	Date        string            `json:"date"`
	Group       string            `json:"group"`
	Decimal     string            `json:"decimal"`
	SymbolFirst bool              `json:"symbolFirst"`
	Symbols     map[string]string `json:"symbols"`
}

type Language struct {
	Tag           Tag     `json:"tag"`
	Parent        Tag     `json:"parent,omitempty"`
	Name          string  `json:"name"`
	Endonym       string  `json:"endonym"`
	Country       string  `json:"country"`
	Intl          string  `json:"intl"`
	Interface     bool    `json:"interface,omitempty"`
	Documents     bool    `json:"documents,omitempty"`
	Communication bool    `json:"communication,omitempty"`
	Landing       string  `json:"landing,omitempty"`
	Format        *Format `json:"format,omitempty"`
}

//go:embed languages.json */*.json
var files embed.FS

var (
	languages []Language
	catalogs  = map[Tag]map[string]string{}
)

func init() {
	data, err := files.ReadFile("languages.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &languages); err != nil {
		panic(fmt.Errorf("lang: languages.json: %w", err))
	}
	for _, l := range languages {
		if l.Parent != "" {
			if _, ok := Lookup(l.Parent); !ok {
				panic(fmt.Errorf("lang: %s has unknown parent %s", l.Tag, l.Parent))
			}
		}
		if l.Format == nil && l.Parent == "" {
			panic(fmt.Errorf("lang: %s has no format", l.Tag))
		}
	}
	matches, err := fs.Glob(files, "*/*.json")
	if err != nil {
		panic(err)
	}
	for _, name := range matches {
		tag := Tag(path.Dir(name))
		if _, ok := Lookup(tag); !ok {
			panic(fmt.Errorf("lang: catalog %s belongs to no language", name))
		}
		data, err := files.ReadFile(name)
		if err != nil {
			panic(err)
		}
		var messages map[string]any
		if err := json.Unmarshal(data, &messages); err != nil {
			panic(fmt.Errorf("lang: %s: %w", name, err))
		}
		if catalogs[tag] == nil {
			catalogs[tag] = map[string]string{}
		}
		flatten(catalogs[tag], strings.TrimSuffix(path.Base(name), ".json"), messages)
	}
}

func flatten(into map[string]string, prefix string, messages map[string]any) {
	for key, value := range messages {
		switch v := value.(type) {
		case string:
			into[prefix+"."+key] = v
		case map[string]any:
			flatten(into, prefix+"."+key, v)
		default:
			panic(fmt.Errorf("lang: %s.%s is neither text nor a group", prefix, key))
		}
	}
}

func All() []Language { return slices.Clone(languages) }

func Lookup(tag Tag) (Language, bool) {
	for _, l := range languages {
		if l.Tag == tag {
			return l, true
		}
	}
	return Language{}, false
}

func tags(keep func(Language) bool) []Tag {
	var out []Tag
	for _, l := range languages {
		if keep(l) {
			out = append(out, l.Tag)
		}
	}
	return out
}

func Interface() []Tag { return tags(func(l Language) bool { return l.Interface }) }

func Documents() []Tag { return tags(func(l Language) bool { return l.Documents }) }

func Communication() []Tag { return tags(func(l Language) bool { return l.Communication }) }

var namespaces = map[string]func(Language) bool{
	"calendar":      func(l Language) bool { return l.Communication },
	"documents":     func(l Language) bool { return l.Documents },
	"emails":        func(l Language) bool { return l.Documents },
	"exports":       func(l Language) bool { return l.Communication },
	"feeds":         func(l Language) bool { return l.Communication },
	"mails":         func(l Language) bool { return l.Communication },
	"notifications": func(l Language) bool { return l.Communication },
}

func Landing() []Language {
	var out []Language
	for _, l := range languages {
		if l.Landing != "" {
			out = append(out, l)
		}
	}
	return out
}

func (t Tag) Chain() []Tag {
	chain := []Tag{}
	for current := t; current != ""; {
		l, ok := Lookup(current)
		if !ok {
			break
		}
		chain = append(chain, current)
		current = l.Parent
	}
	if !slices.Contains(chain, English) {
		chain = append(chain, English)
	}
	return chain
}

func (t Tag) Base() Tag {
	base, _, _ := strings.Cut(string(t), "-")
	return Tag(base)
}

func (t Tag) Language() Language {
	for _, tag := range t.Chain() {
		if l, ok := Lookup(tag); ok {
			return l
		}
	}
	l, _ := Lookup(English)
	return l
}

func (t Tag) Format() Format {
	for _, tag := range t.Chain() {
		if l, ok := Lookup(tag); ok && l.Format != nil {
			return *l.Format
		}
	}
	return Format{}
}

func Match(tag string, among []Tag) (Tag, bool) {
	for _, t := range among {
		if strings.EqualFold(string(t), tag) {
			return t, true
		}
	}
	base, _, _ := strings.Cut(tag, "-")
	for _, t := range among {
		if strings.EqualFold(string(t.Base()), base) {
			return t, true
		}
	}
	return "", false
}
