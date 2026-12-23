#!/usr/bin/env bash
# Prints the text of a release: what CHANGELOG.md says about the version, and
# what to download.
#
#   installer/notes.sh 1.2.3
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?usage: installer/notes.sh <version>}
site=https://connect-orrery.github.io/orrery/
repository=https://github.com/connect-orrery/orrery
# The streaming engine that OrrerySetup brings.
engine=$(sed -n 's/^\tVersion: *"\(.*\)",\r*$/\1/p' core/setup/download.go)

changes=$(tr -d '\r' < CHANGELOG.md | awk -v title="## $version" '/^## /{ on = $0 == title; next } on')
if [[ ! $changes =~ [^[:space:]] ]]; then
  # The maintenance workflow releases security updates without a text of their own.
  if [[ $(git log -1 --format=%an) != 'github-actions[bot]' ]]; then
    echo "CHANGELOG.md says nothing about $version" >&2
    exit 1
  fi
  changes="This version updates parts that Orrery is built from, because of a known vulnerability. Nothing else changes.

$(git log -1 --format=%B)"
fi

cat <<END
## What's new

$changes

## What do I download?

| Your device | What you need |
| --- | --- |
| **Windows 10 or 11 PC** with a 64-bit Intel or AMD processor | **[OrrerySetup.exe]($repository/releases/download/v$version/OrrerySetup.exe)**. Run it and follow the steps. It brings all that the PC needs for your home network. |
| **TV, tablet, phone or laptop** that shows the PC | Nothing from this page. Orrery tells you which free app to install on it. |
| **Mac or Linux computer** | It can show your Windows PC, but Orrery itself does not run on it yet. |

**Already using Orrery?** Open it and choose the update there. Your devices and settings stay.

If Windows shows a blue SmartScreen window, choose **More info**, then **Run anyway**. New programs without a paid certificate get this warning. You can [check that the file is genuine]($repository/blob/v$version/SECURITY.md#verify-a-download).

<details>
<summary>What are the other files?</summary>

You do not need them. Orrery updates itself with the three update files. GitHub adds the source code to every release.

OrrerySetup also holds the unchanged installer of the streaming engine, [Vibepollo $engine](https://github.com/Nonary/Vibepollo/tree/$engine), under the [GPL-3.0](https://github.com/Nonary/Vibepollo/blob/$engine/LICENSE). Its source code is at the first link.

</details>

[Website]($site) · [Questions and answers](${site}questions/) · [Report a problem]($repository/issues)
END
