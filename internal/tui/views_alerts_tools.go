package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderNotificationsSubBar() string {
	unreadLbl := fmt.Sprintf("%s (%d)", m.tr("notif.unread"), m.unreadNotificationCount())
	allLbl := fmt.Sprintf("%s (%d)", m.tr("notif.all"), len(m.notifications))
	var btnUnread, btnAll string
	if m.notifUnreadOnly {
		btnUnread, btnAll = m.theme.PillActive.Render(unreadLbl), m.theme.PillInactive.Render(allLbl)
	} else {
		btnUnread, btnAll = m.theme.PillInactive.Render(unreadLbl), m.theme.PillActive.Render(allLbl)
	}
	pollTxt := m.tr("notif.auto_off")
	if m.autoPollNotifs {
		pollTxt = m.tr("notif.auto_on")
	}
	left := m.mark("notif:unread", btnUnread) + " " + m.mark("notif:all", btnAll)
	right := m.mark("notif:markall", m.theme.ActionChipPrimary.Render(m.tr("btn.mark_all"))) + " " + m.mark("notif:poll", m.theme.ActionChip.Render(pollTxt))
	return m.joinSubBar(left, right)
}

func (m Model) renderToolsSubBar() string {
	defs := []struct {
		sub   toolSubTab
		label string
	}{
		{toolSearch, m.tr("tools.users")},
		{toolDiagnostics, m.tr("tools.health")},
		{toolExport, m.tr("tools.export")},
	}
	pills := make([]string, 0, len(defs))
	for _, d := range defs {
		p := m.theme.PillInactive.Render(d.label)
		if d.sub == m.toolSub {
			p = m.theme.PillActive.Render("● " + d.label)
		}
		pills = append(pills, m.mark(fmt.Sprintf("toolsub:%d", int(d.sub)), p))
	}
	left := strings.Join(pills, " ")

	btnSettings := m.mark("tools:settings", m.theme.ActionChip.Render(m.tr("hdr.settings")+": "+m.themeName+" · "+IconSetShort(m.iconSet)+" ▾"))
	return m.joinSubBar(left, btnSettings)
}

