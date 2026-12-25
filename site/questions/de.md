# Fragen und Antworten

Kurze Antworten auf das, was Leute zu einem PC auf jedem Bildschirm fragen.

## Am Fernseher

### Wie spiele ich die Steam-Spiele meines PCs am Fernseher?

Streame den PC auf den Fernseher. Die Spiele bleiben auf dem PC und laufen dort. Der Fernseher zeigt nur das Bild, er braucht also weder eine Konsole noch eigene Spiele.

1. Installiere Orrery auf deinem Windows-PC.
2. Installiere die kostenlose App Moonlight aus dem App-Store des Fernsehers.
3. Wähle in Orrery **Gerät hinzufügen** und gib die 4 Ziffern ein, die der Fernseher zeigt.
4. Wähle in den Einstellungen von Moonlight die Auflösung. Auf Android TV und Google TV beginnt sie mit 720p.
5. Wähle in Moonlight Steam. Steam öffnet sich im Big-Picture-Modus, und ein mit dem Fernseher verbundenes Gamepad steuert es.

Steam muss auf dem PC installiert sein.

### Welche Fernseher funktionieren?

Android TV, Google TV und Apple TV, mit der App Moonlight aus ihrem Store. Ein Google-TV-Stick oder eine Apple-TV-Box bringt sie auf jeden anderen Fernseher mit HDMI.

### Ist Streaming schnell genug für Spiele?

Für die meisten Spiele ja. Eine neuere Grafikkarte bereitet ein Bild in wenigen Millisekunden vor, und ein gutes Heimnetz fügt wenig hinzu. Am meisten helfen zwei Dinge: den PC per Kabel mit dem Router verbinden und den Spielmodus des Fernsehers einschalten. Für Wettkampf-Shooter bleibt ein Bildschirm direkt am PC die bessere Wahl.

### Was kann ich tun, wenn das Bild ruckelt?

Öffne das Gerät in Orrery und wähle **Herausfinden**. Orrery sieht sich den letzten Stream an und sagt dir, ob der PC, das Netzwerk oder das Gerät langsam war und was du ändern kannst. Die häufigste Ursache ist das WLAN: Schließ den PC per Kabel an oder verbinde das Gerät mit dem 5-GHz-WLAN.

Orrery hilft auch von selbst. Gehen im Netzwerk Daten verloren, schickt es zusätzliche Daten zum Reparieren mit, während du zusiehst. Bleibt das Bild stehen, weil das Netzwerk zu langsam ist, verbinde dich einfach neu: Orrery schickt dann weniger.

## Andere Bildschirme, andere Orte

### Kann ein Tablet oder ein alter Laptop ein zweiter Monitor sein?

Ja. Installiere Moonlight darauf und füge das Gerät in Orrery hinzu. Windows behandelt es dann wie einen weiteren Monitor neben deinem eigenen, ohne Kabel. Neue Fenster öffnen sich darauf. Sollen sie sich lieber am PC öffnen, öffne das Gerät in Orrery und schalte **Als Hauptbildschirm verwenden** aus.

### Wie nutze ich meinen PC zu Hause von unterwegs?

Wähle bei der Installation von Orrery **Zu Hause und unterwegs** oder schalte es später in den Einstellungen ein. Deine Geräte erreichen den PC dann über Tailscale, ein verschlüsseltes privates Netzwerk. Du öffnest keinen Port am Router. Auf dem PC bringt Orrery Tailscale mit. Auf jedem Gerät installierst du die kostenlose App. Auf beiden meldest du dich einmal an.

Der PC muss an und wach sein. Orrery kann ihn wach halten, aber keinen schlafenden PC wecken.

Startet Windows für ein Update von selbst neu, ist der PC wieder in deinem privaten Netzwerk, noch bevor sich jemand anmeldet. Darum kümmert sich Orrery, wenn es den PC mit Tailscale verbindet. Starte den Stream und melde dich bei Windows an, dann geht auch Orrerys Seite auf deinem Handy wieder.

