# Changes

The newest version comes first. Its part becomes the text of the release.

## 0.9.3

- After every update, a small window now shows once what is new and what was fixed, on the phone or the PC, wherever you open Orrery first. Every version brings its own short list. After the update to 0.9.2, Orrery only said that your devices and settings had not changed.

## 0.9.2

- The page “Versions and updates” now always has the button “Check now”. Until now it was missing as soon as Orrery had found an update, so the page could still offer an older version than the newest one.
- When you updated Orrery from a phone and the phone lost its connection for a moment, Orrery said “That did not work”, although the update went on and was installed. The phone now waits for the real result.

## 0.9.1

**The PC's own screens stay on.** While a device is connected, it is one more screen, and new windows open on it. Until now, the PC's screens all turned off, so nobody could use the PC in the meantime. Windows that were already open stay on the PC's screens.

- If you want everything on the device, for example when you are away from home, choose the device in Orrery, then “Only this screen”.
- If you use a tablet beside your PC and want new windows to open on the PC, turn off “Use it as the main screen” on the same page.
- What you have already chosen for a device stays as it is.

**A lost or hacked device can do less.** Until now, the Tailscale that comes with Orrery let your devices reach every program on the PC that waits for connections. Now they reach streaming, Orrery's page, and whatever you let through Windows' firewall yourself, such as remote desktop, a shared folder or a game server. If something else worked away from home and no longer does, choose “Allow an app through firewall” in Windows and add it there. A Tailscale that you installed yourself stays as it is.

When you choose “Disconnect all and lock” at the PC, only the PC can unlock it again. Until now, any phone that opens Orrery's page could do that, also one that you lost. Orrery's page on phones is closed until then. If you lock the PC from a phone with Tailscale, you can still unlock it from there.

**An iPhone with AmneziaWG can manage Orrery.** It can now open Orrery's page, so you can add devices or lock the PC from it, as phones with Tailscale could already. It is off at first. Choose the phone in Orrery on the PC, then “Manage Orrery from this phone”. The phone shows four digits once, which you compare and confirm at the PC. Locking the PC disconnects this iPhone, too, so you then have to unlock it at the PC. We tested this with a simulated phone, not yet with a real iPhone, so please [tell us](https://github.com/connect-orrery/orrery/issues) if something does not work.

Also new:

- Connecting again shortly after you left could fail, because Orrery was just ending the desktop you had left. Orrery now leaves it open for a minute, or for 20 seconds if somebody uses the PC's mouse or keyboard.
- If you remove Orrery, guests whose access was to end later are now also shut out when the streaming engine hangs at that moment. Orrery starts the engine again and tries once more. Until now, it went on without that, and the guest could still connect.
- Orrery now also finds Android TVs that send their answer to the whole network instead of only to the PC that asked. Until now, these TVs were missing from the list.
- When you add a phone or TV for streaming away from home, Orrery now tells you that it runs only one VPN at a time. If you turn on another VPN or a proxy app, Tailscale or AmneziaWG disconnects until you turn it on again.
- After an update, Orrery shows you once, in a few words, what is new.

## 0.8.1

- When a device away from home does not connect directly, its picture goes through one of Tailscale's relay servers, which makes it slower. Orrery now tells you when that happened and shows what it checked: whether IPv6 is on in Windows, and whether the PC and the device have public IPv6 addresses. It then leads you through what is missing, one step at a time, and notices by itself when it is done. As long as everything connects directly, you never see any of this.
- If you can't find the setting in your router, Orrery has a text for the AI you like to use. The AI then asks which router you have and guides you through it.
- iPhones that use AmneziaWG get the same help when they can't reach the PC. Until now, Orrery only said that it does not work.