func (m Model) renderNotificationsTab() string {
	items := m.filteredNotifications()
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	filterLbl := m.tr("notif.all")
	if m.notifUnreadOnly {
		filterLbl = m.tr("notif.unread")
	}
	listLines := []string{m.renderPaneHeader(fmt.Sprintf("%s · %s (%d)", m.trTab(tabNotifications), filterLbl, len(items)), m.notifCursor, len(items), leftW), ""}

	if len(items) == 0 {
		msg := m.tr("notif.empty_all")
		if m.notifUnreadOnly {
			msg = m.tr("notif.empty_unr")
		}
		listLines = append(listLines, m.theme.MutedText.Render(msg))
	} else {
		start, end := visibleWindow(m.notifCursor, len(items), max(3, bodyH-4))
		maxRowW := max(16, leftW-4)
		for i := start; i < end; i++ {
			n := items[i]
			ic, icCol := NotifIcon(n.Module, n.Read, m.theme, m.iconSet)
			ts := ""
			if !n.CreatedAt.IsZero() {
				ts = n.CreatedAt.Local().Format("02.01 15:04")
			}
			tsCol := fmt.Sprintf("%11s", ts)
			dot, dotCol := " ", m.theme.Subtle
			if !n.Read {
				dot, dotCol = "●", m.theme.TabColor(tabNotifications)
			}
			icW := lipgloss.Width(ic)
			titleCol := padRightVisual(n.Title, max(8, maxRowW-len(tsCol)-icW-6))

			var row string
			if i == m.notifCursor {
				lead := m.theme.SelectedPrefixStyle(dotCol).Render(dot+" ") +
					m.theme.SelectedPrefixStyle(icCol).Render(ic+" ")
				restW := max(10, maxRowW-icW-4)
				row = m.selectedAccentBar() + lead + m.theme.RowSelected.Width(restW).Render(truncateVisual(titleCol+" "+tsCol, restW))
			} else {
				style := m.theme.MutedText
				if !n.Read {
					style = m.theme.RowNormal.Bold(true)
				}
				row = fmt.Sprintf(" %s %s %s %s", lipgloss.NewStyle().Foreground(dotCol).Render(dot), lipgloss.NewStyle().Foreground(icCol).Render(ic), style.Render(titleCol), m.theme.SubtleText.Render(tsCol))
			}
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(listLines, "\n"))

	var rightB strings.Builder
	availW := max(20, rightW-4)
	if len(items) > 0 && m.notifCursor < len(items) {
		sel := items[m.notifCursor]
		ic, icCol := NotifIcon(sel.Module, sel.Read, m.theme, m.iconSet)
		statusPill, readState := m.theme.BadgeUnread.Render("● "+m.tr("notif.unread")), m.tr("notif.unread")
		if sel.Read {
			statusPill, readState = m.theme.ActionChip.Render(m.tr("notif.read")), m.tr("notif.read")
		}
		modName := nonEmptyOrDash(sel.Module)
		timeStr := "—"
		if !sel.CreatedAt.IsZero() {
			timeStr = sel.CreatedAt.Local().Format("Mon 02.01.2006 15:04")
		}
		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(icCol).Render(ic)
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, sel.Title, timeStr, []string{statusPill, m.theme.GroupChip.Render(modName)}, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n")
		rightB.WriteString(m.renderDetailActionBar(availW) + "\n\n")
		rightB.WriteString(m.renderStatPair(m.tr("notif.module"), modName, m.tr("notif.status"), readState, m.theme.TabColor(tabNotifications), m.theme.BrandBlue, availW) + "\n\n")
		if sel.Message != "" {
			rightB.WriteString(m.theme.SectionLabel.Render(m.tr("notif.message")) + "\n" + wrapText(sel.Message, max(20, availW-2)) + "\n\n")
		}
		if sel.URL != "" {
			rightB.WriteString(m.theme.SectionLabel.Render(m.tr("notif.link")) + "  " + m.theme.MutedText.Render(truncateVisual(ResolveIServURL(m.client.BaseURL(), sel.URL), max(16, availW-10))))
		}
	} else {
		rightB.WriteString(m.paneTitle(m.tr("notif.details")) + "\n\n" + m.theme.MutedText.Render(m.tr("notif.select")))
	}
	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) renderToolsTab() string {
	switch m.toolSub {
	case toolDiagnostics:
		return m.renderDiagnosticsTool()
	case toolExport:
		return m.renderExportTool()
	default:
		return m.renderUserSearchTool()
	}
}

func (m Model) renderUserSearchTool() string {
	leftW, rightW, bodyH, stacked := m.splitDimensions()

	in := m.userSearchInput
	in.Width = max(16, leftW-10)
	borderCol, promptHint := m.theme.Border, m.tr("tools.dir_hint1")
	if m.userSearchFocused {
		borderCol, promptHint = m.theme.BrandBlue, m.tr("tools.dir_hint2")
	}
	searchBox := m.mark("tools:user_search", lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(borderCol).Width(max(20, leftW-6)).Padding(0, 1).Render(in.View()))

	listLines := []string{
		m.renderPaneHeader(fmt.Sprintf("%s (%d)", m.tr("tools.dir_title"), len(m.userResults)), m.userCursor, len(m.userResults), leftW),
		searchBox,
		m.theme.SubtleText.Render(truncateVisual(promptHint, leftW-6)),
	}
	uGlyph, uCol := SemanticIcon("user", m.theme, m.iconSet)
	if len(m.userResults) == 0 {
		listLines = append(listLines, m.theme.MutedText.Render(m.tr("tools.dir_empty")))
	} else {
		start, end := visibleWindow(m.userCursor, len(m.userResults), max(3, bodyH-7))
		maxRowW := max(14, leftW-4)
		for i := start; i < end; i++ {
			u := m.userResults[i]
			row := m.formatExplorerRow(uGlyph, uCol, firstNonEmpty(u.FullName, u.Account), firstNonEmpty(u.Department, "@"+u.Account, u.Email), maxRowW, i == m.userCursor, true)
			listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
		}
	}
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(listLines, "\n"))

	var rightB strings.Builder
	availW := max(20, rightW-4)
	if len(m.userResults) > 0 && m.userCursor < len(m.userResults) {
		u := m.userResults[m.userCursor]
		pills := []string{m.theme.BadgeTag.Render("@" + nonEmptyOrDash(u.Account))}
		if u.Role != "" {
			pills = append(pills, m.theme.GroupChip.Render(u.Role))
		}
		if u.Department != "" {
			pills = append(pills, m.theme.ActionChipPrimary.Render(u.Department))
		}
		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(m.theme.BrandBlue).Bold(true).Render(initialsFromName(u.FullName, u.Account))
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, firstNonEmpty(u.FullName, u.Account), nonEmptyOrDash(u.Email), pills, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n")
		rightB.WriteString(m.renderDetailActionBar(availW) + "\n\n")
		rightB.WriteString(m.renderStatPair("Email", nonEmptyOrDash(u.Email), m.tr("usr.class_dept"), nonEmptyOrDash(u.Department), m.theme.BrandBlue, m.theme.Cyan, availW) + "\n")
		rightB.WriteString(m.renderStatPair(m.tr("usr.role"), nonEmptyOrDash(u.Role), m.tr("usr.account"), "@"+nonEmptyOrDash(u.Account), m.theme.Text, m.theme.Muted, availW) + "\n\n")
		if u.AvatarURL != "" {
			rightB.WriteString(m.theme.SectionLabel.Render(m.tr("usr.avatar")) + "  " + m.theme.MutedText.Render(truncateVisual(u.AvatarURL, max(16, availW-10))) + "\n")
		}
		if len(u.Groups) > 0 {
			rightB.WriteString(m.paneTitle(m.trTab(tabGroups)) + "\n")
			chips := make([]string, 0, len(u.Groups))
			for _, g := range u.Groups {
				chips = append(chips, m.theme.GroupChip.Render(g))
			}
			rightB.WriteString(m.wrapStyledChips(chips, max(20, availW-2)) + "\n\n")
		}
		rightB.WriteString(m.theme.SubtleText.Render(truncateVisual(m.tr("usr.actions_ht"), availW)))
	} else {
		rightB.WriteString(m.paneTitle(m.tr("tools.dir_details")) + "\n\n" + m.theme.MutedText.Render(m.tr("tools.dir_about")))
	}
	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) renderDiagnosticsTool() string {
	w, h := max(30, m.width-2), m.bodyHeight()
	lines := []string{
		m.paneTitle(m.tr("tools.diag_title")) + "  " + m.theme.MutedText.Render(m.tr("tools.diag_hint")),
		m.theme.Divider.Render(strings.Repeat("─", max(20, w-6))),
		"",
	}
	if len(m.diagResults) == 0 {
		lines = append(lines, m.theme.MutedText.Render(m.tr("tools.diag_run")))
	} else {
		for _, r := range m.diagResults {
			modIc, modCol := SemanticIcon(r.Icon, m.theme, m.iconSet)
			statusGlyph, statusCol := "✓", m.theme.Green
			switch r.Status {
			case "Empty":
				statusGlyph, statusCol = "○", m.theme.Muted
			case "Error":
				statusGlyph, statusCol = "×", m.theme.Red
			}
			ms := int(r.Latency.Milliseconds())
			barUnits := min(14, max(1, ms/40))
			bar := lipgloss.NewStyle().Foreground(m.theme.BrandBlue).Render(strings.Repeat("█", barUnits)) +
				lipgloss.NewStyle().Foreground(m.theme.Border).Render(strings.Repeat("░", 14-barUnits))
			lines = append(lines, fmt.Sprintf(" %s %-15s  %s %-5s  %4dms  %s  %s",
				lipgloss.NewStyle().Foreground(modCol).Render(modIc), r.Module,
				lipgloss.NewStyle().Foreground(statusCol).Bold(true).Render(statusGlyph),
				lipgloss.NewStyle().Foreground(statusCol).Bold(true).Render(r.Status),
				ms, bar, m.theme.MutedText.Render(truncateVisual(r.Detail, max(16, w-58))),
			))
		}
	}
	return m.renderPane(true, w, h, strings.Join(lines, "\n"))
}

