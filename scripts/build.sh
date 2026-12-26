#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
[[ $# == 0 ]] || { echo "Usage: $0" >&2; exit 2; }
export MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=0 GOARCH=arm64

# Guard against pulling network and window support back into the tray app.
deps=$(go list -deps .)
if grep -E '^(crypto(/|$)|net/http|encoding/json|github.com/egoist/mygo/internal/(bridge|update))' <<<"$deps"; then
    echo "Unexpected tray dependency" >&2
    exit 1
fi

app=.build/NetNeko.app
mkdir -p "$app/Contents/"{MacOS,Resources}
cp assets/Info.plist "$app/Contents/"
cp assets/AppIcon.icns "$app/Contents/Resources/"
cp third_party/mygo/LICENSE "$app/Contents/Resources/MyGo-LICENSE.txt"
go build -trimpath -ldflags="-s -w" -o "$app/Contents/MacOS/NetNeko" .
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
