<p align="center"><img src="assets/NetNeko.png" width="160" alt="白发异色瞳的要乐奈和一对网速箭头"></p>
<h1 align="center">NetNeko</h1>
<p align="center">一只蹲在 Mac 菜单栏里看网速的小猫。ฅ^•ﻌ•^ฅ<br>
Powered by <a href="https://github.com/egoist/mygo">MyGo</a>. Inspired by MyGO!!!!!<br>
<a href="README.en.md">English</a></p>

网盘还在同步吗？连手机热点用了多少流量？抬眼看速度，点一下看累计。NetNeko 每两秒更新一次，数字变了，箭头和单位还在原位。

### 猫猫值班中 🐾

- 上排 **↑ 上传**，下排 **↓ 下载**。单位按 1024 自动换算，K 表示每秒 1024 字节。
- **0B** 表示没有流量，**–** 表示暂时算不出速度，比如刚连上 Wi-Fi 或刚唤醒时。
- 点击菜单栏查看本次运行的累计流量。选择「重置统计」或退出应用会清零。勾选「开机自启」后，下次登录猫猫也在。

NetNeko 读取本机启用的 en 系列网卡计数，不重复加上 VPN 隧道流量。统计包含局域网流量，不读取通信内容，也不上传统计。

### 在自己的 Mac 上跑起来

支持搭载 Apple 芯片、运行 macOS 13 或更高版本的 Mac。请安装 Go 1.27.3 和 Xcode 命令行工具，在仓库根目录执行以下命令。

```sh
./scripts/check.sh
./scripts/build.sh
open .build/NetNeko.app
```

源码和测试在 [internal/app](internal/app)。构建关闭 CGO，通过 [purego](https://github.com/ebitengine/purego) 调用 macOS 系统库和 AppKit。

### 制作安装包

需要 Python 3。首次打包会在 `.build/dmg-tools/` 创建虚拟环境并下载打包工具。

```sh
./scripts/package-dmg.sh
(cd .build && shasum -a 256 -c NetNeko-*.dmg.sha256)
```

打开 `.build/` 下的 DMG，将 NetNeko 拖入「应用程序」。本地构建使用临时签名，未经 Apple 公证。

在 GitHub 发布与 `assets/Info.plist` 版本对应的 Release（如 `v0.1.0`）后，[Release DMG](.github/workflows/release.yml) 会自动测试、打包并上传 DMG 和 SHA-256 校验文件。在 Actions 中手动运行只生成保留 7 天的构建产物。两种方式均使用临时签名，未经 Apple 公证。

### 来源与许可

基于 [NetHero](https://github.com/HDH666/NetHero) 用 Go 和 MyGo 重写，源自 [NetworkSpeedBar](https://github.com/eiis/NetworkSpeedBar)。

项目代码采用 [MIT 许可证](LICENSE)。[MyGo 托盘版](third_party/mygo/README.md) 保留上游 MIT 许可证。应用包的 `Contents/Resources/` 中附有项目、MyGo、purego 和 Go 的许可证。
