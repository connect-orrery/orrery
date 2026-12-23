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

# The streaming engine, so that setup needs no network for it.
engine=dist/engine/VibepolloSetup.exe
read -r url sum < <(go run ./installer/engines pinned)
if ! sha256sum --check --status <<<"$sum *$engine" 2>/dev/null; then
  mkdir -p dist/engine
  curl --fail --silent --show-error --location --retry 3 --output "$engine" "$url"
  sha256sum --check --quiet <<<"$sum *$engine"
fi

export MSYS_NO_PATHCONV=1
"$iscc" /Q "/DVersion=$version" 'installer\orrery.iss'
"$iscc" /Q "/DVersion=$version" /DSmall 'installer\orrery.iss'
(cd dist && sha256sum OrrerySetup.exe OrreryUpdate.exe)
