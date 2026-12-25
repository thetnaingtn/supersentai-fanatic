package fandom

import (
	"html"
	"regexp"
	"strings"
)

var (
	sectionHeading = regexp.MustCompile(`(?m)^\s*(={2,6})\s*([^=\n]+?)\s*={2,6}\s*$`)
	wikiLink       = regexp.MustCompile(`\[\[([^\[\]]+)\]\]`)
	wikiComment    = regexp.MustCompile(`(?s)<!--.*?-->`)
	wikiReference  = regexp.MustCompile(`(?is)<ref\b[^>]*>.*?</ref>|<ref\b[^>]*/>`)
	wikiMedia      = regexp.MustCompile(`(?is)<(?:script|style|gallery)\b[^>]*>.*?</(?:script|style|gallery)>`)
	wikiTag        = regexp.MustCompile(`<[^>]*>`)
	wikiEmphasis   = regexp.MustCompile(`'{2,}`)
	externalLink   = regexp.MustCompile(`\[https?://[^\s\]]+(?:\s+([^\]]+))?\]`)
)

// episodeSummary prefers the source's Synopsis or Summary, then falls back to
// Plot. Spoilers are allowed. Only plain text is returned for React to render.
func episodeSummary(wikitext string) string {
	wikitext = wikiComment.ReplaceAllString(wikitext, "")
	headings := sectionHeading.FindAllStringSubmatchIndex(wikitext, -1)
	for _, wanted := range []string{"synopsis", "summary", "spoilerfreesummary", "spoilerfreesynopsis", "spoilerfreepreview", "plot"} {
		for i, h := range headings {
			if normalize(wikitext[h[4]:h[5]]) != wanted {
				continue
			}
			depth := h[3] - h[2]
			end := len(wikitext)
			for _, next := range headings[i+1:] {
				if next[3]-next[2] <= depth {
					end = next[0]
					break
				}
			}
			value := plainWiki(wikitext[h[1]:end])
			if value != "" {
				return limitSummary(value)
			}
		}
	}
	return ""
}
func plainWiki(value string) string {
	value = wikiReference.ReplaceAllString(value, "")
	value = wikiMedia.ReplaceAllString(value, "")
	value = stripTemplates(value)
	value = sectionHeading.ReplaceAllString(value, "\n")
	for i := 0; i < 10 && wikiLink.MatchString(value); i++ {
		value = wikiLink.ReplaceAllStringFunc(value, func(link string) string {
			inner := strings.TrimSuffix(strings.TrimPrefix(link, "[["), "]]")
			parts := strings.Split(inner, "|")
			target := strings.ToLower(strings.TrimSpace(parts[0]))
			if strings.HasPrefix(target, "file:") || strings.HasPrefix(target, "image:") || strings.HasPrefix(target, "category:") {
				return ""
			}
			return parts[len(parts)-1]
		})
	}
	value = externalLink.ReplaceAllString(value, "$1")
	value = wikiTag.ReplaceAllString(value, "")
	value = html.UnescapeString(wikiEmphasis.ReplaceAllString(value, ""))
	if strings.Contains(value, "[[") || strings.Contains(value, "]]") {
		return ""
	}
	paragraphs := []string{}
	for _, paragraph := range strings.Split(value, "\n\n") {
		paragraph = strings.Join(strings.Fields(paragraph), " ")
		if paragraph != "" {
			paragraphs = append(paragraphs, paragraph)
		}
	}
	return strings.Join(paragraphs, "\n\n")
}
func stripTemplates(value string) string {
	var out strings.Builder
	depth := 0
	for i := 0; i < len(value); {
		if strings.HasPrefix(value[i:], "{{") {
			depth++
			i += 2
			continue
		}
		if depth > 0 && strings.HasPrefix(value[i:], "}}") {
			depth--
			i += 2
			continue
		}
		if depth == 0 {
			out.WriteByte(value[i])
		}
		i++
	}
	return out.String()
}
func limitSummary(value string) string {
	words := strings.Fields(value)
	if len(words) <= 180 {
		return value
	}
	shortened := strings.Join(words[:180], " ")
	if end := strings.LastIndexAny(shortened, ".!?"); end > len(shortened)/2 {
		return shortened[:end+1]
	}
	return shortened + "…"
}
