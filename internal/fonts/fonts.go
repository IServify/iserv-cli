// Package fonts detects installed Nerd Fonts and installs the official
// NerdFontsSymbolsOnly fallback font (plus Linux fontconfig fallback rules)
// on Linux, macOS, and Windows.
package fonts

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// SymbolsFontArchiveURL is the official Nerd Fonts Symbols-Only release archive.
// Installing it adds Nerd Font glyphs as a system fallback without changing the user's primary font.
const SymbolsFontArchiveURL = "https://github.com/ryanoasis/nerd-fonts/releases/latest/download/NerdFontsSymbolsOnly.zip"

const (
	maxArchiveBytes  = 16 << 20 // 16 MiB
	maxFontFileBytes = 8 << 20  // 8 MiB
	downloadTimeout  = 45 * time.Second

	fontconfigFileName    = "10-nerd-font-symbols.conf"
	symbolsNerdFamilyName = "Symbols Nerd Font Mono"
	defaultWinTermFace    = "Cascadia Mono"
)

// linuxFontconfigXML appends "Symbols Nerd Font Mono" as a weak fallback for every
// font pattern. Because Symbols Nerd Font Mono only contains Nerd/Powerline PUA
// glyphs (no Latin, Cyrillic, CJK, or box-drawing characters), it never overrides
// regular text while allowing any terminal font to render Nerd icons cleanly.
const linuxFontconfigXML = `<?xml version="1.0"?>
<!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
<fontconfig>
  <match target="pattern">
    <edit name="family" mode="append" binding="weak">
      <string>Symbols Nerd Font Mono</string>
    </edit>
  </match>
</fontconfig>
`

// InstallResult summarizes the outcome of a Symbols Nerd Font installation.
type InstallResult struct {
	Dir                string   `json:"dir"`
	Files              []string `json:"files"`
	FontconfigPath     string   `json:"fontconfig_path,omitempty"`
	TerminalConfigPath string   `json:"terminal_config_path,omitempty"`
	CacheUpdated       bool     `json:"cache_updated"`
	NeedsRestart       bool     `json:"needs_restart"`
}

// HasNerdFont reports whether the current terminal environment is ready to render
// Nerd Font glyphs out of the box.
func HasNerdFont() bool {
	if termHasBuiltinNerdGlyphs(os.Getenv("TERM_PROGRAM")) {
		return true
	}
	hasFull, hasSymbols := scanNerdFonts()
	if hasFull {
		return true
	}
	// Symbols-only fallback works automatically on Linux with fontconfig, or on
	// Windows when Windows Terminal's settings.json includes a Nerd Font fallback.
	if hasSymbols {
		switch runtime.GOOS {
		case "windows":
			if windowsTerminalHasNerdFallback() {
				return true
			}
		case "darwin":
			// macOS terminals require selecting a Nerd Font in their profile settings.
		default:
			if cfgPath, err := LinuxFontconfigPath(); err == nil {
				if _, statErr := os.Stat(cfgPath); statErr == nil {
					return true
				}
			}
		}
	}
	return false
}

// IsSymbolsFontInstalled reports whether Symbols Nerd Font files are already present on disk.
func IsSymbolsFontInstalled() bool {
	hasFull, hasSymbols := scanNerdFonts()
	return hasFull || hasSymbols
}

func termHasBuiltinNerdGlyphs(termProgram string) bool {
	switch strings.ToLower(strings.TrimSpace(termProgram)) {
	case "ghostty", "wezterm":
		return true
	default:
		return false
	}
}

// UserFontDir returns the per-user font installation directory for the current OS.
func UserFontDir() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolving home directory: %w", err)
		}
		return filepath.Join(home, "Library", "Fonts"), nil
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("resolving home directory: %w", err)
			}
			localAppData = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(localAppData, "Microsoft", "Windows", "Fonts"), nil
	default:
		dataHome := os.Getenv("XDG_DATA_HOME")
		if dataHome == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("resolving home directory: %w", err)
			}
			dataHome = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(dataHome, "fonts", "NerdFontsSymbolsOnly"), nil
	}
}

// LinuxFontconfigPath returns the user fontconfig conf.d path for Nerd Font symbol fallback.
func LinuxFontconfigPath() (string, error) {
	cfgHome := os.Getenv("XDG_CONFIG_HOME")
	if cfgHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolving home directory: %w", err)
		}
		cfgHome = filepath.Join(home, ".config")
	}
	return filepath.Join(cfgHome, "fontconfig", "conf.d", fontconfigFileName), nil
}

