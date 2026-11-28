package tui

import (
	"path"
	"strings"

	"github.com/IServify/iserv-go"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/IServify/iserv-cli/internal/fonts"
)

const (
	// IconSetAuto selects Nerd Font glyphs when available and falls back to Universal Unicode.
	IconSetAuto = "auto"
	// IconSetUnicode renders universal 1-cell BMP geometric symbols (works on every OS/font).
	IconSetUnicode = "unicode"
	// IconSetEmoji renders optional color emoji icons.
	IconSetEmoji = "emoji"
	// IconSetNerd renders Catppuccin Nerd Font glyphs (requires Symbols Nerd Font or a Nerd Font).
	IconSetNerd = "nerd"
	// IconSetMinimal is kept as a backwards-compatible alias for [IconSetUnicode].
	IconSetMinimal = IconSetUnicode
)

// DetectDefaultIconSet returns [IconSetNerd] if a Nerd Font or built-in Nerd terminal
// is detected, otherwise [IconSetUnicode].
func DetectDefaultIconSet() string {
	if fonts.HasNerdFont() {
		return IconSetNerd
	}
	return IconSetUnicode
}

// NormalizeIconSet canonicalizes user-supplied icon preset names (including legacy "minimal").
func NormalizeIconSet(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case IconSetUnicode, "minimal":
		return IconSetUnicode
	case IconSetEmoji:
		return IconSetEmoji
	case IconSetNerd:
		return IconSetNerd
	default:
		return IconSetAuto
	}
}

// ResolveIconSet converts "auto" (or empty) to a concrete preset via [DetectDefaultIconSet].
func ResolveIconSet(s string) string {
	if n := NormalizeIconSet(s); n != IconSetAuto {
		return n
	}
	return DetectDefaultIconSet()
}

// NextIconSet cycles icon presets: unicode -> emoji -> nerd -> unicode.
func NextIconSet(cur string) string {
	switch ResolveIconSet(cur) {
	case IconSetUnicode:
		return IconSetEmoji
	case IconSetEmoji:
		return IconSetNerd
	default:
		return IconSetUnicode
	}
}

// IconSetLabel returns a human-readable display name for the active icon preset.
func IconSetLabel(s string) string {
	switch ResolveIconSet(s) {
	case IconSetEmoji:
		return "Emoji"
	case IconSetNerd:
		return "Nerd Font"
	default:
		return "Universal Unicode"
	}
}

// IconSetShort returns a compact badge label for chips and sub-bars.
func IconSetShort(s string) string {
	switch ResolveIconSet(s) {
	case IconSetEmoji:
		return "Emoji"
	case IconSetNerd:
		return "Nerd"
	default:
		return "Unicode"
	}
}

type glyphTriple struct{ uni, emoji, nerd string }

func (g glyphTriple) pick(iconSet string) string {
	switch ResolveIconSet(iconSet) {
	case IconSetEmoji:
		return g.emoji
	case IconSetNerd:
		return g.nerd
	default:
		return g.uni
	}
}

var tabGlyphs = [tabCount]glyphTriple{
	tabProfile:       {"◉", "👤", "\uf007"},
	tabEmail:         {"◈", "📧", "\uf0e0"},
	tabGroups:        {"◎", "👥", "\uf0c0"},
	tabFiles:         {"▸", "📁", "\uf07b"},
	tabCalendar:      {"▦", "📅", "\uf073"},
	tabTasks:         {"✓", "✅", "\uf0ae"},
	tabNotifications: {"◆", "🔔", "\uf0f3"},
	tabTools:         {"❖", "🔧", "\uf0ad"},
}

// TabIconGlyph returns the icon glyph for a workspace tab in the active icon set.
func TabIconGlyph(tab Tab, iconSet string) string {
	if tab >= 0 && tab < tabCount {
		return tabGlyphs[tab].pick(iconSet)
	}
	return glyphTriple{"•", "•", "\uf05a"}.pick(iconSet)
}

type fileKindSpec struct {
	glyph glyphTriple
	color func(Theme) lipgloss.Color
	label string
}

