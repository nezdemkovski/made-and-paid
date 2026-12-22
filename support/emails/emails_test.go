package emails

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
)

func TestPresetKnowsSeznamsServerForItsDomains(t *testing.T) {
	p := PresetFor("Faktury@Email.cz")
	if *p.SmtpHost != "smtp.seznam.cz" || *p.SmtpPort != 465 || !p.SmtpSecure || *p.SmtpUser != "faktury@email.cz" {
		t.Errorf("preset %+v", p)
	}
	if p := PresetFor("me@icloud.com"); *p.SmtpHost != "smtp.mail.me.com" || *p.SmtpPort != 587 || p.SmtpSecure {
		t.Errorf("iCloud preset %+v", p)
	}
}

func TestPresetGuessesTheServerOfAnOwnDomain(t *testing.T) {
	p := PresetFor("info@vasefirma.cz")
	if *p.SmtpHost != "smtp.vasefirma.cz" || *p.SmtpUser != "info@vasefirma.cz" {
		t.Errorf("preset %+v", p)
	}
}

func TestPresetOfAValueWithoutADomainIsEmpty(t *testing.T) {
	for _, v := range []string{"", "faktury", "faktury@"} {
		if p := PresetFor(v); p.SmtpHost != nil || p.SmtpPort != nil || p.SmtpUser != nil || !p.SmtpSecure {
			t.Errorf("%q: preset %+v", v, p)
		}
	}
}

func TestAddressesAreSplitByCommasSemicolonsAndSpaces(t *testing.T) {
	got, err := ParseAddresses(" a@b.cz, c@d.cz;e@f.cz ", 3)
	if err != nil || !reflect.DeepEqual(got, []string{"a@b.cz", "c@d.cz", "e@f.cz"}) {
		t.Errorf("parsed %v, %v", got, err)
	}
	if got, err := ParseAddresses("  ", 3); err != nil || len(got) != 0 {
		t.Errorf("empty parsed %v, %v", got, err)
	}
	if _, err := ParseAddresses("a@b.cz c@d.cz", 1); !errors.Is(err, ErrTooManyAddresses) {
		t.Errorf("two of one: %v", err)
	}
	var invalid *InvalidAddressError
	if _, err := ParseAddresses("a@b.cz neplatny-email", 3); !errors.As(err, &invalid) || invalid.Address != "neplatny-email" {
		t.Errorf("invalid: %v", err)
	}
}

func TestPlaceholdersAreFilledAndUnknownOnesKept(t *testing.T) {
	got := Fill("Faktura #no# (#payment_reference#) #link# #foo# #due#", map[string]string{"no": "2026-0001", "payment_reference": "", "link": "https://x/p/t/1"})
	if got != "Faktura 2026-0001 () https://x/p/t/1 #foo# #due#" {
		t.Errorf("filled %q", got)
	}
}

func TestDefaultTemplatesAreInTheDocumentsLanguageWithTheAccountsName(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	cz := DefaultTemplate(ctx, models.EmailThankYou, models.LanguageCzech, "Moje firma")
	en := DefaultTemplate(ctx, models.EmailThankYou, models.LanguageEnglish, "Moje firma")
	if cz.Subject != "[Zaplacena] Faktura č. #no#" || en.Subject != "[Paid] Invoice No. #no#" {
		t.Errorf("subjects %q, %q", cz.Subject, en.Subject)
	}
	if want := "Dobrý den,\n\nplatba za fakturu č. #no# dorazila. Děkujeme!\n\n#link#\n\nMoje firma"; cz.Body != want {
		t.Errorf("body %q", cz.Body)
	}
	for _, l := range models.Languages {
		for _, k := range models.EmailKinds {
			if d := DefaultTemplate(ctx, k, l, "X"); strings.HasPrefix(d.Subject, "emails.") || !strings.HasSuffix(d.Body, "\nX") {
				t.Errorf("%s %s has no default", l, k)
			}
		}
	}
}

func TestTheSendingWindowHoldsAnEmailUntilItOpens(t *testing.T) {
	prague, _ := time.LoadLocation("Europe/Prague")
	w := Window{Enabled: true, Since: "06:00", Until: "22:00"}
	at := func(s string) time.Time {
		v, _ := time.ParseInLocation("2006-01-02 15:04", s, prague)
		return v
	}
	cases := []struct{ now, want string }{
		{"2026-12-03 12:00", "2026-12-03 12:00"},
		{"2026-12-03 05:10", "2026-12-03 06:00"},
		{"2026-12-03 22:00", "2026-12-04 06:00"},
		{"2026-03-28 23:30", "2026-03-29 06:00"},
	}
	for _, c := range cases {
		if got := NextSendTime(w, at(c.now).UTC(), prague); !got.Equal(at(c.want)) {
			t.Errorf("at %s: %s, want %s", c.now, got.In(prague), c.want)
		}
	}
	if now := at("2026-12-03 23:00"); !NextSendTime(Window{Since: "06:00", Until: "22:00"}, now, prague).Equal(now) {
		t.Error("a disabled window holds the email")
	}
}

func TestOnlyHalfHoursAreSendingTimes(t *testing.T) {
	for v, want := range map[string]bool{"06:00": true, "23:30": true, "6:00": false, "24:00": false, "08:15": false} {
		if regexp.MustCompile(HalfHourPattern).MatchString(v) != want {
			t.Errorf("%q", v)
		}
	}
}

func TestMissingAndUnknownLanguagesUseTheEnglishMessage(t *testing.T) {
	t.Parallel()
	ctx := languagestest.Context(t, models.LanguageCzech.Tag())
	for _, language := range []models.Language{"", "fr"} {
		if DefaultTemplate(ctx, models.EmailInvoice, language, "Company") != DefaultTemplate(ctx, models.EmailInvoice, models.LanguageEnglish, "Company") {
			t.Errorf("unexpected invoice message for %q", language)
		}
	}
}
