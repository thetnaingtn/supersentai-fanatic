# Sentai Fanatic

A personal, desktop-first Super Sentai video library built with Go, Wails, React, and SQLite.

The app focuses on watching from Zokaj: search for a series, add it to your collection, and watch its episodes in order. Favorites, watched status, the last episode opened, and collection covers are saved locally. Movies have their own view. Manual video-file import is not offered.

Zokaj integration supports browsing its public Super Sentai catalog, adding a series or movie by URL, syncing published episodes into the library, and opening published player embeds. Downloading, external subtitle import, and editable episode metadata are pending. No video files are bundled.

## Run the desktop app

Requirements: Go 1.25 or later for the desktop module, Node 22.12 or later, pnpm, and the [Wails v2 platform prerequisites](https://v2.wails.io/docs/gettingstarted/installation/). On macOS, install Xcode Command Line Tools.

From the project root:

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
cd desktop
go mod tidy
wails dev
```

Ensure your Go bin directory is on PATH. Wails installs/builds the frontend in `web/` using pnpm, as configured in `desktop/wails.json`. The launcher is a separate Go module in `desktop/`; the existing HTTP/gRPC entry point in `cmd/` remains available.

To package the desktop application, run `wails build` from `desktop/`.

## Local storage

The SQLite library is stored in the system's user configuration directory under `sentai-fanatic/library.sqlite3` (on macOS, `~/Library/Application Support/sentai-fanatic/`). It holds collection metadata, source page links, cover URLs, favorites, watched status, and the last episode opened. Zokaj video files are not downloaded or stored by the app; playback happens in the source's embedded player. The WebView may maintain its own temporary browser cache.

Previously imported local entries remain readable for compatibility. Removing the manual import flow does not delete those entries or their original files.

## Watch from Zokaj

1. Restart the desktop app after updating the Go code (`cd desktop` then `wails dev`).
2. Choose **Browse Zokaj** in the sidebar or at the top of the library.
3. Use **Search Super Sentai** to search titles across catalog pages, then choose **Add to library** on a result. Search ignores capitalization and matches all words you enter. **Clear** returns to browsing. The first search reads the catalog; subsequent searches use a ten-minute cache, and **Refresh** reloads it. You can also paste a Zokaj series/movie URL into **Have a series or movie link?**, for example, `https://zokaj.com/no-1-sentai-gozyuger.html`.
4. Open the added collection and choose an episode. The app resolves the published player link each time you open it.
5. Use **Next episode**, favorite controls, and **Mark watched** to track your viewing.

When an episode guide provides a title, episodes appear as **Episode 01 (Title)** throughout the library and player. Episodes without a title retain **Episode 01**. Re-add an existing series through **Browse Zokaj** to refresh its titles while keeping favorites and watched status.

Collection cards display the published series/movie cover. Covers are saved with new imports; existing Zokaj collections fetch missing artwork automatically when displayed and cache the URL in the library. Missing or unreadable covers use the shield fallback. Card artwork stays aligned at the top even when titles wrap onto multiple lines.

To remove a collection, click the trash button on its card. A confirmation dialog names the collection and shows its video count. **Cancel** leaves it unchanged; **Delete collection** removes all of that collection's library entries, including favorites and watched status. It does not remove files or affect the source website. The confirm button shows **Deleting…** and is disabled while the operation runs. You can add the collection again later.

The source adapter reads public HTML headings, numbered episode buttons/links, and explicit iframe/player links. It only requests HTTPS pages on `zokaj.com` and accepts published player URLs on `s.zokaj.net`. It does not execute page scripts, infer missing episode ranges, or fetch video files. Re-adding a series syncs listed episodes while preserving favorites and watched status. Existing local libraries gain source columns automatically without losing their data.

The app remembers the last online episode opened, but cannot observe playback time inside a separate-origin player. Online episodes therefore use manual watched tracking; precise timestamp resume is unavailable for embedded streams. The source player may show ads. If it refuses embedding, needs a browser session, or has no published embed link, use **Open on Zokaj**. The embedded frame is isolated from desktop bindings and cannot open popups or navigate the app window.

If the catalog fails to load, try pasting the series URL. If importing also fails, the error may indicate a network failure, site challenge, or changed page layout. No hidden stream extraction or fallback URL guessing is performed.

## Frontend preview and checks

```sh
cd web
pnpm install
pnpm run dev
pnpm run build
pnpm run lint
```

The browser preview is at `http://localhost:8888`. Browsing Zokaj, adding collections, and playback require the desktop Go bindings, so those controls are disabled in a standalone browser. The production frontend builds into `server/frontend/dist/` for Go embedding.

From the root module:

```sh
go test ./...
```

Tests cover persisted progress/favorites, duplicate import, import atomicity, invalid progress, media authorization, byte ranges, missing files, catalog/episode parsing, published player discovery, source URL and redirect restrictions, HTTP failures, page size limits, and migration of existing libraries. The listener lifecycle test skips only when the environment explicitly denies binding a local port. Desktop module compilation is separate from the root tests.

## Validation in the development sandbox

The React production build, lint for the new UI files, root Go tests, and desktop module compilation have been checked. Full frontend lint still reports three pre-existing empty-interface errors in the old product UI components. The loopback listener lifecycle test skips because this sandbox denies local port binding; the request/byte-range handlers are tested without a socket.

Live Zokaj HTML could be inspected only through the web reader. Shell DNS access to Zokaj is blocked, and the browser tool could not connect. Source parsing has therefore been checked against synthetic fixtures reflecting the visible page structure, not a downloaded HTML snapshot. The catalog parser and live iframe playback need a desktop smoke test on a machine with site access. A successful build does not establish that the source currently permits or serves a working embed.
