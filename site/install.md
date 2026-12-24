# Install Orrery with an AI

This guide is for an AI that can run commands on the owner's Windows PC. Orrery
streams that PC to the owner's TV, tablet, laptop and phone.

## Ground rules

- Speak the owner's language. Say what a step does before you run it.
- Leave every Windows permission prompt and every sign-in to the owner. Never ask
  for a password.
- Download Orrery only from https://github.com/connect-orrery/orrery. If the checksum
  below does not match, stop and tell the owner.
- Don't turn off antivirus, SmartScreen or the firewall. If one of them steps in,
  explain what it says and let the owner decide.

The commands are for PowerShell and need no administrator rights.

## 1. Check the PC

```powershell
(Get-CimInstance Win32_OperatingSystem).Caption + ' ' + [Environment]::OSVersion.Version
(Get-CimInstance Win32_Processor).Name
(Get-CimInstance Win32_VideoController).Name
Test-Path "$env:ProgramFiles\Orrery\orrery.exe"
```

- Orrery runs on 64-bit Windows 10 (version 10.0.19041 or newer) or Windows 11, with
  an Intel or AMD processor. On any other system, and on a PC with an ARM processor,
  stop here: they are not supported for now.
- The graphics card needs a hardware video encoder, which nearly all cards of the
  last ten years have.
- If the last line says `True`, Orrery is already installed. Go on with step 4.

## 2. Ask the owner

- Where will they use it: only at home, or away from home as well? Away from home
  also turns on Tailscale, which comes with Orrery, has a free plan and needs a
  sign-in. They can change this later.
- Which screen do they want to start with?

## 3. Download and install

```powershell
$release = Invoke-RestMethod https://api.github.com/repos/connect-orrery/orrery/releases/latest
$asset = $release.assets | Where-Object name -eq 'OrrerySetup.exe'
$setup = Join-Path $env:TEMP 'OrrerySetup.exe'
Invoke-WebRequest $asset.browser_download_url -OutFile $setup -UseBasicParsing
"sha256:" + (Get-FileHash $setup -Algorithm SHA256).Hash.ToLower() -eq $asset.digest
```

Continue only if the last line says `True`. Then start the installer:

```powershell
Start-Process $setup
```

Windows asks the owner for permission. Orrery's own window then opens, and the
owner chooses where to use it. It installs the streaming engine, which it brings
along. That takes a few minutes. Don't wait for the process to end. Ask the owner to
tell you when the window says that it is done.

If the PC already has Vibepollo, Orrery keeps it and its paired devices. If the PC has
Sunshine or Apollo, tell the owner before you start: Orrery's window asks whether
Vibepollo may take its place. The settings and the paired devices stay.

## 4. Check the result

```powershell
& "$env:ProgramFiles\Orrery\orrery.exe" doctor
```

Explain anything that is not in order and help the owner fix it. This shows what
setup would still change, without changing it:

```powershell
& "$env:ProgramFiles\Orrery\orrery.exe" setup --dry-run
```

## 5. Add the first screen

```powershell
Start-Process "$env:ProgramFiles\Orrery\orrery-desktop.exe" add
```

Orrery opens and shows the steps for each kind of device. In short: the owner
installs the free app Moonlight on the device, chooses this PC in it, and types the
4 digits that the device shows into Orrery. Then they choose the resolution in
Moonlight's settings, because on Android it starts at 720p.

## 6. Offer to connect yourself

With add-ons, an AI can look into devices such as a TV and suggest changes. The
owner approves each change in Orrery. If they want this, add Orrery as an MCP server
that runs `orrery.exe` with the argument `mcp`:

```powershell
claude mcp add --scope user orrery -- "$env:ProgramFiles\Orrery\orrery.exe" mcp
codex mcp add orrery -- "$env:ProgramFiles\Orrery\orrery.exe" mcp
```

Run only the line for the AI that you are. Others have a settings file for MCP
servers. You see the new tools once the owner starts you again. You can also do
without MCP: `orrery.exe addon list` shows the add-ons, and `orrery.exe help` shows
every command.

## If something goes wrong

- The installer writes a log to `%TEMP%`, named `Setup Log` and the date.
- Common questions are answered at https://connect-orrery.github.io/orrery/questions/.
- Problems can be reported at https://github.com/connect-orrery/orrery/issues. Show the
  owner the text first, and leave out names, addresses and other private details.
- To go back, uninstall Orrery in the Windows settings. It asks whether Vibepollo goes
  too: keep it if the owner had it before. A Tailscale that the owner installed stays.
