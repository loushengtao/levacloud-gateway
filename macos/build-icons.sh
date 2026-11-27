#!/bin/sh
set -eu
assets="$1"
mark=design/icons/pigeon.svg
# Render the native template and Finder icon from the same wing-bar silhouette.
sips -s format png "$mark" --out "$assets/pigeon-template.png" >/dev/null
icon_work=$(mktemp -d "${TMPDIR:-/tmp}/pigeon-icon.XXXXXXXX")
iconset="$icon_work/Pigeon.iconset"
mkdir "$iconset"
{
  echo '<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024">'
  echo '<rect x="56" y="56" width="912" height="912" rx="200" fill="#23394a"/>'
  echo '<g transform="translate(144 135) scale(11.5)">'
  sed -n '/<path /,/"\/>/p' "$mark" | sed 's/fill="#23394a"/fill="#f4f1e7"/'
  echo '</g></svg>'
} > "$icon_work/app.svg"
sips -s format png "$icon_work/app.svg" --out "$icon_work/Pigeon.png" >/dev/null
for size in 16 32 128 256 512; do
  sips -z "$size" "$size" "$icon_work/Pigeon.png" --out "$iconset/icon_${size}x${size}.png" >/dev/null
  retina=$((size * 2))
  sips -z "$retina" "$retina" "$icon_work/Pigeon.png" --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$assets/Pigeon.icns"
cp "$icon_work/Pigeon.png" dist/Pigeon.png
# Remove only the private scratch directory created by this build.
find "$icon_work" -depth -delete
