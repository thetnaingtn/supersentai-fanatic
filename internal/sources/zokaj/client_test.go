package zokaj

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func clientWith(body string, status int) *Client {
	c := NewClient()
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"text/html"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	return c
}
func document(t *testing.T, body string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestPageURLRestrictions(t *testing.T) {
	for _, address := range []string{"http://zokaj.com/a.html", "https://evil.test/a.html", "https://zokaj.com.evil.test/", "https://zokaj.com@evil.test/", "https://user@zokaj.com/", "https://zokaj.com:443/", "file:///etc/passwd", "javascript:alert(1)", "https://zokaj.com/a%5Cb"} {
		if _, err := PageURL(address); err == nil {
			t.Errorf("accepted %q", address)
		}
	}
	got, err := PageURL("https://www.zokaj.com/team.html?ep=2#watch")
	if err != nil || got != "https://zokaj.com/team.html?ep=2" {
		t.Fatalf("canonical URL: %q %v", got, err)
	}
}
func TestCatalogHeadingsAndPagination(t *testing.T) {
	doc := document(t, `<h2><a href="/team.html">Team &amp; Friends</a></h2><h3><a href="/movie.html">The Movie</a></h3><h2><a href="/team.html">Duplicate</a></h2><h2><a href="https://ads.test/a.html">Ad</a></h2><h2><a href="/category">Category</a></h2><a rel="next" href="/super-sentai/page/2">›</a>`)
	catalog := parseCatalog(doc, BaseURL+"/super-sentai")
	if len(catalog.Titles) != 2 || catalog.Titles[0].Title != "Team & Friends" || catalog.NextURL != BaseURL+"/super-sentai/page/2" {
		t.Fatalf("bad catalog: %+v", catalog)
	}
}
func TestSeriesParsesOnlyPublishedEpisodeNumbers(t *testing.T) {
	series, err := parseSeries(document(t, `<h1>No.1 Sentai Gozyuger</h1><a href="?ep=49">Final episode</a><a href="/other.html?ep=88">Related show</a><button>02</button><button>00</button><button>01</button><button>02</button><button>Next</button>`), BaseURL+"/team.html")
	if err != nil {
		t.Fatal(err)
	}
	if len(series.Episodes) != 4 {
		t.Fatalf("must not invent missing episodes: %+v", series)
	}
	for i, n := range []int{0, 1, 2, 49} {
		if series.Episodes[i].Number != n {
			t.Fatalf("bad episode order: %+v", series.Episodes)
		}
	}
	if series.Episodes[2].URL != BaseURL+"/team.html?ep=2" {
		t.Fatal("bad episode page URL")
	}
}
func TestMovieAndChangedLayout(t *testing.T) {
	movie, err := parseSeries(document(t, `<h1>Team: The Movie</h1><a href="https://s.zokaj.net/player/example">Watch</a>`), BaseURL+"/movie.html")
	if err != nil || movie.Kind != "movie" || len(movie.Episodes) != 1 || movie.Episodes[0].Title != "Team: The Movie" {
		t.Fatalf("bad movie: %+v %v", movie, err)
	}
	if _, err := parseSeries(document(t, `<h1>Challenge</h1>`), BaseURL+"/team.html"); err == nil {
		t.Fatal("challenge treated as a series")
	}
	if _, err := clientWith(`<h1>Just a moment</h1>`, 200).Browse(context.Background(), ""); err == nil {
		t.Fatal("empty catalog accepted")
	}
}
func TestPlaybackUsesOnlyPublishedTrustedPlayerLinks(t *testing.T) {
	c := clientWith(`<iframe src="https://ads.test/embed"></iframe><script>const stream="https://s.zokaj.net/hidden";</script><iframe src="//s.zokaj.net/embed/published"></iframe>`, 200)
	playback, err := c.Playback(context.Background(), BaseURL+"/team.html?ep=2")
	if err != nil || playback.EmbedURL != "https://s.zokaj.net/embed/published" {
		t.Fatalf("wrong embed: %+v %v", playback, err)
	}
	c = clientWith(`<a href="https://s.zokaj.net/watch/published">Watch episode</a>`, 200)
	playback, err = c.Playback(context.Background(), BaseURL+"/team.html")
	if err != nil || playback.EmbedURL != "https://s.zokaj.net/watch/published" {
		t.Fatalf("wrong player link: %+v %v", playback, err)
	}
	c = clientWith(`<script>const stream="https://s.zokaj.net/hidden";</script>`, 200)
	playback, err = c.Playback(context.Background(), BaseURL+"/team.html")
	if err != nil || playback.EmbedURL != "" {
		t.Fatal("script-only player should fall back to source page")
	}
}
func TestHTTPFailuresPageLimitsAndRedirectRestrictions(t *testing.T) {
	for _, status := range []int{403, 429, 500} {
		if _, err := clientWith("blocked", status).Browse(context.Background(), ""); err == nil {
			t.Fatalf("HTTP %d accepted", status)
		}
	}
	if _, err := clientWith(strings.Repeat("x", maxPageSize+1), 200).Browse(context.Background(), ""); err == nil {
		t.Fatal("oversized page accepted")
	}
	c := NewClient()
	calls := 0
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"http://127.0.0.1/private"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	if _, err := c.Browse(context.Background(), ""); err == nil || calls != 1 {
		t.Fatal("unsafe redirect followed")
	}
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) { return nil, errors.New("offline") })
	if _, err := c.Browse(context.Background(), ""); err == nil {
		t.Fatal("network error hidden")
	}
}
