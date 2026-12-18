package useragent

import (
	"regexp"
	"strings"
)

type pattern struct {
	re   *regexp.Regexp
	name string
}

var browsers = []pattern{
	{regexp.MustCompile(`Edg/([\d.]+)`), "Edge"},
	{regexp.MustCompile(`OPR/([\d.]+)`), "Opera"},
	{regexp.MustCompile(`Firefox/([\d.]+)`), "Firefox"},
	{regexp.MustCompile(`Chrome/([\d.]+)`), "Chrome"},
	{regexp.MustCompile(`Version/([\d.]+).*Safari/`), "Safari"},
}

var systems = []pattern{
	{regexp.MustCompile(`iPhone|iPad`), "iOS"},
	{regexp.MustCompile(`Android`), "Android"},
	{regexp.MustCompile(`Mac OS X|Macintosh`), "macOS"},
	{regexp.MustCompile(`Windows`), "Windows"},
	{regexp.MustCompile(`CrOS`), "ChromeOS"},
	{regexp.MustCompile(`Linux`), "Linux"},
}

func Describe(ua string) string {
	var parts []string
	for _, b := range browsers {
		if m := b.re.FindStringSubmatch(ua); m != nil {
			parts = append(parts, b.name+" "+m[1])
			break
		}
	}
	for _, s := range systems {
		if s.re.MatchString(ua) {
			parts = append(parts, s.name)
			break
		}
	}
	return strings.Join(parts, " ")
}