var fileExtSpecs = map[string]fileKindSpec{
	".pdf":     {glyphTriple{"▪", "📕", "\uf1c1"}, func(t Theme) lipgloss.Color { return t.Red }, "PDF Document"},
	".md":      {glyphTriple{"≡", "📝", "\ue73e"}, func(t Theme) lipgloss.Color { return t.Cyan }, "Markdown"},
	".doc":     {glyphTriple{"≡", "📄", "\uf15c"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Document"},
	".docx":    {glyphTriple{"≡", "📄", "\uf15c"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Document"},
	".odt":     {glyphTriple{"≡", "📄", "\uf15c"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Document"},
	".txt":     {glyphTriple{"≡", "📄", "\uf15c"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Document"},
	".rtf":     {glyphTriple{"≡", "📄", "\uf15c"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Document"},
	".xls":     {glyphTriple{"⊞", "📊", "\uf1c3"}, func(t Theme) lipgloss.Color { return t.Green }, "Spreadsheet"},
	".xlsx":    {glyphTriple{"⊞", "📊", "\uf1c3"}, func(t Theme) lipgloss.Color { return t.Green }, "Spreadsheet"},
	".ods":     {glyphTriple{"⊞", "📊", "\uf1c3"}, func(t Theme) lipgloss.Color { return t.Green }, "Spreadsheet"},
	".csv":     {glyphTriple{"⊞", "📊", "\uf1c3"}, func(t Theme) lipgloss.Color { return t.Green }, "Spreadsheet"},
	".ppt":     {glyphTriple{"▣", "📑", "\uf1c4"}, func(t Theme) lipgloss.Color { return t.Peach }, "Presentation"},
	".pptx":    {glyphTriple{"▣", "📑", "\uf1c4"}, func(t Theme) lipgloss.Color { return t.Peach }, "Presentation"},
	".odp":     {glyphTriple{"▣", "📑", "\uf1c4"}, func(t Theme) lipgloss.Color { return t.Peach }, "Presentation"},
	".png":     {glyphTriple{"◇", "🎨", "\uf1c5"}, func(t Theme) lipgloss.Color { return t.Violet }, "Image"},
	".jpg":     {glyphTriple{"◇", "🎨", "\uf1c5"}, func(t Theme) lipgloss.Color { return t.Violet }, "Image"},
	".jpeg":    {glyphTriple{"◇", "🎨", "\uf1c5"}, func(t Theme) lipgloss.Color { return t.Violet }, "Image"},
	".gif":     {glyphTriple{"◇", "🎨", "\uf1c5"}, func(t Theme) lipgloss.Color { return t.Violet }, "Image"},
	".svg":     {glyphTriple{"◇", "🎨", "\uf1c5"}, func(t Theme) lipgloss.Color { return t.Violet }, "Image"},
	".webp":    {glyphTriple{"◇", "🎨", "\uf1c5"}, func(t Theme) lipgloss.Color { return t.Violet }, "Image"},
	".zip":     {glyphTriple{"◫", "📦", "\uf1c6"}, func(t Theme) lipgloss.Color { return t.Amber }, "Archive"},
	".tar":     {glyphTriple{"◫", "📦", "\uf1c6"}, func(t Theme) lipgloss.Color { return t.Amber }, "Archive"},
	".gz":      {glyphTriple{"◫", "📦", "\uf1c6"}, func(t Theme) lipgloss.Color { return t.Amber }, "Archive"},
	".7z":      {glyphTriple{"◫", "📦", "\uf1c6"}, func(t Theme) lipgloss.Color { return t.Amber }, "Archive"},
	".rar":     {glyphTriple{"◫", "📦", "\uf1c6"}, func(t Theme) lipgloss.Color { return t.Amber }, "Archive"},
	".go":      {glyphTriple{"⌘", "💻", "\ue627"}, func(t Theme) lipgloss.Color { return t.Cyan }, "Go Source"},
	".py":      {glyphTriple{"⌘", "🐍", "\ue73c"}, func(t Theme) lipgloss.Color { return t.Amber }, "Python"},
	".js":      {glyphTriple{"⌘", "💻", "\ue74e"}, func(t Theme) lipgloss.Color { return t.Amber }, "JavaScript"},
	".ts":      {glyphTriple{"⌘", "💻", "\ue628"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "TypeScript"},
	".tsx":     {glyphTriple{"⌘", "💻", "\ue628"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "TypeScript"},
	".html":    {glyphTriple{"⌘", "🌐", "\ue736"}, func(t Theme) lipgloss.Color { return t.Peach }, "HTML"},
	".css":     {glyphTriple{"⌘", "🎨", "\ue749"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Stylesheet"},
	".scss":    {glyphTriple{"⌘", "🎨", "\ue749"}, func(t Theme) lipgloss.Color { return t.BrandBlue }, "Stylesheet"},
	".json":    {glyphTriple{"⌘", "🧾", "\ue60b"}, func(t Theme) lipgloss.Color { return t.Amber }, "Config / JSON"},
	".yaml":    {glyphTriple{"⌘", "🧾", "\ue60b"}, func(t Theme) lipgloss.Color { return t.Amber }, "Config / JSON"},
	".yml":     {glyphTriple{"⌘", "🧾", "\ue60b"}, func(t Theme) lipgloss.Color { return t.Amber }, "Config / JSON"},
	".toml":    {glyphTriple{"⌘", "🧾", "\ue60b"}, func(t Theme) lipgloss.Color { return t.Amber }, "Config / JSON"},
	".java":    {glyphTriple{"⌘", "☕", "\ue738"}, func(t Theme) lipgloss.Color { return t.Red }, "Java"},
	".c":       {glyphTriple{"⌘", "💻", "\uf121"}, func(t Theme) lipgloss.Color { return t.Sapphire }, "Source Code"},
	".cpp":     {glyphTriple{"⌘", "💻", "\uf121"}, func(t Theme) lipgloss.Color { return t.Sapphire }, "Source Code"},
	".h":       {glyphTriple{"⌘", "💻", "\uf121"}, func(t Theme) lipgloss.Color { return t.Sapphire }, "Source Code"},
	".rs":      {glyphTriple{"⌘", "💻", "\uf121"}, func(t Theme) lipgloss.Color { return t.Sapphire }, "Source Code"},
	".sh":      {glyphTriple{"›", "📜", "\uf489"}, func(t Theme) lipgloss.Color { return t.Green }, "Script"},
	".ps1":     {glyphTriple{"›", "📜", "\uf489"}, func(t Theme) lipgloss.Color { return t.Green }, "Script"},
	".bat":     {glyphTriple{"›", "📜", "\uf489"}, func(t Theme) lipgloss.Color { return t.Green }, "Script"},
	".mp4":     {glyphTriple{"▶", "🎬", "\uf03d"}, func(t Theme) lipgloss.Color { return t.Violet }, "Video"},
	".mkv":     {glyphTriple{"▶", "🎬", "\uf03d"}, func(t Theme) lipgloss.Color { return t.Violet }, "Video"},
	".mov":     {glyphTriple{"▶", "🎬", "\uf03d"}, func(t Theme) lipgloss.Color { return t.Violet }, "Video"},
	".avi":     {glyphTriple{"▶", "🎬", "\uf03d"}, func(t Theme) lipgloss.Color { return t.Violet }, "Video"},
	".mp3":     {glyphTriple{"♪", "🎵", "\uf001"}, func(t Theme) lipgloss.Color { return t.Pink }, "Audio"},
	".wav":     {glyphTriple{"♪", "🎵", "\uf001"}, func(t Theme) lipgloss.Color { return t.Pink }, "Audio"},
	".ogg":     {glyphTriple{"♪", "🎵", "\uf001"}, func(t Theme) lipgloss.Color { return t.Pink }, "Audio"},
	".flac":    {glyphTriple{"♪", "🎵", "\uf001"}, func(t Theme) lipgloss.Color { return t.Pink }, "Audio"},
	".url":     {glyphTriple{"↗", "🔗", "\uf0c1"}, func(t Theme) lipgloss.Color { return t.Cyan }, "Web Link"},
	".webloc":  {glyphTriple{"↗", "🔗", "\uf0c1"}, func(t Theme) lipgloss.Color { return t.Cyan }, "Web Link"},
	".desktop": {glyphTriple{"↗", "🔗", "\uf0c1"}, func(t Theme) lipgloss.Color { return t.Cyan }, "Web Link"},
}

// FileIcon maps a file or directory entry to an icon glyph, color, and kind label.
func FileIcon(f iserv.FileEntry, theme Theme, iconSet string) (string, lipgloss.Color, string) {
	if f.IsDir {
		return glyphTriple{"▸", "📁", "\uf07b"}.pick(iconSet), theme.BrandBlue, "Folder"
	}
	if sp, ok := fileExtSpecs[strings.ToLower(path.Ext(f.Name))]; ok {
		return sp.glyph.pick(iconSet), sp.color(theme), sp.label
	}
	return glyphTriple{"▫", "📄", "\uf15b"}.pick(iconSet), theme.Muted, "File"
}

// NotifIcon returns the themed icon glyph and color for a notification alert.
func NotifIcon(module string, read bool, theme Theme, iconSet string) (string, lipgloss.Color) {
	lower := strings.ToLower(strings.TrimSpace(module))
	kind := "alert"
	switch {
	case strings.Contains(lower, "mail"):
		kind = "mail"
	case strings.Contains(lower, "exercise") || strings.Contains(lower, "task") || strings.Contains(lower, "aufgabe"):
		kind = "task"
	case strings.Contains(lower, "cal"):
		kind = "calendar"
	case strings.Contains(lower, "file"):
		kind = "file"
	case strings.Contains(lower, "group"):
		kind = "group"
	}
	glyph, color := SemanticIcon(kind, theme, iconSet)
	if read {
		color = theme.Subtle
	}
	return glyph, color
}

// SemanticIcon returns a themed glyph paired with its accent color.
func SemanticIcon(kind string, theme Theme, iconSet string) (string, lipgloss.Color) {
	pick := func(uni, emoji, nerd string) string {
		return glyphTriple{uni, emoji, nerd}.pick(iconSet)
	}
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "profile", "user":
		return pick("◉", "👤", "\uf007"), theme.TabColor(tabProfile)
	case "group", "groups":
		return pick("◎", "👥", "\uf0c0"), theme.TabColor(tabGroups)
	case "mail":
		return pick("◈", "📧", "\uf0e0"), theme.TabColor(tabEmail)
	case "file", "files", "folder":
		return pick("▸", "📁", "\uf07b"), theme.TabColor(tabFiles)
	case "calendar", "event":
		return pick("▦", "📅", "\uf073"), theme.TabColor(tabCalendar)
	case "task", "tasks":
		return pick("✓", "✅", "\uf0ae"), theme.TabColor(tabTasks)
	case "done":
		return pick("✓", "✅", "\uf00c"), theme.Green
	case "open", "clock", "pending", "today":
		return pick("●", "🕒", "\uf017"), theme.BrandBlue
	case "overdue", "error":
		return pick("!", "❗", "\uf071"), theme.Red
	case "alert", "alerts", "notification":
		return pick("◆", "🔔", "\uf0f3"), theme.TabColor(tabNotifications)
	case "directory", "search":
		return pick("/", "🔍", "\uf002"), theme.Cyan
	case "bookmark":
		return pick("★", "⭐", "\uf005"), theme.Amber
	case "attach":
		return pick("@", "📎", "\uf0c6"), theme.Muted
	case "export", "download":
		return pick("↓", "📥", "\uf019"), theme.Green
	case "health":
		return pick("+", "💚", "\uf21e"), theme.Red
	case "theme":
		return pick("◐", "🎨", "\uf1fc"), theme.Violet
	case "icons", "font":
		return pick("◇", "🔤", "\uf031"), theme.Pink
	case "refresh", "poll":
		return pick("↻", "🔄", "\uf021"), theme.Cyan
	case "browser", "link":
		return pick("↗", "🌐", "\uf0ac"), theme.BrandBlue
	case "copy":
		return pick("⎘", "📋", "\uf0c5"), theme.Accent
	case "prev":
		return pick("‹", "⏪", "\uf053"), theme.Muted
	case "next":
		return pick("›", "⏩", "\uf054"), theme.Muted
	case "up":
		return pick("↑", "📤", "\uf062"), theme.Muted
	case "add":
		return pick("+", "➕", "\uf067"), theme.Green
	case "actions":
		return pick("❖", "✨", "\uf0e7"), theme.Amber
	default:
		return pick("•", "•", "\uf15b"), theme.Muted
	}
}

func truncateVisual(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	return ansi.Truncate(s, maxWidth, "…")
}

func padRightVisual(s string, width int) string {
	tr := truncateVisual(s, width)
	if w := lipgloss.Width(tr); w < width {
		return tr + strings.Repeat(" ", width-w)
	}
	return tr
}
