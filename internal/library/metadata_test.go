package library

import (
	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
	"testing"
)

func TestFandomMetadataPersistsAndSurvivesSourceFallback(t *testing.T) {
	l, _, dbPath := fixture(t)
	series := zokaj.Series{Title: "Example Team", Kind: "episode", Episodes: []zokaj.Episode{{
		Number: 1, Title: "Episode 01 (A New Adventure)", URL: "https://zokaj.com/team.html?ep=1",
		MetadataURL:    "https://powerrangers.fandom.com/wiki/Ep._1:_A_New_Adventure",
		Summary:        "The team visits a quiet town.",
		SummaryChecked: true,
	}}}
	if err := l.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	items, err := l.List()
	if err != nil || len(items) != 1 {
		t.Fatal("missing imported episode", err)
	}
	id := items[0].ID
	if err := l.SetFavorite(id, true); err != nil {
		t.Fatal(err)
	}
	if err := l.SetWatched(id, true); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	l, err = Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	items, err = l.List()
	if err != nil || len(items) != 1 || items[0].Title != series.Episodes[0].Title || items[0].MetadataURL != series.Episodes[0].MetadataURL || items[0].Summary != series.Episodes[0].Summary {
		t.Fatal("metadata lost after restart", err)
	}
	fallback := series
	fallback.Episodes = []zokaj.Episode{{Number: 1, Title: "Episode 01", URL: series.Episodes[0].URL}}
	if err := l.ImportZokaj(fallback); err != nil {
		t.Fatal(err)
	}
	items, _ = l.List()
	if items[0].Title != series.Episodes[0].Title || items[0].Summary != series.Episodes[0].Summary || !items[0].Favorite || !items[0].Watched {
		t.Fatalf("fallback import erased metadata or history: %+v", items[0])
	}
	// A successful later check may clear a summary removed from the source.
	series.Episodes[0].SummaryChecked = false
	series.Episodes[0].Summary = ""
	if err := l.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	items, _ = l.List()
	if items[0].Summary == "" {
		t.Fatal("an unavailable preview check erased cached text")
	}
	series.Episodes[0].SummaryChecked = true
	if err := l.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	items, _ = l.List()
	if items[0].Summary != "" || !items[0].Favorite || !items[0].Watched {
		t.Fatal("summary refresh failed")
	}
}

func TestEpisodeThumbnailPersistsAndSurvivesCollectionRefresh(t *testing.T) {
	l, _, dbPath := fixture(t)
	series := zokaj.Series{Title: "Team", Kind: "episode", Episodes: []zokaj.Episode{{Number: 1, Title: "Episode 01", URL: "https://zokaj.com/team.html?ep=1"}}}
	if err := l.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	items, err := l.List()
	if err != nil || len(items) != 1 {
		t.Fatal("missing episode", err)
	}
	id := items[0].ID
	address := "https://zokaj.com/thumbs/episode-1.jpg"
	if err := l.SaveThumbnail(id, address); err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	if err := reopened.SaveThumbnail(id, ""); err != nil {
		t.Fatal(err)
	}
	items, err = reopened.List()
	if err != nil || len(items) != 1 || items[0].ThumbnailURL != address {
		t.Fatalf("thumbnail was not preserved: %+v %v", items, err)
	}
}
