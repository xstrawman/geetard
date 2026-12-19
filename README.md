# terminal GEETARD

TUI tab reader. Search a song, open a chord sheet, sit in an old-school theme.

Never talks to `ultimate-guitar.com`. Catalog comes from public freetar instances
(`tabs.utilibre.org`, `freetar.habedieeh.re`, then `freetar.de` as a last try).

```bash
go test ./...
go run ./cmd/geetard
```

Install on this machine:

```bash
./scripts/build-release.sh
./scripts/install.sh
geetard
```

Keys: `/` search, enter open, `l` library, `s` settings, `a` autoscroll, `t` theme, `p` print, `q` back/quit.

See `docs/superpowers/specs/2026-08-17-terminal-geetard-design.md`.

## Print

In the reader, press `p`. Geetard writes a print-ready PDF to
`~/.local/share/geetard/print/` and shows the path in the footer.

The sheet is made for one-man-band use: US Letter, 0.5 in margins, big
Courier type (up to 30 pt), chords in bold over the lyrics. The font grows to
fill the printable page. A short song fits on one page. A long one continues on
more pages at 7 pt.

```bash
xdg-open ~/.local/share/geetard/print/
```

## ChromeOS (Chromebook)

This is a terminal app. It runs in **Linux (Crostini)**, not in the Chrome browser
and not in crosh (`Ctrl+Alt+T`).

1. On the Chromebook: **Settings → Advanced → Developers → Linux development environment → Turn on**.
   Wait for the penguin container to finish installing, then open **Terminal**.
2. Copy `dist/geetard-chromeos.tar.gz` onto the Chromebook (USB, Drive, or `scp`)
   and move it into Linux files.
3. In the Linux Terminal:

```bash
mkdir -p ~/apps && tar -C ~/apps -xf geetard-chromeos.tar.gz
cd ~/apps/geetard
./install.sh
geetard
```

If `geetard` is not found, open a **new** Terminal tab (so `~/.local/bin` is on `PATH`)
or run `~/.local/bin/geetard`.

Intel/AMD Chromebooks use the amd64 binary; ARM Chromebooks use arm64.
`install.sh` picks the right one.

## Windows

Download [geetard-windows-amd64.zip](https://github.com/xstrawman/geetard/releases/latest)
(ARM: `geetard-windows-arm64.zip`), unzip, and run `geetard.exe` from
Windows Terminal or Command Prompt.

Settings are saved in `%USERPROFILE%\.config\geetard`. Opened tabs are saved in
`%USERPROFILE%\.local\share\geetard\tabs`.

Override catalog hosts if you self-host freetar:

```bash
export FREETAR_SEARCH_HOST=https://freetar.example
export FREETAR_TAB_HOST=https://freetar.example
geetard
```
