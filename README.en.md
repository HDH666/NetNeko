<p align="center"><img src="assets/NetNeko.png" width="160" alt="Rāna Kaname with upload and download arrows"></p>
<h1 align="center">NetNeko</h1>
<p align="center">A little cat watching network speeds from your Mac menu bar.<br>
Powered by <a href="https://github.com/egoist/mygo">MyGo</a>. Inspired by MyGO!!!!!<br>
<a href="README.md">中文</a></p>

Still syncing files? Wondering how much of your hotspot data you’ve used? Glance at the two rows for current speeds and click for session totals.

### On duty 🐾

- **↑ Upload** sits above **↓ Download**. Both refresh every two seconds. Units scale by 1024, with K meaning 1024 bytes per second.
- **0B** means no traffic. **–** means a rate isn’t available yet, often just after waking up.
- Select **重置统计** to reset totals, **开机自启** to launch at login, or **退出** to quit. Totals last until reset or quit.

NetNeko reads byte counters from active en interfaces, including local network traffic. It skips VPN tunnel interfaces to avoid double counting. It never inspects packet contents or sends statistics anywhere.

### Run locally

Use an Apple silicon Mac running macOS 13 or later. Install Go 1.27.3 and the Xcode Command Line Tools, then run these commands from the repository root.

```sh
./scripts/check.sh
./scripts/build.sh
open .build/NetNeko.app
```

Source and tests live in [internal/app](internal/app). The build disables CGO and uses [purego](https://github.com/ebitengine/purego) to call macOS system libraries and AppKit.

### Package a disk image

Install Python 3. The first run creates a virtual environment in `.build/dmg-tools/` and downloads the packaging tools.

```sh
./scripts/package-dmg.sh
(cd .build && shasum -a 256 -c NetNeko-*.dmg.sha256)
```

Open the DMG in `.build/` and drag NetNeko into Applications. Local builds use an ad hoc signature and are not notarized.

Publish a GitHub Release with a tag matching the version in `assets/Info.plist` (e.g. `v0.1.0`). [Release DMG](.github/workflows/release.yml) runs the tests and attaches the DMG and SHA-256 checksum. Manual runs only produce a workflow artifact kept for seven days. Both builds use ad hoc signing without Apple notarization.

### Credits and licenses

NetNeko is a Go and MyGo rewrite of [NetHero](https://github.com/HDH666/NetHero), derived from [NetworkSpeedBar](https://github.com/eiis/NetworkSpeedBar).

The project code uses the [MIT license](LICENSE). The [MyGo tray adaptation](third_party/mygo/README.md) retains its upstream MIT license. The app ships licenses for NetNeko, MyGo, purego and Go in `Contents/Resources/`.
