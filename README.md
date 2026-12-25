<p align="center"><a href="https://connect-orrery.github.io/orrery/"><img src="docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Your PC stays home. Everything on it comes along. Every screen you meet, made new.</b><br>Your Studio goes where you go. Behind every screen, your best PC and your AI.</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/">Visit the website →</a></h3>
<p align="center">
  <b>English</b> ·
  <a href="docs/readme/README.zh.md">简体中文</a> ·
  <a href="docs/readme/README.zh-tw.md">繁體中文</a> ·
  <a href="docs/readme/README.ja.md">日本語</a> ·
  <a href="docs/readme/README.ko.md">한국어</a> ·
  <a href="docs/readme/README.de.md">Deutsch</a> ·
  <a href="docs/readme/README.es.md">Español</a> ·
  <a href="docs/readme/README.fr.md">Français</a> ·
  <a href="docs/readme/README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/connect-orrery/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/connect-orrery/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml"><img src="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery streams your PC to your TV, tablet, laptop and phone, live. Your games, your files, the chat with your AI: open them on whichever screen you're at.

The Studio PC is the best computer in your house, running Windows. As for the screens, almost anything you already own will do.

<p align="center"><img src="docs/images/screens.svg" alt="The Studio PC, with its picture on screens at home, for remote work, in another home and on a phone"></p>

## What you can do with it

