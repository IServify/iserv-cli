package tui

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed locales/*.json
var localesFS embed.FS

const (
	// LangEN selects English UI labels (default).
	LangEN = "en"
	// LangRU selects Russian UI labels.
	LangRU = "ru"
	// LangDE selects German UI labels.
	LangDE = "de"
)

var translations = loadLocales()

func loadLocales() map[string]map[string]string {
	out := make(map[string]map[string]string, 3)
	for _, code := range []string{LangEN, LangRU, LangDE} {
		raw, err := localesFS.ReadFile("locales/" + code + ".json")
		if err != nil {
			panic("missing embedded locale " + code + ": " + err.Error())
		}
		var m map[string]string
		if err := json.Unmarshal(raw, &m); err != nil {
			panic("invalid embedded locale " + code + ": " + err.Error())
		}
		out[code] = m
	}
	return out
}

// NormalizeLang returns [LangRU] or [LangDE] when requested, otherwise [LangEN].
func NormalizeLang(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case LangRU, "russian", "русский":
		return LangRU
	case LangDE, "german", "deutsch":
		return LangDE
	default:
		return LangEN
	}
}

// NextLang cycles through supported UI languages: EN -> RU -> DE -> EN.
func NextLang(cur string) string {
	switch NormalizeLang(cur) {
	case LangEN:
		return LangRU
	case LangRU:
		return LangDE
	default:
		return LangEN
	}
}

// PrevLang cycles backwards through supported UI languages: EN -> DE -> RU -> EN.
func PrevLang(cur string) string {
	switch NormalizeLang(cur) {
	case LangEN:
		return LangDE
	case LangDE:
		return LangRU
	default:
		return LangEN
	}
}

// LangLabel returns the localized display name for the active language.
func LangLabel(s string) string {
	switch NormalizeLang(s) {
	case LangRU:
		return "Русский"
	case LangDE:
		return "Deutsch"
	default:
		return "English"
	}
}

// LangShort returns the compact 2-letter code for sub-bars and badges.
func LangShort(s string) string { return strings.ToUpper(NormalizeLang(s)) }

func (m Model) tr(key string) string { return tr(m.lang, key) }
func (m Model) trTab(tab Tab) string { return tr(m.lang, fmt.Sprintf("tab.%d", int(tab))) }

func tr(lang, key string) string {
	if m, ok := translations[NormalizeLang(lang)]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	if v, ok := translations[LangEN][key]; ok {
		return v
	}
	return key
}
