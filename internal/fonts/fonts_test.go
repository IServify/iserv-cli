package fonts

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func buildMockFontZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	entries := map[string]string{
		"SymbolsNerdFontMono-Regular.ttf": "MOCK-TTF-DATA",
		"nested/SymbolsNerdFont.otf":      "MOCK-OTF-DATA",
		"../../evil.ttf":                  "ZIP-SLIP-STRIPPED",
		"README.md":                       "ignore me",
		"__MACOSX/._Symbols.ttf":          "ignore macos fork",
	}
	for name, body := range entries {
		w, err := zw.Create(name)
		require.NoError(t, err)
		_, err = w.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestInstallSymbolsNerdFontFrom(t *testing.T) {
	t.Parallel()
	req := require.New(t)
	ass := assert.New(t)

	archive := buildMockFontZip(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(archive)
	}))
	defer srv.Close()

	destDir := t.TempDir()
	res, err := InstallSymbolsNerdFontFrom(t.Context(), srv.URL, destDir, srv.Client())
	req.NoError(err)

	ass.Equal(destDir, res.Dir)
	ass.Len(res.Files, 3)

	raw, err := os.ReadFile(filepath.Join(destDir, "SymbolsNerdFontMono-Regular.ttf"))
	req.NoError(err)
	ass.Equal("MOCK-TTF-DATA", string(raw))

	_, err = os.Stat(filepath.Join(destDir, "evil.ttf"))
	ass.NoError(err)
	_, err = os.Stat(filepath.Join(destDir, "README.md"))
	ass.ErrorIs(err, os.ErrNotExist)
}

func TestScanDirAndFontconfigRule(t *testing.T) {
	t.Parallel()
	req := require.New(t)
	ass := assert.New(t)

	ass.True(termHasBuiltinNerdGlyphs("ghostty"))
	ass.True(termHasBuiltinNerdGlyphs("WezTerm"))
	ass.False(termHasBuiltinNerdGlyphs("kgx"))

	dir := t.TempDir()
	full, sym := scanDirForNerdFonts(dir)
	ass.False(full)
	ass.False(sym)

	nested := filepath.Join(dir, "NerdFonts")
	req.NoError(os.MkdirAll(nested, 0o755))
	req.NoError(os.WriteFile(filepath.Join(nested, "SymbolsNerdFontMono-Regular.ttf"), []byte("x"), 0o644))
	full, sym = scanDirForNerdFonts(dir)
	ass.False(full)
	ass.True(sym)

	req.NoError(os.WriteFile(filepath.Join(nested, "JetBrainsMonoNerdFont-Regular.ttf"), []byte("x"), 0o644))
	full, sym = scanDirForNerdFonts(dir)
	ass.True(full)
	ass.True(sym)

	fcPath := filepath.Join(t.TempDir(), "fontconfig", "conf.d", fontconfigFileName)
	req.NoError(writeFontconfigRule(fcPath))
	raw, err := os.ReadFile(fcPath)
	req.NoError(err)
	ass.Contains(string(raw), "Symbols Nerd Font Mono")

	// Ensure fontconfig XML parses cleanly with no deprecated multi-value <test> blocks.
	var doc struct {
		Matches []struct {
			Tests []struct {
				Strings []string `xml:"string"`
			} `xml:"test"`
		} `xml:"match"`
	}
	req.NoError(xml.Unmarshal(raw, &doc))
	req.NotEmpty(doc.Matches)
	for _, m := range doc.Matches {
		for _, tst := range m.Tests {
			ass.LessOrEqual(len(tst.Strings), 1, "fontconfig <test> must not contain multiple <string> values")
		}
	}
}

func TestWriteFontFileIdempotentAndWindowsTerminalFallback(t *testing.T) {
	t.Parallel()
	req := require.New(t)
	ass := assert.New(t)

	// Rewriting identical font bytes succeeds without touching a read-only file.
	fontPath := filepath.Join(t.TempDir(), "SymbolsNerdFontMono-Regular.ttf")
	req.NoError(writeFontFile(fontPath, []byte("FONT-BYTES")))
	req.NoError(os.Chmod(fontPath, 0o400))
	t.Cleanup(func() { _ = os.Chmod(fontPath, 0o600) })
	req.NoError(writeFontFile(fontPath, []byte("FONT-BYTES")))

	// Windows Terminal JSONC settings.json patching preserves primary fonts and handles comments/trailing commas.
	wtPath := filepath.Join(t.TempDir(), "settings.json")
	jsonc := `{
		// User comment preserved cleanly during parse
		"profiles": {
			"defaults": {
				"font": {
					"face": "Consolas",
				},
			},
			"list": [
				{ "name": "PowerShell", "font": { "face": "Cascadia Code" } },
				{ "name": "AlreadyNerd", "font": { "face": "JetBrainsMono Nerd Font" } },
				{ "name": "InheritsDefaults" },
			],
		},
	}`
	req.NoError(os.WriteFile(wtPath, []byte(jsonc), 0o600))
	ass.False(settingsFileHasNerdFont(wtPath))

	req.NoError(patchWindowsTerminalSettings(wtPath))
	ass.True(settingsFileHasNerdFont(wtPath))

	raw, err := os.ReadFile(wtPath)
	req.NoError(err)
	text := string(raw)
	ass.Contains(text, `"Consolas, Symbols Nerd Font Mono"`)
	ass.Contains(text, `"Cascadia Code, Symbols Nerd Font Mono"`)
	ass.Contains(text, `"JetBrainsMono Nerd Font"`)
	ass.NotContains(text, `"JetBrainsMono Nerd Font, Symbols Nerd Font Mono"`)

	// Second call is idempotent.
	req.NoError(patchWindowsTerminalSettings(wtPath))
	raw2, err := os.ReadFile(wtPath)
	req.NoError(err)
	ass.Equal(text, string(raw2))
}
