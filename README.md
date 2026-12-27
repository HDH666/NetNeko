<p align="center"><img src="docs/NetNeko.png" width="160" alt="白发异色瞳的要乐奈和一对网速箭头"></p>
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

检查脚本会分别检查主模块和内置的 MyGo 模块，并运行测试。检查和构建均关闭 CGO，通过 [purego](https://github.com/ebitengine/purego) 调用 macOS 系统库和 AppKit。

### 制作安装包

需要 Python 3。首次打包会在 `.build/dmg-tools/` 创建虚拟环境并下载打包工具。

```sh
./scripts/package-dmg.sh
(cd .build && shasum -a 256 -c NetNeko-*.dmg.sha256)
```

打开 `.build/` 下的 DMG，将 NetNeko 拖入「应用程序」。本地构建使用临时签名，未经 Apple 公证。

### 项目结构

| 文件 | 用途 |
| --- | --- |
| `main.go` | MyGo 菜单栏、定时刷新和登录项 |
| `monitor.go` | 按网卡计算差值、累计流量和格式化 |
| `network_darwin.go` | 读取 macOS 的 64 位网卡计数和连续时钟 |
| `render_darwin.go` | 用系统字体绘制双行模板图，显示登录项错误提示 |
| `atlas_darwin.go` | 缓存系统字体的数字、箭头和单位，按网速拼合模板图 |
| `assets/`、`docs/` | 应用资源和高清插图 |
| `third_party/mygo/` | MyGo 0.11.1 的 macOS 托盘源码和 MIT 许可证 |
| `scripts/` | 构建、签名和 DMG 打包 |

测试文件与对应源码放在一起。`*_darwin.go` 和 `*_darwin_test.go` 仅用于 macOS。

### 来源与许可

基于 [NetHero](https://github.com/HDH666/NetHero) 用 Go 和 MyGo 重写，源自 [NetworkSpeedBar](https://github.com/eiis/NetworkSpeedBar)。

项目代码采用 [MIT 许可证](LICENSE)。[MyGo 托盘版](third_party/mygo/README.md) 保留上游 MIT 许可证。应用包的 `Contents/Resources/` 中附有项目、MyGo、purego 和 Go 的许可证。
