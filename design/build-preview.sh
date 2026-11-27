#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
bundle="dist/Pigeon Preview.app"
contents="$bundle/Contents"
assets="$contents/Resources"
mkdir -p "$contents/MacOS" "$assets/design/icons" "$assets/web"
swiftc -O design/MenuPreview.swift -o "$contents/MacOS/PanelPreview"
cp design/index.html design/prototype.css design/prototype.js design/preferences.js design/settings.css design/settings.js design/preview-release.json "$assets/design/"
cp design/icons/*.svg "$assets/design/icons/"
if [ -f "$assets/design/icons/pigeon-illustration.webp" ]; then unlink "$assets/design/icons/pigeon-illustration.webp"; fi
cp web/meridian.css "$assets/web/"
# Render the native template and Finder icon from the same wing-bar silhouette.
sips -s format png design/icons/pigeon.svg --out "$assets/pigeon-template.png" >/dev/null
icon_work=$(mktemp -d "${TMPDIR:-/tmp}/pigeon-icon.XXXXXXXX")
iconset="$icon_work/Pigeon.iconset"
mkdir "$iconset"
{
  echo '<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024">'
  echo '<rect x="56" y="56" width="912" height="912" rx="200" fill="#23394a"/>'
  echo '<g transform="translate(144 135) scale(11.5)">'
  sed -n '/<path /,/"\/>/p' design/icons/pigeon.svg | sed 's/fill="#23394a"/fill="#f4f1e7"/'
  echo '</g></svg>'
} > "$icon_work/app.svg"
sips -s format png "$icon_work/app.svg" --out "dist/Pigeon.png" >/dev/null
for size in 16 32 128 256 512; do
  sips -z "$size" "$size" dist/Pigeon.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
  retina=$((size * 2))
  sips -z "$retina" "$retina" dist/Pigeon.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$assets/Pigeon.icns"
# Remove only the private scratch directory created by this build.
find "$icon_work" -depth -delete
cat > "$contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>PanelPreview</string>
<key>CFBundleIdentifier</key><string>cc.levacloud.gateway.design-preview</string>
<key>CFBundleName</key><string>Pigeon Preview</string>
<key>CFBundleDisplayName</key><string>Pigeon 设计预览</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>Pigeon.icns</string>
<key>CFBundleVersion</key><string>2</string>
<key>CFBundleShortVersionString</key><string>1.1</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$bundle"
