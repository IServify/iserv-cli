package tui

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/aymanbagabas/go-osc52/v2"
	"github.com/pkg/browser"
)

const maxLinkFileBytes = 64 * 1024

var reWeblocString = regexp.MustCompile(`(?is)<string>\s*(https?://[^<\s]+)\s*</string>`)

// IsLinkShortcutFile reports whether name is an internet shortcut (.url, .webloc, .desktop).
func IsLinkShortcutFile(name string) bool {
	switch strings.ToLower(path.Ext(strings.TrimSpace(name))) {
	case ".url", ".webloc", ".desktop":
		return true
	default:
		return false
	}
}

// ExtractShortcutURL extracts and validates an HTTP(S) target URL from .url/.webloc/.desktop files.
func ExtractShortcutURL(name string, raw []byte) string {
	txt := strings.TrimPrefix(string(raw), "\xef\xbb\xbf")
	if strings.EqualFold(path.Ext(strings.TrimSpace(name)), ".webloc") {
		if m := reWeblocString.FindStringSubmatch(txt); len(m) == 2 {
			if u := validateHTTPURL(m[1]); u != "" {
				return u
			}
		}
	}
	for line := range strings.Lines(strings.ReplaceAll(txt, "\r\n", "\n")) {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) >= 4 && strings.EqualFold(trimmed[:4], "URL=") {
			if u := validateHTTPURL(trimmed[4:]); u != "" {
				return u
			}
		}
	}
	if m := reWeblocString.FindStringSubmatch(txt); len(m) == 2 {
		return validateHTTPURL(m[1])
	}
	return ""
}

func validateHTTPURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return ""
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
		return ""
	}
	return trimmed
}

// BuildIServFileWebURL maps an IServ WebDAV path to the authenticated IServ web file browser URL.
func BuildIServFileWebURL(baseURL, davPath string) string {
	trimmedBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	normalized := strings.ReplaceAll(strings.TrimSpace(davPath), "\\", "/")
	if normalized == "" || normalized == "/" || normalized == "." {
		return trimmedBase + "/iserv/file"
	}
	var escaped []string
	for seg := range strings.SplitSeq(normalized, "/") {
		if seg == "" || seg == "." {
			continue
		}
		if seg == ".." {
			return trimmedBase + "/iserv/file"
		}
		escaped = append(escaped, url.PathEscape(seg))
	}
	if len(escaped) == 0 {
		return trimmedBase + "/iserv/file"
	}
	return trimmedBase + "/iserv/file/-/" + strings.Join(escaped, "/")
}

// ResolveIServURL normalizes a relative or absolute IServ URL against baseURL.
func ResolveIServURL(baseURL, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return trimmed
	}
	return strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/" + strings.TrimLeft(trimmed, "/")
}

// OpenInBrowser opens a validated HTTP(S) URL or existing local file using the OS handler.
func OpenInBrowser(target string) error {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return fmt.Errorf("browser target is empty")
	}
	if validateHTTPURL(trimmed) != "" {
		return browser.OpenURL(trimmed)
	}
	if _, err := os.Stat(trimmed); err != nil {
		return fmt.Errorf("unsupported or missing browser target: %q", trimmed)
	}
	return browser.OpenFile(trimmed)
}

// CopyToClipboard writes text to the OS clipboard (Wayland wl-copy, native OS
// clipboard via atotto/clipboard, and OSC 52 terminal fallback for SSH/headless).
func CopyToClipboard(text string) error {
	if runtime.GOOS == "linux" && os.Getenv("WAYLAND_DISPLAY") != "" {
		if wlCopy, err := exec.LookPath("wl-copy"); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			cmd := exec.CommandContext(ctx, wlCopy) // #nosec G204 -- fixed wl-copy binary from PATH
			cmd.Stdin = strings.NewReader(text)
			runErr := cmd.Run()
			cancel()
			if runErr == nil {
				return nil
			}
		}
	}
	if err := clipboard.WriteAll(text); err == nil {
		return nil
	}
	_, err := osc52.New(text).WriteTo(os.Stderr)
	return err
}
