<p align="center"><a href="https://connect-orrery.github.io/orrery/ja/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>PC は家に、続きはどこででも。行く先々の画面が、見ちがえる。</b><br>あなたのいる場所が、Studio になる。どの画面の向こうにも、いちばんの PC と AI。</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/ja/">公式サイトを見る →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <b>日本語</b> ·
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

Orrery は、PC の画面をテレビ、タブレット、ノート PC、スマホへリアルタイムに届けます。ゲームも、ファイルも、AI との会話も、目の前の画面で開けます。

Studio PC とは、家でいちばんいい Windows パソコンのこと。画面のほうは、手もとにあるものがほぼ何でも使えます。

<p align="center"><img src="../../docs/images/screens.ja.svg" alt="Studio PC と、その画面を映す家の中のデバイス、リモートワーク先、別の家、スマホ"></p>

## できること

| 例 | どうなるか |
| --- | --- |
| **リビングが、ゲームセンターに** | テレビで Steam を開けば、ライブラリがまるごと目の前に。あとはゲームパッドを手に、ソファへ。 |
| **ケーブルのいらない、2 枚目のモニター** | モニターの横にタブレットを置くだけで、デスクトップが広がります。古いノート PC でも大丈夫。 |
| **持ち歩くのは、軽いノート PC だけ** | グラフィックボードもソフトもファイルも、家で待っています。ノート PC は軽いほどいい。 |
| **友だちと分け合う** | 友だちは、自分の家のテレビで遊べます。許可するのはゲームパッドだけ。日曜日になれば、アクセスは自動で終わります。 |
| **テレビが重いわけを、AI に聞く** | メモリ、ストレージ、アプリをひととおり調べて、原因を教えてくれます。 |
| **[Google TV を身軽に](#ai-で-google-tv-を大掃除)** | 一度も開いていないプリインストールアプリを、AI が見つけます。「はい」と答えればオフにして、そのぶんのメモリを空けます。 |

<img src="../../docs/images/home-light.ja.webp" alt="Orrery のデバイス一覧">

## 家でも外でも、同じ PC

最大 4K・120fps、HDR 対応。

- **家ではローカルネットワーク（LAN）**：Wi-Fi でも有線でも。映像は家の外に出ません。
- **外ではインターネット**：Tailscale が暗号化し、ルーターのポートを開ける必要はありません。中国本土の App Store には Tailscale がないため、そこの iPhone では AmneziaWG を使います。
- **表示方法は自由**：PC の画面はついたまま、画面が 1 つ増えます。この画面だけを使うことも、PC と同じものを映すこともできます。切断すると PC のデスクトップは元どおりです。
- **権限は画面ごと**：見るだけ、ゲームパッド、タッチ、フルコントロール。期限も付けられます。
- **スマホがリモコンになる**：デバイスの確認、PC のロック、タッチパッドとキーボードとしての利用。
- **手持ちのデバイスで使える**：Android TV、Google TV、Apple TV、iOS、Android、Windows、macOS、Linux。

<p align="center">
  <img src="../../docs/images/device-light.ja.webp" width="560" alt="デバイスのページ：権限と表示モード">
  <img src="../../docs/images/touchpad-light.ja.webp" width="213" alt="タッチパッドとキーボードとして使うスマホ">
</p>

<details>
<summary>権限の詳細</summary>

| 権限 | 表示とアプリの起動 | ゲームパッド | タッチとマウス | キーボード |
| --- | :-: | :-: | :-: | :-: |
| 画面だけ | ✓ | – | – | – |
| 画面とゲームパッド | ✓ | ✓ | – | – |
| 画面とタップ | ✓ | – | ✓ | – |
| すべて操作 | ✓ | ✓ | ✓ | ✓ |

どの権限でも、クリップボード、ファイル転送、サーバーコマンドは使えません。

</details>

### どのくらい速い？

グラフィックボードが映像をハードウェアエンコードし、画面へ送り出します。120fps を出すには、1 フレームを 8.3 ミリ秒（ms）以内に処理する必要があります。4K の 1 フレームのエンコードに実際にかかる時間は、およそ：

| グラフィックボード | 4K の 1 フレーム | 向いている画質 |
| --- | --- | --- |
| RTX 40 シリーズ | 3.4 ms | 4K・120fps |
| RTX 3060 | 4–5 ms | 4K・120fps |
| GTX 1060 | 7–8 ms | 4K・60fps、または 1440p・120fps |

同じ世代なら、手ごろなカードも最上位のカードも、エンコードの速さはほぼ同じ。ネットワークと画面にも、それぞれ少しずつ遅れがあります。もし映像がカクついたら、原因が PC かネットワークかデバイスか、Orrery が教えます。途中で映像を保存したり変換したりするサーバーはありません。

## AI の手は、PC の外にも届く

AI はあなたの Studio PC にいて、どの画面からでも話しかけられます。アドオンを入れれば、ほかのデバイスの中を調べ、手を加えることもできます。Android の root 化は不要。変更の前には、必ずあなたに確認します。

Claude Code、Codex、Cursor のほか、MCP（Model Context Protocol）に対応した AI なら何でも使えます。

### アドオン

テレビ、タブレット、ノート PC では、ハードウェアもシステムも違います。アドオンは、そのどれか一つに合わせて作られます。だから、中のことをよく知っています。

最初の 3 つは Android TV と Google TV 用。一つはハードウェアとシステムを読み取り、一つは使わないアプリを整理し、もう一つはホーム画面を広告のないものに替えます。ほかの画面にも広げていきます。

| アドオン | プラットフォーム | 用途 |
| --- | --- | --- |
| [テレビレポート](../../addons/android-tv/device-insight) | Android TV、Google TV | ハードウェア、ソフトウェア、映像性能、設定を読み取る |
| [テレビを整理](../../addons/android-tv/system-debloat) | Android TV、Google TV | 不要なアプリを無効にし、元に戻す |
| [すっきりしたホーム画面](../../addons/android-tv/home-screen) | Android TV、Google TV | ホーム画面を広告のないものに替え、元にも戻せる |

アドオンづくりには誰でも参加でき、プラットフォームも問いません。[自分で作る](../../sdk/PROTOCOL.md)のも、[あなたの画面に足りないものを教える](https://github.com/connect-orrery/orrery/issues)のも歓迎です。

### AI で Google TV を大掃除

多くのテレビには、買った日から、頼んだ覚えのないアプリが並んでいます。ストア、デモ、体験版。勝手に起動して、もともと少ないメモリを埋めてしまいます。テレビをつないで、PC の AI エージェントにひとこと：

> Orrery を使って、テレビの片づけを手伝って。

Orrery で「AI に任せる」を選んでもかまいません。

1. **まず、様子を見る**：メモリとストレージの空きと、入っているアプリを確かめます。
2. **何を使うか、たずねる**：使っているものは、そのまま。ほかのアプリは、何のためのものか、オフにすると何が使えなくなるかを説明します。
3. **承認してから、オフにする**：1 回に最大 10 個、すべて名前を挙げます。
4. **最後に、もう一度確かめる**：ホーム画面、キーボード、ストリーミングがすべて動いてから、次の回へ。

残るのは、自分で選んだアプリと、ゆとりのあるメモリ。ほかのアプリも削除はせず、オフにしただけ。いつでも呼び戻せます。

<p align="center">
  <img src="../../docs/images/addons-light.ja.webp" width="720" alt="空きメモリの少ないテレビのレポートと、それを片づけるアドオン">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.ja.webp" width="720" alt="承認を待つ、AI からの変更の申請">
</p>

## しくみ

開くのは Orrery だけ。残りはすべて Orrery がインストールし、更新があれば知らせ、デバイスの追加も一つずつ案内します。

<p align="center"><img src="../../docs/images/parts.ja.svg" alt="Studio PC の Orrery が、ストリーミングエンジン、あなたの AI、ローカルネットワーク、Tailscale、各デバイスの Moonlight をつなぐ"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo)：PC 側のストリーミングエンジン
- [Moonlight](https://moonlight-stream.org)：各デバイスのアプリ
- [Tailscale](https://tailscale.com)：リモート接続

## インストール

必要なもの：Intel または AMD の 64 ビットプロセッサで動く Windows 10 または 11 と、ハードウェア動画エンコードに対応したグラフィックボード。いまのところ対応しているのは Windows だけです。今後、ほかの OS に対応する可能性もあります。

1. [最新リリース](https://github.com/connect-orrery/orrery/releases/latest)から `OrrerySetup.exe` をダウンロードして実行します。SmartScreen が表示されたら、**詳細情報**、**実行** の順に選びます。
2. 画面の案内に沿って設定します。ストリーミングエンジンと、リモート接続を使う場合は Tailscale もインストールされます。
3. **デバイスを追加** を選び、デバイスに合わせた手順に進みます。

> [!TIP]
> すでに Sunshine、Apollo、Vibepollo をお使いですか？ペアリング済みのデバイスはそのまま残ります。Orrery は Vibepollo を使い、ほかの 2 つはこれに置き換えます。

### AI にインストールを任せる

Claude Code、Codex、Cursor など、あなたの PC でコマンドを実行できる AI に貼り付けてください。

```text
この Windows PC に Orrery をインストールするのを手伝ってください。まず下のガイドを読み、順番どおりに進めてください。実行する前に、その手順で何をするのかを教えてください。

https://connect-orrery.github.io/orrery/install.md
```

## セキュリティ

Orrery にはアカウントもテレメトリーもありません。ネットワークの公開範囲、権限、ダウンロードの検証方法は [SECURITY.md](../../SECURITY.md) をご覧ください。

## 貢献

不具合の報告やアイデアは [Issues](https://github.com/connect-orrery/orrery/issues) へ、アドオンと翻訳はプルリクエストでお寄せください。詳しくは [CONTRIBUTING.md](../../CONTRIBUTING.md) をご覧ください。

## ライセンス

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Orrery がお役に立ったら、GitHub でスターを。ほかの人が見つけやすくなります。</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery は今も、これからも無料です。<a href="https://buymeacoffee.com/c6c6not">コーヒーを一杯、またはトークンを少しおごる</a></p>