func systemFontDirs() []string {
	var dirs []string
	if udir, err := UserFontDir(); err == nil && udir != "" {
		if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
			dirs = append(dirs, filepath.Dir(udir))
		} else {
			dirs = append(dirs, udir)
		}
	}
	switch runtime.GOOS {
	case "darwin":
		dirs = append(dirs, "/Library/Fonts")
	case "windows":
		if windir := os.Getenv("WINDIR"); windir != "" {
			dirs = append(dirs, filepath.Join(windir, "Fonts"))
		}
	default:
		dirs = append(dirs, "/usr/share/fonts", "/usr/local/share/fonts")
	}
	return dirs
}

func scanNerdFonts() (hasFull, hasSymbols bool) {
	for _, dir := range systemFontDirs() {
		f, s := scanDirForNerdFonts(dir)
		hasFull = hasFull || f
		hasSymbols = hasSymbols || s
		if hasFull && hasSymbols {
			return true, true
		}
	}
	return hasFull, hasSymbols
}

func scanDirForNerdFonts(root string) (hasFull, hasSymbols bool) {
	if root == "" {
		return false, false
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return false, false
	}
	baseDepth := strings.Count(filepath.Clean(root), string(filepath.Separator))
	if walkErr := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil //nolint:nilerr // best-effort scan skips unreadable font subdirectories
		}
		if d.IsDir() {
			if strings.Count(filepath.Clean(p), string(filepath.Separator))-baseDepth > 3 {
				return fs.SkipDir
			}
			return nil
		}
		low := strings.ToLower(d.Name())
		if !strings.HasSuffix(low, ".ttf") && !strings.HasSuffix(low, ".otf") {
			return nil
		}
		if strings.Contains(low, "symbolsnerdfont") {
			hasSymbols = true
		} else if strings.Contains(low, "nerd") {
			hasFull = true
		}
		if hasFull && hasSymbols {
			return fs.SkipAll
		}
		return nil
	}); walkErr != nil {
		return hasFull, hasSymbols
	}
	return hasFull, hasSymbols
}

// InstallSymbolsNerdFont downloads and installs the official NerdFontsSymbolsOnly
// fallback font (and Linux fontconfig fallback rule) into the user's font directory.
func InstallSymbolsNerdFont(ctx context.Context) (InstallResult, error) {
	return InstallSymbolsNerdFontFrom(ctx, SymbolsFontArchiveURL, "", nil)
}

// InstallSymbolsNerdFontFrom downloads a Nerd Fonts zip archive from archiveURL
// and extracts its .ttf/.otf files into destDir (defaulting to [UserFontDir]).
func InstallSymbolsNerdFontFrom(ctx context.Context, archiveURL, destDir string, httpClient *http.Client) (InstallResult, error) {
	if ctx == nil {
		return InstallResult{}, errors.New("context must not be nil")
	}
	if strings.TrimSpace(archiveURL) == "" {
		archiveURL = SymbolsFontArchiveURL
	}
	if strings.TrimSpace(destDir) == "" {
		var err error
		destDir, err = UserFontDir()
		if err != nil {
			return InstallResult{}, err
		}
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: downloadTimeout}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, archiveURL, http.NoBody)
	if err != nil {
		return InstallResult{}, fmt.Errorf("creating font download request: %w", err)
	}
	req.Header.Set("User-Agent", "IServify-iserv-cli")

	resp, err := httpClient.Do(req) // #nosec G704 -- archiveURL defaults to official Nerd Fonts release or explicit --url flag
	if err != nil {
		return InstallResult{}, fmt.Errorf("downloading Symbols Nerd Font: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return InstallResult{}, fmt.Errorf("downloading Symbols Nerd Font: HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return InstallResult{}, fmt.Errorf("reading font archive: %w", err)
	}
	if len(raw) > maxArchiveBytes {
		return InstallResult{}, fmt.Errorf("font archive exceeds %d byte safety limit", maxArchiveBytes)
	}

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return InstallResult{}, fmt.Errorf("opening font archive: %w", err)
	}

	if err := os.MkdirAll(destDir, 0o750); err != nil {
		return InstallResult{}, fmt.Errorf("creating font directory %q: %w", destDir, err)
	}

	var installed []string
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || strings.Contains(f.Name, "__MACOSX") {
			continue
		}
		base := filepath.Base(f.Name)
		low := strings.ToLower(base)
		if strings.HasPrefix(base, ".") || (!strings.HasSuffix(low, ".ttf") && !strings.HasSuffix(low, ".otf")) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return InstallResult{}, fmt.Errorf("opening %q in archive: %w", base, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, maxFontFileBytes+1))
		_ = rc.Close()
		if readErr != nil {
			return InstallResult{}, fmt.Errorf("reading %q from archive: %w", base, readErr)
		}
		if len(data) > maxFontFileBytes {
			return InstallResult{}, fmt.Errorf("font file %q exceeds size limit", base)
		}

		dst := filepath.Join(destDir, base)
		if err := writeFontFile(dst, data); err != nil {
			return InstallResult{}, fmt.Errorf("writing font %q: %w", dst, err)
		}
		installed = append(installed, dst)
	}

	if len(installed) == 0 {
		return InstallResult{}, errors.New("archive contained no .ttf or .otf font files")
	}

	res := InstallResult{
		Dir:          destDir,
		Files:        installed,
		NeedsRestart: !termHasBuiltinNerdGlyphs(os.Getenv("TERM_PROGRAM")),
	}

	// Only update system fontconfig / font caches when installing to the real user font directory.
	if userDir, err := UserFontDir(); err == nil && filepath.Clean(destDir) == filepath.Clean(userDir) {
		switch runtime.GOOS {
		case "linux", "freebsd", "openbsd", "netbsd":
			if cfgPath, err := LinuxFontconfigPath(); err == nil {
				if writeErr := writeFontconfigRule(cfgPath); writeErr == nil {
					res.FontconfigPath = cfgPath
				}
			}
			// Bump the parent fonts directory mtime so desktop font monitors detect the new subdirectory.
			now := time.Now()
			if err := os.Chtimes(filepath.Dir(destDir), now, now); err != nil {
				res.CacheUpdated = false
			}
			if fcPath, err := exec.LookPath("fc-cache"); err == nil {
				cmdCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				err = exec.CommandContext(cmdCtx, fcPath, "-f").Run() // #nosec G204 -- fixed fc-cache refresh
				cancel()
				res.CacheUpdated = err == nil
			}
		case "windows":
			regOK := registerWindowsUserFonts(ctx, installed)
			notifyWindowsFontChange(installed)
			wtPath, wtOK := configureWindowsTerminalFallback()
			if wtPath != "" {
				res.TerminalConfigPath = wtPath
			}
			res.CacheUpdated = regOK || wtOK
		}
	}

	return res, nil
}

