<div align="center">
  <img src="assets/icon.png" width="128" height="128" alt="iserv-cli logo" />

  <h1>iserv-cli</h1>

  <p>
    <strong>Unofficial interactive terminal workspace &amp; scriptable CLI for <a href="https://iserv.de/">IServ</a> school portals</strong><br />
    Powered by <a href="https://github.com/IServify/iserv-go"><code>github.com/IServify/iserv-go</code></a> &amp; Bubble Tea
  </p>

  <p>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" /></a>
    <a href="https://github.com/IServify/iserv-cli/actions/workflows/test.yml"><img src="https://img.shields.io/github/actions/workflow/status/IServify/iserv-cli/test.yml?branch=main&label=CI&style=flat-square&logo=github" alt="CI" /></a>
    <a href="https://github.com/IServify/iserv-cli/actions/workflows/lint.yml"><img src="https://img.shields.io/github/actions/workflow/status/IServify/iserv-cli/lint.yml?branch=main&label=Lint&style=flat-square&logo=github" alt="Lint" /></a>
    <a href="https://github.com/IServify/iserv-cli/actions/workflows/security.yml"><img src="https://img.shields.io/github/actions/workflow/status/IServify/iserv-cli/security.yml?branch=main&label=Security&style=flat-square&logo=github" alt="Security" /></a>
    <a href="https://github.com/IServify/iserv-cli/releases"><img src="https://img.shields.io/github/v/release/IServify/iserv-cli?style=flat-square&color=89B4FA" alt="Release" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-A6E3A1?style=flat-square" alt="MIT License" /></a>
  </p>

  <p>
    <a href="#interactive-tui">Interactive TUI</a> ·
    <a href="#scriptable-cli">Scriptable CLI</a> ·
    <a href="#installation">Installation</a> ·
    <a href="#commands">Commands</a> ·
    <a href="#configuration">Configuration</a>
  </p>
</div>

> [!NOTE]
> **Unofficial Project** — `iserv-cli` is an independent, community-built open-source application and is **not** affiliated with, endorsed by, or officially connected to **IServ GmbH**. All trademarks belong to their respective owners.

---

## Interactive TUI

Run `iserv-cli` with no arguments to launch the full 8-tab interactive terminal workspace — with `bubblezone` mouse support, **per-account persistent Spotlight omni-search (`Ctrl+K`)**, card-style **Appearance & Settings modal (`,`)** with live palette & icon previews, **Catppuccin Mocha & Dracula themes**, **EN / RU / DE** localization (with Russian ЙЦУКЕН hotkey support), calendar month grid (`v`), live parallel health diagnostics, and automatic minimum terminal size guard (`100×25`):

<div align="center">
  <img src="assets/demo-tui.gif" alt="iserv-cli interactive TUI walkthrough" width="100%" />
</div>

### Workspace Highlights

- **8 integrated tabs** — Profile, Mail (with HTML-to-Markdown rendering), Groups, Files (WebDAV), Calendar (List & Month Grid), Tasks (with spacious Hero detail view), Alerts (with auto-polling), and Tools (Directory Search, Health Diagnostics, Exporter).
- **Instant Spotlight (`Ctrl+K`) with per-account cache** — Caches up to 400 lightweight item paths & metadata per `(domain, username)` in `<UserCacheDir>/iserv-cli/spotlight/` (`0700`/`0600`) so previously browsed files, emails, groups, events, and tasks are searchable immediately after sign-in — strictly isolated per account, and never storing file contents, email bodies, or passwords.
- **Effortless keyboard & mouse navigation** — Fast `bubblezone` mouse click & wheel support, `Space` contextual action menu with live contextual & global hotkeys (including Russian ЙЦУКЕН layout mapping), bookmarks (`b`), cross-platform clipboard copy (`y`, supporting Wayland `wl-copy`, X11, macOS, Windows, and OSC 52 over SSH), browser / `.url` shortcut opener (`o`), and a clickable OSC 8 GitHub footer link.
- **Card-style Settings (`,`), clean themes & 1-click Nerd Font installer** — Defaults to `auto`: renders crisp 1-cell **Universal Unicode** glyphs on every terminal with zero missing boxes, and switches automatically to **Nerd Font** when ready. Open **Settings** (`,` or click **Settings** in the header) for rounded selector cards (Theme: clean borderless **Catppuccin Mocha** or **Dracula**; Icons: live **Unicode** / **Emoji** / **Nerd Font** previews; Language: **EN / RU / DE** flags), an automatic Yes/No Nerd Font installation prompt when choosing Nerd Font without a font installed, and a subtle **Fix icons** action (`iserv-cli install-fonts` also installs `NerdFontsSymbolsOnly` and writes `~/.config/fontconfig/conf.d/10-nerd-font-symbols.conf` on Linux).
- **Responsive size guard** — Automatically displays a clean localized resize prompt with current and minimum (`100×25`) dimensions if the terminal window is too small.
- **Safe by default** — Passwords are never saved to disk; downloads and exports are confined to their target directory via Go's `os.OpenRoot` with `0600` permissions; `--debug-log` emits sanitized [`pnmd`](https://github.com/TallSmaN/pnmd) logs.

