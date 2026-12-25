package fandom

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
)

// Enrich never adds source episodes or changes playback URLs. Partial metadata
// can be returned with a warning; the caller should still save the collection.
func (c *Client) Enrich(ctx context.Context, source zokaj.Series) (zokaj.Series, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	result := source
	result.Episodes = append([]zokaj.Episode(nil), source.Episodes...)
	p, err := c.resolve(ctx, source.Title)
	if err != nil {
		return result, err
	}
	if source.Kind == "movie" {
		for i := range result.Episodes {
			result.Episodes[i].Title = p.Title
			result.Episodes[i].MetadataURL = p.URL
		}
		summaries, err := c.summaries(ctx, []string{p.Title})
		for i := range result.Episodes {
			result.Episodes[i].Summary, result.Episodes[i].SummaryChecked = summaries[p.Title]
		}
		return result, err
	}
	entries := episodeEntries(p)
	if len(entries) == 0 {
		guide := episodeGuidePage(p)
		if guide != "" {
			list, err := c.parse(ctx, guide)
			if err != nil {
				return result, err
			}
			entries = episodeEntries(list)
		}
	}
	if len(entries) == 0 {
		return result, errors.New("no unambiguous Fandom episode guide found")
	}
	pageTitles := []string{}
	seen := map[string]bool{}
	for i, ep := range result.Episodes {
		info, ok := entries[ep.Number]
		if !ok {
			continue
		}
		result.Episodes[i].Title = fmt.Sprintf("Episode %02d (%s)", ep.Number, info.Title)
		result.Episodes[i].MetadataURL = info.URL
		if !seen[info.PageTitle] {
			seen[info.PageTitle] = true
			pageTitles = append(pageTitles, info.PageTitle)
		}
	}
	if len(pageTitles) == 0 {
		return result, errors.New("Fandom episode numbers did not match available episodes")
	}
	summaries, err := c.summaries(ctx, pageTitles)
	for i, ep := range result.Episodes {
		if info, ok := entries[ep.Number]; ok {
			result.Episodes[i].Summary, result.Episodes[i].SummaryChecked = summaries[info.PageTitle]
		}
	}
	return result, err
}

func (c *Client) summaries(ctx context.Context, titles []string) (map[string]string, error) {
	result := map[string]string{}
	for start := 0; start < len(titles); start += 50 {
		end := start + 50
		if end > len(titles) {
			end = len(titles)
		}
		var data struct {
			Query struct {
				Pages []struct {
					Title     string `json:"title"`
					Revisions []struct {
						Slots struct {
							Main struct {
								Content string `json:"content"`
							} `json:"main"`
						} `json:"slots"`
					} `json:"revisions"`
				} `json:"pages"`
			} `json:"query"`
		}
		err := c.api(ctx, url.Values{"action": {"query"}, "prop": {"revisions"}, "rvprop": {"content"}, "rvslots": {"main"}, "titles": {strings.Join(titles[start:end], "|")}}, &data)
		if err != nil {
			return result, err
		}
		for _, page := range data.Query.Pages {
			if len(page.Revisions) > 0 {
				result[page.Title] = episodeSummary(page.Revisions[0].Slots.Main.Content)
			}
		}
	}
	return result, nil
}
