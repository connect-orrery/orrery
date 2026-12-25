<p align="center"><a href="https://connect-orrery.github.io/orrery/de/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>Der PC bleibt zu Hause. Alles darauf kommt mit. Und jeder Bildschirm glänzt wie neu.</b><br>Wo du bist, ist dein Studio. Hinter jedem Bildschirm: dein bester PC und deine KI.</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/de/">Zur Website →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a> ·
  <b>Deutsch</b> ·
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

Orrery bringt das Bild deines PCs live auf Fernseher, Tablet, Laptop und Handy. Deine Spiele, deine Dateien, das Gespräch mit deiner KI: Öffne sie auf dem Bildschirm, vor dem du gerade sitzt.

Der Studio PC ist der beste Windows-Computer, den du hast. Als Bildschirm taugt fast alles, was schon da ist.

<p align="center"><img src="../../docs/images/screens.de.svg" alt="Der Studio PC und sein Bild auf Bildschirmen zu Hause, beim mobilen Arbeiten, in einer anderen Wohnung und auf einem Handy"></p>

## Was du damit machen kannst

| Beispiel | Was passiert |
| --- | --- |
| **Spieleabend auf dem großen Bildschirm** | Steam am Fernseher öffnen, und deine ganze Bibliothek ist da. Gamepad schnappen, aufs Sofa, losspielen. |
| **Ein zweiter Monitor, ganz ohne Kabel** | Stell ein Tablet neben deinen Monitor, und dein Desktop wird breiter. Ein alter Laptop tut es genauso. |
| **Unterwegs reicht der leichte Laptop** | Grafikkarte, Programme und Dateien bleiben zu Hause und stehen bereit. Je leichter der Laptop, desto besser. |
| **Teil ihn mit Freunden** | Sie spielen am eigenen Fernseher. Gib ihnen nur das Gamepad, und am Sonntag endet der Zugang von selbst. |
| **Frag, warum der Fernseher lahmt** | Deine KI sieht sich Arbeitsspeicher, Speicherplatz und Apps an und sagt dir, woran es liegt. |
| **[Entlaste deinen Google TV](#frühjahrsputz-für-deinen-google-tv-mit-ki)** | Die KI findet die vorinstallierten Apps, die du nie öffnest. Sagst du Ja, schaltet sie sie ab, und der Speicher wird wieder frei. |

<img src="../../docs/images/home-light.de.webp" alt="Die Geräteliste von Orrery">

## Zu Hause oder unterwegs, derselbe PC

Bis zu 4K mit 120 Bildern pro Sekunde und HDR.

- **Zu Hause über dein lokales Netzwerk (LAN).** Per WLAN oder Kabel, und nichts verlässt das Haus.
- **Unterwegs über das Internet.** Verschlüsselt von Tailscale, ohne einen Port am Router zu öffnen. iPhones aus Festlandchina, wo es Tailscale im App Store nicht gibt, nutzen AmneziaWG.
- **Die Anzeige, die du willst.** Das Gerät ist ein Bildschirm mehr, und die am PC bleiben an. Du kannst auch nur diesen Bildschirm nutzen oder dasselbe wie am PC sehen. Nach dem Trennen ist der Desktop wie zuvor.
- **Rechte für jeden Bildschirm.** Nur sehen, Gamepad, Touch oder volle Kontrolle, auf Wunsch mit Enddatum.
- **Dein Handy ist die Fernbedienung.** Sieh jedes Gerät, sperre den PC oder nutze das Handy als Touchpad und Tastatur.
- **Läuft mit dem, was du hast.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS und Linux.

<p align="center">
  <img src="../../docs/images/device-light.de.webp" width="560" alt="Die Seite eines Geräts mit Rechten und Anzeigemodus">
  <img src="../../docs/images/touchpad-light.de.webp" width="213" alt="Das Handy als Touchpad und Tastatur">
</p>

<details>
<summary>Die Rechte im Einzelnen</summary>

| Rechte | Ansehen und Apps öffnen | Gamepad | Touch und Maus | Tastatur |
| --- | :-: | :-: | :-: | :-: |
| Nur sehen | ✓ | – | – | – |
| Sehen und Gamepad | ✓ | ✓ | – | – |
| Sehen und tippen | ✓ | – | ✓ | – |
| Volle Kontrolle | ✓ | ✓ | ✓ | ✓ |

Zwischenablage, Dateiübertragung und Serverbefehle sind mit keinem Recht möglich.

</details>

### Wie schnell ist es?

Deine Grafikkarte encodiert das Bild in Hardware und schickt es dann zum Bildschirm. Für 120 Bilder pro Sekunde darf jedes höchstens 8,3 ms dauern. Ein 4K-Bild zu encodieren dauert tatsächlich nur etwa:

| Grafikkarte | Ein 4K-Bild | Gut für |
| --- | --- | --- |
| RTX-40-Serie | 3,4 ms | 4K mit 120 Bildern pro Sekunde |
| RTX 3060 | 4–5 ms | 4K mit 120 Bildern pro Sekunde |
| GTX 1060 | 7–8 ms | 4K mit 60 oder 1440p mit 120 |

Innerhalb einer Generation ist eine günstige Karte dabei etwa so schnell wie das Spitzenmodell. Netzwerk und Bildschirm bringen jeweils etwas Verzögerung mit. Und wenn das Bild doch einmal ruckelt, sagt dir Orrery, woran es liegt: am PC, am Netzwerk oder am Gerät. Kein Server speichert oder wandelt das Bild unterwegs um.

## Deine KI reicht über den PC hinaus

Deine KI ist auf deinem Studio PC zu Hause, und du erreichst sie von jedem Bildschirm aus. Mit Add-ons kann sie in andere Geräte hineinsehen und dort etwas ändern. Android braucht dafür kein Root, und nichts ändert sich ohne deine Zustimmung.

Das kann Claude Code, Codex, Cursor oder jede andere KI sein, die MCP (Model Context Protocol) unterstützt.

### Add-ons

Fernseher, Tablet und Laptop unterscheiden sich in Hardware und System. Jedes Add-on ist für eines davon geschrieben und kennt sich darin aus.

Die ersten drei sind für Android TV und Google TV: Eines liest Hardware und System aus, eines räumt Apps auf, und eines bringt einen Startbildschirm ohne Werbung. Andere Bildschirme folgen.

| Add-on | Plattform | Zweck |
| --- | --- | --- |
| [Fernseher-Bericht](../../addons/android-tv/device-insight) | Android TV, Google TV | Liest Hardware, Software, Videofähigkeiten und Einstellungen aus |
| [Fernseher aufräumen](../../addons/android-tv/system-debloat) | Android TV, Google TV | Schaltet nicht benötigte Apps ab und wieder ein |
| [Ruhiger Startbildschirm](../../addons/android-tv/home-screen) | Android TV, Google TV | Ersetzt den Startbildschirm durch einen ohne Werbung und holt den alten auf Wunsch zurück |

Bei Add-ons kann jeder mitmachen, für jede Plattform. [Schreib dein eigenes](../../sdk/PROTOCOL.md) oder [sag uns, was deinem Bildschirm fehlt](https://github.com/connect-orrery/orrery/issues).

### Frühjahrsputz für deinen Google TV mit KI

Viele Fernseher stecken schon beim Auspacken voller Apps, die du nie wolltest: Shops, Demos, Testversionen. Sie starten von selbst und füllen den ohnehin knappen Speicher. Verbinde den Fernseher und sag dem KI-Agenten auf deinem PC:

> Hilf mir, meinen Fernseher mit Orrery aufzuräumen.

Oder wähle in Orrery **Deiner KI übergeben**.

1. **Sie verschafft sich einen Überblick.** Wie viel Speicher noch frei ist und welche Apps installiert sind.
2. **Sie fragt, was du nutzt.** Diese Apps bleiben. Bei den übrigen erklärt sie, wozu sie da sind und was dir fehlen würde.
3. **Du genehmigst die Liste.** Höchstens 10 Apps pro Runde, jede mit Namen.
4. **Sie prüft nach.** Erst wenn Startbildschirm, Tastatur und Streaming laufen, geht es in die nächste Runde.

Am Ende bleiben die Apps, die du gewählt hast, und reichlich freier Speicher. Die übrigen sind nur abgeschaltet, nicht gelöscht, und jede kann zurückkommen.

<p align="center">
  <img src="../../docs/images/addons-light.de.webp" width="720" alt="Der Bericht eines Fernsehers mit wenig freiem Speicher und das Add-on, das ihn aufräumt">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.de.webp" width="720" alt="Eine Änderung, die die KI anfragt, wartet auf Genehmigung">
</p>

## So funktioniert es

Du öffnest nur Orrery. Es installiert alles Weitere, meldet sich bei Updates und führt dich durch jedes Gerät, das du hinzufügst.

<p align="center"><img src="../../docs/images/parts.de.svg" alt="Orrery auf dem Studio PC verbindet die Streaming-Engine, deine KI, das lokale Netzwerk, Tailscale und die Moonlight-App auf jedem Gerät"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo), die Streaming-Engine auf dem PC
- [Moonlight](https://moonlight-stream.org), die App auf jedem Gerät
- [Tailscale](https://tailscale.com), die Verbindung aus der Ferne

## Installation

Voraussetzungen: Windows 10 oder 11 auf einem 64-Bit-Prozessor von Intel oder AMD und eine Grafikkarte mit Hardware-Videoencoder. Derzeit wird nur Windows unterstützt, andere Systeme kommen vielleicht später dazu.

1. Lade `OrrerySetup.exe` aus dem [neuesten Release](https://github.com/connect-orrery/orrery/releases/latest) herunter und führe sie aus. Erscheint SmartScreen, wähle **Weitere Informationen** und dann **Trotzdem ausführen**.
2. Folge der Einrichtung. Sie installiert die Streaming-Engine und, wenn du Fernzugriff möchtest, Tailscale.
3. Wähle **Gerät hinzufügen** und folge den Schritten für dein Gerät.

> [!TIP]
> Du nutzt schon Sunshine, Apollo oder Vibepollo? Deine gekoppelten Geräte bleiben. Orrery arbeitet mit Vibepollo und setzt es an die Stelle der beiden anderen.

### Von deiner KI installieren lassen

Füge das in Claude Code, Codex, Cursor oder eine andere KI ein, die auf deinem PC Befehle ausführen kann.

```text
Hilf mir, Orrery auf diesem Windows-PC zu installieren. Lies zuerst diese Anleitung und folge ihr Schritt für Schritt. Sag mir vor jedem Schritt, was er bewirkt.

https://connect-orrery.github.io/orrery/install.md
```

## Sicherheit

Orrery hat kein Konto und keine Telemetrie. Erreichbarkeit im Netzwerk, Rechte und die Überprüfung eines Downloads beschreibt [SECURITY.md](../../SECURITY.md).

## Mitmachen

Fehlermeldungen und Ideen sind in den [Issues](https://github.com/connect-orrery/orrery/issues) willkommen, Add-ons und Übersetzungen als Pull Request. Siehe [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Lizenz

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Wenn Orrery dir hilft, hilft ein Stern auf GitHub anderen, es zu finden.</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery ist kostenlos und bleibt es. <a href="https://buymeacoffee.com/c6c6not">Gib mir einen Kaffee aus, oder ein paar Token</a></p>
