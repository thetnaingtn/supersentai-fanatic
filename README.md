# Sentai Fanatic

A personal, desktop-first Super Sentai video library built with Go, Wails, React, and SQLite.

The app focuses on watching from Zokaj: search for a series, add it to your collection, and watch its episodes in order. Favorites, watched status, the last episode opened, and collection covers are saved locally. My Library contains nested Series and Movies views, each counting collections rather than episodes. Collections can be sorted by name (A–Z or Z–A) or release year (newest or oldest); episode order stays unchanged. Release years are read from explicitly labelled Zokaj release metadata and saved in SQLite. Use **Fetch missing years** to update existing collections without changing watch history. Unknown years sort last and can be retried later. Manual video-file import is not offered.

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

For a standalone app on your current Mac, you can also run this from the project root:

```sh
./scripts/build-macos.sh
```

This builds and embeds the frontend, compiles the production Go executable, packages a locally signed app, and creates an archive:

- `desktop/build/bin/Sentai Fanatic.app`
- `desktop/build/bin/Sentai-Fanatic-macOS-arm64.zip` on Apple Silicon (or `x86_64.zip` on Intel)

In Finder, drag **Sentai Fanatic.app** to your Desktop or Applications folder, then double-click it. Running the packaged app does not require `wails dev`, a frontend development server, Go, or Node. It uses the saved library in Application Support. Re-run the build script after code changes and replace your installed copy while it is closed.

## Automated releases

The [release workflow](.github/workflows/release.yml) builds on native GitHub-hosted runners and publishes a GitHub Release when you push a version tag such as `v1.0.0`. All four builds and their Go backend tests must succeed before publication. Tags with a suffix such as `v1.0.0-beta.1` create prereleases.

Release downloads include:

- `Sentai-Fanatic-macOS-arm64.zip` for Apple Silicon Macs.
- `Sentai-Fanatic-macOS-x86_64.zip` for Intel Macs.
- `Sentai-Fanatic-Windows-amd64.zip` containing the Windows x64 executable.
- `Sentai-Fanatic-Linux-amd64.tar.gz` containing the Linux x64 executable.
- `SHA256SUMS.txt` for verifying the downloads.

After merging the workflow, create a release from the intended commit:

```sh
git tag v1.0.0
git push origin v1.0.0
```

You can also use **Actions → Release desktop app → Run workflow** to check packaging without publishing a release. Manual runs upload packages as workflow artifacts retained for 14 days. GitHub shows this manual trigger after the workflow reaches the default branch; select the branch you want to build when running it.

No additional secrets are required: publishing uses the workflow's `GITHUB_TOKEN`. macOS apps use ad hoc signing, without Apple notarization, and Windows executables are unsigned, so operating system security prompts may appear. Windows uses Wails' WebView2 download bootstrapper when the runtime is missing (internet access is required). Linux packages target Ubuntu 24.04 or compatible distributions and require GTK 3 and WebKitGTK 4.1 at runtime (`sudo apt-get install libgtk-3-0t64 libwebkit2gtk-4.1-0` on Ubuntu 24.04); they are not standalone packages for every Linux distribution.

The macOS build script also accepts `RELEASE_VERSION=v1.0.0` to set the app bundle version; local builds default to `0.1.0`.

## Local storage

The SQLite library is stored in the system's user configuration directory under `sentai-fanatic/library.sqlite3` (on macOS, `~/Library/Application Support/sentai-fanatic/`). It holds collection metadata, source page links, cover URLs, favorites, watched status, and the last episode opened. Zokaj video files are not downloaded or stored by the app; playback happens in the source's embedded player. The WebView may maintain its own temporary browser cache.

Previously imported local entries remain readable for compatibility. Removing the manual import flow does not delete those entries or their original files.

## Watch from Zokaj

