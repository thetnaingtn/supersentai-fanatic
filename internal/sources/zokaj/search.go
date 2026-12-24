package zokaj

import (
	"context"
	"errors"
	"strings"
	"time"
)

const maxCatalogPages = 30

// Search indexes the public Super Sentai category, following only published
// pagination links. Cache a complete index so subsequent queries need no fetches.
func (c *Client) Search(ctx context.Context, query string, refresh bool) (Catalog, error) {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return Catalog{}, errors.New("enter a Super Sentai title to search")
	}
	if len(query) > 200 {
		return Catalog{}, errors.New("search must be 200 characters or fewer")
	}
	c.indexMu.RLock()
	index := c.index
	valid := time.Now().Before(c.indexExpires)
	c.indexMu.RUnlock()
	if refresh || !valid {
		var err error
		index, err = c.loadSearchIndex(ctx)
		if err != nil {
			return Catalog{}, err
		}
		c.indexMu.Lock()
		c.index, c.indexExpires = index, time.Now().Add(10*time.Minute)
		c.indexMu.Unlock()
	}
	result := Catalog{Titles: []Title{}}
	for _, title := range index {
		name := strings.ToLower(title.Title)
		matches := true
		for _, word := range words {
			if !strings.Contains(name, word) {
				matches = false
				break
			}
		}
		if matches {
			result.Titles = append(result.Titles, title)
		}
	}
	return result, nil
}

func (c *Client) loadSearchIndex(ctx context.Context) ([]Title, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	page := BaseURL + "/super-sentai"
	visited, seen := map[string]bool{}, map[string]bool{}
	index := []Title{}
	for count := 0; count < maxCatalogPages; count++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if visited[page] {
			return nil, errors.New("Zokaj catalog pagination repeated a page; try again later")
		}
		visited[page] = true
		catalog, err := c.Browse(ctx, page)
		if err != nil {
			return nil, err
		}
		for _, title := range catalog.Titles {
			if !seen[title.URL] {
				seen[title.URL] = true
				index = append(index, title)
			}
		}
		if catalog.NextURL == "" {
			return index, nil
		}
		page = catalog.NextURL
	}
	return nil, errors.New("Zokaj catalog exceeds the search page limit; browse its pages instead")
}
