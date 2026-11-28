# Configuration Reference

`iserv-cli` resolves configuration using strict layered precedence:

1. **CLI flags** (highest priority)
2. **Environment variables** (`ISERV_*` and `NO_COLOR`)
3. **Configuration file** (`--config <path>` or `<UserConfigDir>/iserv-cli/config.yaml`)
4. **Saved TUI preferences** (`<UserConfigDir>/iserv-cli/state.json`)
5. **Built-in defaults** (lowest priority)

Passwords are **never** persisted to disk. Always supply passwords via `ISERV_PASSWORD` or the interactive login screen.

## Example `config.yaml`

Place this file at:
- Linux: `~/.config/iserv-cli/config.yaml`
- macOS: `~/Library/Application Support/iserv-cli/config.yaml`
- Windows: `%AppData%\iserv-cli\config.yaml`

```yaml
domain: school.example.de
username: firstname.lastname
output: table
timeout: 20s
theme: Catppuccin # Catppuccin or Dracula
icon_set: auto    # auto, unicode, emoji, or nerd
language: en      # en, ru, or de
downloads_dir: downloads
exports_dir: exports
```

## Settings Matrix

| Config Key | Flag | Environment Variable | Default | Description |
|---|---|---|---|---|
| `domain` | `--domain` | `ISERV_DOMAIN` | `""` | School FQDN or base URL (supports subpath mounts) |
| `username` | `--username` | `ISERV_USERNAME` | `""` | IServ account username |
| `password` | `--password` | `ISERV_PASSWORD` | `""` | IServ password (never saved to disk) |
| `output` | `-o, --output` | `ISERV_OUTPUT` | `table` | Output format: `table`, `json`, or `plain` |
| `timeout` | `--timeout` | `ISERV_TIMEOUT` | `20s` | Per-request upstream HTTP timeout |
| `allow_insecure_http` | `--allow-insecure-http` | `ISERV_ALLOW_INSECURE_HTTP` | `false` | Permit `http://` and localhost (dev/testing only) |
| `debug_log` | `--debug-log` | `ISERV_DEBUG_LOG` | `""` | Write sanitized [`pnmd`](https://github.com/TallSmaN/pnmd) SDK debug logs to a `0600` file |
| `theme` | `--theme` | `ISERV_THEME` | `Catppuccin` | TUI palette: `Catppuccin` or `Dracula` |
| `icon_set` | `--icons` | `ISERV_ICON_SET` | `auto` | TUI icon set: `auto` (detect Nerd Font else Universal Unicode), `unicode`, `emoji`, or `nerd` (`minimal` accepted as legacy alias for `unicode`) |
| `language` | `--lang` | `ISERV_LANGUAGE` | `en` | TUI locale: `en`, `ru`, or `de` |
| `downloads_dir` | `--downloads-dir` | `ISERV_DOWNLOADS_DIR` | `downloads` | Confined directory for WebDAV downloads |
| `exports_dir` | `--exports-dir` | `ISERV_EXPORTS_DIR` | `exports` | Confined directory for ICS/JSON/CSV exports |
| `no_color` | `--no-color` | `ISERV_NO_COLOR` / `NO_COLOR` | `false` | Disable ANSI color output |

## On-Disk Files & Cache Locations

All persistent files created by `iserv-cli` use restrictive user-only permissions (`0700` directories, `0600` files) and **never** contain passwords, file contents, or email bodies:

| File | Location | Purpose |
|---|---|---|
| `config.yaml` | `<UserConfigDir>/iserv-cli/config.yaml` | Optional user-managed defaults (domain, username, theme, icon set, language, timeouts) |
| `state.json` | `<UserConfigDir>/iserv-cli/state.json` | Saved TUI preferences (last domain/username, theme, icon set, language, bookmarks) |
| Per-account Spotlight cache | `<UserCacheDir>/iserv-cli/spotlight/<sha256[:16]>.json` | Lightweight Spotlight index (up to 400 entries: kind, title, subtitle, remote path/ID, directory flag) keyed by `SHA-256(domain + "\0" + username)` so switching accounts never mixes cached entries |
| Linux Fontconfig rule | `~/.config/fontconfig/conf.d/10-nerd-font-symbols.conf` | Universal fallback rule written by `iserv-cli install-fonts` / Settings so `Symbols Nerd Font Mono` glyphs render in any terminal font |
