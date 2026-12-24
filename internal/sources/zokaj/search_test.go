package zokaj

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSearchAcrossPagesAndCachedQueries(t *testing.T) {
	c := NewClient()
	calls := 0
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		var body string
		switch r.URL.Path {
		case "/super-sentai":
			body = `<h2><a href="/boonboomger.html">Bakuage Sentai Boonboomger</a></h2><a rel="next" href="/super-sentai/page/2">Next</a>`
		case "/super-sentai/page/2":
			body = `<h2><a href="/gokaiger.html">Kaizoku Sentai Gokaiger</a></h2><h2><a href="/boonboomger.html">Bakuage Sentai Boonboomger</a></h2>`
		default:
			t.Errorf("unexpected search request: %s", r.URL)
			body = ""
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"text/html"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	result, err := c.Search(context.Background(), "  GOKAIger  ", false)
	if err != nil || len(result.Titles) != 1 || result.Titles[0].URL != BaseURL+"/gokaiger.html" || calls != 2 {
		t.Fatalf("cross-page search: %+v %v calls=%d", result, err, calls)
	}
	result, err = c.Search(context.Background(), "sentai", false)
	if err != nil || len(result.Titles) != 2 || calls != 2 {
		t.Fatalf("cache or dedup failed: %+v %v calls=%d", result, err, calls)
	}
	result, err = c.Search(context.Background(), "kaizoku gokaiger", false)
	if err != nil || len(result.Titles) != 1 {
		t.Fatalf("multi-word search: %+v %v", result, err)
	}
	result, err = c.Search(context.Background(), "not a sentai title", false)
	if err != nil || result.Titles == nil || len(result.Titles) != 0 || result.NextURL != "" {
		t.Fatalf("no matches should be an empty result: %+v %v", result, err)
	}
	if _, err = c.Search(context.Background(), "gokaiger", true); err != nil || calls != 4 {
		t.Fatalf("refresh did not refetch: %v calls=%d", err, calls)
	}
}

func TestSearchRejectsInvalidQueriesAndPaginationLoops(t *testing.T) {
	c := clientWith(`<h2><a href="/team.html">Sentai Team</a></h2><a rel="next" href="/super-sentai">Next</a>`, 200)
	for _, query := range []string{"  ", strings.Repeat("x", 201)} {
		if _, err := c.Search(context.Background(), query, false); err == nil {
			t.Fatalf("invalid search accepted: %q", query)
		}
	}
	if _, err := c.Search(context.Background(), "team", false); err == nil {
		t.Fatal("pagination loop accepted")
	}
	if len(c.index) != 0 {
		t.Fatal("partial index cached")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Search(ctx, "team", false); err == nil {
		t.Fatal("cancelled index fetch accepted")
	}
}

func TestSearchDoesNotHideFailedCatalogPages(t *testing.T) {
	c := NewClient()
	calls := 0
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/super-sentai" {
			return nil, fmt.Errorf("offline")
		}
		body := `<h2><a href="/team.html">Sentai Team</a></h2><a rel="next" href="/super-sentai/page/2">Next</a>`
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	for i := 0; i < 2; i++ {
		if _, err := c.Search(context.Background(), "team", false); err == nil {
			t.Fatal("partial catalog returned as complete results")
		}
	}
	if calls != 4 || len(c.index) != 0 {
		t.Fatal("failed index should be retried, not cached")
	}
}
