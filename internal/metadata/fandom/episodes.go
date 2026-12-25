package fandom

import (
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

type entry struct {
	Number                int
	Title, PageTitle, URL string
}

var (
	numberedPrefix = regexp.MustCompile(`(?i)^(?:ep(?:isode)?\.?|act|task|stage|quest|case|lesson|mission|gp|epic|brave|station|shinobi|zyuoh|space|ryusoul|don|bakuage)\s*(\d{1,3})\s*[:：.\-–—]\s*(.+)$`)
	finalPrefix    = regexp.MustCompile(`(?i)^(?:final|last)\s+(?:ep(?:isode)?\.?)?\s*[:：.\-–—]\s*(.+)$`)
)

func episodeSectionLabel(n *html.Node) bool {
	label := normalize(strings.ReplaceAll(text(n), "[edit]", ""))
	return label == "episodes" || label == "episodelist" || label == "episodeguide" || label == "listofepisodes"
}
func firstEntryLink(n *html.Node) (label, title, address string) {
	walk(n, func(link *html.Node) {
		if address != "" || link.Type != html.ElementNode || link.Data != "a" {
			return
		}
		t, u := linkedPage(attr(link, "href"))
		if u == "" {
			return
		}
		value := text(link)
		if value == "" {
			return
		}
		label, title, address = value, t, u
	})
	return
}
func numberedEntry(label string, ordinal int) (int, string) {
	if match := numberedPrefix.FindStringSubmatch(label); match != nil {
		n, _ := strconv.Atoi(match[1])
		return n, strings.TrimSpace(match[2])
	}
	if match := finalPrefix.FindStringSubmatch(label); match != nil {
		return ordinal, strings.TrimSpace(match[1])
	}
	return ordinal, strings.TrimSpace(label)
}
func episodeEntries(p page) map[int]entry {
	result := map[int]entry{}
	collect := func(root *html.Node) {
		walk(root, func(n *html.Node) {
			if n.Type != html.ElementNode {
				return
			}
			if n.Data == "ol" {
				ordinal := 1
				if start, err := strconv.Atoi(attr(n, "start")); err == nil {
					ordinal = start
				}
				for li := n.FirstChild; li != nil; li = li.NextSibling {
					if li.Type != html.ElementNode || li.Data != "li" {
						continue
					}
					if value, err := strconv.Atoi(attr(li, "value")); err == nil {
						ordinal = value
					}
					label, title, address := firstEntryLink(li)
					if address != "" {
						number, name := numberedEntry(label, ordinal)
						if number >= 0 && name != "" {
							if _, exists := result[number]; !exists {
								result[number] = entry{Number: number, Title: name, PageTitle: title, URL: address}
							}
						}
					}
					ordinal++
				}
			}
			if n.Data == "tr" {
				cells := []*html.Node{}
				for child := n.FirstChild; child != nil; child = child.NextSibling {
					if child.Type == html.ElementNode && (child.Data == "td" || child.Data == "th") {
						cells = append(cells, child)
					}
				}
				if len(cells) < 2 {
					return
				}
				ordinal, err := strconv.Atoi(text(cells[0]))
				if err != nil {
					return
				}
				label, title, address := firstEntryLink(cells[1])
				if address == "" {
					return
				}
				number, name := numberedEntry(label, ordinal)
				if number == ordinal && name != "" {
					if _, exists := result[number]; !exists {
						result[number] = entry{Number: number, Title: name, PageTitle: title, URL: address}
					}
				}
			}
		})
	}
	found := false
	walk(p.Document, func(n *html.Node) {
		if n.Type != html.ElementNode || (n.Data != "h2" && n.Data != "h3") || !episodeSectionLabel(n) {
			return
		}
		found = true
		heading := n
		if n.Parent != nil && n.Parent.Type == html.ElementNode && strings.Contains(attr(n.Parent, "class"), "mw-heading") {
			heading = n.Parent
		}
		for sibling := heading.NextSibling; sibling != nil; sibling = sibling.NextSibling {
			if sibling.Type == html.ElementNode && (sibling.Data == "h2" || sibling.Data == "h3") {
				break
			}
			if sibling.Type == html.ElementNode && strings.Contains(attr(sibling, "class"), "mw-heading") {
				break
			}
			collect(sibling)
		}
	})
	// A dedicated "[Series] Episodes" page may begin directly with a table.
	if !found && strings.HasSuffix(normalize(p.Title), "episodes") {
		collect(p.Document)
	}
	return result
}
func episodeGuidePage(p page) string {
	target := normalize(p.Title + " Episodes")
	found := ""
	walk(p.Document, func(n *html.Node) {
		if found != "" || n.Type != html.ElementNode || n.Data != "a" {
			return
		}
		title, address := linkedPage(attr(n, "href"))
		if address != "" && normalize(title) == target {
			found = title
		}
	})
	return found
}
