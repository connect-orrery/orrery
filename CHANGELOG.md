# Changes

The newest version comes first. Its part becomes the text of the release.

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
