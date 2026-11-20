# gitkeeper

> Every repo on your machine in one TUI. Clone, browse and release your git repos without leaving
> the terminal.

![Go](https://img.shields.io/badge/Go-1.25.8+-00ADD8?style=flat&logo=go&logoColor=white)
![License](https://img.shields.io/github/license/bkenks/gitkeeper)
![Version](https://img.shields.io/github/v/tag/bkenks/gitkeeper?label=version)

## Contents

- [What it does](#what-it-does)
- [Install](#install)
- [Getting started](#getting-started)
- [Repo list keys](#repo-list-keys)
- [Screens](#screens)
- [Configuration](#configuration)
- [How it works](#how-it-works)
- [License](#license)

## What it does

gitkeeper keeps your repos in one directory as `<repos>/<namespace>/<repo>` and gives you a
searchable list of them. From that list you can:

- clone repos, pull all of them at once, or delete one
- open a shell in a repo or copy its path
- bind any key to any command: lazygit, your editor, Claude Code, whatever
- tag and push the next major, minor or patch release

It's plain `git` underneath, with no `ghq`. The only requirement is [git](https://git-scm.com/).

## Install

### Install script

macOS or Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/bkenks/gitkeeper/main/install.sh | bash
```

It downloads the latest release for your OS and CPU, checks it against `SHA256SUMS`, and puts it
in `~/.local/bin/gitkeeper`. Run it again to update.

### mise

gitkeeper isn't in the mise registry, so point mise's `github` backend at the repo:

```bash
mise use -g 'github:bkenks/gitkeeper[bin=gitkeeper,minimum_release_age=0h]'
```

Or in a `mise.toml`:

```toml
[tools]
"github:bkenks/gitkeeper" = { version = "latest", bin = "gitkeeper", minimum_release_age = "0h" }
```

- `bin` installs the release binary as `gitkeeper`.
- `minimum_release_age = "0h"` gets you a new release as soon as it's out, even if your mise
  settings hold new releases back for a while.

Update it with `mise upgrade`.

### Prebuilt binary

Every [release](https://github.com/bkenks/gitkeeper/releases) has binaries for macOS, Linux
and Windows on amd64 and arm64, plus a `SHA256SUMS` file. This is the way to go on Windows.

```bash
sha256sum -c SHA256SUMS --ignore-missing
chmod +x gitkeeper-*-darwin-arm64
mv gitkeeper-*-darwin-arm64 ~/.local/bin/gitkeeper
```

### go install

```bash
go install github.com/bkenks/gitkeeper@latest
```

This installs to `$GOBIN` (or `$(go env GOPATH)/bin`). It's built from source rather than a
release binary, so `gitkeeper --version` prints `dev`.

### From source

```bash
git clone https://github.com/bkenks/gitkeeper.git
cd gitkeeper
mise run install
```

The other build tasks are in [building gitkeeper](.project/docs/build.md).

## Getting started

```bash
gitkeeper            # launch
gitkeeper --help     # keys and config location
gitkeeper --version
```

The first launch writes `~/.config/gitkeeper/config.json` and asks where your repos live, unless
`$GITKEEPER_REPOS` or `reposDir` already points at a directory. Then clone with `c`.

## Repo list keys

| Key | Action |
|---|---|
| `↑` / `↓` | Move through the list |
| `/` | Filter |
| `s` | Open a **shell** in the repo |
| `y` | **Copy** the repo's path |
| `r` | **Refresh** the list |
| `c` | **Clone** repos |
| `p` | **Pull** every repo (`git pull --ff-only`, skips anything that can't fast-forward) |
| `S` | Cycle the **sort**: recent, name a-z, name z-a, namespace |
| `t` | Show or hide **git stats** |
| `v` | **Tag and push** the repo's next version |
| `d` | **Delete** the repo |
| `1` | **Settings** |
| `2` | **Custom keybinds** |
| `3` | **Repo settings**: tag format |
| `Esc` | Clear the filter. `Esc` is back on every screen and never quits |
| `q` / `Ctrl+C` | Quit |

Letters do things, numbers open settings screens. The sort you pick is saved.

## Screens

### Clone

Paste one or more URLs, one per line. `Ctrl+P` clones them, `Esc` backs out. Each one is a plain
`git clone <url> <repos>/<namespace>/<repo>`, so its `origin` is the URL you pasted.

### Repo settings (`3`)

One form for the selected repo:

- **Tag prefix** and **Tag suffix**: what goes around `MAJOR.MINOR.PATCH` in its release tags.
  `v` gives `v1.2.3`, `mypkg/v` gives `mypkg/v1.2.3`, a `-mypkg` suffix gives `1.2.3-mypkg`. The
  suffix field previews the latest tag and the next ones.

`Enter` moves through the fields and saves on the last one; `Ctrl+s` saves from any field. `Esc`
leaves without saving.

### Tag version (`v`)

Pick patch, minor or major. Each option shows the tag it'll make: the repo's highest local tag in
its tag format, bumped, or bumped from `0.0.0` if there isn't one. Confirm, and gitkeeper makes an
annotated tag at `HEAD` and pushes just that tag to `origin`.

- If the push fails, the tag stays local. Retry with `git push origin <tag>`.
- Tags are read locally, so `git fetch --tags` first if someone else might have released.

### Custom keybinds (`2`)

| Key | Action |
|---|---|
| `n` | New keybind |
| `e` | Edit it |
| `Ctrl+\` | Delete it |
| `Ctrl+s` | Save the form from any field |
| `Esc` | Back, or cancel the form |

A keybind is a name, a key, a command, and a **Return to gitkeeper on command end** toggle. Type
the key as text, like `ctrl + g` or `cmd + shift + r`. Key names: `ctrl`, `alt`, `cmd`, `shift`,
`tab`, `caps`, `return`, `esc`, `space`, `backspace`, `del`, arrows, `home`, `end`, `pgup`,
`pgdown`, `insert`, `f1`–`f12`, or any single character. Keys gitkeeper or another keybind already
uses are refused.

Pressing it on the repo list runs the command in your shell, in the repo's directory, with the
whole terminal. With the toggle on, gitkeeper comes back as soon as the command exits (quit lazygit
with `q`, Claude Code with `esc`). With it off, you press `Enter` first, so you can read output
like `git status`.

Want an editor key? Bind `o` to `code .` (or `zed .`, `nvim .`) with the toggle on.

`ctrl+shift` combos and `cmd` need a terminal that reports them: Ghostty, kitty, WezTerm, or
iTerm2 with CSI u on.

### Delete (`d`)

`←` / `→` (or `h` / `l`) picks yes or no, `Enter` confirms, `Ctrl+P` deletes right away, `Esc`
backs out. Turn the prompt off with **Confirm before deleting** in settings.

## Configuration

Everything is in one JSON file, `$XDG_CONFIG_HOME/gitkeeper/config.json`
(`~/.config/gitkeeper/config.json` by default, or `$GITKEEPER_CONFIG`). Edit it by hand or through
the app.

```json
{
  "reposDir": "/home/you/Development",
  "tools": { "shell": "" },
  "ui": {
    "colors": {
      "dark": { "main": "", "accent": "", "gray": "" },
      "light": { "main": "", "accent": "", "gray": "" }
    },
    "showFullPath": false,
    "showStats": true,
    "sortMode": "recent"
  },
  "behavior": { "confirmDelete": true },
  "keybinds": [
    { "name": "lazygit", "keys": "ctrl+g", "command": "lazygit", "returnOnExit": true }
  ],
  "repos": {
    "bkenks/myrepo": { "tagPrefix": "v" }
  }
}
```

- `reposDir`: where repos live. `$GITKEEPER_REPOS` overrides it.
- `tools.shell`: the shell `s` and keybinds use. File only; restart after changing it.
- `ui.sortMode`: `recent`, `name-asc`, `name-desc`, or `namespace`.
- `ui.colors`: three hex colors per terminal background. `main` is title bars and buttons,
  `accent` the selected row and highlights, `gray` text and borders. gitkeeper builds every other
  shade from these, so whatever you pick stays matched. Empty keeps the default (`#5F5FD7`,
  `#EE6FF8`, `#777777`).
- `keybinds`, `repos`: managed with `2` and `3`.

Settings (`1`) covers the delete prompt, row display, sort and colors. `Enter` moves
through the fields and saves on the last one; `Ctrl+s` saves from any field; `Esc` leaves without
saving.

Recent-use history for the sort is in `$XDG_DATA_HOME/gitkeeper/interactions.json`
(`~/.local/share/gitkeeper/interactions.json` by default).

## How it works

gitkeeper is Go on the [Charm](https://github.com/charmbracelet) stack: Bubbletea, Bubbles, Huh and
Lipgloss. On launch it walks the repo directory to build the list. Cloning runs `git clone` on
the URL you paste and leaves the remote as git set it up. Keybinds hand the terminal to their
command until it exits. Deleting removes the directory and any namespace directories left
empty. Errors show up in the footer instead of crashing the app.

## License

[GPL-3.0](LICENSE)
