package feeds

import (
	"context"
	"encoding/xml"
	"net/http"
	"strings"
	"time"

	"app/languages"
)

const ContentType = "application/rss+xml; charset=utf-8"

type Item struct {
	Title       string
	Description string
	Link        string
	GUID        string
	At          time.Time
}

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string  `xml:"title"`
	Description string  `xml:"description"`
	Link        string  `xml:"link"`
	GUID        rssGUID `xml:"guid"`
	PubDate     string  `xml:"pubDate"`
}

type rssGUID struct {
	IsPermaLink bool   `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

func RSS(ctx context.Context, link, description string, items []Item) (string, error) {
	channel := rssChannel{Title: "Made & Paid", Link: xmlText(link), Description: xmlText(description), Language: string(languages.Of(ctx).Language().Tag)}
	for _, i := range items {
		channel.Items = append(channel.Items, rssItem{
			Title: xmlText(i.Title), Description: xmlText(i.Description), Link: xmlText(i.Link),
			GUID: rssGUID{Value: xmlText(i.GUID)}, PubDate: i.At.UTC().Format(http.TimeFormat),
		})
	}
	out, err := xml.MarshalIndent(rssDocument{Version: "2.0", Channel: channel}, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(out) + "\n", nil
}

func xmlText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r <= 0xD7FF || r >= 0xE000 && r <= 0xFFFD || r >= 0x10000 && r <= 0x10FFFF {
			return r
		}
		return -1
	}, s)
}