func writeFontFile(dst string, data []byte) error {
	if existing, err := os.ReadFile(dst); err == nil && bytes.Equal(existing, data) { // #nosec G304 -- sanitized font file path inside destDir
		return nil
	}
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		// On Windows, DirectWrite / Windows Font Cache locks loaded .ttf/.otf files
		// (ERROR_SHARING_VIOLATION). Keep the already-installed non-empty font file
		// so re-running Fix icons or install-fonts succeeds and configures fallbacks.
		if runtime.GOOS == "windows" {
			if info, statErr := os.Stat(dst); statErr == nil && info.Size() > 0 {
				return nil
			}
		}
		return err
	}
	return nil
}

func writeFontconfigRule(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(linuxFontconfigXML), 0o600)
}

func registerWindowsUserFonts(ctx context.Context, files []string) bool {
	regExe, err := exec.LookPath("reg")
	if err != nil {
		return false
	}
	const key = `HKCU\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`
	updated := false
	for _, p := range files {
		base := filepath.Base(p)
		name := strings.TrimSuffix(base, filepath.Ext(base)) + " (TrueType)"
		cmdCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		if runErr := exec.CommandContext(cmdCtx, regExe, "add", key, "/v", name, "/t", "REG_SZ", "/d", p, "/f").Run(); runErr == nil { // #nosec G204 -- controlled user font registration
			updated = true
		}
		cancel()
	}
	return updated
}

func windowsTerminalSettingsPaths() []string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		localAppData = filepath.Join(home, "AppData", "Local")
	}
	return []string{
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(localAppData, "Microsoft", "Windows Terminal", "settings.json"),
	}
}

func windowsTerminalHasNerdFallback() bool {
	return slices.ContainsFunc(windowsTerminalSettingsPaths(), settingsFileHasNerdFont)
}

func settingsFileHasNerdFont(path string) bool {
	raw, err := os.ReadFile(path) // #nosec G304 -- standard Windows Terminal settings.json path
	if err != nil {
		return false
	}
	var root map[string]any
	if err := json.Unmarshal(stripJSONC(raw), &root); err != nil {
		return false
	}
	profiles, ok := root["profiles"].(map[string]any)
	if !ok {
		return false
	}
	if defaults, ok := profiles["defaults"].(map[string]any); ok {
		if fontObj, ok := defaults["font"].(map[string]any); ok {
			if face, ok := fontObj["face"].(string); ok && strings.Contains(strings.ToLower(face), "nerd") {
				return true
			}
		}
	}
	return false
}

