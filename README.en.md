<p align="center"><img src="docs/NetNeko.png" width="160" alt="Rāna Kaname with upload and download arrows"></p>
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

The build targets macOS 13 on Apple silicon. Install Go 1.27.3. The build disables CGO and uses purego to call macOS system libraries and AppKit.

```sh
CGO_ENABLED=0 go test ./...
./scripts/build.sh
open .build/NetNeko.app
```

With Python 3 installed, run `./scripts/package-dmg.sh` to create a disk image in `.build/`. Open it and drag NetNeko into Applications. Local builds use an ad hoc signature and are not notarized.

### Project layout

| Path | Purpose |
| --- | --- |
| `main.go` | MyGo tray, refresh timer and login item |
| `monitor.go` | Per-interface deltas, totals and formatting |
| `native_darwin.go` | macOS 64-bit counters and continuous clock |
| `render_darwin.go` | Two-row template image and login error dialog |
| `assets/`, `docs/` | App resources and high-resolution illustration |
| `scripts/` | Build, signing and DMG packaging |

A Go and MyGo rewrite of [NetHero](https://github.com/HDH666/NetHero), derived from [NetworkSpeedBar](https://github.com/eiis/NetworkSpeedBar) · [MIT](LICENSE)

### Experimental tray-only build

Install Python 3 and run the following from the repository root. The default build still uses the full MyGo module.

```sh
./scripts/build.sh --tray
CGO_ENABLED=0 go test -modfile=.build/tray.mod ./...
./scripts/package-dmg.sh --tray
```

The app and disk image are in `.build/tray/`. Both builds use the same bundle identifier. Quit NetNeko before switching builds. Quitting clears the session totals.

This local profile targets MyGo 0.11.1 on Apple silicon with macOS 13 or later. The generator in `scripts/tray/` reuses MyGo’s tray, native menus, main-thread queue and login service. It leaves out windows, WebView, IPC and the updater. It supports only the APIs NetNeko uses and leaves the Go module cache unchanged. Review the extraction rules before upgrading MyGo.
