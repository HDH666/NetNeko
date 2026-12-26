#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=0 GOARCH=arm64
app=.build/NetNeko.app
mkdir -p "$app/Contents/"{MacOS,Resources}
cp assets/Info.plist "$app/Contents/"
cp assets/AppIcon.icns "$app/Contents/Resources/"
go build -trimpath -ldflags="-s -w" -o "$app/Contents/MacOS/NetNeko" .
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