func configureWindowsTerminalFallback() (string, bool) {
	firstPatched := ""
	anyOK := false
	for _, p := range windowsTerminalSettingsPaths() {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := patchWindowsTerminalSettings(p); err == nil {
			if firstPatched == "" {
				firstPatched = p
			}
			anyOK = true
		}
	}
	return firstPatched, anyOK
}

// patchWindowsTerminalSettings appends Symbols Nerd Font Mono as a comma-separated
// fallback font in Windows Terminal's settings.json (profiles.defaults.font.face and
// any per-profile font.face override), preserving the user's primary font.
func patchWindowsTerminalSettings(path string) error {
	raw, err := os.ReadFile(path) // #nosec G304 -- standard Windows Terminal settings.json path
	if err != nil {
		return err
	}
	var root map[string]any
	if err := json.Unmarshal(stripJSONC(raw), &root); err != nil {
		return fmt.Errorf("parsing Windows Terminal settings %q: %w", path, err)
	}
	if root == nil {
		root = make(map[string]any)
	}

	profiles, ok := root["profiles"].(map[string]any)
	if !ok || profiles == nil {
		profiles = make(map[string]any)
		root["profiles"] = profiles
	}
	defaults, ok := profiles["defaults"].(map[string]any)
	if !ok || defaults == nil {
		defaults = make(map[string]any)
		profiles["defaults"] = defaults
	}

	changed := ensureFontFaceFallback(defaults, true)
	if list, ok := profiles["list"].([]any); ok {
		for _, item := range list {
			if prof, ok := item.(map[string]any); ok {
				if ensureFontFaceFallback(prof, false) {
					changed = true
				}
			}
		}
	}
	if !changed {
		return nil
	}

	out, err := json.MarshalIndent(root, "", "    ")
	if err != nil {
		return fmt.Errorf("encoding Windows Terminal settings: %w", err)
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0o600)
}

func ensureFontFaceFallback(profile map[string]any, createIfMissing bool) bool {
	fontObj, hasFont := profile["font"].(map[string]any)
	if !hasFont || fontObj == nil {
		if !createIfMissing {
			return false
		}
		profile["font"] = map[string]any{
			"face": defaultWinTermFace + ", " + symbolsNerdFamilyName,
		}
		return true
	}
	face, hasFace := fontObj["face"].(string)
	trimmed := strings.TrimSpace(face)
	if !hasFace || trimmed == "" {
		if !createIfMissing {
			return false
		}
		fontObj["face"] = defaultWinTermFace + ", " + symbolsNerdFamilyName
		return true
	}
	if strings.Contains(strings.ToLower(trimmed), "nerd") {
		return false
	}
	fontObj["face"] = trimmed + ", " + symbolsNerdFamilyName
	return true
}

// stripJSONC removes // line comments, /* */ block comments, and trailing commas
// outside JSON strings so Windows Terminal's JSONC settings.json parses cleanly.
func stripJSONC(src []byte) []byte {
	// Strip UTF-8 BOM if present.
	src = bytes.TrimPrefix(src, []byte{0xEF, 0xBB, 0xBF})
	noComments := make([]byte, 0, len(src))
	inStr := false
	escaped := false
	for i := 0; i < len(src); i++ {
		ch := src[i]
		if inStr {
			noComments = append(noComments, ch)
			switch {
			case escaped:
				escaped = false
			case ch == '\\':
				escaped = true
			case ch == '"':
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			noComments = append(noComments, ch)
			continue
		}
		if ch == '/' && i+1 < len(src) && src[i+1] == '/' {
			for i+1 < len(src) && src[i+1] != '\n' {
				i++
			}
			continue
		}
		if ch == '/' && i+1 < len(src) && src[i+1] == '*' {
			i += 2
			for i < len(src) {
				if src[i] == '*' && i+1 < len(src) && src[i+1] == '/' {
					i++
					break
				}
				i++
			}
			continue
		}
		noComments = append(noComments, ch)
	}

	// Strip trailing commas before '}' or ']' outside strings.
	out := make([]byte, 0, len(noComments))
	inStr, escaped = false, false
	for i := 0; i < len(noComments); i++ {
		ch := noComments[i]
		if inStr {
			out = append(out, ch)
			switch {
			case escaped:
				escaped = false
			case ch == '\\':
				escaped = true
			case ch == '"':
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			out = append(out, ch)
			continue
		}
		if ch == ',' {
			j := i + 1
			for j < len(noComments) && (noComments[j] == ' ' || noComments[j] == '\t' || noComments[j] == '\r' || noComments[j] == '\n') {
				j++
			}
			if j < len(noComments) && (noComments[j] == '}' || noComments[j] == ']') {
				continue
			}
		}
		out = append(out, ch)
	}
	return out
}
