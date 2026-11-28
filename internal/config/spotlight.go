package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxSpotlightCacheEntries = 400

// SpotlightEntry stores a lightweight metadata pointer (path, title, ID) for
// Spotlight omni-search. File contents, email bodies, and passwords are never stored.
type SpotlightEntry struct {
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle,omitempty"`
	Path      string `json:"path,omitempty"`
	ID        string `json:"id,omitempty"`
	IsDir     bool   `json:"is_dir,omitempty"`
	UpdatedAt int64  `json:"updated_at,omitempty"`
}

// SpotlightAccountKey returns a deterministic, filesystem-safe hash uniquely
// identifying a (domain, username) account pair so caches never leak across accounts.
func SpotlightAccountKey(domain, username string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimRight(d, "/")
	u := strings.ToLower(strings.TrimSpace(username))
	if d == "" || u == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(d + "\x00" + u))
	return hex.EncodeToString(sum[:8])
}

// SpotlightCachePath resolves the per-account Spotlight index path under baseDir
// (or the user's OS cache directory when baseDir is empty).
func SpotlightCachePath(baseDir, domain, username string) (string, error) {
	key := SpotlightAccountKey(domain, username)
	if key == "" {
		return "", os.ErrInvalid
	}
	if baseDir == "" {
		var err error
		baseDir, err = os.UserCacheDir()
		if err != nil || baseDir == "" {
			baseDir, err = os.UserConfigDir()
			if err != nil {
				return "", err
			}
		}
		baseDir = filepath.Join(baseDir, "iserv-cli", "spotlight")
	}
	return filepath.Join(baseDir, key+".json"), nil
}

// LoadSpotlightCache loads the persisted Spotlight metadata index for (domain, username).
func LoadSpotlightCache(domain, username string) []SpotlightEntry {
	return LoadSpotlightCacheFrom("", domain, username)
}

// LoadSpotlightCacheFrom loads a per-account Spotlight metadata index from baseDir.
func LoadSpotlightCacheFrom(baseDir, domain, username string) []SpotlightEntry {
	p, err := SpotlightCachePath(baseDir, domain, username)
	if err != nil {
		return nil
	}
	raw, err := os.ReadFile(p) // #nosec G304 -- path derived from user cache directory and SHA-256 account key
	if err != nil {
		return nil
	}
	var entries []SpotlightEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}
	return entries
}

// SaveSpotlightCache persists a per-account Spotlight metadata index with 0700/0600 permissions.
func SaveSpotlightCache(domain, username string, entries []SpotlightEntry) error {
	return SaveSpotlightCacheTo("", domain, username, entries)
}

// SaveSpotlightCacheTo persists a per-account Spotlight metadata index under baseDir.
func SaveSpotlightCacheTo(baseDir, domain, username string, entries []SpotlightEntry) error {
	p, err := SpotlightCachePath(baseDir, domain, username)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if len(entries) > maxSpotlightCacheEntries {
		entries = entries[:maxSpotlightCacheEntries]
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func spotlightEntryKey(e SpotlightEntry) string {
	k := strings.ToLower(strings.TrimSpace(e.Kind))
	if e.Path != "" && (k == "file" || k == "folder" || k == "group") {
		return k + "|p:" + strings.ToLower(e.Path)
	}
	if e.ID != "" {
		return k + "|i:" + strings.ToLower(e.Path) + "|" + strings.ToLower(e.ID)
	}
	return k + "|t:" + strings.ToLower(strings.TrimSpace(e.Title))
}

// MergeSpotlightEntries upserts incoming entries into existing, preserving newest
// entries first and capping total size at maxItems.
func MergeSpotlightEntries(existing, incoming []SpotlightEntry, maxItems int) []SpotlightEntry {
	if maxItems <= 0 {
		maxItems = maxSpotlightCacheEntries
	}
	merged := make(map[string]SpotlightEntry, len(existing)+len(incoming))
	for _, e := range existing {
		if strings.TrimSpace(e.Title) == "" {
			continue
		}
		merged[spotlightEntryKey(e)] = e
	}
	for _, e := range incoming {
		if strings.TrimSpace(e.Title) == "" {
			continue
		}
		merged[spotlightEntryKey(e)] = e
	}
	out := make([]SpotlightEntry, 0, len(merged))
	for _, e := range merged {
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Title < out[j].Title
	})
	if len(out) > maxItems {
		out = out[:maxItems]
	}
	return out
}
