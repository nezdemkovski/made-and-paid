package documents

import (
	"strings"
	"testing"

	"go.laravel.com/date"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
)

func TestThemeSampleKeepsItsIssueYearAndRollsTheDueDateIntoJanuary(t *testing.T) {
	t.Parallel()
	ctx := languagestest.Context(t, languages.English)
	today := date.Date{Year: 2026, Month: 12, Day: 24}
	design := models.ThemeDesign{Value: models.ThemeNoir, Color: "#00ff00"}
	p := ThemeSample(ctx, design, models.LanguageEnglish, "JPY", today)
	if p.Number != "2026-0018" || p.Raw.IssuedOn != "24/12/2026" || p.Raw.DueOn != "07/01/2027" {
		t.Fatalf("sample %q, issued %q, due %q", p.Number, p.Raw.IssuedOn, p.Raw.DueOn)
	}
	if len(p.Lines.Rows) != 3 || p.Lines.Rows[0].Base != "JP¥1,250" || p.Lines.Rows[1].Base != "JP¥500" || p.Lines.Rows[2].Base != "JP¥250" || p.Total != "JP¥2,000" || p.AmountDue != p.Total {
		t.Fatalf("lines %+v, total %q, due %q", p.Lines.Rows, p.Total, p.AmountDue)
	}
	if p.View() != "documents.themes.noir" || p.OnColor != "#1f1f1f" {
		t.Fatalf("sample view %q with text color %q", p.View(), p.OnColor)
	}
	design.Color = ""
	if got := ThemeSample(ctx, design, models.LanguageEnglish, "JPY", today).OnColor; got != "#ffffff" {
		t.Fatalf("missing theme color yielded text color %q", got)
	}
}

func TestNoirEmbedsBothLatinSubsetsEvenWhenAnotherWeightIsMissing(t *testing.T) {
	t.Parallel()
	page := InvoicePage{Theme: models.ThemeNoir}
	font := page.BodoniModa()
	if strings.Count(string(font), `font-family:"Bodoni Moda";font-weight:400;src:url(data:font/woff2;base64,`) != 2 {
		t.Fatal("Noir needs both regular Bodoni Moda subsets")
	}
	if got := embeddedFont("Bodoni Moda", "bodoni-moda", "700", "400"); got != font {
		t.Fatal("missing bold weight affected the regular font")
	}
}
