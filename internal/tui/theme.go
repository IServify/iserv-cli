package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/IServify/iserv-cli/internal/buildinfo"
)

// ThemeNames lists the supported theme presets in cycle order.
var ThemeNames = []string{"Catppuccin", "Dracula"}

func displayVersion() string {
	v := buildinfo.Current().Version
	if v == "" || v == "dev" {
		return "dev"
	}
	if v[0] != 'v' {
		return "v" + v
	}
	return v
}

type palette struct {
	name                                       string
	brandBlue, accent, violet, cyan, sapphire  lipgloss.Color
	green, peach, amber, red, pink, teal       lipgloss.Color
	text, muted, subtle, border, borderFocused lipgloss.Color
	surface, highlight, pillFill, divider      lipgloss.Color
	tileBg, tileFg, chipBg, chipFg             lipgloss.Color
	doneBg, overdueBg, warnBg, avatarFg        lipgloss.Color
	tabs                                       [tabCount]lipgloss.Color
}

var (
	catppuccinPalette = palette{
		name:      "Catppuccin",
		brandBlue: "#89B4FA", accent: "#B4BEFE", violet: "#CBA6F7", cyan: "#89DCEB", sapphire: "#74C7EC",
		green: "#A6E3A1", peach: "#FAB387", amber: "#F9E2AF", red: "#F38BA8", pink: "#F5C2E7", teal: "#94E2D5",
		text: "#CDD6F4", muted: "#A6ADC8", subtle: "#6C7086", border: "#45475A", borderFocused: "#89B4FA",
		surface: "#1E1E2E", highlight: "#36384C", pillFill: "#45475A", divider: "#313244",
		tileBg: "#313244", tileFg: "#CDD6F4", chipBg: "#313244", chipFg: "#CDD6F4",
		doneBg: "#1E2E26", overdueBg: "#31202B", warnBg: "#2E2837", avatarFg: "#B4BEFE",
		tabs: [tabCount]lipgloss.Color{"#7287FD", "#89B4FA", "#74C7EC", "#74C7EC", "#A864F5", "#6EE787", "#F29F4B", "#89DCEB"},
	}
	draculaPalette = palette{
		name:      "Dracula",
		brandBlue: "#BD93F9", accent: "#FF79C6", violet: "#BD93F9", cyan: "#8BE9FD", sapphire: "#8BE9FD",
		green: "#50FA7B", peach: "#FFB86C", amber: "#F1FA8C", red: "#FF5555", pink: "#FF79C6", teal: "#8BE9FD",
		text: "#F8F8F2", muted: "#BFBFD0", subtle: "#6272A4", border: "#44475A", borderFocused: "#BD93F9",
		surface: "#282A36", highlight: "#44475A", pillFill: "#44475A", divider: "#44475A",
		tileBg: "#44475A", tileFg: "#F8F8F2", chipBg: "#44475A", chipFg: "#F8F8F2",
		doneBg: "#213A2F", overdueBg: "#3E242E", warnBg: "#3B312B", avatarFg: "#BD93F9",
		tabs: [tabCount]lipgloss.Color{"#BD93F9", "#8BE9FD", "#BD93F9", "#BD93F9", "#FF79C6", "#50FA7B", "#FFB86C", "#8BE9FD"},
	}
)

// Theme holds the Lip Gloss color palette and reusable component styles for iserv-cli.
type Theme struct {
	Name string

	BrandBlue, Accent, Violet, Cyan, Sapphire  lipgloss.Color
	Green, Peach, Amber, Red, Pink, Teal       lipgloss.Color
	Text, Muted, Subtle, Border, BorderFocused lipgloss.Color
	Surface, Highlight, PillFill, DividerColor lipgloss.Color
	TileBg, TileFg                             lipgloss.Color
	tabColors                                  [tabCount]lipgloss.Color

	HeaderBar, BrandBadge, VersionPill, UserBadge, Divider    lipgloss.Style
	TabActive, TabInactive, TabBar, SubBar                    lipgloss.Style
	PillActive, PillInactive, PillCount                       lipgloss.Style
	ActionChip, ActionChipPrimary, AvatarTile, StatCard       lipgloss.Style
	GroupChip, Pane, PaneFocused, Card, PaneTitle             lipgloss.Style
	RowNormal, RowSelected, RowPast, RowToday                 lipgloss.Style
	MutedText, SubtleText, SectionLabel                       lipgloss.Style
	BadgeUnread, BadgeDone, BadgeOverdue, BadgeWarn, BadgeTag lipgloss.Style
	ToastSuccess, ToastError, FooterBar, KeyBadge             lipgloss.Style
	LoginBox, HelpBox, ModalBox, SearchBar                    lipgloss.Style
}

// NextThemeName returns the next theme preset name after cur.
func NextThemeName(cur string) string {
	for i, n := range ThemeNames {
		if n == cur {
			return ThemeNames[(i+1)%len(ThemeNames)]
		}
	}
	return ThemeNames[0]
}

// DefaultTheme builds the default Catppuccin Mocha palette.
func DefaultTheme() Theme { return ThemeByName("Catppuccin") }

