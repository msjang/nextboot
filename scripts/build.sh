#!/usr/bin/env bash
# Local build for the host OS/arch.
#
# NOTE: the menu-bar app uses cgo (fyne.io/systray -> Cocoa), so it cannot be
# cross-compiled. nextboot is macOS/Intel only anyway: bless --nextonly is an
# EFI facility and is unsupported on Apple Silicon.
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p bin
echo "Building nextboot for $(go env GOOS)/$(go env GOARCH)…"
go build -o bin/nextboot     ./cmd/nextboot
go build -o bin/nextboot-gui ./cmd/nextboot-gui
echo "→ bin/nextboot"
echo "→ bin/nextboot-gui"
