# Questions and answers

Short answers to what people ask about using their PC on other screens.

## On the TV

### How do I play my PC's Steam games on the TV?

Stream the PC to the TV. The games stay on the PC and run there. The TV only shows the picture, so you don't need a console or any games on the TV.

1. Install Orrery on your Windows PC.
2. Install the free app Moonlight from the TV's app store.
3. In Orrery, choose **Add a device** and enter the 4 digits that the TV shows.
4. In Moonlight's settings, choose the resolution. On Android TV and Google TV, it starts at 720p.
5. Choose Steam in Moonlight. It opens in Big Picture mode, and you play with a gamepad connected to the TV.

You need Steam on the PC.

### Which TVs work?

Android TV, Google TV and Apple TV. Just install Moonlight from the TV's app store. For any other TV with HDMI, plug in a Google TV stick or an Apple TV box.

### Is streaming fast enough for games?

For most games, yes. A recent graphics card needs only a few milliseconds per frame, and a good home network adds very little. Two things help the most: connect the PC to the router by cable, and turn on the TV's game mode. For competitive shooters, you're still better off sitting at the PC.

### What can I do when the picture stutters?

Open the device in Orrery and choose **Find out**. Orrery looks at the last stream and tells you whether the PC, the network or the device was slow, and what to change. The most common cause is Wi-Fi: put the PC on a cable, or move the device to 5 GHz Wi-Fi.

Orrery also helps by itself. If the network loses data, it sends extra data for repairs while you watch. If the picture stands still because the network is too slow, just connect again: Orrery then sends less.

## Other screens, other places

### Can a tablet or an old laptop be a second monitor?

Yes. Install Moonlight on it and add it in Orrery. Windows treats it like an extra monitor next to your own, with no cable. New windows open on it. If you want them to open on the PC instead, open the tablet in Orrery and turn off **Use it as the main screen**.

### How do I use my home PC from somewhere else?

Choose **At home and away** when you install Orrery, or turn it on later in the settings. Your devices then reach the PC through Tailscale, an encrypted private network. You don't have to open any ports on your router. On the PC, Tailscale comes with Orrery. On each device you install its free app. You sign in once on both.

The PC has to be on and awake. Orrery can keep it awake, but it can't wake a PC that's already asleep.

If Windows restarts by itself for an update, the PC is back in your private network before anybody signs in. Orrery takes care of that when it connects the PC to Tailscale. Start the stream and sign in to Windows, and Orrery's page on your phone works again too.

### Does it work with an iPhone from mainland China?

Yes. At home it works like any other iPhone. The App Store there doesn't have Tailscale, so away from home Orrery uses AmneziaWG instead, a free app that this App Store has. Open the iPhone in Orrery, set it up for away from home and scan the code. When you leave home, turn AmneziaWG on.

For this, your router opens one port, which only answers phones that have scanned a code. Some internet connections don't let anyone in from outside. Orrery checks that and tells you right away. When your home gets a new internet address, Orrery asks you to scan a new code.

Only these iPhones need it. TVs, Android phones and computers use Tailscale, and both work at the same time.

### Does it work while a VPN or proxy software is on?

On the PC, yes. Even if proxy software takes over all connections, often called TUN mode, the picture goes straight to your devices. If you installed Tailscale yourself, first add a rule to the proxy software that lets **tailscaled.exe** connect directly. Some VPNs let nothing past them. The picture then goes through the VPN, which is slower.

A phone can only have one VPN on at a time. At home you need none. Away from home, turn the other one off while you watch, and turn on Tailscale or AmneziaWG.

### Can a friend use my PC on their TV?

Yes. Share the PC with their own Tailscale account. They can reach this PC and none of your other devices. Orrery walks you through it. You can allow just a gamepad, and pick the day their access ends.

### Can my phone be the keyboard and mouse of the PC?

Yes. Allow it once in Orrery on the PC. Orrery's page on your phone then gives you a touchpad, a keyboard and dictation, which is handy when the PC's picture is on the TV. The PC shows who is in control and can stop it at any time.

## A slow TV, and AI

### Why is my Google TV slow, and what helps?

Many TVs don't have much memory, and the preinstalled apps start on their own and fill it up. Turning off the ones you never use helps the most. Restarting the TV and freeing up storage help too.

Orrery reads the TV's memory, storage and apps, and your AI explains which of them you can do without.

### How do I clean up a Google TV with AI?

1. Turn on USB debugging on the TV. Orrery shows where to find it.
2. Open the TV in Orrery, choose **Connect**, then choose Allow on the TV.
3. Install the add-on **Clear out a TV** and choose **Hand it to your AI**.
4. Tell your AI what you use the TV for. It explains every other app and asks Orrery to turn off the ones you can do without.
5. Approve the request in Orrery. It lists the exact names, at most 10 at a time.

After each round, your AI checks that the home screen and the keyboard still work. Turn USB debugging off again when you are done.

### Can I get rid of the ads on the TV's home screen?

On many TVs, yes. Install the add-on **Calm home screen** and choose **Hand it to your AI**. Your AI suggests home screens from the TV's own Play Store. You install the one you like, and Orrery switches to it.