### Geht das mit einem iPhone aus Festlandchina?

Ja. Zu Hause geht es wie mit jedem anderen iPhone. Im App Store dort gibt es Tailscale nicht. Unterwegs nutzt Orrery deshalb AmneziaWG, eine kostenlose App, die es dort gibt. Öffne das iPhone in Orrery, richte es für unterwegs ein und scanne den Code. Wenn du aus dem Haus gehst, schalte AmneziaWG ein.

Dafür öffnet dein Router einen Port, der nur Handys antwortet, die einen Code gescannt haben. Manche Internetanschlüsse lassen niemanden von außen herein. Orrery prüft das und sagt es dir sofort. Bekommt dein Zuhause eine neue Internetadresse, bittet dich Orrery, einen neuen Code zu scannen.

Nur diese iPhones brauchen das. Fernseher, Android-Handys und Computer nutzen Tailscale, und beides geht gleichzeitig.

### Geht das auch, wenn ein VPN oder Proxy-Programm läuft?

Auf dem PC ja. Auch wenn ein Proxy-Programm alle Verbindungen übernimmt, oft TUN-Modus genannt, geht das Bild direkt an deine Geräte. Hast du Tailscale selbst installiert, lege im Proxy-Programm zuerst eine Regel an, die **tailscaled.exe** direkt verbinden lässt. Manche VPNs lassen nichts an sich vorbei. Dann geht das Bild durch das VPN und braucht länger.

Auf einem Handy kann immer nur ein VPN an sein. Zu Hause brauchst du keins. Schalte unterwegs das andere aus, solange du zusiehst, und Tailscale oder AmneziaWG ein.

### Kann ein Freund meinen PC an seinem Fernseher nutzen?

Ja. Teile den PC mit seinem eigenen Tailscale-Konto. Er erreicht damit diesen PC und keines deiner anderen Geräte. Orrery zeigt die Schritte. Erlaube seinem Fernseher nur ein Gamepad und wähle den Tag, an dem der Zugang endet.

### Kann mein Handy Tastatur und Maus des PCs sein?

Ja. Erlaube es einmal in Orrery am PC. Die Orrery-Seite auf dem Handy hat dann ein Touchpad, eine Tastatur und Spracheingabe. Das ist praktisch, wenn das Bild des PCs auf dem Fernseher läuft. Der PC zeigt, wer ihn steuert, und kann es jederzeit beenden.

## Ein langsamer Fernseher und KI

### Warum ist mein Google TV langsam, und was hilft?

Viele Fernseher haben wenig Arbeitsspeicher, und mitgelieferte Apps starten von selbst und füllen ihn. Am meisten hilft es, die abzuschalten, die du nie benutzt. Auch ein Neustart und mehr freier Speicherplatz helfen.

Orrery liest Arbeitsspeicher, Speicherplatz und Apps des Fernsehers aus, und deine KI erklärt, auf welche du verzichten kannst.

### Wie räume ich einen Google TV mit KI auf?

1. Schalte am Fernseher das USB-Debugging ein. Orrery zeigt, wo du es findest.
2. Öffne den Fernseher in Orrery, wähle **Verbinden** und bestätige die Frage am Fernseher.
3. Installiere das Add-on **Fernseher aufräumen** und wähle **Deiner KI übergeben**.
4. Sag deiner KI, wofür du den Fernseher nutzt. Sie erklärt jede andere App und bittet Orrery, die entbehrlichen abzuschalten.
5. Genehmige die Anfrage in Orrery. Sie nennt die genauen Namen, höchstens 10 auf einmal.

Nach jeder Runde prüft deine KI, ob Startbildschirm und Tastatur noch funktionieren. Schalte das USB-Debugging wieder aus, wenn du fertig bist.

### Werde ich die Werbung auf dem Startbildschirm los?

Bei vielen Fernsehern ja. Installiere das Add-on **Ruhiger Startbildschirm** und wähle **Deiner KI übergeben**. Deine KI schlägt Startbildschirme aus dem Play Store des Fernsehers vor. Du installierst den, der dir gefällt, und Orrery stellt darauf um.

