package library

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
)

func TestZokajImportKeepsHistoryAndCannotServeRemoteAsFile(t *testing.T) {
	l, path, _ := fixture(t)
	if err := l.Import([]string{path}, "Local Team", "episode"); err != nil {
		t.Fatal(err)
	}
	series := zokaj.Series{Title: "Online Team", Kind: "episode", Episodes: []zokaj.Episode{
		{Title: "Episode 01", URL: "https://zokaj.com/team.html?ep=1"},
		{Title: "Episode 02", URL: "https://zokaj.com/team.html?ep=2"},
	}}
	series.CoverURL = "https://zokaj.com/covers/team.jpg"
	if err := l.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	items, _ := l.List()
	if len(items) != 3 {
		t.Fatalf("wrong import size: %d", len(items))
	}
	var remote Video
	for _, v := range items {
		if v.Source == "zokaj" {
			remote = v
			break
		}
	}
	if remote.ID == "" {
		t.Fatal("missing online source")
	}
	if remote.CoverURL != series.CoverURL {
		t.Fatal("import lost collection cover")
	}
	if err := l.SaveProgress(remote.ID, 10, 100, false); err == nil {
		t.Fatal("online playback must not report unobservable timestamps")
	}
	if _, err := l.File(remote.ID); err == nil {
		t.Fatal("remote URL exposed to local file handler")
	}
	if err := l.SetFavorite(remote.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := l.SetWatched(remote.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := l.MarkOpened(remote.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.SaveCollectionArtwork(series.Title, "https://zokaj.com/covers/new.jpg"); err != nil {
		t.Fatal(err)
	}
	_, cover, err := l.CollectionArtwork(series.Title)
	if err != nil || cover != "https://zokaj.com/covers/new.jpg" {
		t.Fatalf("cover backfill failed: %q %v", cover, err)
	}
	series.CoverURL = ""
	for i := range series.Episodes {
		if series.Episodes[i].URL == remote.SourceURL {
			series.Episodes[i].Title += " (The Adventure Begins)"
		}
	}
	if err := l.ImportZokaj(series); err != nil {
		t.Fatal(err)
	}
	items, _ = l.List()
	if len(items) != 3 {
		t.Fatal("sync duplicated videos")
	}
	for _, v := range items {
		if v.ID == remote.ID && (!v.Watched || !v.Favorite || v.LastPlayed == 0) {
			t.Fatalf("sync lost history: %+v", v)
		}
		if v.ID == remote.ID && v.Title != remote.Title+" (The Adventure Begins)" {
			t.Fatalf("sync did not update the episode title: %+v", v)
		}
		if v.Source == "zokaj" && v.CoverURL != "https://zokaj.com/covers/new.jpg" {
			t.Fatal("sync erased a cached cover")
		}
	}
	page, err := l.OnlinePage(remote.ID)
	if err != nil || page != remote.SourceURL {
		t.Fatalf("bad page reference %q %v", page, err)
	}
	series.Episodes = append(series.Episodes, zokaj.Episode{Title: "Invalid", URL: "http://127.0.0.1/private"})
	if err := l.ImportZokaj(series); err == nil {
		t.Fatal("unsafe page accepted")
	}
	items, _ = l.List()
	if len(items) != 3 {
		t.Fatal("invalid sync committed partial data")
	}
}

func TestSourceMigrationPreservesExistingLibrary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`CREATE TABLE videos (
 id TEXT PRIMARY KEY,title TEXT NOT NULL,series TEXT NOT NULL,kind TEXT NOT NULL,path TEXT NOT NULL UNIQUE,
 position REAL NOT NULL DEFAULT 0,duration REAL NOT NULL DEFAULT 0,favorite INTEGER NOT NULL DEFAULT 0,
 watched INTEGER NOT NULL DEFAULT 0,last_played INTEGER NOT NULL DEFAULT 0);
 INSERT INTO videos(id,title,series,kind,path,position,favorite) VALUES('old','Episode 1','Team','episode','/old.mp4',42,1)`)
	old.Close()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	items, err := l.List()
	if err != nil || len(items) != 1 {
		t.Fatal("migration lost video", err)
	}
	got := items[0]
	if got.Position != 42 || !got.Favorite || got.Source != "local" || got.SourceURL != "" || got.CoverURL != "" {
		t.Fatalf("migration changed metadata: %+v", got)
	}
}