func (m Model) renderExportTool() string {
	leftW, rightW, bodyH, stacked := m.splitDimensions()
	opts := m.exportPresets()

	listLines := make([]string, 0, 2+len(opts))
	listLines = append(listLines, m.renderPaneHeader(m.tr("tools.exp_title"), m.exportCursor, len(opts), leftW), "")
	maxRowW := max(14, leftW-4)
	counts := []int{len(m.events), len(m.events), len(m.emails), len(m.groups), len(m.tasks), len(m.userResults)}
	for i, o := range opts {
		glyph, col := SemanticIcon(o.kind, m.theme, m.iconSet)
		row := m.formatExplorerRow(glyph, col, o.label, fmt.Sprintf(m.tr("tools.exp_items"), counts[i]), maxRowW, i == m.exportCursor, i == m.exportCursor)
		listLines = append(listLines, m.mark(fmt.Sprintf("listrow:%d", i), row))
	}
	leftPane := m.renderPane(true, leftW, bodyH, strings.Join(listLines, "\n"))

	var rightB strings.Builder
	availW := max(20, rightW-4)
	if m.exportCursor >= 0 && m.exportCursor < len(opts) {
		sel := opts[m.exportCursor]
		glyph, col := SemanticIcon(sel.kind, m.theme, m.iconSet)
		pills := []string{
			m.theme.BadgeTag.Render(fmt.Sprintf(m.tr("tools.exp_ready"), counts[m.exportCursor])),
			m.mark("tools:export_run", m.theme.ActionChipPrimary.Render(m.tr("tools.exp_btn"))),
		}
		tileGlyph := lipgloss.NewStyle().Background(m.theme.TileBg).Foreground(col).Render(glyph)
		rightB.WriteString(m.renderExplorerHero(tileGlyph, m.theme.TileBg, sel.label, fmt.Sprintf(m.tr("tools.exp_saves_to"), m.exportsDir), pills, rightW) + "\n")
		rightB.WriteString(m.theme.Divider.Render(strings.Repeat("─", max(16, rightW-6))) + "\n\n")
		rightB.WriteString(m.theme.SectionLabel.Render(m.tr("tools.exp_about")) + "\n" + wrapText(sel.desc, max(20, availW-2)) + "\n\n")
		rightB.WriteString(m.theme.MutedText.Render(m.tr("tools.exp_tip")))
	}
	rightPane := m.renderPane(false, rightW, bodyH, rightB.String())
	if stacked {
		return leftPane
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}