Every router and every internet provider is a little different. If a step does not fit yours, please [tell us](https://github.com/connect-orrery/orrery/issues).

## 0.8.0

**One download sets up the whole PC.** OrrerySetup now brings the streaming engine and Tailscale along. A PC for your home network is set up without an internet connection, and setup no longer fails where GitHub is slow or blocked. Tailscale, which connects your devices away from home, has no window and no icon of its own on the PC: turn it on in Orrery and sign in once. If you already have Tailscale on the PC, Orrery goes on using that.

**The picture adapts to your network.** When a network loses data and the picture stutters, Orrery sends extra data for repairs within seconds, while you go on watching. When a network is too slow and the picture stands still, just connect again: Orrery sends less from then on. On a very slow network this can take two or three times. The device's page tells you about it, and the full quality comes back by itself, after a day or when the device is home again.

**iPhones from mainland China work away from home.** The App Store there has no Tailscale, so they use AmneziaWG, a free app that it does have. Open the iPhone in Orrery and scan a code, and Orrery tells you at once whether it works with your internet connection. Your router has to keep one port open for this, so it is off until you turn it on, and Tailscale stays the better choice where you can get it. We tested this with a simulated phone, not yet with a real iPhone in mainland China, so please [tell us](https://github.com/connect-orrery/orrery/issues) if something does not work. [How this is protected](https://github.com/connect-orrery/orrery/blob/main/SECURITY.md#phones-without-tailscale).

**Android works without Google Play.** When you add a phone or a TV, Orrery gives you the Android files of Moonlight and Tailscale, straight from their makers. A TV takes them from a USB stick. In mainland China, where GitHub does not always answer, a phone can also get Moonlight from F-Droid's copy at Nanjing University.

**Adding a device shows one thing at a time.** Orrery asks whether a phone is an Android phone or an iPhone and then only shows what that one needs. The codes open the app's own page in the store. At the end, Orrery tells you to raise the resolution in Moonlight, which starts low on phones and TVs.

**On the PC you only see Orrery.** The icon and the Start menu entry of Vibepollo, the streaming engine, are gone. Both led to a page that you could not sign in to. When you uninstall Orrery, it asks whether the engine goes too. If you keep it, its icon and its entry come back.

Also new:

- If proxy software on the PC takes over all connections, in what is often called TUN mode, the picture still goes straight to your devices. With a Tailscale that you installed yourself, add a rule to the proxy software that lets `tailscaled.exe` connect directly.
- A guest's access still ends on time after the streaming engine took more than a minute to start. Until now Orrery could take your devices for gone meanwhile, and forget that end and which add-ons your TV has.
- If you add a device again that was connected before, Orrery now says that it may already work. Until now it only said that the device did not finish connecting.

This one update is larger than the ones after it, because it brings the engine and Tailscale along. If it stops on a slow connection, download OrrerySetup and run it. Your devices and settings stay.

## 0.7.3

- Guests whose access has an end are now also shut out if you uninstall Orrery while the streaming engine is stopped or just starting. Until now they could stay let in.

## 0.7.2

- OrrerySetup works whatever your Windows account is called. Until now it stopped at its last step when the account's folder had letters that Windows' language does not have, such as Chinese ones on an English Windows.
- You can type the digits of a new device, and the address of a TV, with a Japanese or Chinese keyboard turned on. Until now digits could vanish while you typed them.
- When Windows itself refuses something during setup, its reason is readable in every language. Until now, letters other than English ones came out wrong.
- **Calm home screen** no longer says that an app is back on when it was uninstalled in the meantime.

## 0.7.1

**Orrery now also works when an AI app installed or opened it.** Some AI apps, such as Claude's desktop app, keep everything that their programs save in a private folder. Until now that included Orrery's settings: Orrery was missing from the Start menu, updates failed, and after a restart of the PC it could not reach the streaming engine. Orrery now leaves such an app by itself.

**Did an update fail with “too many levels of symbolic links”?** This was the reason. Right-click the Orrery icon beside the clock, choose **Quit Orrery**, open Orrery from the Start menu and update again. If it is not in the Start menu, download OrrerySetup and run it yourself.

## 0.7.0

**Your PC stays within reach when it restarts by itself.** Windows often restarts at night to install updates. Until now, Tailscale then waited until somebody signed in at the PC, and nobody could reach it from outside. Orrery now tells you, and one button fixes it: **Status**, **Turn it on**.

**Already using Sunshine or Apollo? Your devices stay paired.** Orrery needs Vibepollo, which is built on both. OrrerySetup now asks you and then puts it in their place. Your settings stay, and your devices connect as before without pairing again. Until now setup stopped halfway, after it had already replaced the login of Sunshine or Apollo.

**Fix streaming from your phone.** When a device can't connect, open **Status** on the phone and choose **Restart**. You can also update the streaming engine from there. Turn this on once at the PC: **Settings**, **On your phone**, **Updates and repairs from your phone**. If you already allowed updates from your phone, nothing more is needed.

**A home screen without ads for your TV.** The new add-on **Calm home screen** replaces the home screen of an Android TV or Google TV with one that only shows your apps. Your AI walks you through it, and one step brings the old home screen back.

Many smaller things are better too.

### On your phone and away from home

- When the PC doesn't answer, Orrery's page still opens on your phone and says what to do. Until now you only saw an error of your browser.
- When your phone loses its connection for a moment, **Settings** and **Versions and updates** come back by themselves. Until now they could stay on an error until you closed the page, or say that the streaming engine is not on this PC.
- Tailscale signs a PC out after about six months, and then nobody can reach it from outside. Orrery tells you a month before.
- **Turn it on** and **Sign in** for Tailscale also work after you changed something in Tailscale itself.
- When a phone lost its connection right after it asked for something, such as locking the PC, Orrery could stop halfway. It now finishes what it began.
- Orrery's page rests while nobody looks at it, and no longer says that it can't reach the PC in the moment after you unlock your phone.
- The phone as a touchpad: **Left click** is also the left click when you swapped the mouse buttons in Windows, and a key you hold stops when you leave the page.
- On a phone, a wide button no longer squeezes the text beside it into a narrow column.
- When you hold an iPhone sideways, its camera no longer covers the edge of Orrery's page.
- A PC that is not online yet when it wakes up looks for updates again ten minutes later. Until now it waited a whole day.

### Devices, guests and the lock

- Orrery could forget what it knew about your devices, such as the day a guest's access ends. This happened when it asked the streaming engine for its devices at the wrong moment twice, hours apart.
- A locked PC stays locked until you unlock it. Until now the lock ended when no device was left that it had blocked, for example after you removed the last one.
- When you lock the PC from the icon next to the clock and a device can't be disconnected, Orrery says so.
- When a guest's time is up and its stream can't be ended at once, Orrery tries again until it has ended.
- A blocked device can be let in again on its own page.
- A phone or laptop that was paired before you had Orrery is no longer shown as a TV if its name gives it away, and you can say what a device is: open it and choose **Kind of device**.
- When a new phone has the name an old one had before, Orrery no longer mixes up their streams when it explains why the picture stutters.
- When a VPN or a proxy app runs on this PC, Orrery still tells you the right address to enter in Moonlight at home. Until now it could be the address of the VPN, or none at all.
- If your streaming engine uses another port than usual, the addresses that Orrery gives you for Moonlight include it.

### TVs and add-ons

- A TV that got a new address, for example from a new router, can be found again: **Change** next to its address. Orrery also remembers which TV it is, so an add-on never works on another one that has the old address now.
- When Orrery looks for TVs, it asks several times, because Wi-Fi often loses the question.
- If Windows can no longer read the key that your TV knows this PC by, as after your Windows password was reset, Orrery makes a new one and the TV asks you again. Until now an add-on could not reach the TV any more.
- **Calm home screen** and the add-on that tidies up a TV can be undone in any order, and also after you removed an app from the TV yourself.
- **TV report** said that a TV has no HDR when an older Android just doesn't say what the screen can do. What can't be read is now left out and named under **Could not be read**.
- An AI that is connected through MCP can use an add-on as soon as you allow it, and finds Orrery when Orrery starts after it. Until now you had to restart the AI.

### Installing and repairing

- Orrery reaches GitHub through the proxy that Windows is set to, as your browser does. Until now, setup and updates stopped with "GitHub could not be reached" on a PC that needs one.
- When something goes wrong during the installation, Orrery says why in your language and what to do. Until now most of it was in English and hard to understand.
- If you install the streaming engine again, Orrery notices that it can't sign in to it any more. **Repair** under **Status** sets it up again. Until now you only saw an error in English.
- After an update of the streaming engine, Orrery checks that it runs again.
- After you add a device, Orrery reminds you if the PC still needs its restart for the streaming engine.
- OrrerySetup also works with a Vibepollo that you installed in a folder of your own, and with settings of it that you wrote by hand over several lines. Until now it said that the streaming engine had not started.
- Orrery now reads the settings of the streaming engine exactly as the engine does. With a stray space or a comment behind a setting, Orrery said that only this PC can open the engine's admin page, while the other PCs in your home could too. **Status** now shows that, and running OrrerySetup again closes the page.
- The installer says right away when a PC has an ARM processor, on which streaming does not work yet.
- When somebody with another Windows account on the same PC opens the installer and cancels it, your Orrery stays. Until now that removed it.
- Before you uninstall Orrery, it says what stays on the PC. It also ends the access of guests, and remembers which apps it turned off on a TV in case you install it again.

### The windows of Orrery

- On a small screen, or one with a large scale in Windows, the windows of Orrery and its installer fit. Until now the top could be off the screen, and with it the button that closes the window.
- The title bar of Orrery's windows matches the page below it. Until now it stayed white in dark mode.
- Orrery is easier to use with a keyboard, a screen reader or the high contrast of Windows.
- Explanations that you open on a page stay open.
- **Report a problem** now gives you the details that help us find it, without names or addresses.

## 0.6.0

**You can now update Orrery from your phone.** Open Orrery's page on the phone and choose **Update**. Orrery closes, installs the new version and opens again by itself, and the page comes back. Nobody has to be at the PC.

Turn it on once at the PC: **Settings**, **On your phone**, **Update Orrery from your phone**. Windows then asks for permission, and not again for later updates. Only a genuine, newer release of Orrery can be installed this way.

Also better:

- After an update at the PC, Orrery could keep administrator rights until you signed in to Windows again, and the phone could not be used as a touchpad. It now always opens with normal rights.

This version still has to be installed at the PC.

## 0.5.2

This version makes Orrery easier to read in five languages. Nothing else in the program changes.

- **Spanish, French, Japanese, Korean and Portuguese:** sentences that were unclear or stiff now say plainly what they mean. The French text about updates, for example, could be read as if something was sent to your PC. It means that nothing about your PC is sent.

Does a sentence in your language still sound wrong? Please [tell us](https://github.com/connect-orrery/orrery/issues).

## 0.5.1

This version makes the first installation reliable.

On some PCs that never had a streaming engine, 0.5.0 could set up the engine a moment too early. The engine then ran, but no device could be added. Orrery now waits until the engine is ready, and gives slow PCs more time to get there.

**Did you install 0.5.0, and adding a device fails?** Uninstall Vibepollo and Orrery in the Windows settings, delete the folder `C:\Program Files\Apollo`, and install this version. If your devices work, simply update.

## 0.5.0

The first public version of Orrery.

- **At home and away.** Your PC's picture reaches each screen in up to 4K at 120 frames per second, with HDR. Away from home, Tailscale encrypts the connection.
- **You decide what each device can do,** from just watching to full control, and until when.
- **Your phone is the remote.** See what's connected, lock the PC, or use the phone as a touchpad and keyboard.
- **Add-ons for your AI.** The first two look into Android TV and Google TV, and turn off the apps you never use.

This is an early version. If something does not work, or your screen needs an add-on, please [open an issue](https://github.com/connect-orrery/orrery/issues).
