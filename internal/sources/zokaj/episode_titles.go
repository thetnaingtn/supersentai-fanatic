package zokaj

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

var (
	guideEpisodeNumber = regexp.MustCompile(`(?i)\b(?:episode|ep\.?)\s*(\d{1,3})\b`)
	guideTitlePrefix   = regexp.MustCompile(`(?i)^(?:final\s+)?(?:episode|ep\.?)\s*(?:\d{1,3})?\s*[:：\-–—]\s*`)
	guideNumberOnly    = regexp.MustCompile(`(?i)^(?:final\s+)?(?:episode|ep\.?)\s*\d{0,3}\s*$`)
)

// Zokaj's episode guide uses episode / release date / name columns. Only
// enrich episodes discovered by the existing selectors; a guide row alone
// does not establish that an episode is available to watch.
func episodeGuideTitles(doc *html.Node, base string) map[int]string {
	names := map[int]string{}
	baseURL, _ := url.Parse(base)
	walk(doc, func(row *html.Node) {
		if row.Type != html.ElementNode || row.Data != "tr" {
			return
		}
		cells := []*html.Node{}
		for cell := row.FirstChild; cell != nil; cell = cell.NextSibling {
			if cell.Type == html.ElementNode && cell.Data == "td" {
				cells = append(cells, cell)
			}
		}
		if len(cells) < 3 {
			return
		}
		match := guideEpisodeNumber.FindStringSubmatch(text(cells[0]))
		if match == nil {
			return
		}
		belongs := true
		walk(cells[0], func(n *html.Node) {
			if n.Type != html.ElementNode || n.Data != "a" {
				return
			}
			address := resolvePage(base, attr(n, "href"))
			u, err := url.Parse(address)
			if address == "" || err != nil || u.Path != baseURL.Path {
				belongs = false
			}
		})
		if !belongs {
			return
		}
		value, _ := strconv.Atoi(match[1])
		name := guideEpisodeTitle(cells[len(cells)-1])
		if name != "" && names[value] == "" {
			names[value] = name
		}
	})
	return names
}

func guideEpisodeTitle(cell *html.Node) string {
	// The English title is followed by a line break and alternate-language
	// spellings on many pages. Keep the published first line only.
	var content strings.Builder
	done := false
	var read func(*html.Node)
	read = func(n *html.Node) {
		if done {
			return
		}
		if n.Type == html.ElementNode && n.Data == "br" {
			done = true
			return
		}
		if n.Type == html.TextNode {
			content.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			read(child)
		}
	}
	read(cell)
	name := strings.Join(strings.Fields(content.String()), " ")
	// Some pages separate the translation with whitespace instead of <br>.
	// Extract the leading quoted title without including that translation.
	for _, pair := range [][2]string{{`"`, `"`}, {"“", "”"}} {
		if strings.HasPrefix(name, pair[0]) {
			rest := strings.TrimPrefix(name, pair[0])
			for offset := 0; offset < len(rest); {
				next := strings.Index(rest[offset:], pair[1])
				if next < 0 {
					break
				}
				end := offset + next
				tail := strings.TrimSpace(rest[end+len(pair[1]):])
				if tail == "" || strings.HasPrefix(tail, "(") || strings.HasPrefix(tail, "（") {
					name = rest[:end]
					break
				}
				offset = end + len(pair[1])
			}
			break
		}
	}
	name = strings.TrimSpace(guideTitlePrefix.ReplaceAllString(name, ""))
	if guideNumberOnly.MatchString(name) {
		return ""
	}
	return name
}
