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
sh macos/build-icons.sh "$assets"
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