Auch die Empfehlungen verschwinden, auf einem Google TV außerdem die Schnelleinstellungen. Fehlen sie dir, holt ein Schritt den alten Startbildschirm zurück. Manche Hersteller lassen keinen anderen Startbildschirm zu. Dann bleibt alles, wie es war.

### Kann mein Fernseher dabei kaputtgehen?

Jeder Schritt lässt sich rückgängig machen. Apps werden abgeschaltet, nicht gelöscht, und Orrery kann jede wieder einschalten. Der Fernseher wird nicht gerootet. Orrery weigert sich, abzuschalten, was der Fernseher braucht, etwa Startbildschirm und Tastatur. Nichts ändert sich, bevor du es genehmigst.

### Welche KI kann ich nutzen?

Jeden KI-Agenten, der auf deinem PC läuft und dort Befehle ausführen kann oder das Model Context Protocol (MCP) unterstützt. Zum Beispiel:

- **Claude Code** von Anthropic.
- **Codex** von OpenAI, dem Unternehmen hinter ChatGPT. Du kannst dich mit deinem ChatGPT-Konto anmelden.
- **Cursor**, ein Code-Editor mit eingebautem KI-Agenten.
- **DeepSeek** und andere Modelle, über einen Agenten, der mit ihnen arbeitet. Wie das in Claude Code geht, steht in der Dokumentation von DeepSeek.

Ein Chat im Browser reicht nicht, denn er kommt nicht an die Programme auf deinem PC heran.

Der Agent läuft unter deinem eigenen Konto. Orrery selbst enthält keine KI und sendet auch nichts an eine.

## Die Wahl

### Was unterscheidet Orrery von Moonlight und Sunshine?

Es baut auf ihnen auf. Moonlight ist die App auf jedem Bildschirm. Vibepollo, ein Verwandter von Sunshine, ist die Engine auf dem PC. Orrery richtet beides ein und ergänzt, was für ein ganzes Zuhause fehlt: Rechte und Enddaten für jedes Gerät, eine Seite fürs Handy, die Verbindung von unterwegs, eine Diagnose für langsame Streams und Add-ons für deine KI.

Wenn du Sunshine gern selbst einrichtest und nur einen Bildschirm hast, brauchst du Orrery nicht.

### Orrery, Steam Link, Parsec oder Chrome Remote Desktop?

Das hängt vom Bildschirm ab und davon, was du dort tust.

| | Orrery | Steam Link | Parsec | Chrome Remote Desktop |
| --- | --- | --- | --- | --- |
| App für Fernseher | Android TV, Google TV, Apple TV | Android TV, Apple TV | keine | keine |
| App für iPhone und iPad | ja | ja | keine | ja |
| Läuft im Browser | nein | nein | ja | ja |
| Preis | kostenlos, Open Source | kostenlos | privat kostenlos, mehr im Abo | kostenlos |
| Am besten für | mehrere Bildschirme zu Hause und eine KI, die den Fernseher aufräumt | nur Steam-Spiele | Arbeiten von einem anderen Computer aus | schnelle Hilfe am Computer anderer |

Nach den Seiten der Hersteller, Dezember 2026.

### Wann sollte ich etwas anderes wählen?

- Dein Hauptcomputer läuft mit macOS oder Linux. Orrery unterstützt derzeit nur Windows. Andere Systeme kommen vielleicht später dazu.
- Du möchtest dich im Browser verbinden, ohne eine App zu installieren.
- Du musst Dateien oder die Zwischenablage zwischen den Computern austauschen. Darauf verzichtet Orrery mit Absicht.

## Privatsphäre, Preis und der PC

### Läuft mein Bild über fremde Server?

Zu Hause nicht. Es geht vom PC über dein eigenes Netzwerk zum Bildschirm. Von unterwegs verbindet Tailscale beide direkt, wo immer es kann. Manche Netzwerke erlauben das nicht. Dann läuft das Bild über einen Server von Tailscale, verschlüsselt, sodass es dort niemand sehen kann. Orrery zeigt, was davon gerade gilt. Es selbst hat keine Server, kein Konto und keine Telemetrie.

