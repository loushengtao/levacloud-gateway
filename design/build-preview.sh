#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
bundle="dist/Levacloud Panel Preview.app"
contents="$bundle/Contents"
assets="$contents/Resources"
mkdir -p "$contents/MacOS" "$assets/design/icons" "$assets/web"
swiftc -O design/MenuPreview.swift -o "$contents/MacOS/PanelPreview"
cp design/index.html design/prototype.css design/prototype.js "$assets/design/"
cp design/icons/*.svg "$assets/design/icons/"
cp web/meridian.css web/brand.svg "$assets/web/"
cp macos/Gateway.icns "$assets/"
cat > "$contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>PanelPreview</string>
<key>CFBundleIdentifier</key><string>cc.levacloud.gateway.design-preview</string>
<key>CFBundleName</key><string>Levacloud Panel Preview</string>
<key>CFBundleDisplayName</key><string>Levacloud 面板预览</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>Gateway.icns</string>
<key>CFBundleVersion</key><string>1</string>
<key>CFBundleShortVersionString</key><string>1.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$bundle"
