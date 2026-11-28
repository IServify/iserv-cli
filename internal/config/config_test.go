package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/IServify/iserv-cli/internal/config"
)

func TestLoadLayeredPrecedence(t *testing.T) {
	t.Run("flag overrides env overrides file overrides saved state", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.yaml")
		req.NoError(os.WriteFile(cfgPath, []byte(`
domain: file.school.de
username: fileuser
theme: Dracula
timeout: 35s
`), 0o600))

		t.Setenv("ISERV_USERNAME", "envuser")
		t.Setenv("ISERV_PASSWORD", "envpass")

		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		fs.String("domain", "", "")
		fs.String("username", "", "")
		fs.String("password", "", "")
		fs.String("output", "table", "")
		fs.Duration("timeout", 20*time.Second, "")
		fs.String("theme", "Catppuccin", "")
		req.NoError(fs.Parse([]string{"--domain", "flag.school.de", "--output", "json"}))

		saved := &config.SavedConfig{
			Domain:    "saved.school.de",
			Username:  "saveduser",
			IconSet:   "minimal",
			Language:  "de",
			ThemeName: "Catppuccin",
		}

		cfg, err := config.Load(viper.New(), fs, config.LoaderOptions{
			ConfigFile: cfgPath,
			SavedState: saved,
		})
		req.NoError(err)

		ass.Equal("flag.school.de", cfg.Domain, "flag must win over file/saved")
		ass.Equal("envuser", cfg.Username, "env must win over file/saved")
		ass.Equal("envpass", cfg.Password, "env password must be loaded")
		ass.Equal("json", cfg.Output, "flag output must apply")
		ass.Equal("Dracula", cfg.Theme, "file theme must win over saved state")
		ass.Equal(35*time.Second, cfg.Timeout, "file timeout must parse")
		ass.Equal("minimal", cfg.IconSet, "saved icon set applies when unset")
		ass.Equal("de", cfg.Language, "saved language applies when unset")
	})

	t.Run("saved state applies when flag exists with default but is not passed", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
		fs.String("theme", "Catppuccin", "")
		fs.String("icons", "nerd", "")
		fs.String("lang", "en", "")
		req.NoError(fs.Parse(nil))

		cfg, err := config.Load(viper.New(), fs, config.LoaderOptions{
			DefaultCfgDir: t.TempDir(),
			SavedState: &config.SavedConfig{
				Domain:    "saved.school.de",
				Username:  "saveduser",
				ThemeName: "Dracula",
				IconSet:   "minimal",
				Language:  "ru",
			},
		})
		req.NoError(err)
		ass.Equal("saved.school.de", cfg.Domain)
		ass.Equal("saveduser", cfg.Username)
		ass.Equal("Dracula", cfg.Theme)
		ass.Equal("minimal", cfg.IconSet)
		ass.Equal("ru", cfg.Language)
	})

	t.Run("missing default config file is ignored gracefully", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		cfg, err := config.Load(viper.New(), nil, config.LoaderOptions{
			DefaultCfgDir: t.TempDir(),
		})
		req.NoError(err)
		ass.Equal("table", cfg.Output)
		ass.Equal(20*time.Second, cfg.Timeout)
		ass.Equal("Catppuccin", cfg.Theme)
		ass.Equal("auto", cfg.IconSet)
	})

	t.Run("saved state roundtrip never stores passwords", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		statePath := filepath.Join(t.TempDir(), "state.json")
		in := config.SavedConfig{
			Domain:    "school.example.de",
			Username:  "alice",
			ThemeName: "Dracula",
			IconSet:   "minimal",
			Language:  "en",
			Bookmarks: []config.Bookmark{{Label: "Math", Kind: "group", Path: "/Groups/Math"}},
		}
		req.NoError(config.SaveSavedTo(statePath, in))
		got := config.LoadSavedFrom(statePath)
		ass.Equal(in, got)
	})

	t.Run("spotlight cache isolates accounts strictly and merges deduplicated entries", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		cacheDir := t.TempDir()
		aliceEntries := []config.SpotlightEntry{
			{Kind: "File", Title: "Lab.pdf", Path: "/Groups/Physics/Lab.pdf", UpdatedAt: 100},
			{Kind: "Mail", Title: "Exam Notice", Path: "INBOX", ID: "42", UpdatedAt: 200},
		}
		req.NoError(config.SaveSpotlightCacheTo(cacheDir, "https://school.example.de/", "Alice", aliceEntries))

		// Same account with normalized domain/case gets its cached index.
		gotAlice := config.LoadSpotlightCacheFrom(cacheDir, "school.example.de", "alice")
		req.Len(gotAlice, 2)
		ass.Equal("Lab.pdf", gotAlice[0].Title)

		// Different user on same domain NEVER sees Alice's cache.
		gotBob := config.LoadSpotlightCacheFrom(cacheDir, "school.example.de", "bob")
		ass.Empty(gotBob)

		// Same username on different school domain NEVER sees Alice's cache.
		gotOtherSchool := config.LoadSpotlightCacheFrom(cacheDir, "other.example.de", "alice")
		ass.Empty(gotOtherSchool)

		// Merge upserts existing path and keeps newest first.
		merged := config.MergeSpotlightEntries(gotAlice, []config.SpotlightEntry{
			{Kind: "File", Title: "Lab.pdf", Path: "/Groups/Physics/Lab.pdf", UpdatedAt: 300},
			{Kind: "Task", Title: "Essay", ID: "t1", UpdatedAt: 250},
		}, 10)
		req.Len(merged, 3)
		ass.Equal("Lab.pdf", merged[0].Title)
		ass.Equal("Essay", merged[1].Title)
		ass.Equal("Exam Notice", merged[2].Title)
	})
}
