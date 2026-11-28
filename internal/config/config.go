package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/IServify/iserv-cli/internal/safeio"
)

// AppConfig holds the effective runtime configuration resolved across
// flags > environment variables (ISERV_*) > config file > saved UI state > defaults.
// Password is only ever accepted from flags or environment variables and is never written to disk.
type AppConfig struct {
	Domain            string        `mapstructure:"domain"`
	Username          string        `mapstructure:"username"`
	Password          string        `mapstructure:"password"`
	Output            string        `mapstructure:"output"`
	Timeout           time.Duration `mapstructure:"timeout"`
	AllowInsecureHTTP bool          `mapstructure:"allow_insecure_http"`
	DebugLog          string        `mapstructure:"debug_log"`
	Theme             string        `mapstructure:"theme"`
	IconSet           string        `mapstructure:"icon_set"`
	Language          string        `mapstructure:"language"`
	DownloadsDir      string        `mapstructure:"downloads_dir"`
	ExportsDir        string        `mapstructure:"exports_dir"`
	NoColor           bool          `mapstructure:"no_color"`
}

// LoaderOptions controls where config files and saved TUI state are loaded from.
type LoaderOptions struct {
	ConfigFile    string
	SavedState    *SavedConfig
	DefaultCfgDir string
}

// Load resolves [AppConfig] using a fresh, isolated [*viper.Viper] instance so
// callers and tests never share global Viper state.
func Load(v *viper.Viper, flags *pflag.FlagSet, opts LoaderOptions) (AppConfig, error) {
	if v == nil {
		v = viper.New()
	}

	defaultTheme := "Catppuccin"
	defaultIconSet := "auto"
	defaultLanguage := "en"
	if opts.SavedState != nil {
		if opts.SavedState.Domain != "" {
			v.SetDefault("domain", opts.SavedState.Domain)
		}
		if opts.SavedState.Username != "" {
			v.SetDefault("username", opts.SavedState.Username)
		}
		defaultTheme = cmp.Or(opts.SavedState.ThemeName, defaultTheme)
		defaultIconSet = cmp.Or(opts.SavedState.IconSet, defaultIconSet)
		defaultLanguage = cmp.Or(opts.SavedState.Language, defaultLanguage)
	}

	v.SetDefault("output", "table")
	v.SetDefault("timeout", 20*time.Second)
	v.SetDefault("allow_insecure_http", false)
	v.SetDefault("theme", defaultTheme)
	v.SetDefault("icon_set", defaultIconSet)
	v.SetDefault("language", defaultLanguage)
	v.SetDefault("downloads_dir", safeio.DefaultDownloadsDir)
	v.SetDefault("exports_dir", safeio.DefaultExportsDir)
	v.SetDefault("no_color", false)

	// Configure env prefix and replacer BEFORE BindEnv so keys bind strictly to
	// ISERV_* variables and never collide with OS vars like Windows's USERNAME.
	v.SetEnvPrefix("ISERV")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	// Explicitly register keys so AutomaticEnv resolves env-only settings during Unmarshal.
	for _, key := range []string{
		"domain", "username", "password", "output", "timeout",
		"allow_insecure_http", "debug_log", "theme", "icon_set",
		"language", "downloads_dir", "exports_dir", "no_color",
	} {
		if err := v.BindEnv(key); err != nil {
			return AppConfig{}, fmt.Errorf("binding env %q: %w", key, err)
		}
	}

	if opts.ConfigFile != "" {
		v.SetConfigFile(opts.ConfigFile)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		if opts.DefaultCfgDir != "" {
			v.AddConfigPath(opts.DefaultCfgDir)
		} else if userDir, err := os.UserConfigDir(); err == nil && userDir != "" {
			v.AddConfigPath(filepath.Join(userDir, "iserv-cli"))
		}
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound && opts.ConfigFile != "" {
			return AppConfig{}, fmt.Errorf("reading config file %q: %w", opts.ConfigFile, err)
		}
		if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound && !errors.Is(err, os.ErrNotExist) {
			return AppConfig{}, fmt.Errorf("reading config file: %w", err)
		}
	}

	if flags != nil {
		flagToKey := map[string]string{
			"domain":              "domain",
			"username":            "username",
			"password":            "password",
			"output":              "output",
			"timeout":             "timeout",
			"allow-insecure-http": "allow_insecure_http",
			"debug-log":           "debug_log",
			"theme":               "theme",
			"icons":               "icon_set",
			"lang":                "language",
			"downloads-dir":       "downloads_dir",
			"exports-dir":         "exports_dir",
			"no-color":            "no_color",
		}
		for flagName, key := range flagToKey {
			// Only bind flags explicitly passed by the caller so unchanged Cobra
			// defaults do not shadow saved TUI state or config-file values.
			if f := flags.Lookup(flagName); f != nil && f.Changed {
				if err := v.BindPFlag(key, f); err != nil {
					return AppConfig{}, fmt.Errorf("binding flag --%s: %w", flagName, err)
				}
			}
		}
	}

	var cfg AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return AppConfig{}, fmt.Errorf("decoding configuration: %w", err)
	}

	// Honor standard NO_COLOR convention (https://no-color.org/).
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		cfg.NoColor = true
	}

	cfg.Domain = strings.TrimSpace(cfg.Domain)
	cfg.Username = strings.TrimSpace(cfg.Username)
	cfg.Output = cmp.Or(strings.ToLower(strings.TrimSpace(cfg.Output)), "table")
	if cfg.Timeout <= 0 {
		cfg.Timeout = 20 * time.Second
	}
	return cfg, nil
}
