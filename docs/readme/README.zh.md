<p align="center"><a href="https://connect-orrery.github.io/orrery/zh/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>电脑在家，桌面随行。所到之屏，焕然一新。</b><br>人在哪里，Studio 就在哪里。每块屏幕背后，都是你最强的电脑和 AI。</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/zh/">去官网看看 →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <b>简体中文</b> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/connect-orrery/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/connect-orrery/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml"><img src="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery 把电脑的画面实时送到电视、平板、笔记本和手机上。游戏、文件、跟 AI 的聊天，手边是哪块屏幕，就在哪块屏幕上打开。

Studio PC 指的就是你家最好的那台 Windows 电脑。至于屏幕，手边有什么就用什么。

<p align="center"><img src="../../docs/images/screens.zh.svg" alt="Studio PC，画面出现在家里、另一个家、手机和远程办公用的电脑上"></p>

## 可以这样用

| 场景 | 怎么用 |
| --- | --- |
| **客厅变成游戏厅** | 在电视上打开 Steam，整个游戏库都在眼前。拿起手柄，坐下就玩。 |
| **不用接线的第二块显示器** | 把平板往显示器旁边一放，桌面就宽了一截。旧笔记本也一样好用。 |
| **出门只带轻薄本** | 显卡、软件、文件都在家里待命，包里的电脑越轻越好。 |
| **和朋友一起玩** | 朋友坐在自己家的电视前就能玩。只给手柄，不给键盘，到了周日自动收回。 |
| **电视为什么卡，问 AI** | 内存、存储、应用，它一样样看过，再告诉你问题出在哪儿。 |
| **[给 Google TV 减减负](#用-ai-给-google-tv-做个大扫除)** | 哪些自带应用你从没打开过，AI 替你找出来。你同意了它才关，占着的内存也就空出来了。 |

<img src="../../docs/images/home-light.zh.webp" alt="Orrery 的设备列表">

## 在家在外，都是同一台电脑

最高 4K 120 帧，支持 HDR。

- **在家走局域网**：Wi-Fi 或网线都行，画面不出家门。
- **出门走互联网**：由 Tailscale 加密，路由器不用开端口。中国大陆的 App Store 里没有 Tailscale，那里的 iPhone 改用 AmneziaWG。
- **三种显示方式**：电脑自己的屏幕亮着，再多一块屏幕。也可以只用这块屏幕，或者和电脑一样。断开以后，电脑的屏幕恢复原样。
- **权限分开给**：只看画面、用手柄、能点按，还是完全控制，每台设备各设各的，也能设定哪天到期。
- **手机就是遥控器**：看看谁连着，锁定电脑，也能当触控板和键盘用。
- **设备几乎不挑**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。

<p align="center">
  <img src="../../docs/images/device-light.zh.webp" width="560" alt="设备页面：权限和显示方式">
  <img src="../../docs/images/touchpad-light.zh.webp" width="213" alt="手机当触控板和键盘">
</p>

<details>
<summary>各权限的具体范围</summary>

| 权限 | 观看和打开应用 | 手柄 | 触摸和鼠标 | 键盘 |
| --- | :-: | :-: | :-: | :-: |
| 只看画面 | ✓ | – | – | – |
| 看画面和用手柄 | ✓ | ✓ | – | – |
| 看画面和点按 | ✓ | – | ✓ | – |
| 完全控制 | ✓ | ✓ | ✓ | ✓ |

任何权限都不能使用剪贴板、传输文件或执行服务器命令。

</details>

### 有多快

画面由显卡硬件编码，再送往屏幕。要跑满 120 帧，每帧最多只花 8.3 毫秒（ms）。而编码一帧 4K 画面，实际只要大约：

| 显卡 | 编码一帧 4K | 适合 |
| --- | --- | --- |
| RTX 40 系列 | 3.4 毫秒 | 4K 120 帧 |
| RTX 3060 | 4–5 毫秒 | 4K 120 帧 |
| GTX 1060 | 7–8 毫秒 | 4K 60 帧或 1440p 120 帧 |

同一代显卡里，入门款和旗舰的编码速度差不多。网络和屏幕会各添一点延迟。万一画面卡了，Orrery 会告诉你，是电脑、网络还是设备拖了后腿。画面一路上不经任何服务器保存或转码。

## AI 的本事，不止于电脑

你的 AI 就住在 Studio PC 上，从哪块屏幕都能跟它说话。装上 Add-on，它还能看懂别的设备，替你动手调整。安卓不用 root，每次改动都先经你同意。

Claude Code、Codex、Cursor 都可以，其他支持 MCP（Model Context Protocol）的 AI 也行。

### Add-on

电视、平板、笔记本，硬件和系统各不相同。每个 Add-on 只为其中一种而写，所以摸得透它的底细。

最早的三个给了 Android TV 和 Google TV：一个读懂硬件和系统，一个清理用不到的应用，一个把桌面换成没有广告的。别的屏幕会陆续跟上。

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [电视报告](../../addons/android-tv/device-insight) | Android TV、Google TV | 读取硬件、软件、视频能力和设置 |
| [清理电视](../../addons/android-tv/system-debloat) | Android TV、Google TV | 关闭不需要的应用，也能恢复 |
| [清爽桌面](../../addons/android-tv/home-screen) | Android TV、Google TV | 把电视桌面换成没有广告的，也能换回来 |

Add-on 欢迎所有人参与，什么平台都行。你可以[自己写一个](../../sdk/PROTOCOL.md)，也可以[告诉我们你的屏幕还缺什么](https://github.com/connect-orrery/orrery/issues)。

### 用 AI 给 Google TV 做个大扫除

很多电视一开箱，就塞满了你没要过的应用：商店、演示、试用版。它们自己启动，把本就不多的内存占满。连上电视，跟电脑上的 AI agent 说一声：

> 用 Orrery 帮我清理一下电视。

或者在 Orrery 里点「交给你的 AI」，效果一样。

1. **先摸清底细**：内存和存储还剩多少，装了哪些应用。
2. **问你平时用什么**：你在用的，一个不动。其余的，它会说清楚是做什么的，关掉会少了什么。
3. **你批准，它才关**：一轮最多 10 个，个个写明名字。
4. **关完再查一遍**：主屏幕、键盘、串流都正常，才会开始下一轮。

最后留下的，是你自己选的应用，和宽裕的内存。其余的只是关闭，并没有删除，随时可以请回来。

<p align="center">
  <img src="../../docs/images/addons-light.zh.webp" width="720" alt="一台内存所剩不多的电视的报告，以及清理它的 Add-on">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.zh.webp" width="720" alt="AI 申请的一项修改，等待批准">
</p>

## 背后的运作

你只需要打开 Orrery。其余的软件由它来装，有更新它会提醒，每添加一台设备，它都会一步步带着你做。

<p align="center"><img src="../../docs/images/parts.zh.svg" alt="Studio PC 上的 Orrery 把串流引擎、你的 AI、局域网、Tailscale 和每台设备上的 Moonlight 串在一起"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：Studio PC 上的串流引擎
- [Moonlight](https://moonlight-stream.org)：每台设备上的应用
- [Tailscale](https://tailscale.com)：从其他地方连接

## 安装

系统要求：使用 64 位 Intel 或 AMD 处理器的 Windows 10 或 11，以及支持硬件视频编码的显卡。目前只支持 Windows，以后可能会加上其他系统。

1. 从[最新版本](https://github.com/connect-orrery/orrery/releases/latest)下载 `OrrerySetup.exe` 并运行。如果出现 SmartScreen 提示，选择**更多信息**，再选择**仍要运行**。
2. 按照向导完成设置。它会安装串流引擎；需要远程连接时，还会安装 Tailscale。
3. 点击**添加设备**，按照对应设备的步骤操作。

> [!TIP]
> 已经在用 Sunshine、Apollo 或 Vibepollo？配对过的设备都还在。Orrery 用的是 Vibepollo，会用它换掉另外两个。

### 让 AI 帮你安装

把这段话粘贴给 Claude Code、Codex、Cursor，或者其他能在你电脑上运行命令的 AI。

```text
帮我在这台 Windows 电脑上安装 Orrery。先读完下面这份指南，再一步步照着做。每一步动手之前，先告诉我它会做什么。

https://connect-orrery.github.io/orrery/install.md
```

## 安全

Orrery 没有账号，也不收集你的信息。哪些部分对网络开放、每种权限能做什么、怎样验证下载的文件，都写在 [SECURITY.md](../../SECURITY.md) 里。

## 参与贡献

遇到问题，或者有好主意，请到 [Issues](https://github.com/connect-orrery/orrery/issues) 告诉我们。Add-on 和翻译欢迎直接提 PR，做法见 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 许可证

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>如果 Orrery 帮到了你，点个星标能让更多人找到它。</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery 现在免费，以后也免费。<a href="https://buymeacoffee.com/c6c6not">请我喝杯咖啡，或者赞助点 token</a></p>