1. Restart the desktop app after updating the Go code (`cd desktop` then `wails dev`).
2. Choose **Browse Zokaj** in the sidebar or at the top of the library.
   Scroll down in the dialog to load more titles automatically. Browse cards display catalog covers and share the collection library’s card height, artwork height, spacing, and title styling, with a shield fallback for unavailable images. Loaded titles stay visible; there are no previous/next page controls. If loading more titles fails, use **Retry** without losing the existing list.
3. Use **Search Super Sentai** to search titles across catalog pages, then choose **Add to library** on a result. Search ignores capitalization and matches all words you enter. **Clear** returns to browsing. The first search reads the catalog; subsequent searches use a ten-minute cache, and **Refresh** reloads it. You can also paste a Zokaj series/movie URL into **Have a series or movie link?**, for example, `https://zokaj.com/no-1-sentai-gozyuger.html`.
   Adding a title keeps the dialog open. The added card fades out and the remaining cards slide into its place. Titles already in your library are hidden in catalog and search results, including on later pages. Reduced-motion preferences disable these animations. To refresh an existing collection, paste its Zokaj URL into the link field.
4. Close the browse dialog, open the added collection, and choose an episode. The app resolves the published player link each time you open it.
5. Use **Next episode**, favorite controls, and **Mark watched** to track your viewing.

Adding a collection also attempts to match it to [RangerWiki on Fandom](https://powerrangers.fandom.com/). Matched Fandom episode titles take precedence and appear as **Episode 01 (Title)** throughout the library and player, with a Fandom source link beside the episode. A matching movie uses its Fandom title. Matching is conservative: unrelated titles, sequels, and unmatched episode numbers retain Zokaj metadata. Playback URLs and available episode numbers always come from Zokaj. Re-add an existing series through **Browse Zokaj** to refresh metadata while keeping favorites and watched status.

Summaries appear directly below **Open on Zokaj** and **Mark watched** in the player. Spoilers are allowed. Fandom's **Synopsis** or **Summary** section is preferred, with **Plot** as a fallback. Wiki formatting, references, templates, and media are removed, and long descriptions are capped at about 180 words. The Fandom source link provides attribution and access to the full article. Summaries are no longer shown as collapsed previews in the episode list.

Fandom uses its public MediaWiki API, with a 25-second enrichment deadline and at most 50 episode revision pages per batch. If it is unavailable or the match is uncertain, the collection is still added and a notice explains that some metadata could not be loaded. Previously saved Fandom titles and summaries survive such fallback imports. Titles, summaries, and attribution URLs are stored in SQLite during collection add/re-add. Opening the library or an episode reads that saved metadata and makes no automatic Fandom requests, even if a summary is missing. Re-add a collection to explicitly refresh missing or outdated metadata. Fandom source links provide the original text, contributor history, and licensing details.

Collection cards display the published series/movie cover. Covers are saved with new imports; existing Zokaj collections fetch missing artwork automatically when displayed and cache the URL in the library. Missing or unreadable covers use the shield fallback. Card artwork stays aligned at the top even when titles wrap onto multiple lines.

Continue Watching displays the episode's published video poster or preview image when available, then falls back to the saved collection cover. Thumbnail URLs are saved in SQLite during the existing Zokaj playback-page lookup and survive restarts and collection refreshes. Displaying Continue Watching does not trigger a Fandom lookup or fetch a video file to generate an image. If every image is unavailable, the shield remains as a fallback. Click the image or the continue button to open the episode.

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

Live Zokaj and Fandom HTML could be inspected only through the web reader. Fandom enrichment is tested with synthetic API responses covering matching, title mapping, summary extraction and markup cleanup, fallback, and persistence; live API access remains unverified in this sandbox. Shell DNS access to Zokaj is blocked, and the browser tool could not connect. Source parsing has therefore been checked against synthetic fixtures reflecting the visible page structure, not a downloaded HTML snapshot. The catalog parser and live iframe playback need a desktop smoke test on a machine with site access. A successful build does not establish that the source currently permits or serves a working embed.
