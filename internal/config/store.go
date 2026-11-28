// Package config manages layered CLI configuration (flags > env > config file >
// defaults) via an injected Viper instance and persists non-sensitive TUI user
// preferences (domain, username, theme, icon set, language, bookmarks).
// Passwords are never written to disk.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Bookmark represents a pinned IServ group or directory shortcut in the TUI.
type Bookmark struct {
	Label  string `json:"label"`
	Kind   string `json:"kind"` // "files" or "group"
	Path   string `json:"path"`
	IsFile bool   `json:"is_file,omitempty"`
}

// SavedConfig stores non-sensitive connection defaults and TUI preferences.
// Passwords are never persisted.
type SavedConfig struct {
	Domain    string     `json:"domain"`
	Username  string     `json:"username"`
	ThemeName string     `json:"theme_name,omitempty"`
	IconSet   string     `json:"icon_set,omitempty"`
	Language  string     `json:"language,omitempty"`
	Bookmarks []Bookmark `json:"bookmarks,omitempty"`
}

// LoadSaved reads saved UI preferences from the user's OS config directory.
func LoadSaved() SavedConfig {
	p, err := savedStateFilePath()
	if err != nil {
		return SavedConfig{}
	}
	return LoadSavedFrom(p)
}

// LoadSavedFrom reads saved UI preferences from an explicit file path.
func LoadSavedFrom(filePath string) SavedConfig {
	raw, err := os.ReadFile(filePath) // #nosec G304 -- path derived from user config directory or explicit test path
	if err != nil {
		return SavedConfig{}
	}
	var cfg SavedConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return SavedConfig{}
	}
	return cfg
}

// SaveSaved persists non-sensitive UI preferences to the user's OS config directory
// using owner-only permissions (0700 directory, 0600 file).
func SaveSaved(cfg SavedConfig) error {
	p, err := savedStateFilePath()
	if err != nil {
		return err
	}
	return SaveSavedTo(p, cfg)
}

// SaveSavedTo persists non-sensitive UI preferences to filePath with 0700/0600 permissions.
func SaveSavedTo(filePath string, cfg SavedConfig) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0o600)
}

func savedStateFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "iserv-cli", "state.json"), nil
}