// ThemeByName returns either "Catppuccin" (Mocha, default) or "Dracula".
func ThemeByName(name string) Theme {
	p := catppuccinPalette
	if name == "Dracula" {
		p = draculaPalette
	}
	chip := func(bg, fg lipgloss.Color, bold bool) lipgloss.Style {
		st := lipgloss.NewStyle().Background(bg).Foreground(fg).Padding(0, 1)
		if bold {
			st = st.Bold(true)
		}
		return st
	}
	box := func(border lipgloss.Color, padV, padH int) lipgloss.Style {
		return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(padV, padH)
	}

	isCatppuccin := p.name == "Catppuccin"
	tabActive := chip(p.pillFill, p.brandBlue, true)
	pillActive := chip(p.pillFill, p.cyan, true)
	rowSelected := lipgloss.NewStyle().Background(p.highlight).Foreground(p.text).Bold(true)
	if isCatppuccin {
		tabActive = lipgloss.NewStyle().Foreground(p.cyan).Bold(true).Padding(0, 1)
		pillActive = lipgloss.NewStyle().Foreground(p.cyan).Bold(true).Padding(0, 1)
		rowSelected = lipgloss.NewStyle().Foreground(p.brandBlue).Bold(true)
	}

	return Theme{
		Name: p.name, BrandBlue: p.brandBlue, Accent: p.accent, Violet: p.violet, Cyan: p.cyan, Sapphire: p.sapphire,
		Green: p.green, Peach: p.peach, Amber: p.amber, Red: p.red, Pink: p.pink, Teal: p.teal,
		Text: p.text, Muted: p.muted, Subtle: p.subtle, Border: p.border, BorderFocused: p.borderFocused,
		Surface: p.surface, Highlight: p.highlight, PillFill: p.pillFill, DividerColor: p.divider,
		TileBg: p.tileBg, TileFg: p.tileFg, tabColors: p.tabs,

		HeaderBar:         lipgloss.NewStyle().Foreground(p.text).Padding(0, 1),
		BrandBadge:        lipgloss.NewStyle().Foreground(p.text).Bold(true),
		VersionPill:       chip(p.highlight, p.brandBlue, false),
		UserBadge:         lipgloss.NewStyle().Foreground(p.cyan),
		Divider:           lipgloss.NewStyle().Foreground(p.divider),
		TabActive:         tabActive,
		TabInactive:       lipgloss.NewStyle().Foreground(p.text).Padding(0, 1),
		TabBar:            lipgloss.NewStyle().Padding(0, 1),
		SubBar:            lipgloss.NewStyle().Padding(0, 1),
		PillActive:        pillActive,
		PillInactive:      lipgloss.NewStyle().Foreground(p.muted).Padding(0, 1),
		PillCount:         lipgloss.NewStyle().Foreground(p.cyan),
		ActionChip:        chip(p.highlight, p.text, false),
		ActionChipPrimary: chip(p.pillFill, p.cyan, true),
		AvatarTile:        lipgloss.NewStyle().Background(p.tileBg).Foreground(p.avatarFg).Bold(true).Padding(1, 2),
		StatCard:          box(p.border, 0, 2),
		GroupChip:         chip(p.chipBg, p.chipFg, false),
		Pane:              box(p.border, 0, 1),
		PaneFocused:       box(p.borderFocused, 0, 1),
		Card:              box(p.border, 1, 2),
		PaneTitle:         lipgloss.NewStyle().Foreground(p.brandBlue).Bold(true),
		RowNormal:         lipgloss.NewStyle().Foreground(p.text),
		RowSelected:       rowSelected,
		RowPast:           lipgloss.NewStyle().Foreground(p.subtle),
		RowToday:          lipgloss.NewStyle().Foreground(p.cyan).Bold(true),
		MutedText:         lipgloss.NewStyle().Foreground(p.muted),
		SubtleText:        lipgloss.NewStyle().Foreground(p.subtle),
		SectionLabel:      lipgloss.NewStyle().Foreground(p.cyan),
		BadgeUnread:       lipgloss.NewStyle().Foreground(p.brandBlue).Bold(true),
		BadgeDone:         chip(p.doneBg, p.green, true),
		BadgeOverdue:      chip(p.overdueBg, p.red, true),
		BadgeWarn:         chip(p.warnBg, p.peach, true),
		BadgeTag:          chip(p.highlight, p.cyan, false),
		ToastSuccess:      chip(p.doneBg, p.green, true),
		ToastError:        chip(p.overdueBg, p.red, true),
		FooterBar:         lipgloss.NewStyle().Foreground(p.subtle).Padding(0, 1),
		KeyBadge:          lipgloss.NewStyle().Foreground(p.brandBlue).Bold(true),
		LoginBox:          box(p.border, 1, 3),
		HelpBox:           box(p.borderFocused, 1, 2),
		ModalBox:          box(p.borderFocused, 1, 2),
		SearchBar:         box(p.borderFocused, 0, 1),
	}
}

// TabColor returns the cohesive palette accent color for each workspace tab.
func (t Theme) TabColor(tab Tab) lipgloss.Color {
	if tab >= 0 && tab < tabCount {
		return t.tabColors[tab]
	}
	return t.BrandBlue
}

// HeroTile returns a compact 3-line hero badge tile style.
func (t Theme) HeroTile(bg lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Background(bg).Foreground(t.TileFg).Bold(true).Padding(1, 2)
}

// SelectedPrefixStyle styles a selected row's leading icon/dot (text-only in Catppuccin, shaded in Dracula).
func (t Theme) SelectedPrefixStyle(fg lipgloss.Color) lipgloss.Style {
	if t.Name == "Catppuccin" {
		return lipgloss.NewStyle().Foreground(fg).Bold(true)
	}
	return lipgloss.NewStyle().Background(t.Highlight).Foreground(fg)
}

// SelectedChipStyle styles a selected chip (text-only color change in Catppuccin, filled pill in Dracula).
func (t Theme) SelectedChipStyle(fg lipgloss.Color) lipgloss.Style {
	st := lipgloss.NewStyle().Foreground(fg).Bold(true).Padding(0, 1)
	if t.Name != "Catppuccin" {
		st = st.Background(t.PillFill)
	}
	return st
}