| Example | What happens |
| --- | --- |
| **Game night on the big screen** | Open Steam on the TV, and your whole library is there. Grab a gamepad and sink into the couch. |
| **A second monitor, minus the cable** | Stand a tablet next to your monitor, and your desktop gets wider. An old laptop works just as well. |
| **Pack the light laptop** | The graphics card, the programs and the files stay home, ready when you are. The lighter the laptop, the better. |
| **Share it with a friend** | They play from the TV at their place. Hand over a gamepad and nothing else, and on Sunday the access ends by itself. |
| **Ask why the TV is slow** | Your AI goes through its memory, storage and apps, then tells you what's holding it back. |
| **[Lighten the load on your Google TV](#spring-clean-your-google-tv-with-ai)** | The AI spots the preinstalled apps you never open. Say yes, and it turns them off and frees the memory they were using. |

<img src="docs/images/home-light.webp" alt="Orrery's list of devices">

## Home or away, it's the same PC

Up to 4K at 120 frames per second, with HDR.

- **At home, over your local network (LAN).** Wi-Fi or cable, and the picture never leaves the house.
- **Away, over the internet.** Encrypted by Tailscale, with no open ports on your router. iPhones from mainland China, where the App Store has no Tailscale, use AmneziaWG.
- **Three ways to show the PC.** The device is one more screen, and the PC's own stay on. You can also use only this screen, or show the same as the PC. Disconnect, and the PC's screens go back to the way they were.
- **Permissions for each device.** View only, gamepad, touch or full control, until whatever day you pick.
- **Your phone is the remote.** See what's connected, lock the PC, or use the phone as a touchpad and keyboard.
- **Works with what you have.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS and Linux.

<p align="center">
  <img src="docs/images/device-light.webp" width="560" alt="A device's page, with its permissions and display mode">
  <img src="docs/images/touchpad-light.webp" width="213" alt="The phone as a touchpad and keyboard">
</p>

<details>
<summary>Permissions in detail</summary>

| Role | Watch and open apps | Gamepad | Touch and mouse | Keyboard |
| --- | :-: | :-: | :-: | :-: |
| View only | ✓ | – | – | – |
| View and use a gamepad | ✓ | ✓ | – | – |
| View and tap | ✓ | – | ✓ | – |
| Full control | ✓ | ✓ | ✓ | ✓ |

No role can use the clipboard, transfer files or run server commands.

</details>

### How fast is it?

Your graphics card encodes the picture in hardware, then sends it off to the screen. For 120 frames per second, each frame may take 8.3 ms at most. Encoding one in 4K really takes only about:

| Graphics card | One 4K frame | Good for |
| --- | --- | --- |
| RTX 40 series | 3.4 ms | 4K at 120 frames per second |
| RTX 3060 | 4–5 ms | 4K at 120 frames per second |
| GTX 1060 | 7–8 ms | 4K at 60 or 1440p at 120 |

Within a generation, a budget card does this about as fast as a flagship. The network and the screen each add a little delay. And if the picture ever stutters, Orrery tells you which one is to blame: the PC, the network or the device. No server stores or converts the picture along the way.

## Your AI reaches beyond the PC

Your AI lives on your Studio PC, and you can talk to it from any screen. Add-ons let it look inside other devices and make changes there. Android needs no root, and nothing changes without your approval.

It can be Claude Code, Codex, Cursor or any other AI that speaks MCP (Model Context Protocol).

### Add-ons

A TV, a tablet and a laptop differ in hardware and system. Each add-on is written for one of them, so it knows its way around inside.

The first three are for Android TV and Google TV: one reads the hardware and the system, one clears out apps, and one brings a home screen without ads. Other screens will follow.

| Add-on | Platform | Purpose |
| --- | --- | --- |
| [TV report](addons/android-tv/device-insight) | Android TV, Google TV | Reads the TV's hardware, software, video formats and settings |
| [Clear out a TV](addons/android-tv/system-debloat) | Android TV, Google TV | Turns off apps you don't need, and can turn them back on |
| [Calm home screen](addons/android-tv/home-screen) | Android TV, Google TV | Replaces the home screen with one without ads, and can bring the old one back |

Add-ons are open to everyone, for any platform. [Write your own](sdk/PROTOCOL.md), or [tell us what your screen could use](https://github.com/connect-orrery/orrery/issues).

### Spring-clean your Google TV with AI

Many TVs come out of the box full of apps you never asked for: stores, demos, trials. They start on their own and fill what little memory there is. Connect the TV, and tell the AI agent on your PC:

> Help me clean up my TV with Orrery.

You can also choose **Hand it to your AI** in Orrery.

1. **It takes a look around.** How much memory and storage is left, and which apps are installed.
2. **It asks what you use.** Those apps stay. For the others, it explains what each one does and what you'd miss.
3. **You approve the list.** Ten apps a round at most, each one by name.
4. **It double-checks.** The home screen, the keyboard and streaming must all work before the next round.

You end up with the apps you chose and memory to spare. The others are only turned off, not deleted, so any of them can come back.

<p align="center">
  <img src="docs/images/addons-light.webp" width="720" alt="A TV's report with little free memory, and the add-on that clears it out">
</p>
<p align="center">
  <img src="docs/images/approve-light.webp" width="720" alt="A change that the AI asks for, waiting for approval">
</p>

## How it works

Orrery is all you open. It installs the rest, tells you when there's an update, and walks you through every device you add.

<p align="center"><img src="docs/images/parts.svg" alt="Orrery on the Studio PC joins the streaming engine, your AI, the local network, Tailscale and the Moonlight app on each device"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), the streaming engine on the Studio PC
- [Moonlight](https://moonlight-stream.org), the app on each device
- [Tailscale](https://tailscale.com), the connection from anywhere else

## Installation

Requirements: Windows 10 or 11 on a 64-bit Intel or AMD processor, and a graphics card with a hardware video encoder. Only Windows is supported for now, and other systems may follow.

1. Download `OrrerySetup.exe` from the [latest release](https://github.com/connect-orrery/orrery/releases/latest) and run it. If SmartScreen appears, choose **More info**, then **Run anyway**.
2. Follow the setup. It installs the streaming engine, and Tailscale if you want remote access.
3. Choose **Add a device** and follow the steps for your device.

> [!TIP]
> Already using Sunshine, Apollo or Vibepollo? Your paired devices stay paired. Orrery works with Vibepollo and puts it in the place of the other two.

### Let your AI install it

Paste this into Claude Code, Codex, Cursor or any other AI that can run commands on your PC.

```text
Help me install Orrery on this Windows PC. Read this guide first and follow it step by step. Tell me what each step does before you run it.

https://connect-orrery.github.io/orrery/install.md
```

## Security

Orrery has no accounts and collects nothing about you. [SECURITY.md](SECURITY.md) explains what is open to the network, what each permission allows and how to verify a download.

## Contributing

Found a bug, or have an idea? Open an [issue](https://github.com/connect-orrery/orrery/issues). Add-ons and translations are welcome as pull requests, and [CONTRIBUTING.md](CONTRIBUTING.md) shows how.

## License

[Apache License 2.0](LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="docs/images/star.svg" width="44" alt=""></a><br>If Orrery helps you, a star on GitHub helps others find it.</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="docs/images/coffee.svg" width="44" alt=""></a><br>Orrery is free, and it stays free. <a href="https://buymeacoffee.com/c6c6not">Buy me a coffee, or sponsor a few more tokens</a></p>
