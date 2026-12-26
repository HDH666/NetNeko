#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=0 GOARCH=arm64
out=.build
if [[ $# == 1 && $1 == --tray ]]; then
    out=.build/tray
    python3 scripts/tray/prepare.py
    flags=(-modfile=.build/tray.mod)
    # Keep the profile honest even if the upstream dependency graph changes.
    deps=$(go list "${flags[@]}" -deps .)
    if grep -E '^(crypto(/|$)|net/http|encoding/json|github.com/egoist/mygo/internal/(bridge|update))' <<<"$deps"; then
        echo "Unexpected tray dependency" >&2
        exit 1
    fi
elif [[ $# == 0 ]]; then
    # The full framework imports net/http even for offline applications.
    flags=(-tags nethttpomithttp2 -gcflags='net/...=-l' -gcflags='crypto/...=-l' -gcflags='encoding/...=-l')
else
    echo "Usage: $0 [--tray]" >&2
    exit 2
fi
app="$out/NetNeko.app"
mkdir -p "$app/Contents/"{MacOS,Resources}
cp assets/Info.plist "$app/Contents/"
cp assets/AppIcon.icns "$app/Contents/Resources/"
if [[ "$out" == .build/tray ]]; then
    cp .build/mygo-tray/LICENSE "$app/Contents/Resources/MyGo-LICENSE.txt"
fi
go build -trimpath -ldflags="-s -w" "${flags[@]}" -o "$app/Contents/MacOS/NetNeko" .
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
