#!/usr/bin/env bash
# Render assets/AppIcon.icns from tools/appicon.
set -euo pipefail
cd "$(dirname "$0")/.."

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
set="$tmp/AppIcon.iconset"
mkdir -p "$set"

for s in 16 32 128 256 512; do
	go run ./tools/appicon "$s"          "$set/icon_${s}x${s}.png"
	go run ./tools/appicon "$((s * 2))"  "$set/icon_${s}x${s}@2x.png"
done

mkdir -p assets
iconutil -c icns "$set" -o assets/AppIcon.icns
echo "→ assets/AppIcon.icns"
