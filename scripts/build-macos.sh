#!/bin/bash
set -euo pipefail

if [[ "$(uname -s)" != "Darwin" ]]; then
  printf 'Build this app on macOS.\n' >&2
  exit 1
fi

project_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
app_dir="$project_dir/desktop/build/bin/Sentai Fanatic.app"
archive_path="$project_dir/desktop/build/bin/Sentai-Fanatic-macOS-$(uname -m).zip"
release_version="${RELEASE_VERSION:-0.1.0}"
# CFBundle versions contain only numbers; keep any prerelease suffix in the release tag.
bundle_version="${release_version#v}"
bundle_version="${bundle_version%%[-+]*}"
if [[ ! "$bundle_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'RELEASE_VERSION must have the form v1.2.3 or 1.2.3 (with an optional suffix).\n' >&2
  exit 1
fi

pnpm --dir "$project_dir/web" run build
mkdir -p "$app_dir/Contents/MacOS" "$app_dir/Contents/Resources"

(
  cd "$project_dir/desktop"
  CGO_ENABLED=1 CGO_LDFLAGS="${CGO_LDFLAGS:-} -framework UniformTypeIdentifiers" \
    go build -buildvcs=false -tags desktop,production -ldflags '-w -s' \
      -o "$app_dir/Contents/MacOS/Sentai Fanatic" .
)

# Generate every macOS icon size from the project's selected artwork.
icon_source="$project_dir/assets/sentai-fanatic-icon.png"
icon_work_dir="$(mktemp -d "${TMPDIR:-/tmp}/sentai-icon.XXXXXX")"
trap 'rm -rf "$icon_work_dir"' EXIT
iconset_dir="$icon_work_dir/Sentai.iconset"
mkdir -p "$iconset_dir"
for icon_size in 16 32 128 256 512; do
  sips -z "$icon_size" "$icon_size" "$icon_source" \
    --out "$iconset_dir/icon_${icon_size}x${icon_size}.png" >/dev/null
  retina_size=$((icon_size * 2))
  sips -z "$retina_size" "$retina_size" "$icon_source" \
    --out "$iconset_dir/icon_${icon_size}x${icon_size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset_dir" -o "$app_dir/Contents/Resources/iconfile.icns"
# Keep Wails builds on the same artwork.
sips -z 1024 1024 "$icon_source" --out "$project_dir/desktop/build/appicon.png" >/dev/null

cat > "$app_dir/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleName</key><string>Sentai Fanatic</string>
  <key>CFBundleDisplayName</key><string>Sentai Fanatic</string>
  <key>CFBundleExecutable</key><string>Sentai Fanatic</string>
  <key>CFBundleIdentifier</key><string>com.thetnaingtn.sentaifanatic</string>
  <key>CFBundleVersion</key><string>0.1.0</string>
  <key>CFBundleShortVersionString</key><string>0.1.0</string>
  <key>CFBundleIconFile</key><string>iconfile</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSAppTransportSecurity</key><dict>
    <key>NSAllowsLocalNetworking</key><true/>
  </dict>
</dict></plist>
PLIST

/usr/libexec/PlistBuddy -c "Set :CFBundleVersion $bundle_version" "$app_dir/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $bundle_version" "$app_dir/Contents/Info.plist"
plutil -lint "$app_dir/Contents/Info.plist"
codesign --force --deep --sign - "$app_dir"
codesign --verify --deep --strict "$app_dir"
ditto -c -k --sequesterRsrc --keepParent "$app_dir" "$archive_path"

printf '\nApp: %s\nZip: %s\n' "$app_dir" "$archive_path"
