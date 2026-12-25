<p align="center"><a href="https://connect-orrery.github.io/orrery/zh-tw/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>電腦在家，桌面隨行。所到之屏，煥然一新。</b><br>人在哪裡，Studio 就在哪裡。每個螢幕背後，都是你最強的電腦和 AI。</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/zh-tw/">到官網看看 →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <b>繁體中文</b> ·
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

Orrery 把電腦的畫面即時送到電視、平板、筆電和手機上。遊戲、檔案、跟 AI 的聊天，手邊是哪個螢幕，就在哪個螢幕上打開。

Studio PC 指的就是你家最好的那台 Windows 電腦。至於螢幕，手邊有什麼就用什麼。

<p align="center"><img src="../../docs/images/screens.zh-tw.svg" alt="Studio PC，畫面出現在家裡、另一個家、手機和遠端辦公用的電腦上"></p>

## 可以這樣用

| 場景 | 怎麼用 |
| --- | --- |
| **客廳變成遊戲廳** | 在電視上打開 Steam，整個遊戲庫都在眼前。拿起手把，坐下就玩。 |
| **不用接線的第二台螢幕** | 把平板往螢幕旁邊一放，桌面就寬了一截。舊筆電也一樣好用。 |
| **出門只帶輕薄筆電** | 顯示卡、軟體、檔案都在家裡待命，包包裡的電腦越輕越好。 |
| **和朋友一起玩** | 朋友坐在自己家的電視前就能玩。只給手把，不給鍵盤，到了週日自動收回。 |
| **電視為什麼慢，問 AI** | 記憶體、儲存空間、應用程式，它一樣樣看過，再告訴你問題出在哪裡。 |
| **[幫 Google TV 減減負擔](#用-ai-幫-google-tv-做個大掃除)** | 哪些內建應用程式你從沒打開過，AI 幫你找出來。你同意了它才關，占著的記憶體也就空出來了。 |

<img src="../../docs/images/home-light.zh-tw.webp" alt="Orrery 的裝置清單">

## 在家在外，都是同一台電腦

最高 4K 120 幀，支援 HDR。

- **在家走區域網路**：Wi-Fi 或網路線都行，畫面不出家門。
- **出門走網際網路**：由 Tailscale 加密，路由器不用開連接埠。中國大陸的 App Store 裡沒有 Tailscale，那裡的 iPhone 改用 AmneziaWG。
- **三種顯示方式**：電腦自己的螢幕亮著，再多一個螢幕。也可以只用這個螢幕，或者和電腦一樣。中斷連線以後，電腦的螢幕恢復原樣。
- **權限分開給**：只看畫面、用手把、能點按，還是完全控制，每台裝置各設各的，也能設定哪天到期。
- **手機就是遙控器**：看看誰連著，鎖定電腦，也能當觸控板和鍵盤用。
- **裝置幾乎不挑**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS 和 Linux。

<p align="center">
  <img src="../../docs/images/device-light.zh-tw.webp" width="560" alt="裝置頁面：權限和顯示方式">
  <img src="../../docs/images/touchpad-light.zh-tw.webp" width="213" alt="手機當觸控板和鍵盤">
</p>

<details>
<summary>各權限的具體範圍</summary>

| 權限 | 觀看和開啟應用程式 | 手把 | 觸控和滑鼠 | 鍵盤 |
| --- | :-: | :-: | :-: | :-: |
| 只看畫面 | ✓ | – | – | – |
| 看畫面和用手把 | ✓ | ✓ | – | – |
| 看畫面和點按 | ✓ | – | ✓ | – |
| 完全控制 | ✓ | ✓ | ✓ | ✓ |

任何權限都不能使用剪貼簿、傳輸檔案或執行伺服器命令。

</details>

### 有多快

畫面由顯示卡硬體編碼，再送往螢幕。要跑滿 120 幀，每幀最多只花 8.3 毫秒（ms）。而編碼一幀 4K 畫面，實際只要大約：

| 顯示卡 | 編碼一幀 4K | 適合 |
| --- | --- | --- |
| RTX 40 系列 | 3.4 ms | 4K 120 幀 |
| RTX 3060 | 4–5 ms | 4K 120 幀 |
| GTX 1060 | 7–8 ms | 4K 60 幀或 1440p 120 幀 |

同一代顯示卡裡，入門款和旗艦的編碼速度差不多。網路和螢幕會各添一點延遲。萬一畫面卡了，Orrery 會告訴你，是電腦、網路還是裝置拖了後腿。畫面一路上不經任何伺服器儲存或轉碼。

## AI 的本事，不止於電腦

你的 AI 就住在 Studio PC 上，從哪個螢幕都能跟它說話。裝上 Add-on，它還能看懂別的裝置，替你動手調整。Android 不用 root，每次改動都先經你同意。

Claude Code、Codex、Cursor 都可以，其他支援 MCP（Model Context Protocol）的 AI 也行。

### Add-on

電視、平板、筆電，硬體和系統各不相同。每個 Add-on 只為其中一種而寫，所以摸得透它的底細。

最早的三個給了 Android TV 和 Google TV：一個讀懂硬體和系統，一個清理用不到的應用程式，一個把桌面換成沒有廣告的。別的螢幕會陸續跟上。

| Add-on | 平台 | 用途 |
| --- | --- | --- |
| [電視報告](../../addons/android-tv/device-insight) | Android TV、Google TV | 讀取硬體、系統、影片能力和設定 |
| [清理電視](../../addons/android-tv/system-debloat) | Android TV、Google TV | 停用不需要的應用程式，並可恢復 |
| [清爽桌面](../../addons/android-tv/home-screen) | Android TV、Google TV | 把電視桌面換成沒有廣告的，也能換回來 |

Add-on 歡迎所有人參與，什麼平台都行。你可以[自己寫一個](../../sdk/PROTOCOL.md)，也可以[告訴我們你的螢幕還缺什麼](https://github.com/connect-orrery/orrery/issues)。

### 用 AI 幫 Google TV 做個大掃除

很多電視一開箱，就塞滿了你沒要過的應用程式：商店、展示、試用版。它們自己啟動，把本就不多的記憶體占滿。連上電視，跟電腦上的 AI agent 說一聲：

> 用 Orrery 幫我清理一下電視。

或者在 Orrery 裡點「交給你的 AI」，效果一樣。

1. **先摸清底細**：記憶體和儲存空間還剩多少，裝了哪些應用程式。
2. **問你平時用什麼**：你在用的，一個不動。其餘的，它會說清楚是做什麼的，關掉會少了什麼。
3. **你批准，它才關**：一輪最多 10 個，個個寫明名稱。
4. **關完再查一遍**：主畫面、鍵盤、串流都正常，才會開始下一輪。

最後留下的，是你自己選的應用程式，和寬裕的記憶體。其餘的只是關閉，並沒有刪除，隨時可以請回來。

<p align="center">
  <img src="../../docs/images/addons-light.zh-tw.webp" width="720" alt="一台記憶體所剩不多的電視的報告，以及清理它的 Add-on">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.zh-tw.webp" width="720" alt="AI 申請的修改，等待批准">
</p>

## 背後的運作

你只需要打開 Orrery。其餘的軟體由它來裝，有更新它會提醒，每新增一台裝置，它都會一步步帶著你做。

<p align="center"><img src="../../docs/images/parts.zh-tw.svg" alt="Studio PC 上的 Orrery 把串流引擎、你的 AI、區域網路、Tailscale 和每台裝置上的 Moonlight 串在一起"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：Studio PC 上的串流引擎
- [Moonlight](https://moonlight-stream.org)：各裝置上的應用程式
- [Tailscale](https://tailscale.com)：遠端連線

## 安裝

系統需求：使用 64 位元 Intel 或 AMD 處理器的 Windows 10 或 11，以及支援硬體視訊編碼的顯示卡。目前只支援 Windows，以後可能會加上其他系統。

1. 從[最新版本](https://github.com/connect-orrery/orrery/releases/latest)下載 `OrrerySetup.exe` 並執行。如果出現 SmartScreen 提示，選擇**其他資訊**，再選擇**仍要執行**。
2. 依照精靈完成設定。它會安裝串流引擎；需要遠端連線時，還會安裝 Tailscale。
3. 按一下**新增裝置**，依照對應裝置的步驟操作。

> [!TIP]
> 已經在用 Sunshine、Apollo 或 Vibepollo？配對過的裝置都還在。Orrery 用的是 Vibepollo，會用它取代另外兩個。

### 讓 AI 幫你安裝

把這段文字貼給 Claude Code、Codex、Cursor，或其他能在你電腦上執行指令的 AI。

```text
幫我在這台 Windows 電腦上安裝 Orrery。先讀完下面這份指南，再一步步照著做。每一步動手之前，先告訴我它會做什麼。

https://connect-orrery.github.io/orrery/install.md
```

## 安全

Orrery 沒有帳號，也不收集你的資訊。哪些部分對網路開放、每種權限能做什麼、怎樣驗證下載的檔案，都寫在 [SECURITY.md](../../SECURITY.md) 裡。

## 參與貢獻

遇到問題，或者有好主意，請到 [Issues](https://github.com/connect-orrery/orrery/issues) 告訴我們。Add-on 和翻譯歡迎直接提 PR，做法見 [CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 授權條款

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>如果 Orrery 幫到了你，點個星標能讓更多人找到它。</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery 現在免費，以後也免費。<a href="https://buymeacoffee.com/c6c6not">請我喝杯咖啡，或者贊助點 token</a></p>
