#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=0 GOARCH=arm64
app=.build/NetNeko.app
mkdir -p "$app/Contents/"{MacOS,Resources}
cp assets/Info.plist "$app/Contents/"
cp assets/AppIcon.icns "$app/Contents/Resources/"
# This tray app has no HTTP client. Omit HTTP/2 and limit code growth in
# transitive dependencies while keeping normal inlining for UI and sampling.
go build -trimpath -ldflags="-s -w" -tags nethttpomithttp2 \
    -gcflags='net/...=-l' -gcflags='crypto/...=-l' -gcflags='encoding/...=-l' \
    -o "$app/Contents/MacOS/NetNeko" .
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
