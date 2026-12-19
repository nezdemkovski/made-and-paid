package lang

import "testing"

func TestARegionalVariantFallsBackToItsParentBeforeEnglish(t *testing.T) {
	saved := catalogs
	t.Cleanup(func() { catalogs = saved })
	catalogs = map[Tag]map[string]string{
		"en":    {"t.till": "Cash register", "t.only": "English only"},
		"de":    {"t.till": "Kasse"},
		"de-AT": {},
	}
	if got := Tag("de-AT").T("t.till"); got != "Kasse" {
		t.Errorf("de-AT till = %q, want the shared German word", got)
	}
	catalogs["de-AT"]["t.till"] = "Kassa"
	if got := Tag("de-AT").T("t.till"); got != "Kassa" {
		t.Errorf("de-AT till = %q, want its own word", got)
	}
	if got := Tag("de-DE").T("t.till"); got != "Kasse" {
		t.Errorf("de-DE till = %q, want German, not Austrian", got)
	}
	if got := Tag("de-AT").T("t.only"); got != "English only" {
		t.Errorf("missing German text = %q, want English", got)
	}
}

func TestCountsPickTheLanguagesPluralForm(t *testing.T) {
	saved := catalogs
	t.Cleanup(func() { catalogs = saved })
	catalogs = map[Tag]map[string]string{
		"en": {"t.files_one": "{{count}} file", "t.files_other": "{{count}} files"},
		"cs": {"t.files_one": "{{count}} soubor", "t.files_few": "{{count}} soubory", "t.files_other": "{{count}} souborů"},
	}
	for _, c := range []struct {
		tag   Tag
		count int
		want  string
	}{
		{"en", 1, "1 file"}, {"en", 3, "3 files"},
		{"cs", 1, "1 soubor"}, {"cs", 3, "3 soubory"}, {"cs", 5, "5 souborů"},
	} {
		if got := c.tag.T("t.files", "count", c.count); got != c.want {
			t.Errorf("%s %d = %q, want %q", c.tag, c.count, got, c.want)
		}
	}
}
