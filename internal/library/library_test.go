package library

import (
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func fixture(t *testing.T) (*Library, string, string) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "library.db")
	l, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	videoPath := filepath.Join(dir, "Episode 01.mp4")
	if err := os.WriteFile(videoPath, []byte("0123456789"), 0600); err != nil {
		t.Fatal(err)
	}
	return l, videoPath, dbPath
}

func TestLibrarySurvivesRestartAndReimport(t *testing.T) {
	l, path, dbPath := fixture(t)
	if err := l.Import([]string{path}, "Gokaiger", "episode"); err != nil {
		t.Fatal(err)
	}
	items, err := l.List()
	if err != nil || len(items) != 1 {
		t.Fatalf("initial list: %v %v", items, err)
	}
	id := items[0].ID
	if err := l.SaveProgress(id, 42, 100, false); err != nil {
		t.Fatal(err)
	}
	if err := l.SetFavorite(id, true); err != nil {
		t.Fatal(err)
	}
	if err := l.Import([]string{path}, "Other", "movie"); err != nil {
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
	items, err = reopened.List()
	if err != nil || len(items) != 1 {
		t.Fatalf("reopened list: %v %v", items, err)
	}
	got := items[0]
	if got.Position != 42 || got.Duration != 100 || !got.Favorite || got.Series != "Gokaiger" || got.LastPlayed == 0 {
		t.Fatalf("metadata lost: %+v", got)
	}
	if err := reopened.SaveProgress(id, 100, 100, true); err != nil {
		t.Fatal(err)
	}
	if err := reopened.SaveProgress(id, 20, 100, false); err != nil {
		t.Fatal(err)
	}
	items, _ = reopened.List()
	if !items[0].Watched {
		t.Fatal("replaying should preserve watched status")
	}
	if err := reopened.SetWatched(id, false); err != nil {
		t.Fatal(err)
	}
	items, _ = reopened.List()
	if items[0].Watched || items[0].Position != 0 {
		t.Fatal("mark unwatched must reset progress")
	}
}

func TestImportIsAtomicAndProgressValidated(t *testing.T) {
	l, path, _ := fixture(t)
	if err := l.Import([]string{path, path + ".missing"}, "Team", "episode"); err == nil {
		t.Fatal("expected missing file error")
	}
	items, err := l.List()
	if err != nil || len(items) != 0 {
		t.Fatal("partial import committed", items, err)
	}
	if err := l.Import([]string{path}, " ", "episode"); err == nil {
		t.Fatal("blank series accepted")
	}
	if err := l.Import([]string{path}, "Team", "invalid"); err == nil {
		t.Fatal("invalid kind accepted")
	}
	if err := l.Import([]string{path}, "Team", "episode"); err != nil {
		t.Fatal(err)
	}
	items, _ = l.List()
	for _, values := range [][2]float64{{-1, 100}, {1010, 100}, {1, 0}, {math.NaN(), 100}, {1, math.Inf(1)}} {
		if err := l.SaveProgress(items[0].ID, values[0], values[1], false); err == nil {
			t.Fatalf("invalid progress accepted: %v", values)
		}
	}
	if err := l.SetFavorite("missing", true); err == nil {
		t.Fatal("missing video accepted")
	}
}

func TestMediaRangesAuthorizationAndMissingFiles(t *testing.T) {
	l, path, _ := fixture(t)
	if err := l.Import([]string{path}, "Team", "episode"); err != nil {
		t.Fatal(err)
	}
	items, _ := l.List()
	handler := mediaHandler(l, "secret")
	goodPath := "/secret/" + items[0].ID
	for _, test := range []struct {
		path, method, byteRange string
		status                  int
		body                    string
	}{
		{goodPath, "GET", "bytes=2-5", http.StatusPartialContent, "2345"},
		{goodPath, "HEAD", "", http.StatusOK, ""},
		{"/wrong/" + items[0].ID, "GET", "", http.StatusNotFound, ""},
		{"/secret/missing", "GET", "", http.StatusNotFound, ""},
		{goodPath, "POST", "", http.StatusMethodNotAllowed, ""},
		{goodPath, "GET", "bytes=99-100", http.StatusRequestedRangeNotSatisfiable, ""},
	} {
		req := httptest.NewRequest(test.method, test.path, nil)
		if test.byteRange != "" {
			req.Header.Set("Range", test.byteRange)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != test.status {
			t.Fatalf("%s: got status %d want %d", test.path, w.Code, test.status)
		}
		if test.body != "" && w.Body.String() != test.body {
			t.Fatalf("wrong range: %q", w.Body.String())
		}
		if test.status == http.StatusPartialContent && w.Header().Get("Content-Range") != "bytes 2-5/10" {
			t.Fatal("missing content range")
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", goodPath, nil))
	if w.Code != http.StatusNotFound {
		t.Fatal("missing file should return 404")
	}
}

func TestMediaServerLifecycle(t *testing.T) {
	l, path, _ := fixture(t)
	if err := l.Import([]string{path}, "Team", "episode"); err != nil {
		t.Fatal(err)
	}
	items, _ := l.List()
	server, err := StartMedia(l)
	if err != nil {
		if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
			t.Skipf("environment blocks loopback listeners: %v", err)
		}
		t.Fatal(err)
	}
	defer server.Close()
	response, err := http.Get(server.URL(items[0].ID))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil || string(content) != "0123456789" {
		t.Fatalf("stream failed: %q %v", content, err)
	}
}
