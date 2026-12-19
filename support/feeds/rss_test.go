package feeds

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

func TestTheFeedLeavesOutCharactersXMLCannotHold(t *testing.T) {
	out, err := RSS(czech, "https://example.com", "Události", []Item{{Title: "Faktura\x00\x0b 1", Description: "Zaplaceno\x1f\ufffe", At: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<title>Faktura 1</title>") || !strings.Contains(out, "<description>Zaplaceno</description>") {
		t.Errorf("the control characters stayed in\n%s", out)
	}
	if err := xml.Unmarshal([]byte(out), new(rssDocument)); err != nil {
		t.Errorf("the feed is not well-formed XML: %v", err)
	}
}
