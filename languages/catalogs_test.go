package languages

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const frameworkMessages = "framework"

var namespaces = map[string]func(Language) bool{
	frameworkMessages: func(l Language) bool { return l.Interface || hasChild(l.Tag) },
	"validation":      func(l Language) bool { return l.Interface || hasChild(l.Tag) },
	"errors":          func(l Language) bool { return l.Interface || hasChild(l.Tag) },
	"calendar":        func(l Language) bool { return l.Communication },
	"documents":       func(l Language) bool { return l.Documents },
	"emails":          func(l Language) bool { return l.Documents },
	"identities":      func(l Language) bool { return l.Documents || l.Communication },
	"exports":         func(l Language) bool { return l.Communication },
	"feeds":           func(l Language) bool { return l.Communication },
	"mails":           func(l Language) bool { return l.Communication },
	"notifications":   func(l Language) bool { return l.Communication },
}

var plurals = regexp.MustCompile(`_(zero|one|two|few|many|other)$`)

var contexts = regexp.MustCompile(`_[A-Z]{2}$`)

var variants = regexp.MustCompile(`_([A-Z]{2}|[a-z]+)$`)

var (
	serverPlaceholder    = regexp.MustCompile(`:(\w+)`)
	interfacePlaceholder = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)
)

func readFlat(t *testing.T, dir string) map[Tag]map[string]map[string]string {
	t.Helper()
	tree := map[Tag]map[string]map[string]string{}
	names, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var messages map[string]any
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		tag := Tag(strings.TrimSuffix(filepath.Base(name), ".json"))
		tree[tag] = map[string]map[string]string{}
		for key, value := range messages {
			ns, _, namespaced := strings.Cut(key, ".")
			if !namespaced || strings.Contains(ns, " ") {
				ns = frameworkMessages
			}
			if tree[tag][ns] == nil {
				tree[tag][ns] = map[string]string{}
			}
			switch v := value.(type) {
			case string:
				tree[tag][ns][key] = v
			case map[string]any:
				for form, text := range v {
					tree[tag][ns][key+"_"+form], _ = text.(string)
				}
			default:
				t.Errorf("%s: %s is neither text nor plural forms", name, key)
			}
		}
	}
	return tree
}

func flatten(into map[string]string, prefix string, messages map[string]any) {
	for key, value := range messages {
		switch v := value.(type) {
		case string:
			into[prefix+"."+key] = v
		case map[string]any:
			flatten(into, prefix+"."+key, v)
		}
	}
}

func readTree(t *testing.T, dir string) map[Tag]map[string]map[string]string {
	t.Helper()
	tree := map[Tag]map[string]map[string]string{}
	folders, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		if !folder.IsDir() {
			continue
		}
		names, _ := filepath.Glob(filepath.Join(dir, folder.Name(), "*.json"))
		for _, name := range names {
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			var messages map[string]any
			if err := json.Unmarshal(data, &messages); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			ns := strings.TrimSuffix(filepath.Base(name), ".json")
			flat := map[string]string{}
			flatten(flat, ns, messages)
			if tree[Tag(folder.Name())] == nil {
				tree[Tag(folder.Name())] = map[string]map[string]string{}
			}
			tree[Tag(folder.Name())][ns] = flat
		}
	}
	return tree
}

func placeholders(placeholder *regexp.Regexp, message string) []string {
	var names []string
	for _, match := range placeholder.FindAllStringSubmatch(message, -1) {
		names = append(names, match[1])
	}
	for _, match := range regexp.MustCompile(`</?(\w+)>`).FindAllStringSubmatch(message, -1) {
		names = append(names, "<"+match[1]+">")
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func checkTree(t *testing.T, dir string, tree map[Tag]map[string]map[string]string, placeholder *regexp.Regexp, required func(l Language, ns, key string) bool) {
	english := tree[English]
	if len(english) == 0 {
		t.Fatalf("%s has no English catalogs", dir)
	}
	known := func(ns, key string) (string, bool) {
		if message, ok := english[ns][key]; ok {
			return message, true
		}
		for _, base := range []string{plurals.ReplaceAllString(key, ""), variants.ReplaceAllString(key, "")} {
			for _, form := range []string{"", "_other"} {
				if message, ok := english[ns][base+form]; ok {
					return message, true
				}
			}
		}
		return "", false
	}
	for tag, namespaces := range tree {
		if _, ok := Lookup(tag); !ok {
			t.Errorf("%s/%s belongs to no language in languages.json", dir, tag)
		}
		if tag == English {
			continue
		}
		for ns, messages := range namespaces {
			for key, message := range messages {
				source, ok := known(ns, key)
				if !ok {
					t.Errorf("%s/%s/%s.json has %q, which English does not", dir, tag, ns, key)
					continue
				}
				if !slices.Equal(placeholders(placeholder, message), placeholders(placeholder, source)) {
					t.Errorf("%s/%s/%s.json %q uses %v; English uses %v", dir, tag, ns, key, placeholders(placeholder, message), placeholders(placeholder, source))
				}
			}
		}
	}
	for _, l := range languages {
		if l.Parent != "" {
			continue
		}
		if l.Tag == English {
			continue
		}
		own := tree[l.Tag]
		for ns, messages := range english {
			if !required(l, ns, "") {
				continue
			}
			translated, ok := own[ns]
			if !ok {
				t.Errorf("%s/%s lacks %s.json", dir, l.Tag, ns)
				continue
			}
			for key := range messages {
				if contexts.MatchString(key) || !required(l, ns, key) {
					continue
				}
				base := plurals.ReplaceAllString(key, "")
				if _, ok := translated[key]; ok {
					continue
				}
				if base != key {
					if _, ok := translated[base+"_other"]; ok {
						continue
					}
				}
				t.Errorf("%s/%s/%s.json lacks %q", dir, l.Tag, ns, key)
			}
		}
	}
}

func TestServerCatalogsMatchEnglish(t *testing.T) {
	checkTree(t, "../lang", readFlat(t, "../lang"), serverPlaceholder, func(l Language, ns, _ string) bool {
		needs, ok := namespaces[ns]
		if !ok {
			t.Errorf("lang has %s keys, which have no purpose in namespaces", ns)
			return false
		}
		return needs(l)
	})
}

func TestInterfaceCatalogsMatchEnglish(t *testing.T) {
	dir := "../resources/js/i18n/locales"
	checkTree(t, dir, readTree(t, dir), interfacePlaceholder, func(l Language, ns, key string) bool {
		if l.Interface || hasChild(l.Tag) {
			return true
		}
		return l.Documents && ns == "printouts" && (key == "" || strings.HasPrefix(key, "printouts.document."))
	})
}

func hasChild(tag Tag) bool {
	for _, l := range languages {
		if l.Parent == tag {
			return true
		}
	}
	return false
}
