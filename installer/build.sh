#!/usr/bin/env bash
# Builds dist/OrrerySetup.exe on Windows, in Git Bash, and OrreryUpdate.exe,
# which is the same without the streaming engine. It needs Go and Inno Setup 6.7.
#
#   installer/build.sh 1.2.3
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?usage: installer/build.sh <version>}
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "the version must look like 1.2.3, not $version" >&2
  exit 2
fi

for dir in "${LOCALAPPDATA:-}/Programs" "${PROGRAMFILES:-}" 'C:/Program Files (x86)'; do
  if [[ -x "$dir/Inno Setup 6/ISCC.exe" ]]; then
    iscc="$dir/Inno Setup 6/ISCC.exe"
    break
  fi
done
: "${iscc:?Inno Setup 6 is not installed}"

# The programs' icon and version, which the Go linker picks up.
(cd desktop/icon && go run ./gen "$version")

export CGO_ENABLED=0 GOOS=windows GOARCH=amd64
mkdir -p dist/bin
go build -trimpath -ldflags "-s -w -X main.version=$version" -o dist/bin/orrery.exe ./cmd/orrery
go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/bin/orrery-desktop.exe ./cmd/orrery-desktop
# The way in for phones without Tailscale. Orrery only runs it for a phone that
# has a key.
go -C direct build -trimpath -ldflags "-s -w" -o ../dist/bin/orrery-direct.exe .

# Tailscale for PCs that have none, from its source code. It is one program, the
# service and the command, without what Orrery does not need. Above all it does
# not update itself, because that would install Tailscale's own app.
tags=ts_include_cli
for feature in clientupdate webclient serve ssh taildrop drive appconnectors relayserver wakeonlan aws kube \
  cloud identityfederation oauthkey synology tap bird systray completion completion_scripts capture debugportmapper; do
  tags+=,ts_omit_$feature
done
program=tailscale.com/cmd/tailscaled
tailscale=$(go -C installer/tailscale list -m -f '{{.Version}}' tailscale.com)
stamp=tailscale.com/version
# Proxy software on the PC may put a tunnel in front of every connection.
# Tailscale would send the picture through it, to the proxy's server and back.
# no-detour.patch lets the picture go straight out. Tailscale also opens every
# program on the PC to the owner's devices. own-rules.patch leaves that to setup,
# once setup has opened what they need. A new version of Tailscale that a patch does
# not fit stops the build.
source=dist/tailscale-source
rm -rf $source
go -C installer/tailscale mod download tailscale.com
cp -r "$(cygpath "$(go -C installer/tailscale list -m -f '{{.Dir}}' tailscale.com)")" $source
chmod -R u+w $source
for change in installer/tailscale/*.patch; do
  patch --directory=$source --strip=1 --fuzz=0 --binary <"$change"
done
cp installer/tailscale/go.mod dist/tailscale-source.mod
cp installer/tailscale/go.sum dist/tailscale-source.sum
go mod edit -replace "tailscale.com=../../$source" dist/tailscale-source.mod
go -C installer/tailscale build -modfile ../../dist/tailscale-source.mod -trimpath -tags "$tags" -o ../../dist/tailscale/tailscaled.exe \
  -ldflags "-s -w -X $stamp.shortStamp=${tailscale#v} -X $stamp.longStamp=${tailscale#v}-Orrery" $program

# fetch downloads a file unless it is there. It has to have the given SHA-256.
fetch() {
  sha256sum --check --status <<<"$2 *$3" 2>/dev/null && return
  mkdir -p "$(dirname "$3")"
  curl --fail --silent --show-error --location --retry 3 --output "$3" "$1"
  sha256sum --check --quiet <<<"$2 *$3"
}

# The driver of Tailscale's network adapter, signed by its makers.
driver=dist/wintun
fetch https://www.wintun.net/builds/wintun-0.14.1.zip \
  07c256185d6ee3652e09fa55c0b673e2624b565e02c4b9091c79ca7d2f24ef51 $driver/wintun.zip
# The tar of Windows also opens zip files. Git's does not.
"$SYSTEMROOT/System32/tar.exe" -xf $driver/wintun.zip -C $driver
cp $driver/wintun/bin/amd64/wintun.dll dist/tailscale/

# licenses prints those of a program's parts, which whoever passes it on has to
# pass on, too.
licenses() {
  go -C "$1" list -deps -tags "$tags" -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}' "$2" |
    sort -u | while IFS='|' read -r name dir; do
      [[ -n $name ]] || continue
      printf '\n==== %s\n\n' "$name"
      find "$(cygpath "$dir")" -maxdepth 1 -type f \( -iname 'licen[sc]e*' -o -iname 'copying*' -o -iname 'notice*' \) -exec cat {} +
    done
}
{
  echo "orrery-direct is part of Orrery and has these parts:"
  licenses direct .
} > dist/bin/orrery-direct.txt
{
  echo "Tailscale ${tailscale#v}, built from https://github.com/tailscale/tailscale with the changes in"
  echo "https://github.com/connect-orrery/orrery/tree/main/installer/tailscale, with these parts:"
  licenses installer/tailscale $program
  printf '\n==== Wintun\n\n'
  cat $driver/wintun/LICENSE.txt
} > dist/tailscale/LICENSES.txt

# The streaming engine, so that setup needs no network for it.
read -r url sum < <(go run ./installer/engines pinned)
fetch "$url" "$sum" dist/engine/VibepolloSetup.exe

export MSYS_NO_PATHCONV=1
"$iscc" /Q "/DVersion=$version" 'installer\orrery.iss' &
"$iscc" /Q "/DVersion=$version" /DSmall 'installer\orrery.iss'
wait $!
(cd dist && sha256sum OrrerySetup.exe OrreryUpdate.exe)
