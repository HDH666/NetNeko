#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export CGO_ENABLED=0

# The local MyGo module is outside the root module's ./... pattern.
for module in . third_party/mygo; do
    (
        cd "$module"
        go mod tidy -diff
        go vet ./...
        go test -count=1 ./...
    )
done
plutil -lint assets/Info.plist
