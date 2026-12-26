#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
./scripts/build.sh "$@"
out=.build
if [[ ${1:-} == --tray ]]; then out=.build/tray; fi
version=$(plutil -extract CFBundleShortVersionString raw assets/Info.plist)
name="NetNeko-$version-arm64.dmg"
tools=.build/dmg-tools
if [[ ! -x "$tools/bin/dmgbuild" ]]; then
    python3 -m venv "$tools"
    "$tools/bin/python" -m pip install --disable-pip-version-check -q dmgbuild==1.6.5 ds-store==1.3.4 mac-alias==2.2.4
fi
stage=$(mktemp -d .build/dmg.XXXXXXXX)
trap 'rm -rf "$stage"' EXIT
"$tools/bin/python" -m dmgbuild -s scripts/dmg.py -D "app=$PWD/$out/NetNeko.app" NetNeko "$stage/$name"
hdiutil verify -quiet "$stage/$name"
(cd "$stage" && shasum -a 256 "$name" > "$name.sha256")
mv "$stage/$name" "$stage/$name.sha256" "$out/"
