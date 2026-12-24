package library

import (
	"os"
	"testing"

	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
)

func TestDeleteCollectionIsExactAndPersists(t *testing.T) {
	l, path, dbPath := fixture(t)
	if err := l.Import([]string{path}, "Local Team", "episode"); err != nil {
		t.Fatal(err)
	}
	name := "Team%_O'Brien"
	for _, series := range []zokaj.Series{
		{Title: name, Kind: "episode", Episodes: []zokaj.Episode{
			{Title: "Episode 01", URL: "https://zokaj.com/team.html?ep=1"},
			{Title: "Episode 02", URL: "https://zokaj.com/team.html?ep=2"},
		}},
		{Title: name + " Special", Kind: "movie", Episodes: []zokaj.Episode{{Title: "Movie", URL: "https://zokaj.com/special.html"}}},
	} {
		if err := l.ImportZokaj(series); err != nil {
			t.Fatal(err)
		}
	}
	items, err := l.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range items {
		if v.Series == name {
			if err := l.SetFavorite(v.ID, true); err != nil {
				t.Fatal(err)
			}
			if err := l.SetWatched(v.ID, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := l.DeleteCollection(name); err != nil {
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
	remaining, err := reopened.List()
	if err != nil || len(remaining) != 2 {
		t.Fatalf("unexpected remaining records: %+v %v", remaining, err)
	}
	for _, v := range remaining {
		if v.Series == name {
			t.Fatal("deleted collection returned after restart")
		}
	}
	for _, v := range items {
		if v.Series == name {
			if _, err := reopened.OnlinePage(v.ID); err == nil {
				t.Fatal("deleted video still accessible")
			}
			if err := reopened.SetFavorite(v.ID, true); err == nil {
				t.Fatal("deleted favorite still exists")
			}
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("unrelated local video file was modified", err)
	}
}

func TestDeleteCollectionNeverDeletesFilesAndRejectsMissingNames(t *testing.T) {
	l, path, _ := fixture(t)
	if err := l.Import([]string{path}, "Team", "episode"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "  ", "Missing"} {
		if err := l.DeleteCollection(name); err == nil {
			t.Fatalf("invalid collection accepted: %q", name)
		}
	}
	items, err := l.List()
	if err != nil || len(items) != 1 {
		t.Fatal("invalid deletion changed library")
	}
	if err := l.DeleteCollection("Team"); err != nil {
		t.Fatal(err)
	}
	items, err = l.List()
	if err != nil || len(items) != 0 {
		t.Fatal("collection not removed")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "0123456789" {
		t.Fatal("delete modified the original video file")
	}
}
