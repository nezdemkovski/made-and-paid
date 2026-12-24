package documents

import (
	"testing"

	"go.laravel.com/numeric"

	"app/models"
)

func TestAmountsInWords(t *testing.T) {
	for _, c := range []struct {
		amount, currency string
		language         models.Language
		want             string
	}{
		{"0.307", "KWD", models.LanguageEnglish, "Zero KWD and 307/1000"},
		{"0.007", "KWD", models.LanguageCzech, "Nula KWD 7/1000"},
		{"0.4", "KWD", models.LanguageEnglish, "Zero KWD and 400/1000"},
		{"15.00", "JPY", models.LanguageEnglish, "Fifteen JPY"},
		{"999999999999.99", "CZK", models.LanguageCzech, "Devět set devadesát devět miliard devět set devadesát devět milionů devět set devadesát devět tisíc devět set devadesát devět korun českých a 99 haléřů"},
		{"1001001001.01", "EUR", models.LanguageSlovak, ""},
		{"1000000000", "CZK", models.LanguageEnglish, "One billion Czech crowns"},
		{"920.50", "CZK", models.LanguageCzech, "Devět set dvacet korun českých a 50 haléřů"},
		{"1.01", "CZK", models.LanguageCzech, "Jedna koruna česká a 1 haléř"},
		{"121.25", "USD", models.LanguageEnglish, "One hundred twenty-one USD and 25/100"},
		{"1", "CZK", models.LanguageEnglish, "One Czech crown"},
		{"12.30", "EUR", models.LanguageEnglish, "Twelve EUR and 30/100"},
		{"1.29", "EUR", models.LanguageGerman, ""},
		{"2001.00", "CZK", models.LanguageCzech, "Dva tisíce jedna korun českých"},
		{"1121000", "CZK", models.LanguageCzech, "Milion sto dvacet jeden tisíc korun českých"},
		{"0.05", "CZK", models.LanguageCzech, "Nula korun českých a 5 haléřů"},
		{"3.01", "EUR", models.LanguageCzech, "Tři EUR 1/100"},
		{"1540", "USD", models.LanguageEnglish, "One thousand five hundred forty USD"},
		{"-1500.50", "CZK", models.LanguageCzech, "Mínus tisíc pět set korun českých a 50 haléřů"},
		{"-0.05", "EUR", models.LanguageCzech, "Mínus nula EUR 5/100"},
		{"-12.30", "USD", models.LanguageEnglish, "Minus twelve USD and 30/100"},
		{"-1", "CZK", models.LanguageEnglish, "Minus one Czech crown"},
		{"-2000000000", "CZK", models.LanguageCzech, "Mínus dvě miliardy korun českých"},
		{"-1.29", "EUR", models.LanguageGerman, ""},
	} {
		if got := AmountInWords(numeric.MustParse(c.amount), c.currency, c.language); got != c.want {
			t.Errorf("%s %s: got %q, want %q", c.amount, c.currency, got, c.want)
		}
	}
}