The recommendations go too, and on a Google TV also the quick settings panel. If you miss them, one step brings the old home screen back. Some makers don't allow another home screen. Everything then stays as it was.

### Can this break my TV?

Every step can be undone. Apps are turned off, not deleted, and Orrery can turn each one back on. The TV is not rooted. Orrery refuses to turn off what the TV needs to work, such as its home screen and keyboard, and nothing changes until you approve it.

### Which AI can I use?

Any AI agent that runs on your PC and can run commands there, or that supports the Model Context Protocol (MCP). For example:

- **Claude Code** from Anthropic.
- **Codex** from OpenAI, the company behind ChatGPT. You can sign in with your ChatGPT account.
- **Cursor**, a code editor with an AI agent built in.
- **DeepSeek** and other models, through an agent that works with them. DeepSeek's own documentation shows how to use it in Claude Code.

A chat in the browser is not enough, because it can't reach the programs on your PC.

The agent runs under your own account. Orrery doesn't include an AI, and it doesn't send anything to one.

## Choosing

### How is Orrery different from Moonlight and Sunshine?

It builds on them. Moonlight is the app on each screen. Vibepollo, a relative of Sunshine, is the engine on the PC. Orrery sets them up for you and adds what you want once you have several devices: permissions and end dates for each one, a page on your phone, access from outside your home, help when a stream stutters, and add-ons for your AI.

If you like setting up Sunshine yourself and only have one screen, you don't need Orrery.

### Orrery, Steam Link, Parsec or Chrome Remote Desktop?

It depends on the screen and on what you do there.

| | Orrery | Steam Link | Parsec | Chrome Remote Desktop |
| --- | --- | --- | --- | --- |
| App for TVs | Android TV, Google TV, Apple TV | Android TV, Apple TV | none | none |
| App for iPhone and iPad | yes | yes | none | yes |
| Works in a browser | no | no | yes | yes |
| Price | free, open source | free | free for personal use, more with a subscription | free |
| Best for | several screens at home, plus an AI that can clean up the TV | Steam games only | working from another computer | quick help on someone's computer |

From the makers' own pages, December 2026.

### When should I choose something else?

- Your main computer runs macOS or Linux. Orrery only supports Windows for now, though other systems may follow.
- You want to connect from a browser without installing an app.
- You need to copy files or share a clipboard between computers. Orrery leaves that out on purpose, for security.

## Privacy, price and the PC

### Does my picture go through someone else's server?

At home, no. It goes from the PC to the screen over your own network. Away from home, Tailscale connects the two directly whenever it can. Some networks don't allow that. The picture then passes through a Tailscale server, but it's encrypted, so nobody there can see it. Orrery shows you which of the two it is. Orrery itself has no servers, no accounts and no telemetry.

### What does it cost?

Nothing. Orrery is open source under the Apache License 2.0. Moonlight and Vibepollo are free too, and Tailscale has a free plan for personal use.

### Which PC do I need?

Windows 10 or 11 on a 64-bit Intel or AMD processor, and a graphics card with a video encoder, which nearly all cards of the last ten years have. The Home edition of Windows is fine. An RTX 3060 is enough for 4K at 120 frames per second, and a GTX 1060 for 4K at 60. A PC with an ARM processor, such as a Snapdragon, can't stream yet.

### I already use Sunshine, Apollo or Vibepollo. What happens to it?

Orrery works with Vibepollo, which is built on the other two. If you have Vibepollo, Orrery keeps it, along with all your paired devices. One thing changes: Orrery replaces the login of its settings page, because you now set everything in Orrery.

If you have Sunshine or Apollo, OrrerySetup asks you and then puts Vibepollo in its place. Your settings stay, and your devices connect as before, without pairing again.

### How do I move to a new PC?

Install Orrery on the new PC and add your devices there. That takes about 3 minutes each, and there is nothing to copy. Orrery's page on your phone has a new address too: you find it on the new PC under **Settings**, **On your phone**.

If an add-on turned off apps on your TV, turn them back on from the old PC first, because the new one doesn't know about them. Then uninstall Orrery on the old PC.

### How do I uninstall it?

In Windows, open **Settings > Apps** and remove Orrery. This also undoes its changes to the streaming engine. Orrery asks whether the engine itself, Vibepollo, goes too. If you keep it, devices you added can still connect. The Tailscale that came with Orrery is removed as well. If you installed Tailscale yourself, it stays.

If an add-on turned off apps on your TV, turn them back on in Orrery first.

If you go on using Vibepollo without Orrery, its settings page needs a new login. Open PowerShell as an administrator, run **& "C:\Program Files\Apollo\sunshine.exe" --creds NAME PASSWORD** with a name and a password of your choice, and restart the PC.

### A blue window from Windows stops OrrerySetup. Is it safe?

Windows shows this window for programs that few people have downloaded so far. Orrery is one of them, and it isn't signed with a paid certificate. Choose **More info**, then **Run anyway**. If your browser holds the download back before that, tell it to keep the file.

Do this only with a file from this website or from Orrery's page on GitHub. GitHub builds it from the public source code, and [you can check that your copy is genuine](https://github.com/connect-orrery/orrery/blob/main/SECURITY.md#verify-a-download).
