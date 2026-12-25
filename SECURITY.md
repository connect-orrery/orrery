# Security

A PC that streams holds everything its owner does on it. Orrery is designed so
that only the owner's devices reach it, each with no more access than it needs.

## Reporting a vulnerability

Report vulnerabilities in private through
[GitHub Security Advisories](https://github.com/connect-orrery/orrery/security/advisories/new),
with the impact and the steps to reproduce it. Fixes are released for the latest
version.

## Network exposure

| Component | Reachable from |
| --- | --- |
| Orrery's local API | A socket in the user's folder. It has no port, so web pages and other computers cannot reach it. |
| Orrery's page on a phone | The owner's tailnet, over HTTPS, when it is turned on. Orrery verifies the caller's identity with Tailscale and never relies on request headers. |
| The streaming engine | The home network and the tailnet, for paired devices. A firewall rule blocks IPv6 addresses from the internet. |
| Orrery's search for TVs | The home network, on UDP port 5353, and only for the few seconds in which the owner looks for a TV. |
| The engine's settings page | The PC itself. |
| The way in for phones without Tailscale | The internet, for phones with a key, and only while there is one. It is closed until the owner gives a phone its key. |

Away from home, devices connect through Tailscale, which needs no open port on
the router. They come in through a network adapter of its own.

- With the Tailscale that comes with Orrery, setup opens streaming and Orrery's
  page on that adapter. Everything else is up to Windows' firewall, like on the
  home network: a program that the owner let through it, a shared folder or remote
  desktop also works away from home, and the rest is closed.
- Tailscale itself would open every program on the PC to the owner's devices. It
  still does if Windows' firewall does not take Orrery's rule, and if the owner
  installed Tailscale on their own. Its
  [access controls](https://tailscale.com/docs/features/access-control) can limit
  that.

## Phones without Tailscale

The App Store in mainland China does not have Tailscale. For an iPhone from there
the owner can choose AmneziaWG, which speaks WireGuard. This is the only part of
Orrery that opens a port on the router, and it is off until the owner gives a
phone its key at the PC.

- A separate program, `orrery-direct`, listens on one UDP port. It runs without
  administrator rights and only as long as a phone has a key. Whoever does not
  have one gets no answer, so the port looks closed.
- Every phone has its own key pair and a second secret. The phone's private key is
  only in the code on the screen and never saved on the PC. The PC's secrets are
  encrypted for the Windows user.
- A phone reaches the six ports that Moonlight needs and nothing else: not the
  engine's settings page, the rest of the PC, the home network or another phone.
  To stream, it also has to be paired like every other device. Orrery's page is
  closed to it unless the owner opens that as well, see below.
- Somebody who gets hold of a phone's code or key can reach those six ports until
  the owner takes the key back. They still cannot stream without pairing.
- The key ends with the device: when it is removed, when its time is up, and when
  the PC is locked. A new code makes the old key worthless.
- Orrery asks the router to open the port for an hour at a time, and closes it
  when the last key is gone or Orrery ends. A router that knows no end keeps it
  open if the PC loses power. Nothing listens there then.
- Windows asks once before the program may receive packets from outside. Removing
  Orrery takes that permission back.
- AmneziaWG itself comes from its makers. Orrery's authors have not reviewed it.

The owner can also let such a phone open Orrery's page. This is off until somebody
turns it on at the PC for that one phone. A device with a time limit cannot have it.

- The key alone is not enough. The first time a browser on the phone opens the
  page, it shows four digits, and somebody at the PC has to compare and confirm
  them. Until then the browser gets nothing else. It then keeps a secret of its
  own, of which the PC only saves a hash.
- The page is at `http://10.77.0.1`, inside of the encrypted connection. Nothing on
  the home network or the internet can open it there. The address has no
  certificate, so the browser calls it "Not Secure".
- While AmneziaWG is off, that address can belong to somebody else, such as the
  owner of a foreign Wi-Fi, who could show a false page. Open it only while
  AmneziaWG is on.
- Locking the PC disconnects the phone completely. It cannot unlock the PC, even if
  it was the one that locked it.
- Turning this off, setting a time limit or taking the key back closes the page at
  once.

## Permissions

Pairing needs a code that the device shows. Each device then has one of these
roles:

| Role | Watch and open apps | Gamepad | Touch and mouse | Keyboard |
| --- | :-: | :-: | :-: | :-: |
| View and use a gamepad | ✓ | ✓ | | |
| View and tap | ✓ | | ✓ | |
| View only | ✓ | | | |
| Full control | ✓ | ✓ | ✓ | ✓ |

No role grants access to the clipboard, file transfer or server commands.
**Disconnect all and lock** ends every session at once and keeps all devices out
until the owner unlocks the PC. Whoever is at the PC has the last word: a lock made
there also closes Orrery's page on phones, and only the PC can undo it. A lock made
from a phone can also be undone from a phone with Tailscale, so that nobody who is
away from home locks themselves out.

## A phone as touchpad and keyboard

This is off until the owner turns it on at the PC. A phone cannot turn it on.

- Only devices of the owner's Tailscale account can use it, one at a time.
  Orrery checks that again every few seconds, and the connection is accepted
  only from Orrery's own page.
- While a phone controls the PC, a bar at the top of the PC's screen names the
  phone. Its **Disconnect** button ends the connection and turns this off.
- It has no more rights than the Windows user's own programs. Permission prompts,
  the lock screen and windows with administrator rights take no input from it,
  and it does not work while Orrery itself has administrator rights.
- Locking the PC in Orrery ends it. What is typed is not logged.

## Updates and repairs from a phone

This is off until the owner turns it on at the PC, where Windows asks for
permission. A phone cannot turn it on.

- Windows then keeps three tasks that have administrator rights: "Orrery Update",
  "Orrery Streaming Update" and "Orrery Streaming Restart". Only an administrator
  can change them.
- The tasks take no input. Each does one thing:
  - The first downloads Orrery's newest release by itself, checks its signature,
    and installs it only if it is newer than the one on the PC.
  - The second does the same with the streaming engine. The versions come from a
    list that Orrery's maker signs, and the installer must have the listed hash.
  - The third stops the engine's service and starts it again.
- The installers and the tasks' results lie in folders that only an administrator
  can write to. The tasks ignore the environment variables of the Windows user.
- Devices of the owner's Tailscale account can start them from Orrery's page. So
  can programs that run as the same Windows user. The most that either achieves
  is up-to-date software and an interrupted stream.
- Orrery itself opens again without administrator rights.
- Turning it off or uninstalling Orrery removes the tasks. An owner who allowed
  updates from a phone in an earlier version allowed what new versions bring, so
  an update of Orrery adds the tasks that are missing.

## After a restart

Tailscale connects only while somebody is signed in to Windows, unless it runs
unattended. Orrery turns that on when it signs the PC in to Tailscale, and
otherwise offers it. The PC is then in the owner's tailnet at the Windows sign-in
screen too. It still asks for the Windows password there.

## Reports of problems

**Report a problem** shows the owner a text to copy. Orrery does not send it. It
holds versions, graphics cards, and the results of Orrery's checks. Names,
addresses and paths are left out: only values from a fixed list are filled in.

## Credentials and data

- The engine's login and Orrery's access token are encrypted with the Windows
  Data Protection API. The token covers only the calls that Orrery makes.
- The key that an Android TV knows the PC by is encrypted the same way.
- The connection to the engine uses HTTPS with a pinned certificate.
- Session history and the audit log of add-ons stay on the PC. Orrery has no
  telemetry.
- A phone keeps Orrery's page, so that it opens while the PC does not answer. The
  page holds Orrery's settings, but no devices, names or addresses.
- Once a day Orrery asks GitHub for the newest releases. This sends nothing about
  the PC, and the settings can turn it off.

## Supply chain

- OrrerySetup brings the installer of Vibepollo from its GitHub releases, or
  Orrery downloads it from there. It is installed only if its SHA-256 matches the
  one built into Orrery or the one in a signed list of newer versions.
- GitHub Actions tests new versions of Vibepollo with Orrery and adds those that
  pass to that list. The test fails if a permission has changed its meaning. A
  version reaches everyone a week after its release. The list has a key of its
  own and can only name installers of Vibepollo's releases. The test does not
  look for malicious code.
- Downloads go through the proxy that Windows is set to, if there is one. The same
  checks apply to what comes out of it.
- OrrerySetup brings a Tailscale for PCs that have none. It is built from
  Tailscale's published source code at a version that is pinned with its checksum,
  without the parts that Orrery does not use, such as file sharing, remote shells
  and updating itself. [One change](installer/tailscale/no-detour.patch) makes it
  send the picture past proxy software on the PC instead of through it.
  [Another](installer/tailscale/own-rules.patch) keeps it from opening every program
  on the PC to the owner's devices. It runs only after the owner has turned it on,
  and updates come with Orrery. A Tailscale that the owner installed is used as it
  is.
- Releases are built by GitHub Actions from the tagged source, with build
  provenance.
- Orrery installs an update only when its owner asks for it, and only if it is
  signed with the release key or its spare. The public halves of both are built
  into Orrery.
- Every day GitHub Actions looks for known vulnerabilities in Go, in the
  dependencies, in Tailscale and in `orrery-direct` that the latest release can
  reach. A version without them is tested and released without waiting for a person.

### Verify a download

With the [GitHub CLI](https://cli.github.com):

```
gh attestation verify OrrerySetup.exe --repo connect-orrery/orrery
```

## Add-ons

Only the add-ons that ship with Orrery run, and only on devices that the owner
allows them for. A command that changes a device waits for the owner's approval,
shows exactly what it will do, and expires after 30 minutes. Add-ons run with
the rights of the Windows user.

## Scope

These are outside of what Orrery can enforce:

- Programs that run as the same Windows user have that user's access.
- A phone that may control the PC can do what its Windows user can. Protect it
  with a screen lock.
- The tailnet is as secure as its accounts. Use two-factor authentication.
- A tailnet starts with a rule that lets each of its devices reach every other one.
  If one of them is hacked, it can try the rest. `orrery acl` prints rules to put
  in its place, which open only the ports of this PC that Orrery needs. This
  matters most if a server on the internet is in the tailnet, too.
- The end of a guest's access is kept by Orrery while it runs. If Orrery is not
  running at that time, the access ends as soon as it starts. Uninstalling
  Orrery ends it right away, if the streaming engine works and you uninstall
  from the Windows account that set Orrery up.
- A paired device keeps its role until it is removed. If one is lost, remove it
  or lock the PC.
- Add-ons for Android TV use USB debugging, which the TV offers to its network
  and confirms with a prompt. Turn it off when no add-on needs it.
- The streaming engine is maintained by the Vibepollo project.
