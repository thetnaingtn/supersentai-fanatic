package fandom

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
	"golang.org/x/net/html"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func reply(r *http.Request, value any) *http.Response {
	data, _ := json.Marshal(value)
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(string(data))), Request: r}
}
func parseReply(r *http.Request, title, body string) *http.Response {
	return reply(r, map[string]any{"parse": map[string]any{"title": title, "text": body}})
}
func revision(title, body string) any {
	return map[string]any{"title": title, "revisions": []any{map[string]any{"slots": map[string]any{"main": map[string]any{"content": body}}}}}
}
func seriesFixture() zokaj.Series {
	return zokaj.Series{Title: "Example Sentai Team", Kind: "episode", Episodes: []zokaj.Episode{
		{Number: 0, Title: "Episode 00", URL: "https://zokaj.com/team.html?ep=0"},
		{Number: 1, Title: "Episode 01 (Source title)", URL: "https://zokaj.com/team.html?ep=1"},
		{Number: 3, Title: "Episode 03", URL: "https://zokaj.com/team.html?ep=3"},
		{Number: 7, Title: "Episode 07", URL: "https://zokaj.com/team.html?ep=7"},
	}}
}

const listHTML = `<div class="mw-parser-output"><h2>Episodes</h2><ol>
 <li><a href="/wiki/Ep._1:_A_New_Adventure">Ep. 1: A New Adventure</a><ul><li>A plot detail that must never become a summary.</li></ul></li>
 <li><a href="/wiki/Ep._2:_A_New_Friend">Ep. 2: A New Friend</a></li>
 <li><a href="/wiki/Final_Ep.:_The_Last_Adventure">Final Ep.: The Last Adventure</a></li>
 </ol><h2>Movies</h2><ol><li><a href="/wiki/Unrelated">Wrong entry</a></li></ol></div>`

