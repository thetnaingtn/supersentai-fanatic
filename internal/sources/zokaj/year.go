package zokaj

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

var releaseYearPattern = regexp.MustCompile(`\b(?:19|20|21)\d{2}\b`)

// ReleaseYear reads published release metadata without requesting media.
func (c *Client) ReleaseYear(ctx context.Context, page string) (int, error) {
	doc, _, err := c.page(ctx, page)
	if err != nil {
		return 0, err
	}
	return parseReleaseYear(doc), nil
}

func parseReleaseYear(doc *html.Node) int {
	year := 0
	walk(doc, func(n *html.Node) {
		if year != 0 || n.Type != html.ElementNode || n.Data != "tr" {
			return
		}
		cells := []*html.Node{}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.ElementNode && (child.Data == "td" || child.Data == "th") {
				cells = append(cells, child)
			}
		}
		if len(cells) < 2 {
			return
		}
		label := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(text(cells[0]))), ":")
		switch label {
		case "original release", "release date", "release dates", "released", "original run", "original airing":
			// The first year is the premiere when a run spans multiple years.
			value := releaseYearPattern.FindString(text(cells[1]))
			year, _ = strconv.Atoi(value)
		}
	})
	return year
}
