package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"

	"github.com/thetnaingtn/sentai-fanatic/internal/library"
	"github.com/thetnaingtn/sentai-fanatic/internal/metadata/fandom"
	"github.com/thetnaingtn/sentai-fanatic/internal/sources/zokaj"
	"github.com/thetnaingtn/sentai-fanatic/server/frontend"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	library *library.Library
	media   *library.MediaServer
	zokaj   *zokaj.Client
	fandom  *fandom.Client
}

type ImportResult struct {
	Videos          []library.Video `json:"videos"`
	MetadataWarning string          `json:"metadataWarning"`
}

func (a *App) BrowseZokaj(page string) (zokaj.Catalog, error) {
	return a.zokaj.Browse(a.ctx, page)
}
func (a *App) SearchZokaj(query string, refresh bool) (zokaj.Catalog, error) {
	return a.zokaj.Search(a.ctx, query, refresh)
}

func (a *App) CollectionArtwork(series string) (string, error) {
	page, cover, err := a.library.CollectionArtwork(series)
	if err != nil || cover != "" {
		return cover, err
	}
	u, err := url.Parse(page)
	if err != nil {
		return "", err
	}
	query := u.Query()
	query.Del("ep")
	u.RawQuery = query.Encode()
	cover, err = a.zokaj.Artwork(a.ctx, u.String())
	if err != nil || cover == "" {
		return cover, err
	}
	return cover, a.library.SaveCollectionArtwork(series, cover)
}
func (a *App) ImportZokaj(page string) (ImportResult, error) {
	series, err := a.zokaj.Series(a.ctx, page)
	if err != nil {
		return ImportResult{}, err
	}
	enriched, metadataErr := a.fandom.Enrich(a.ctx, series)
	result := ImportResult{}
	if metadataErr != nil {
		slog.Warn("Fandom metadata incomplete", "collection", series.Title, "error", metadataErr)
		result.MetadataWarning = "Collection added. Some Fandom metadata could not be loaded; available titles were kept. Add the collection again to retry."
	}
	if err := a.library.ImportZokaj(enriched); err != nil {
		return ImportResult{}, err
	}
	result.Videos, err = a.library.List()
	return result, err
}
func (a *App) OpenFandomPage(page string) error {
	address, err := fandom.PageURL(page)
	if err != nil {
		return err
	}
	runtime.BrowserOpenURL(a.ctx, address)
	return nil
}

func (a *App) ZokajPlayback(id string) (zokaj.Playback, error) {
	page, err := a.library.OnlinePage(id)
	if err != nil {
		return zokaj.Playback{}, err
	}
	result, err := a.zokaj.Playback(a.ctx, page)
	if err != nil {
		return result, err
	}
	if err := a.library.MarkOpened(id); err != nil {
		return result, err
	}
	if err := a.library.SaveThumbnail(id, result.ThumbnailURL); err != nil {
		slog.Warn("could not save video thumbnail", "video", id, "error", err)
	}
	return result, nil
}
func (a *App) OpenZokajPage(page string) error {
	address, err := zokaj.PageURL(page)
	if err != nil {
		return err
	}
	runtime.BrowserOpenURL(a.ctx, address)
	return nil
}

func (a *App) ListVideos() ([]library.Video, error) { return a.library.List() }
func (a *App) DeleteCollection(series string) error { return a.library.DeleteCollection(series) }
func (a *App) SaveProgress(id string, position, duration float64, completed bool) error {
	return a.library.SaveProgress(id, position, duration, completed)
}
func (a *App) SetFavorite(id string, value bool) error { return a.library.SetFavorite(id, value) }
func (a *App) SetWatched(id string, value bool) error  { return a.library.SetWatched(id, value) }
func (a *App) MediaURL(id string) (string, error) {
	if _, err := a.library.File(id); err != nil {
		return "", fmt.Errorf("video not found: %w", err)
	}
	return a.media.URL(id), nil
}

func run() error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "sentai-fanatic")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	collection, err := library.Open(filepath.Join(dir, "library.sqlite3"))
	if err != nil {
		return err
	}
	defer collection.Close()
	media, err := library.StartMedia(collection)
	if err != nil {
		return err
	}
	defer media.Close()
	assets, err := frontend.Assets()
	if err != nil {
		return err
	}
	app := &App{library: collection, media: media, zokaj: zokaj.NewClient(), fandom: fandom.NewClient()}
	return wails.Run(&options.App{
		Title: "Sentai Fanatic", Width: 1360, Height: 900, MinWidth: 960, MinHeight: 680,
		BackgroundColour: &options.RGBA{R: 13, G: 15, B: 20, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		Mac: &mac.Options{
			Preferences: &mac.Preferences{FullscreenEnabled: mac.Enabled},
		},
		OnStartup: func(ctx context.Context) { app.ctx = ctx },
		Bind:      []interface{}{app},
	})
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// FetchMissingReleaseYears is explicit and only reads collection page metadata.
func (a *App) FetchMissingReleaseYears() ([]library.Video, error) {
	videos, err := a.library.List()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	missing := 0
	for _, video := range videos {
		if video.Source != "zokaj" || video.ReleaseYear != 0 || seen[video.Series] {
			continue
		}
		seen[video.Series] = true
		year, fetchErr := a.zokaj.ReleaseYear(a.ctx, video.SourceURL)
		if fetchErr != nil || year == 0 {
			missing++
			continue
		}
		if err := a.library.SaveReleaseYear(video.Series, year); err != nil {
			return nil, err
		}
	}
	if missing > 0 {
		return nil, fmt.Errorf("Release years could not be found for %d collections. Other years were saved; you can retry later.", missing)
	}
	return a.library.List()
}
