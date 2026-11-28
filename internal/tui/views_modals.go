package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const settingsRowCount = 9

func settingsRowStep(cur, delta int) int {
	// Card grid rows + top-right subtle Fix icons button (8):
	//   Header (Fix):     8
	//   Row 0 (Theme):    0, 1
	//   Row 1 (Icons):    2, 3, 4
	//   Row 2 (Language): 5, 6, 7
	switch {
	case delta > 0:
		switch {
		case cur == 8:
			return 0
		case cur == 0:
			return 2
		case cur == 1:
			return 4
		case cur >= 2 && cur <= 4:
			return cur + 3
		default:
			return cur
		}
	case delta < 0:
		switch {
		case cur >= 5 && cur <= 7:
			return cur - 3
		case cur == 2 || cur == 3:
			return 0
		case cur == 4:
			return 1
		case cur == 0 || cur == 1:
			return 8
		default:
			return cur
		}
	}
	return cur
}

func (m Model) modalVPad() int {
	if m.bodyHeight() <= 21 {
		return 0
	}
	return 1
}

func (m Model) renderPickerModal(title string, count int, headerExtra, rows []string, emptyMsg, hint string, modalW int) string {
	vPad := m.modalVPad()
	innerW := max(24, modalW-6)
	lines := []string{m.paneTitle(title) + "  " + m.theme.MutedText.Render(fmt.Sprintf("(%d)", count))}
	lines = append(lines, headerExtra...)
	if len(rows) == 0 {
		lines = append(lines, m.theme.MutedText.Render(truncateVisual(emptyMsg, innerW)))
	} else {
		lines = append(lines, rows...)
	}
	if m.bodyHeight() >= 20 {
		lines = append(lines, "")
	}
	lines = append(lines, m.theme.SubtleText.Render(truncateVisual(hint, innerW)))
	box := m.mark("modal:box", m.theme.ModalBox.Padding(vPad, 2).Width(modalW).Render(strings.Join(lines, "\n")))
	return lipgloss.Place(max(40, m.width), m.bodyHeight(), lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderSpotlightModal() string {
	results := m.spotlightResults()
	modalW := min(74, max(44, m.width-6))
	innerW := max(26, modalW-6)
	overhead := 2 + 2*m.modalVPad() + 5
	start, end := visibleWindow(m.spotlightCursor, len(results), max(3, min(12, m.bodyHeight()-overhead)))

	in := m.spotlightInput
	in.Width = max(18, innerW-6)
	headerExtra := []string{in.View(), m.theme.Divider.Render(strings.Repeat("─", innerW))}

	rows := make([]string, 0, max(0, end-start))
	for i := start; i < end; i++ {
		it := results[i]
		icW := lipgloss.Width(it.icon)
		kindCol := padRightVisual(it.kind, 10)
		titleCol := padRightVisual(it.title, max(10, innerW-12-icW))
		var row string
		if i == m.spotlightCursor {
			icSt := m.theme.SelectedPrefixStyle(it.iconCol).Render(it.icon + " ")
			restW := max(12, innerW-icW-1)
			row = icSt + m.theme.RowSelected.Width(restW).Render(truncateVisual(titleCol+" "+kindCol, restW))
		} else {
			row = fmt.Sprintf("%s %s %s", lipgloss.NewStyle().Foreground(it.iconCol).Render(it.icon), m.theme.RowNormal.Render(titleCol), m.theme.SubtleText.Render(kindCol))
		}
		rows = append(rows, m.mark(fmt.Sprintf("modalrow:%d", i), row))
	}
	return m.renderPickerModal(m.tr("spot.title"), len(results), headerExtra, rows, m.tr("spot.empty"), m.tr("spot.hint"), modalW)
}

func (m Model) renderActionMenuModal() string {
	modalW := min(64, max(40, m.width-6))
	maxRowW := max(24, modalW-6)
	overhead := 2 + 2*m.modalVPad() + 4
	start, end := visibleWindow(m.actionMenuCursor, len(m.actionMenuItems), max(3, min(14, m.bodyHeight()-overhead)))

	rows := make([]string, 0, max(0, end-start))
	for i := start; i < end; i++ {
		act := m.actionMenuItems[i]
		numPlain, numStyled := "  ", "  "
		if i < 9 {
			numPlain = fmt.Sprintf("%d ", i+1)
			numStyled = m.theme.KeyBadge.Render(numPlain)
		}
		shortcut := ""
		if act.shortcut != "" {
			shortcut = "[" + act.shortcut + "]"
		}
		iconW := lipgloss.Width(act.icon)
		labelPlain := padRightVisual(act.label, max(10, maxRowW-len(numPlain)-iconW-len(shortcut)-3))
		var row string
		if i == m.actionMenuCursor {
			lead := m.theme.RowSelected.Render(numPlain) + m.theme.SelectedPrefixStyle(act.iconCol).Render(act.icon+" ")
			restW := max(10, maxRowW-len(numPlain)-iconW-1)
			row = lead + m.theme.RowSelected.Width(restW).Render(truncateVisual(labelPlain+" "+shortcut, restW))
		} else {
			row = fmt.Sprintf("%s%s %s %s", numStyled, lipgloss.NewStyle().Foreground(act.iconCol).Render(act.icon), m.theme.RowNormal.Render(labelPlain), m.theme.SubtleText.Render(shortcut))
		}
		rows = append(rows, m.mark(fmt.Sprintf("modalrow:%d", i), row))
	}
	return m.renderPickerModal(m.tr("act.title"), len(m.actionMenuItems), []string{""}, rows, m.tr("act.empty"), m.tr("act.hint"), modalW)
}

func (m Model) renderFolderPickerModal() string {
	modalW := min(68, max(38, m.width-6))
	maxRowW := max(24, modalW-6)
	overhead := 2 + 2*m.modalVPad() + 4
	start, end := visibleWindow(m.folderPickerCursor, len(m.folders), max(3, min(14, m.bodyHeight()-overhead)))

	rows := make([]string, 0, max(0, end-start))
	for i := start; i < end; i++ {
		f := m.folders[i]
		numPlain, numStyled := "  ", "  "
		if i < 9 {
			numPlain = fmt.Sprintf("%d ", i+1)
			numStyled = m.theme.KeyBadge.Render(numPlain)
		}
		dot, dotCol := " ", m.theme.Subtle
		if i == m.folderIdx {
			dot, dotCol = "●", m.theme.Cyan
		}
		nameCol := padRightVisual(firstNonEmpty(f.Name, f.Path), 20)
		var row string
		if i == m.folderPickerCursor {
			lead := m.theme.RowSelected.Render(numPlain) + m.theme.SelectedPrefixStyle(dotCol).Render(dot+" ")
			counts := fmt.Sprintf("(%d)", f.TotalCount)
			if f.UnreadCount > 0 {
				counts = fmt.Sprintf("%d unread (%d)", f.UnreadCount, f.TotalCount)
			}
			restW := max(10, maxRowW-len(numPlain)-2)
			row = lead + m.theme.RowSelected.Width(restW).Render(truncateVisual(nameCol+" "+counts, restW))
		} else {
			counts := m.theme.MutedText.Render(fmt.Sprintf("(%d)", f.TotalCount))
			if f.UnreadCount > 0 {
				counts = m.theme.PillCount.Render(fmt.Sprintf("%d unread", f.UnreadCount)) + " " + counts
			}
			row = fmt.Sprintf("%s%s %s %s", numStyled, lipgloss.NewStyle().Foreground(dotCol).Render(dot), m.theme.RowNormal.Render(nameCol), counts)
		}
		rows = append(rows, m.mark(fmt.Sprintf("modalrow:%d", i), row))
	}
	return m.renderPickerModal(m.tr("fld.title"), len(m.folders), []string{""}, rows, m.tr("fld.empty"), m.tr("fld.hint"), modalW)
}

func (m Model) renderCalSourcePickerModal() string {
	total := len(m.calendars) + 1
	modalW := min(68, max(38, m.width-6))
	maxRowW := max(24, modalW-6)
	overhead := 2 + 2*m.modalVPad() + 4
	start, end := visibleWindow(m.calSourcePickerCursor, total, max(3, min(14, m.bodyHeight()-overhead)))

	sourceCounts := make(map[string]int, len(m.calendars))
	for _, ev := range m.events {
		if ev.CalendarID != "" {
			sourceCounts[ev.CalendarID]++
		}
	}

	rows := make([]string, 0, max(0, end-start))
	for i := start; i < end; i++ {
		numPlain, numStyled := "  ", "  "
		if i <= 9 {
			numPlain = fmt.Sprintf("%d ", i)
			numStyled = m.theme.KeyBadge.Render(numPlain)
		}
		dot, dotCol := " ", m.theme.Subtle
		if i == m.calSourceIdx {
			dot, dotCol = "●", m.theme.Cyan
		}
		name, cnt := m.tr("cal.all_sources"), len(m.events)
		if i > 0 && i-1 < len(m.calendars) {
			name, cnt = m.calendars[i-1].Name, sourceCounts[m.calendars[i-1].ID]
		}
		nameCol := padRightVisual(name, max(12, maxRowW-14))
		cntStr := fmt.Sprintf("(%d)", cnt)
		var row string
		if i == m.calSourcePickerCursor {
			lead := m.theme.RowSelected.Render(numPlain) + m.theme.SelectedPrefixStyle(dotCol).Render(dot+" ")
			restW := max(10, maxRowW-len(numPlain)-2)
			row = lead + m.theme.RowSelected.Width(restW).Render(truncateVisual(nameCol+" "+cntStr, restW))
		} else {
			row = fmt.Sprintf("%s%s %s %s", numStyled, lipgloss.NewStyle().Foreground(dotCol).Render(dot), m.theme.RowNormal.Render(nameCol), m.theme.MutedText.Render(cntStr))
		}
		rows = append(rows, m.mark(fmt.Sprintf("modalrow:%d", i), row))
	}
	return m.renderPickerModal(m.tr("cal.pick_source"), total, []string{""}, rows, "", m.tr("cal.source_hint"), modalW)
}

func (m Model) renderHelpModal() string {
	modalW := min(84, max(44, m.width-6))
	innerW := max(36, modalW-6)
	lines := []string{
		m.paneTitle(m.tr("help.title")),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("Mouse        "), truncateVisual(m.tr("help.mouse"), innerW-15)),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("Ctrl+K       "), truncateVisual(m.tr("help.spotlight"), innerW-15)),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("Space        "), truncateVisual(m.tr("help.actions"), innerW-15)),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("Tab / 1 - 8  "), truncateVisual(m.tr("help.tabs"), innerW-15)),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("v/T/I/b/y    "), truncateVisual(m.tr("help.toggles"), innerW-15)),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("↑↓←→ / Alt+←→"), truncateVisual(m.tr("help.arrows"), innerW-15)),
		fmt.Sprintf("%s  %s", m.theme.KeyBadge.Render("Enter        "), truncateVisual(m.tr("help.enter"), innerW-15)),
		"",
		m.theme.SectionLabel.Render(m.tr("help.modules_hdr")),
		m.theme.MutedText.Render(truncateVisual(m.tr("help.mod_1"), innerW)),
		m.theme.MutedText.Render(truncateVisual(m.tr("help.mod_2"), innerW)),
		m.theme.MutedText.Render(truncateVisual(m.tr("help.mod_3"), innerW)),
	}
	vPad := m.modalVPad()
	maxLines := max(6, m.bodyHeight()-2-2*vPad)
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	box := m.theme.HelpBox.Padding(vPad, 2).Width(modalW).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(max(40, m.width), m.bodyHeight(), lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderSettingsModal() string {
	if m.confirmNerdInstall {
		return m.renderNerdConfirmModal()
	}

	modalW := min(76, max(76, m.width-6))
	if modalW > m.width-4 {
		modalW = max(70, m.width-4)
	}
	innerW := max(64, modalW-6) // 70 cols: 2×34+2 = 70 (Theme) and 3×22+4 = 70 (Icons & Language)

	swatch := func(cols ...lipgloss.Color) string {
		parts := make([]string, 0, len(cols))
		for _, c := range cols {
			parts = append(parts, lipgloss.NewStyle().Foreground(c).Render("●"))
		}
		return strings.Join(parts, " ")
	}
	iconPreview := func(set string) string {
		sep := " "
		if set == IconSetEmoji {
			sep = ""
		}
		parts := make([]string, 0, tabCount)
		for i := range tabCount {
			g := TabIconGlyph(i, set)
			parts = append(parts, lipgloss.NewStyle().Foreground(m.theme.TabColor(i)).Render(g))
		}
		return strings.Join(parts, sep)
	}

	cardStyle := func(active, focused bool, w int) lipgloss.Style {
		borderCol := m.theme.Border
		if focused {
			borderCol = m.theme.Cyan
		} else if active {
			borderCol = m.theme.BrandBlue
		}
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderCol).
			Width(w-2).
			Padding(0, 1)
	}

	renderCardTitle := func(num int, label string, active, focused bool) string {
		titleSt := m.theme.MutedText
		if focused {
			titleSt = lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true)
		} else if active {
			titleSt = lipgloss.NewStyle().Foreground(m.theme.BrandBlue).Bold(true)
		}
		return m.theme.SubtleText.Render(fmt.Sprintf("%d ", num)) + titleSt.Render(label)
	}

	// Theme cards (2 side-by-side, matching Login's rounded card style).
	themeCardW := (innerW - 2) / 2
	renderThemeCard := func(idx int, name, label, sub string, cols ...lipgloss.Color) string {
		active := m.themeName == name
		focused := m.settingsCursor == idx
		status := m.theme.SubtleText.Render(sub)
		if active {
			status = lipgloss.NewStyle().Foreground(m.theme.Cyan).Bold(true).Render("● " + m.tr("set.active"))
		}
		line1 := renderCardTitle(idx+1, label, active, focused)
		line2 := swatch(cols...) + "   " + status
		return m.mark(fmt.Sprintf("modalrow:%d", idx), cardStyle(active, focused, themeCardW).Render(line1+"\n"+line2))
	}
	themeRow := lipgloss.JoinHorizontal(lipgloss.Top,
		renderThemeCard(0, "Catppuccin", "Catppuccin Mocha", "Mocha", "#89B4FA", "#A6E3A1", "#CBA6F7", "#F38BA8"),
		"  ",
		renderThemeCard(1, "Dracula", "Dracula", "Dark", "#BD93F9", "#50FA7B", "#FF79C6", "#FF5555"),
	)

	// Icon preset cards (3 side-by-side with live terminal icon preview).
	curIcons := ResolveIconSet(m.iconSet)
	triCardW := (innerW - 4) / 3
	renderIconCard := func(idx int, set, label string) string {
		active := curIcons == set
		focused := m.settingsCursor == idx
		dot := ""
		if active {
			dot = lipgloss.NewStyle().Foreground(m.theme.Cyan).Bold(true).Render("● ")
		}
		line1 := iconPreview(set)
		line2 := dot + renderCardTitle(idx+1, label, active, focused)
		return m.mark(fmt.Sprintf("modalrow:%d", idx), cardStyle(active, focused, triCardW).Render(line1+"\n"+line2))
	}
	iconsRow := lipgloss.JoinHorizontal(lipgloss.Top,
		renderIconCard(2, IconSetUnicode, "Unicode"),
		"  ",
		renderIconCard(3, IconSetEmoji, "Emoji"),
		"  ",
		renderIconCard(4, IconSetNerd, "Nerd Font"),
	)

	// Language flag cards (exact same flag style as Login screen).
	renderSettingsLangCard := func(idx int, code string) string {
		active := NormalizeLang(m.lang) == code
		focused := m.settingsCursor == idx
		codeSt, badge := m.theme.SubtleText, LangShort(code)
		if active {
			codeSt = lipgloss.NewStyle().Foreground(m.theme.Cyan).Bold(true)
			badge = "● " + badge
		}
		info := lipgloss.JoinVertical(lipgloss.Left,
			renderCardTitle(idx+1, LangLabel(code), active, focused),
			codeSt.Render(badge),
		)
		body := lipgloss.JoinHorizontal(lipgloss.Center, renderLangFlag(code), "  ", info)
		return m.mark(fmt.Sprintf("modalrow:%d", idx), cardStyle(active, focused, triCardW).Render(body))
	}
	langRow := lipgloss.JoinHorizontal(lipgloss.Top,
		renderSettingsLangCard(5, LangEN),
		"  ",
		renderSettingsLangCard(6, LangRU),
		"  ",
		renderSettingsLangCard(7, LangDE),
	)

	// Header row: title on left, subtle unobtrusive font-repair action on far right
	// (reachable via mouse click, arrow ↑ from Theme, or hotkey f/r/9).
	titleLeft := m.paneTitle(m.tr("set.title"))
	fixStyle := m.theme.SubtleText
	if m.settingsCursor == 8 {
		fixStyle = m.theme.SelectedPrefixStyle(m.theme.Cyan).Underline(true)
	}
	fixBtn := m.mark("modal:repair_font", fixStyle.Render("↻ "+m.tr("set.fix_font")))
	hdrGap := max(2, innerW-lipgloss.Width(titleLeft)-lipgloss.Width(fixBtn))
	headerLine := titleLeft + strings.Repeat(" ", hdrGap) + fixBtn

	lines := []string{headerLine}
	if m.bodyHeight() >= 23 {
		lines = append(lines, m.theme.Divider.Render(strings.Repeat("─", innerW)))
	}
	lines = append(lines,
		m.theme.SectionLabel.Render(m.tr("set.theme")),
		themeRow,
		m.theme.SectionLabel.Render(m.tr("set.icons")),
		iconsRow,
		m.theme.SectionLabel.Render(m.tr("set.lang")),
		langRow,
		m.theme.SubtleText.Render(truncateVisual(m.tr("set.hint"), innerW)),
	)

	vPad := 0
	if m.bodyHeight() >= 24 {
		vPad = 1
	}
	box := m.mark("modal:box", m.theme.ModalBox.Padding(vPad, 2).Width(modalW).Render(strings.Join(lines, "\n")))
	return lipgloss.Place(max(40, m.width), m.bodyHeight(), lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderNerdConfirmModal() string {
	modalW := min(64, max(50, m.width-10))
	innerW := max(42, modalW-6)

	btnStyle := func(selected, primary bool) lipgloss.Style {
		borderCol, fg := m.theme.Border, m.theme.Muted
		if selected {
			borderCol = m.theme.Cyan
			fg = m.theme.Text
			if primary {
				fg = m.theme.Green
			}
		}
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderCol).
			Foreground(fg).
			Bold(selected).
			Padding(0, 2)
	}

	yesBtn := m.mark("modal:nerd_yes", btnStyle(m.confirmNerdYes, true).Render("✓ "+m.tr("set.nerd_confirm_yes")))
	noBtn := m.mark("modal:nerd_no", btnStyle(!m.confirmNerdYes, false).Render("× "+m.tr("set.nerd_confirm_no")))
	btnRow := lipgloss.JoinHorizontal(lipgloss.Top, yesBtn, "   ", noBtn)
	centeredBtns := lipgloss.NewStyle().Width(innerW).Align(lipgloss.Center).Render(btnRow)

	lines := []string{
		m.paneTitle(m.tr("set.nerd_confirm_title")),
		m.theme.Divider.Render(strings.Repeat("─", innerW)),
		m.theme.RowNormal.Render(wrapText(m.tr("set.nerd_confirm_body"), innerW)),
		"",
		centeredBtns,
		"",
		m.theme.SubtleText.Render(truncateVisual(m.tr("set.nerd_confirm_hint"), innerW)),
	}
	box := m.mark("modal:box", m.theme.ModalBox.Padding(m.modalVPad(), 2).Width(modalW).Render(strings.Join(lines, "\n")))
	return lipgloss.Place(max(40, m.width), m.bodyHeight(), lipgloss.Center, lipgloss.Center, box)
}