### Was kostet es?

Nichts. Orrery ist Open Source unter der Apache License 2.0. Auch Moonlight und Vibepollo sind kostenlos, und Tailscale hat einen kostenlosen Tarif für den privaten Gebrauch.

### Welchen PC brauche ich?

Windows 10 oder 11 auf einem 64-Bit-Prozessor von Intel oder AMD und eine Grafikkarte mit Video-Encoder, den fast alle Karten der letzten zehn Jahre haben. Auch die Home-Edition von Windows reicht. Eine RTX 3060 genügt für 4K mit 120 Bildern pro Sekunde, eine GTX 1060 für 4K mit 60. Ein PC mit ARM-Prozessor, etwa einem Snapdragon, kann noch nicht streamen.

### Ich nutze schon Sunshine, Apollo oder Vibepollo. Was passiert damit?

Orrery arbeitet mit Vibepollo, das auf den beiden anderen aufbaut. Hast du Vibepollo, behält Orrery es bei, mit allen gekoppelten Geräten. Nur eines ändert sich: Orrery ersetzt die Zugangsdaten der Einstellungsseite, denn eingestellt wird jetzt alles in Orrery.

Hast du Sunshine oder Apollo, fragt OrrerySetup dich und setzt dann Vibepollo an seine Stelle. Deine Einstellungen bleiben, und deine Geräte verbinden sich wie bisher, ohne neu gekoppelt zu werden.

### Wie ziehe ich auf einen neuen PC um?

Installiere Orrery auf dem neuen PC und füge dort deine Geräte hinzu. Das dauert etwa 3 Minuten pro Gerät, kopieren musst du nichts. Auch die Seite von Orrery auf deinem Handy hat dann eine neue Adresse. Du findest sie auf dem neuen PC unter **Einstellungen**, **Auf deinem Handy**.

Hat ein Add-on Apps auf deinem Fernseher abgeschaltet, schalte sie vorher vom alten PC aus wieder ein, denn der neue weiß nichts davon. Deinstalliere Orrery danach auf dem alten PC.

### Wie deinstalliere ich Orrery?

Öffne in Windows **Einstellungen > Apps** und entferne Orrery. Dabei nimmt es auch seine Änderungen an der Streaming-Engine zurück. Orrery fragt dich, ob die Engine selbst, Vibepollo, auch weg soll. Behältst du sie, können sich hinzugefügte Geräte weiterhin verbinden. Das Tailscale, das Orrery mitgebracht hat, wird ebenfalls entfernt. Hast du Tailscale selbst installiert, bleibt es.

Hat ein Add-on Apps auf deinem Fernseher abgeschaltet, schalte sie vorher in Orrery wieder ein.

Nutzt du Vibepollo ohne Orrery weiter, braucht seine Einstellungsseite neue Zugangsdaten. Öffne PowerShell als Administrator, führe **& "C:\Program Files\Apollo\sunshine.exe" --creds NAME PASSWORD** mit einem Namen und einem Passwort deiner Wahl aus und starte den PC neu.

### Ein blaues Fenster von Windows hält OrrerySetup auf. Ist es sicher?

Dieses Fenster zeigt Windows bei Programmen, die bisher wenige heruntergeladen haben. Orrery gehört dazu und ist nicht mit einem bezahlten Zertifikat signiert. Wähle **Weitere Informationen** und dann **Trotzdem ausführen**. Hält schon dein Browser den Download zurück, sag ihm, dass er die Datei behalten soll.

Tu das nur mit einer Datei von dieser Website oder von Orrerys Seite auf GitHub. GitHub baut sie aus dem öffentlichen Quellcode, und [du kannst prüfen, ob deine Kopie echt ist](https://github.com/connect-orrery/orrery/blob/main/SECURITY.md#verify-a-download).