---

## Scriptable CLI

Every portal module is also available as a composable subcommand supporting **table**, **JSON**, and **plain TSV** output (`-o table|json|plain`):

<div align="center">
  <img src="assets/demo-cli.png" alt="iserv-cli scriptable CLI and JSON pipeline showcase" width="100%" />
</div>

```bash
export ISERV_DOMAIN="school.example.de"
export ISERV_USERNAME="firstname.lastname"
export ISERV_PASSWORD="your-password"

iserv-cli profile
iserv-cli mail list --folder INBOX --limit 10 --output json
iserv-cli files download /Documents/Syllabus.pdf
iserv-cli calendar events --start 2026-04-01 --end 2026-04-30 --export ics
iserv-cli tasks list --status all
iserv-cli health --output json
iserv-cli install-fonts
```

---

## Installation

### Pre-built Binaries

Download the latest archive for **Linux**, **macOS**, or **Windows** (`amd64` / `arm64`) from [GitHub Releases](https://github.com/IServify/iserv-cli/releases) and verify with `checksums.txt`.

### Go Install

```bash
go install github.com/IServify/iserv-cli/cmd/iserv-cli@latest
```

### Build from Source

```bash
git clone https://github.com/IServify/iserv-cli.git
cd iserv-cli
make build
./bin/iserv-cli version
```

<details>
<summary><strong>Shell Completion (Bash, Zsh, Fish, PowerShell)</strong></summary>

```bash
# Bash
iserv-cli completion bash > /etc/bash_completion.d/iserv-cli

# Zsh
iserv-cli completion zsh > "${fpath[1]}/_iserv-cli"

# Fish
iserv-cli completion fish > ~/.config/fish/completions/iserv-cli.fish

# PowerShell
iserv-cli completion powershell | Out-String | Invoke-Expression
```

</details>

---

## Commands

| Command | Description |
|---|---|
| `iserv-cli` / `iserv-cli tui` | Launch the interactive 8-tab Bubble Tea workspace |
| `iserv-cli profile [avatar]` | Inspect profile metadata or download the user avatar |
| `iserv-cli mail folders\|list\|show` | Browse mailboxes, list messages, and read message bodies |
| `iserv-cli files ls\|download` | Browse WebDAV directories and download files safely (`os.OpenRoot`) |
| `iserv-cli groups list\|show` | List school groups and view membership rosters |
| `iserv-cli calendar sources\|events` | List calendars, query events, and export `.ics` or `.json` |
| `iserv-cli tasks list\|show` | List current/past/all assignments and inspect details |
| `iserv-cli notifications list\|read` | List alerts, filter unread, and mark single or all read |
| `iserv-cli directory search <query>` | Search the school user directory |
| `iserv-cli health` | Run concurrent latency and status probes across all 8 modules |
| `iserv-cli install-fonts` | Download & install official `NerdFontsSymbolsOnly` fallback glyphs and enable Nerd icons |
| `iserv-cli version` | Print embedded version, commit, build date, and Go runtime info |

---

## Configuration

`iserv-cli` resolves settings in strict layered precedence:

> **CLI flags** > **`ISERV_*` environment variables** > **YAML config file** > **saved UI state** > **defaults**

Passwords are **never** written to disk. See [docs/configuration.md](docs/configuration.md) for the full configuration matrix and `config.yaml` reference.

### Exit Codes

| Code | Meaning |
|---|---|
| `0` | Success |
| `1` | Runtime, network, or upstream IServ error |
| `2` | Invalid flags, arguments, configuration, or missing credentials |
| `130` | Interrupted via `SIGINT` / `SIGTERM` |

---

## Related

- **[IServify/iserv-go](https://github.com/IServify/iserv-go)** — Unofficial concurrency-safe Go 1.26 SDK powering `iserv-cli`

## License

Released under the [MIT License](LICENSE).