func TestEnrichMatchesEpisodeNumbersAndPreservesPlayback(t *testing.T) {
	c := NewClient()
	calls := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		q := r.URL.Query()
		if q.Get("action") == "parse" {
			return parseReply(r, "Example Sentai Team", listHTML), nil
		}
		if q.Get("prop") != "revisions" {
			t.Fatalf("unexpected API request: %s", r.URL)
		}
		if strings.Contains(q.Get("titles"), "A New Friend") {
			t.Fatal("requested an episode unavailable from Zokaj")
		}
		return reply(r, map[string]any{"query": map[string]any{"pages": []any{
			revision("Ep. 1: A New Adventure", "== Spoiler-free summary ==\nThe team visits a quiet town while looking for a new adventure.\n== Plot ==\nThe hidden villain is revealed."),
			revision("Final Ep.: The Last Adventure", "== Synopsis ==\nThe team finally defeats its enemy."),
		}}}), nil
	})
	source := seriesFixture()
	got, err := c.Enrich(context.Background(), source)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got.Episodes) != len(source.Episodes) {
		t.Fatal("unexpected requests or episode additions")
	}
	if got.Episodes[1].Title != "Episode 01 (A New Adventure)" || got.Episodes[2].Title != "Episode 03 (The Last Adventure)" {
		t.Fatalf("wrong titles: %+v", got.Episodes)
	}
	if got.Episodes[0].Title != "Episode 00" || got.Episodes[3].Title != "Episode 07" {
		t.Fatal("unmatched episodes were renamed")
	}
	if got.Episodes[1].Summary == "" || got.Episodes[2].Summary == "" {
		t.Fatal("synopsis summaries were not collected")
	}
	if got.Episodes[1].MetadataURL != BaseURL+"/wiki/Ep._1:_A_New_Adventure" {
		t.Fatal("missing source attribution")
	}
	for i, ep := range got.Episodes {
		if ep.URL != source.Episodes[i].URL || ep.Number != source.Episodes[i].Number {
			t.Fatal("playback mapping changed")
		}
	}
	if source.Episodes[1].Title != "Episode 01 (Source title)" {
		t.Fatal("input slice mutated")
	}
}
func TestMovieEnrichmentAndConservativeTitleMatching(t *testing.T) {
	c := NewClient()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("action") == "parse" {
			return parseReply(r, "Example Sentai: Ten Heroes", `<p>Movie article.</p>`), nil
		}
		return reply(r, map[string]any{"query": map[string]any{"pages": []any{revision("Example Sentai: Ten Heroes", "== Plot ==\nThe final battle reveals the enemy.")}}}), nil
	})
	source := zokaj.Series{Title: "Example Sentai: 10 Heroes", Kind: "movie", Episodes: []zokaj.Episode{{Title: "Source Movie", URL: "https://zokaj.com/movie.html"}}}
	got, err := c.Enrich(context.Background(), source)
	if err != nil || got.Episodes[0].Title != "Example Sentai: Ten Heroes" || got.Episodes[0].Summary == "" || got.Episodes[0].MetadataURL == "" {
		t.Fatalf("bad movie metadata: %+v %v", got, err)
	}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("action") == "parse" {
			return parseReply(r, "Different Movie", `<p>Wrong article.</p>`), nil
		}
		return reply(r, map[string]any{"query": map[string]any{"search": []any{map[string]any{"title": "Example Sentai: 100 Heroes"}}}}), nil
	})
	got, err = c.Enrich(context.Background(), source)
	if err == nil || got.Episodes[0].Title != "Source Movie" || got.Episodes[0].MetadataURL != "" {
		t.Fatal("inexact movie match should retain source metadata")
	}
}
func TestFandomFailureKeepsCollectionUsable(t *testing.T) {
	c := NewClient()
	source := seriesFixture()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { return nil, errors.New("offline") })
	got, err := c.Enrich(context.Background(), source)
	if err == nil || len(got.Episodes) != len(source.Episodes) || got.Episodes[1].Title != source.Episodes[1].Title {
		t.Fatal("offline enrichment lost source metadata")
	}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("action") == "parse" {
			return parseReply(r, source.Title, listHTML), nil
		}
		return nil, errors.New("preview endpoint offline")
	})
	got, err = c.Enrich(context.Background(), source)
	if err == nil || got.Episodes[1].Title != "Episode 01 (A New Adventure)" || got.Episodes[1].Summary != "" {
		t.Fatal("partial enrichment should keep matched titles")
	}
}
func TestDedicatedGuideAndHeadingWrappers(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(`<div class="mw-heading mw-heading2"><h2>Episodes</h2></div><ol start="8"><li><a href="/wiki/Act_8:_The_Visit">Act 8: The Visit</a></li></ol><div class="mw-heading mw-heading2"><h2>Movies</h2></div><ol><li><a href="/wiki/Other">Other</a></li></ol>`))
	if err != nil {
		t.Fatal(err)
	}
	entries := episodeEntries(page{Title: "Team", Document: doc})
	if len(entries) != 1 || entries[8].Title != "The Visit" {
		t.Fatalf("bad wrapped guide: %+v", entries)
	}
	doc, _ = html.Parse(strings.NewReader(`<table><tr><th>No.</th><th>Title</th></tr><tr><td>2</td><td><a href="/wiki/Ep._2:_An_Adventure">Ep. 2: An Adventure</a></td></tr></table>`))
	entries = episodeEntries(page{Title: "Team Episodes", Document: doc})
	if len(entries) != 1 || entries[2].Title != "An Adventure" {
		t.Fatalf("bad table guide: %+v", entries)
	}
}
func TestRangerWikiURLRestrictionsAndNormalization(t *testing.T) {
	for _, raw := range []string{"http://powerrangers.fandom.com/wiki/A", "https://other.fandom.com/wiki/A", "https://evil.test/wiki/A", "https://user@powerrangers.fandom.com/wiki/A", "https://powerrangers.fandom.com:443/wiki/A", "https://powerrangers.fandom.com/not-an-article"} {
		if _, err := PageURL(raw); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, raw := range []string{"/wiki/File:Music.ogg", "/wiki/Category:Episodes", "https://evil.test/wiki/Title"} {
		if _, address := linkedPage(raw); address != "" {
			t.Errorf("accepted article %q", raw)
		}
	}
	if normalize("Example Sentai: Ten Heroes") != normalize("Example Sentai 10 Heroes") {
		t.Fatal("movie alias not normalized")
	}
	if normalize("Gōkaiger") != normalize("Gokaiger") {
		t.Fatal("diacritics not normalized")
	}
	if normalize("Team 1") == normalize("Team 10") {
		t.Fatal("different titles conflated")
	}
}
