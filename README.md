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

面向 Apple 芯片 Mac，构建目标为 macOS 13。需要 Go 1.27.3。构建脚本关闭 CGO，通过 purego 调用 macOS 的系统库和 AppKit。

```sh
CGO_ENABLED=0 go test ./...
./scripts/build.sh
open .build/NetNeko.app
```

制作安装包还需要 Python 3。执行 `./scripts/package-dmg.sh`，在 `.build/` 里打开 DMG，把 NetNeko 拖入「应用程序」。本地构建使用临时签名，未经 Apple 公证。

### 项目结构

| 文件 | 用途 |
| --- | --- |
| `main.go` | MyGo 菜单栏、定时刷新和登录项 |
| `monitor.go` | 按网卡计算差值、累计流量和格式化 |
| `native_darwin.go` | 读取 macOS 的 64 位网卡计数和连续时钟 |
| `render_darwin.go` | 用系统字体绘制双行模板图，显示登录项错误提示 |
| `assets/`、`docs/` | 应用资源和高清插图 |
| `scripts/` | 构建、签名和 DMG 打包 |

基于 [NetHero](https://github.com/HDH666/NetHero) 用 Go 和 MyGo 重写，源自 [NetworkSpeedBar](https://github.com/eiis/NetworkSpeedBar) · [MIT](LICENSE)

### 实验性纯托盘构建

安装 Python 3 后，在项目根目录执行以下命令。普通构建仍使用完整版 MyGo。

```sh
./scripts/build.sh --tray
CGO_ENABLED=0 go test -modfile=.build/tray.mod ./...
./scripts/package-dmg.sh --tray
```

应用和安装包在 `.build/tray/`。两版使用相同的应用标识，请先退出正在运行的 NetNeko 再切换，退出会清零本次流量。

这是 NetNeko 针对 MyGo 0.11.1 的本地裁剪方案，限 macOS 13 以上的 Apple 芯片 Mac。`scripts/tray/` 从固定版本生成独立模块，保留菜单栏、主线程调度和登录项，省去窗口、WebView、IPC 和更新器。它仅支持本项目使用的 API，不改动 Go 模块缓存。升级 MyGo 时需要重新核对源码提取规则。
