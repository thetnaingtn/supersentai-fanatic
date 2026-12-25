// Package library manages the user's local video collection.
package library

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"

	_ "github.com/mattn/go-sqlite3"
)

type Video struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Series       string  `json:"series"`
	Kind         string  `json:"kind"`
	Path         string  `json:"path"`
	Position     float64 `json:"position"`
	Duration     float64 `json:"duration"`
	Favorite     bool    `json:"favorite"`
	Watched      bool    `json:"watched"`
	LastPlayed   int64   `json:"lastPlayed"`
	Source       string  `json:"source"`
	SourceURL    string  `json:"sourceUrl"`
	CoverURL     string  `json:"coverUrl"`
	Summary      string  `json:"summary"`
	MetadataURL  string  `json:"metadataUrl"`
	ThumbnailURL string  `json:"thumbnailUrl"`
	ReleaseYear  int     `json:"releaseYear"`
}

type Library struct{ db *sql.DB }

func Open(path string) (*Library, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout = 5000;
	CREATE TABLE IF NOT EXISTS videos (
	 id TEXT PRIMARY KEY, title TEXT NOT NULL, series TEXT NOT NULL,
	 kind TEXT NOT NULL CHECK(kind IN ('episode', 'movie')), path TEXT NOT NULL UNIQUE,
	 position REAL NOT NULL DEFAULT 0, duration REAL NOT NULL DEFAULT 0,
	 favorite INTEGER NOT NULL DEFAULT 0, watched INTEGER NOT NULL DEFAULT 0,
	 last_played INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	if err := migrateSources(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Library{db: db}, nil
}

// Add source columns to existing local-only libraries without replacing data.
func migrateSources(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(videos)`)
	if err != nil {
		return err
	}
	columns := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, kind string
		var value any
		if err := rows.Scan(&cid, &name, &kind, &notnull, &value, &pk); err != nil {
			rows.Close()
			return err
		}
		columns[name] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if !columns["source"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN source TEXT NOT NULL DEFAULT 'local'`); err != nil {
			return err
		}
	}
	if !columns["source_url"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN source_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !columns["cover_url"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN cover_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !columns["summary"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN summary TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !columns["metadata_url"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN metadata_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !columns["thumbnail_url"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN thumbnail_url TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !columns["release_year"] {
		if _, err := tx.Exec(`ALTER TABLE videos ADD COLUMN release_year INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (l *Library) Close() error { return l.db.Close() }

// DeleteCollection removes library records only. It never deletes video files.
func (l *Library) DeleteCollection(series string) error {
	if strings.TrimSpace(series) == "" {
		return errors.New("choose a collection to delete")
	}
	result, err := l.db.Exec(`DELETE FROM videos WHERE series=?`, series)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("collection not found")
	}
	return nil
}

func (l *Library) List() ([]Video, error) {
	rows, err := l.db.Query(`SELECT id,title,series,kind,path,position,duration,favorite,watched,last_played,source,source_url,cover_url,summary,metadata_url,thumbnail_url,release_year FROM videos ORDER BY series,title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Video{}
	for rows.Next() {
		var v Video
		if err := rows.Scan(&v.ID, &v.Title, &v.Series, &v.Kind, &v.Path, &v.Position, &v.Duration, &v.Favorite, &v.Watched, &v.LastPlayed, &v.Source, &v.SourceURL, &v.CoverURL, &v.Summary, &v.MetadataURL, &v.ThumbnailURL, &v.ReleaseYear); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

// ImportZokaj syncs public episode page references, preserving watch history.
// Embed URLs are resolved at playback time and never stored as video files.
func (l *Library) ImportZokaj(series zokaj.Series) error {
	if strings.TrimSpace(series.Title) == "" || len(series.Episodes) == 0 {
		return errors.New("Zokaj collection has no episodes")
	}
	if series.Kind != "episode" && series.Kind != "movie" {
		return errors.New("invalid Zokaj video kind")
	}
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, ep := range series.Episodes {
		address, err := zokaj.PageURL(ep.URL)
		if err != nil {
			return err
		}
		key := "zokaj:" + address
		digest := sha256.Sum256([]byte(key))
		id := hex.EncodeToString(digest[:])
		_, err = tx.Exec(`INSERT INTO videos(id,title,series,kind,path,source,source_url,cover_url,summary,metadata_url,release_year)
		 VALUES(?,?,?,?,?,'zokaj',?,?,?,?,?) ON CONFLICT(path) DO UPDATE SET
		 title=CASE WHEN excluded.metadata_url!='' OR videos.metadata_url='' THEN excluded.title ELSE videos.title END,
		 series=excluded.series,kind=excluded.kind,
 release_year=CASE WHEN excluded.release_year>0 THEN excluded.release_year ELSE videos.release_year END,
		 cover_url=CASE WHEN excluded.cover_url!='' THEN excluded.cover_url ELSE videos.cover_url END,
		 summary=CASE WHEN excluded.metadata_url!='' AND ? THEN excluded.summary ELSE videos.summary END,
		 metadata_url=CASE WHEN excluded.metadata_url!='' THEN excluded.metadata_url ELSE videos.metadata_url END`, id, ep.Title, series.Title, series.Kind, key, address, series.CoverURL, ep.Summary, ep.MetadataURL, series.ReleaseYear, ep.SummaryChecked)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (l *Library) CollectionArtwork(series string) (page, cover string, err error) {
	err = l.db.QueryRow(`SELECT source_url,cover_url FROM videos WHERE series=? AND source='zokaj' ORDER BY cover_url DESC LIMIT 1`, series).Scan(&page, &cover)
	return
}

func (l *Library) SaveCollectionArtwork(series, cover string) error {
	return changed(l.db.Exec(`UPDATE videos SET cover_url=? WHERE series=? AND source='zokaj'`, cover, series))
}

func (l *Library) OnlinePage(id string) (string, error) {
	var address string
	err := l.db.QueryRow(`SELECT source_url FROM videos WHERE id=? AND source='zokaj'`, id).Scan(&address)
	if err != nil {
		return "", err
	}
	return zokaj.PageURL(address)
}

func (l *Library) MarkOpened(id string) error {
	return changed(l.db.Exec(`UPDATE videos SET last_played=? WHERE id=? AND source='zokaj'`, time.Now().UnixMilli(), id))
}

func (l *Library) SaveThumbnail(id, address string) error {
	if address == "" {
		return nil
	}
	return changed(l.db.Exec(`UPDATE videos SET thumbnail_url=? WHERE id=? AND source='zokaj'`, address, id))
}

// Import validates the entire selection before committing it. Reimporting a file
// preserves its metadata and watch progress.
func (l *Library) Import(paths []string, series, kind string) error {
	series = strings.TrimSpace(series)
	if series == "" {
		return errors.New("enter a series or collection name")
	}
	if kind != "episode" && kind != "movie" {
		return errors.New("invalid video type")
	}
	files := make([]string, 0, len(paths))
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			return fmt.Errorf("open selected video: %w", err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return errors.New("select regular video files")
		}
		switch strings.ToLower(filepath.Ext(abs)) {
		case ".mp4", ".m4v", ".mov", ".webm", ".mkv":
		default:
			return fmt.Errorf("unsupported video extension: %s", filepath.Ext(abs))
		}
		files = append(files, abs)
	}
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, path := range files {
		digest := sha256.Sum256([]byte(path))
		id := hex.EncodeToString(digest[:])
		title := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if _, err := tx.Exec(`INSERT INTO videos(id,title,series,kind,path) VALUES(?,?,?,?,?) ON CONFLICT(path) DO NOTHING`, id, title, series, kind, path); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("video not found")
	}
	return nil
}

func (l *Library) SaveProgress(id string, position, duration float64, completed bool) error {
	if math.IsNaN(position) || math.IsNaN(duration) || math.IsInf(position, 0) || math.IsInf(duration, 0) || position < 0 || duration <= 0 || position > duration+1 {
		return errors.New("invalid playback position or duration")
	}
	return changed(l.db.Exec(`UPDATE videos SET position=?,duration=?,last_played=?,watched=CASE WHEN ? THEN 1 ELSE watched END WHERE id=? AND source='local'`, math.Min(position, duration), duration, time.Now().UnixMilli(), completed, id))
}

func (l *Library) SetFavorite(id string, favorite bool) error {
	return changed(l.db.Exec(`UPDATE videos SET favorite=? WHERE id=?`, favorite, id))
}

func (l *Library) SetWatched(id string, watched bool) error {
	return changed(l.db.Exec(`UPDATE videos SET watched=?,position=0 WHERE id=?`, watched, id))
}

func (l *Library) File(id string) (string, error) {
	var path string
	err := l.db.QueryRow(`SELECT path FROM videos WHERE id=? AND source='local'`, id).Scan(&path)
	return path, err
}

// SaveReleaseYear fills missing metadata without changing watch history.
func (l *Library) SaveReleaseYear(series string, year int) error {
	if year < 1900 || year > 2199 {
		return errors.New("invalid release year")
	}
	_, err := l.db.Exec(`UPDATE videos SET release_year=? WHERE series=? AND source='zokaj' AND release_year=0`, year, series)
	return err
}
