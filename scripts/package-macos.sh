#!/usr/bin/env bash
# Package the macOS build: "nextboot.app" (menu-bar agent) plus the nextboot CLI,
# zipped for release.
#
# amd64 ONLY, deliberately. bless --nextonly is an EFI facility that does not
# exist on Apple Silicon, so an arm64 build would only ever refuse to start
# (ADR-0010). The app is cgo (systray), so on an Apple-Silicon CI runner it is
# cross-built with `clang -arch x86_64` — no Intel runner needed.
#
# Usage: scripts/package-macos.sh [version]
set -euo pipefail
cd "$(dirname "$0")/.."

VER="${1:-0.0.0-dev}"
VER_NUM="${VER#v}"

APP="dist/nextboot.app"
rm -rf dist build
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources" build

echo "Building menu-bar app (cgo, amd64)…"
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 CC="clang -arch x86_64" \
	go build -trimpath -ldflags "-s -w" -o "$APP/Contents/MacOS/nextboot-gui" ./cmd/nextboot-gui

echo "Building CLI (pure Go, amd64)…"
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
	go build -trimpath -ldflags "-s -w" -o dist/nextboot ./cmd/nextboot

[ -f assets/AppIcon.icns ] || ./scripts/make-icns.sh
cp assets/AppIcon.icns "$APP/Contents/Resources/AppIcon.icns"

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>nextboot</string>
	<key>CFBundleDisplayName</key><string>nextboot</string>
	<key>CFBundleIdentifier</key><string>io.github.msjang.nextboot</string>
	<key>CFBundleExecutable</key><string>nextboot-gui</string>
	<key>CFBundleIconFile</key><string>AppIcon</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>${VER_NUM}</string>
	<key>CFBundleVersion</key><string>${VER_NUM}</string>
	<key>LSMinimumSystemVersion</key><string>11.0</string>
	<!-- Menu-bar only: no Dock tile, no menu bar of its own. -->
	<key>LSUIElement</key><true/>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

echo "Zipping…"
# App and CLI zip names must differ by more than case — GitHub release asset
# names collide case-insensitively — hence the "-cli-" in the CLI zip.
ditto -c -k --keepParent "$APP" "dist/nextboot-macos-amd64.zip"
( cd dist && zip -q "nextboot-cli-macos-amd64.zip" nextboot )

echo "→ dist/nextboot-macos-amd64.zip"
echo "→ dist/nextboot-cli-macos-amd64.zip"
