# Contributing to Orrery

Thank you for helping. This is where each kind of contribution starts:

| Contribution | Start here |
| --- | --- |
| Bugs and ideas | [Open an issue](https://github.com/connect-orrery/orrery/issues) |
| Vulnerabilities | [Security](SECURITY.md) |
| Add-ons | Pull request |
| Translations | Pull request |
| Changes to the core | [Open an issue](https://github.com/connect-orrery/orrery/issues) to discuss them. The maintainers implement them. |

Code, comments, commits and issues are in English. The main branch only changes
through pull requests that pass the tests. The maintainers approve them, except
for security updates, which a workflow makes.

A pull request becomes one commit, so keep it to one topic. Its title becomes the
title of the commit, and a test checks it:

- It says what the change does, as an instruction: `Add Polish translations`.
- It starts with a capital letter and has 10 to 72 characters.
- It has no full stop and no prefix such as `fix:`.

## Add-ons

An add-on lives in `addons/<platform>/<feature>` and follows the
[add-on protocol](sdk/PROTOCOL.md). The [SDK](sdk) has helpers for Go.

- Mark commands that change a device with `"writes": true`, and offer a way to
  undo them.
- Keep add-ons general: no names, addresses or serial numbers of real devices,
  also in tests.
- Test without a device.

## Translations

A language is one file in [`core/words`](core/words), which maps each English
text to its translation, one in [`site/words`](site/words) for the website, the
questions and answers in [`site/questions`](site/questions), and one README in
[`docs/readme`](docs/readme).

To correct a text, change the part after the colon. Keep placeholders such as
`{name}` as they are.

To add a language:

1. Copy `core/words/de.json` to `<code>.json` and translate it. `"language"` is
   the language's name for itself.
2. Add it to `[Languages]` and `[Messages]` in
   [`installer/orrery.iss`](installer/orrery.iss).
3. Translate `site/words/de.json` in the same way, and `site/questions/en.md`. Until
   there is a translation, the website links to the English questions.
4. Run `go test ./...`, which lists every text that is missing.
5. Translate the README, and add the language to the row of links in each one. Use
   the English screenshots. The maintainers make those of the new language.

Write for someone at home, not for a technician: short sentences and everyday
words.

## Building

Orrery needs the version of [Go](https://go.dev) that `go.mod` names.

```
go test ./...
go run ./cmd/orrery help
```

The installer also needs Git Bash and
[Inno Setup](https://jrsoftware.org/isinfo.php) 6.7:

```
installer/build.sh 1.2.3
```

For every pull request, GitHub also installs Orrery on an empty PC, connects a real
Moonlight to it, updates it and removes it. Each night, Moonlight leaves and comes
back many more times, and GitHub opens an issue if that fails. This takes a PC over,
so `go test ./...` leaves it out. To run it, use a virtual machine that you can
throw away:

```
installer/build.sh 0.0.1
ORRERY_TEST_INSTALLER="$PWD/dist/OrrerySetup.exe" go test -v -run TestInstalled ./installer/engines
```

A tag such as `v1.2.3` makes GitHub Actions build, attest, sign and publish a
release. Its text comes from [`CHANGELOG.md`](CHANGELOG.md), so write about the
version there first. `installer/notes.sh 1.2.3` shows the result. A version that
brings something new also needs a few short lines in
[`core/update/news.go`](core/update/news.go), in every language. Orrery shows them
once after the update, and a test fails without them. The release
signs with the secret `ORRERY_RELEASE_KEY` of the environment `release`. `go run
./installer/sign key release <file>` makes that key, once, and `key spare` makes
a second one. Installed copies trust no other keys, so keep the two files safe,
apart from each other and out of the repository. If the first key is lost, put
the spare one into the secret.

## Security updates

The workflow [`maintain`](.github/workflows/maintain.yml) runs every day. It looks
for known vulnerabilities in Go and in the dependencies that the latest release
can reach. If there is a version without them, it updates the release to that,
tests it on Windows and Linux, and releases it as the next patch version. This
needs an environment `release` that asks nobody for approval. It then opens a pull
request that brings the updates to the main branch and merges by itself once the
tests have passed. This works because `CODEOWNERS` gives nobody `go.mod` and
`go.sum`, the only files in it.

## New versions of the engine

The workflow [`engines`](.github/workflows/engines.yml) runs every day. It tests
new versions of Vibepollo with the latest release of Orrery on an empty PC and
publishes those that pass, so that Orrery offers them without a release of its
own:

- A version that passes goes to everyone who wants new versions early.
- A stable version goes to everyone once it has been out for a week.

When the test fails, GitHub notifies the maintainers, and the list stays as it
is. The workflow signs with the secret `ORRERY_ENGINES_KEY` of the environment
`engines`. `go run ./installer/sign key engines <file>` makes that key, once.

`go run ./site` writes the website to `dist/site`.

`core` depends on Go's standard library and `golang.org/x` only, which a test
enforces.
