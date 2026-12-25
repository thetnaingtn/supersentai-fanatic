package library

import (
	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
	"testing"
)

func TestReleaseYearPersistsAcrossRefreshAndRestart(t *testing.T) {
	l, _, path := fixture(t)
	source := zokaj.Series{Title: "Team", Kind: "episode", ReleaseYear: 1993, Episodes: []zokaj.Episode{{Title: "Episode 01", URL: "https://zokaj.com/team.html?ep=1"}}}
	if err := l.ImportZokaj(source); err != nil {
		t.Fatal(err)
	}
	source.ReleaseYear = 0
	if err := l.ImportZokaj(source); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	items, err := l.List()
	if err != nil || len(items) != 1 || items[0].ReleaseYear != 1993 {
		t.Fatalf("saved year lost: %+v %v", items, err)
	}
	// Backfill never overwrites a known year or alters history.
	if err := l.SetWatched(items[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := l.SaveReleaseYear("Team", 2020); err != nil {
		t.Fatal(err)
	}
	items, err = l.List()
	if err != nil || items[0].ReleaseYear != 1993 || !items[0].Watched {
		t.Fatalf("backfill changed known metadata: %+v %v", items, err)
	}
}

func TestReleaseYearBackfillFillsUnknownCollections(t *testing.T) {
	l, _, _ := fixture(t)
	defer l.Close()
	source := zokaj.Series{Title: "Movie", Kind: "movie", Episodes: []zokaj.Episode{{Title: "Movie", URL: "https://zokaj.com/movie.html"}}}
	if err := l.ImportZokaj(source); err != nil {
		t.Fatal(err)
	}
	if err := l.SaveReleaseYear("Movie", 2022); err != nil {
		t.Fatal(err)
	}
	items, err := l.List()
	if err != nil || items[0].ReleaseYear != 2022 {
		t.Fatalf("backfill failed: %+v %v", items, err)
	}
	if err := l.SaveReleaseYear("Movie", 12); err == nil {
		t.Fatal("accepted invalid year")
	}
}
