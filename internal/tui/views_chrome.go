package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/charmbracelet/lipgloss"
)

type detailActionDef struct{ id, txt string }

func (m Model) renderTooSmallView() string {
	title := lipgloss.NewStyle().Foreground(m.theme.Red).Bold(true).Render("✕ " + m.tr("term.too_small"))
	dims := m.theme.RowNormal.Render(fmt.Sprintf(m.tr("term.size_info"), m.width, m.height, MinTermWidth, MinTermHeight))
	hint := m.theme.MutedText.Render(m.tr("term.resize_hint"))

	w, h := max(1, m.width), max(1, m.height)
	if w < 30 || h < 8 {
		msg := fmt.Sprintf("%s\n%dx%d (min %dx%d)", m.tr("term.too_small"), m.width, m.height, MinTermWidth, MinTermHeight)
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, msg)
	}
	boxW := min(62, max(28, w-4))
	innerW := max(20, boxW-6)
	center := lipgloss.NewStyle().Width(innerW).Align(lipgloss.Center)
	inner := lipgloss.JoinVertical(lipgloss.Center, center.Render(title), "", center.Render(dims), center.Render(hint))
	box := m.theme.HelpBox.Width(boxW).Render(inner)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderDashboard() string {
	parts := []string{m.renderHeader(), m.renderTabBar()}
	if sub := m.renderSubBar(); sub != "" {
		parts = append(parts, sub)
	}
	if m.toastText != "" {
		msg := truncateVisual(m.toastText, max(16, m.width-6))
		if m.toastIsErr {
			parts = append(parts, m.theme.ToastError.Width(max(20, m.width-2)).Inline(true).Render("✕ "+msg))
		} else {
			parts = append(parts, m.theme.ToastSuccess.Width(max(20, m.width-2)).Inline(true).Render("✓ "+msg))
		}
	}
	if m.searching {
		parts = append(parts, m.theme.SearchBar.Width(max(20, m.width-2)).Render(m.searchInput.View()))
	} else if m.searchQuery != "" {
		parts = append(parts, m.theme.MutedText.Render(truncateVisual(fmt.Sprintf("  / Filter: %q  (/ edit · Esc clear)", m.searchQuery), max(20, m.width-2))))
	}

	var body string
	switch {
	case m.showHelp:
		body = m.renderHelpModal()
	case m.showSettings:
		body = m.renderSettingsModal()
	case m.showSpotlight:
		body = m.renderSpotlightModal()
	case m.showActionMenu:
		body = m.renderActionMenuModal()
	case m.showFolderPicker:
		body = m.renderFolderPickerModal()
	case m.showCalSourcePicker:
		body = m.renderCalSourcePickerModal()
	default:
		switch m.activeTab {
		case tabProfile:
			body = m.renderProfileTab()
		case tabEmail:
			body = m.renderEmailTab()
		case tabGroups:
			body = m.renderGroupsTab()
		case tabFiles:
			body = m.renderFilesTab()
		case tabCalendar:
			body = m.renderCalendarTab()
		case tabTasks:
			body = m.renderTasksTab()
		case tabNotifications:
			body = m.renderNotificationsTab()
		case tabTools:
			body = m.renderToolsTab()
		default:
		}
	}
	parts = append(parts, body, m.renderFooter())
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m Model) renderHeader() string {
	availW := max(20, m.width-2) // HeaderBar has Padding(0, 1)
	miniLogo := lipgloss.NewStyle().Background(m.theme.BrandBlue).Foreground(m.theme.Surface).Bold(true).Padding(0, 1).Render("i")
	left := miniLogo + " " + m.theme.BrandBadge.Render("IServ CLI") + " " + m.theme.VersionPill.Render(displayVersion())

	settingsChip := m.mark("open:settings", m.theme.ActionChip.Render(m.tr("hdr.settings")))
	if m.loadingCount > 0 {
		syncPart := "  " + lipgloss.NewStyle().Foreground(m.theme.Cyan).Render(m.spinner.View()+" "+m.tr("hdr.syncing"))
		if lipgloss.Width(left)+lipgloss.Width(syncPart)+lipgloss.Width(settingsChip)+4 <= availW {
			left += syncPart
		}
	}

	leftW := lipgloss.Width(left)
	rem := max(0, availW-leftW-2) // reserve at least 2 spaces between left and right

	var rightParts []string
	usedRight := lipgloss.Width(settingsChip)
	tryAdd := func(part string) {
		pw := lipgloss.Width(part)
		if usedRight+1+pw > rem {
			return
		}
		rightParts = append(rightParts, part)
		usedRight += 1 + pw
	}

	unread := m.unreadNotificationCount()
	alertChip := m.theme.ActionChip.Render(fmt.Sprintf("%s 0", m.tr("hdr.alerts")))
	if unread > 0 {
		alertChip = m.theme.ActionChipPrimary.Render(fmt.Sprintf("%s %d", m.tr("hdr.alerts"), unread))
	}
	tryAdd(m.mark("open:alerts", alertChip))
	if m.width >= 108 {
		tryAdd(m.mark("open:spotlight", m.theme.ActionChip.Render("Ctrl+K")))
	}
	tryAdd(m.theme.MutedText.Render(time.Now().Local().Format("15:04")))

	actionsChip := ""
	if m.width >= 114 {
		cand := m.mark("open:actions", m.theme.ActionChip.Render(m.tr("hdr.actions")))
		if usedRight+1+lipgloss.Width(cand)+12 <= rem {
			actionsChip = cand
			usedRight += 1 + lipgloss.Width(cand)
		}
	}
	if maxUser := rem - usedRight - 1; maxUser >= 10 {
		userBadge := m.theme.UserBadge.Render(truncateVisual(fmt.Sprintf("%s@%s", m.username(), m.domain()), maxUser))
		rightParts = append(rightParts, userBadge)
	}
	rightParts = append(rightParts, settingsChip)
	if actionsChip != "" {
		rightParts = append(rightParts, actionsChip)
	}

	right := strings.Join(rightParts, " ")
	gap := max(1, availW-leftW-lipgloss.Width(right))
	row := m.theme.HeaderBar.Width(max(20, m.width)).Render(left + strings.Repeat(" ", gap) + right)
	divider := m.theme.Divider.Render(strings.Repeat("─", max(20, m.width)))
	return lipgloss.JoinVertical(lipgloss.Left, row, divider)
}

func (m Model) renderTabBar() string {
	calLabel := m.trTab(tabCalendar)
	if len(m.events) > 0 {
		if filtered := len(m.filteredEvents()); filtered != len(m.events) {
			calLabel += fmt.Sprintf(" %d/%d", filtered, len(m.events))
		} else {
			calLabel += countSuffix(len(m.events))
		}
	}
	alertLabel := m.trTab(tabNotifications)
	if unread := m.unreadNotificationCount(); unread > 0 {
		alertLabel = fmt.Sprintf("%s (%d)", alertLabel, unread)
	} else if len(m.notifications) > 0 {
		alertLabel = fmt.Sprintf("%s (%d)", alertLabel, len(m.notifications))
	}

	fullLabels := [tabCount]string{
		tabProfile:       m.trTab(tabProfile),
		tabEmail:         m.trTab(tabEmail) + countSuffix(len(m.emails)),
		tabGroups:        m.trTab(tabGroups) + countSuffix(len(m.groups)),
		tabFiles:         m.trTab(tabFiles),
		tabCalendar:      calLabel,
		tabTasks:         m.trTab(tabTasks) + countSuffix(len(m.tasks)),
		tabNotifications: alertLabel,
		tabTools:         m.trTab(tabTools),
	}
	shortLabels := [tabCount]string{
		tabProfile:       m.trTab(tabProfile),
		tabEmail:         m.trTab(tabEmail),
		tabGroups:        m.trTab(tabGroups),
		tabFiles:         m.trTab(tabFiles),
		tabCalendar:      m.trTab(tabCalendar),
		tabTasks:         m.trTab(tabTasks),
		tabNotifications: m.trTab(tabNotifications),
		tabTools:         m.trTab(tabTools),
	}

	availW := max(20, m.width-2) // TabBar has Padding(0, 1)
	buildPills := func(lbls [tabCount]string, withNums, compactPad bool) ([]string, int) {
		pills := make([]string, tabCount)
		totalW := 0
		for i := range tabCount {
			tab := i
			glyph := TabIconGlyph(tab, m.iconSet)
			col := m.theme.TabColor(tab)
			txt := lbls[i]
			if withNums {
				txt = fmt.Sprintf("%d %s", i+1, txt)
			}
			padH := 1
			if compactPad && tab != m.activeTab {
				padH = 0
			}
			var pill string
			if tab == m.activeTab {
				st := lipgloss.NewStyle().Foreground(col).Bold(true).Padding(0, padH)
				if m.theme.Name != "Catppuccin" {
					st = st.Background(m.theme.PillFill)
				}
				pill = st.Render(glyph + " " + txt)
			} else {
				pill = lipgloss.NewStyle().Padding(0, padH).Render(lipgloss.NewStyle().Foreground(col).Render(glyph) + " " + m.theme.MutedText.Render(txt))
			}
			pills[i] = pill
			if i > 0 {
				totalW++
			}
			totalW += lipgloss.Width(pill)
		}
		return pills, totalW
	}

	pills, totalW := buildPills(fullLabels, m.width >= 126, false)
	if totalW > availW {
		pills, totalW = buildPills(fullLabels, false, false)
	}
	if totalW > availW {
		pills, totalW = buildPills(shortLabels, false, false)
	}
	if totalW > availW {
		pills, totalW = buildPills(shortLabels, false, true)
	}

	// If all 8 fit, render all 8; otherwise expand a window centered on activeTab so it never wraps.
	start, end := 0, int(tabCount)
	if totalW > availW {
		act := int(m.activeTab)
		start, end = act, act+1
		curW := lipgloss.Width(pills[act])
		for {
			expanded := false
			if start > 0 {
				pw := lipgloss.Width(pills[start-1]) + 1
				if curW+pw <= availW {
					start--
					curW += pw
					expanded = true
				}
			}
			if end < int(tabCount) {
				pw := lipgloss.Width(pills[end]) + 1
				if curW+pw <= availW {
					end++
					curW += pw
					expanded = true
				}
			}
			if !expanded {
				break
			}
		}
	}

	rendered := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		rendered = append(rendered, m.mark(fmt.Sprintf("tab:%d", i), pills[i]))
	}
	return m.theme.TabBar.Render(strings.Join(rendered, " "))
}

func (m Model) renderSubBar() string {
	switch m.activeTab {
	case tabEmail:
		return m.renderEmailSubBar()
	case tabGroups:
		return m.renderGroupsSubBar()
	case tabFiles:
		return m.renderFilesSubBar()
	case tabCalendar:
		return m.renderCalendarSubBar()
	case tabTasks:
		return m.renderTasksSubBar()
	case tabNotifications:
		return m.renderNotificationsSubBar()
	case tabTools:
		return m.renderToolsSubBar()
	default:
		return ""
	}
}

func (m Model) joinSubBar(left, right string) string {
	w := max(20, m.width)
	innerW := max(18, w-2) // SubBar has Padding(0, 1)
	if right == "" || lipgloss.Width(left)+lipgloss.Width(right)+2 > innerW {
		return m.theme.SubBar.Width(w).Render(left)
	}
	gap := max(2, innerW-lipgloss.Width(left)-lipgloss.Width(right))
	return m.theme.SubBar.Width(w).Render(left + strings.Repeat(" ", gap) + right)
}

func (m Model) renderEmailSubBar() string {
	pickerBtn := m.mark("mail:picker", m.theme.ActionChip.Render(m.tr("mail.folders_btn")))
	right := pickerBtn
	if m.width >= 96 {
		right += "  " + m.theme.SubtleText.Render(m.tr("mail.step_hint"))
	}
	if len(m.folders) == 0 {
		return m.joinSubBar(m.theme.MutedText.Render(m.tr("mail.loading_folders")), right)
	}

	pills := make([]string, len(m.folders))
	for i, f := range m.folders {
		name := truncateVisual(firstNonEmpty(f.Name, f.Path), 24)
		label := name
		switch {
		case f.UnreadCount > 0:
			label = fmt.Sprintf("%s (%d)", name, f.UnreadCount)
		case f.TotalCount > 0:
			label = fmt.Sprintf("%s (%d)", name, f.TotalCount)
		}
		if i == m.folderIdx {
			pills[i] = m.theme.PillActive.Render("● " + label)
		} else {
			pills[i] = m.theme.PillInactive.Render(label)
		}
	}

	avail := max(16, m.width-lipgloss.Width(right)-6)
	start, end := m.folderIdx, m.folderIdx+1
	curW := lipgloss.Width(pills[m.folderIdx])
	for {
		expanded := false
		if start > 0 {
			w := lipgloss.Width(pills[start-1]) + 1
			extra := 0
			if start-1 > 0 {
				extra += 2
			}
			if end < len(pills) {
				extra += 2
			}
			if curW+w+extra <= avail {
				start--
				curW += w
				expanded = true
			}
		}
		if end < len(pills) {
			w := lipgloss.Width(pills[end]) + 1
			extra := 0
			if start > 0 {
				extra += 2
			}
			if end+1 < len(pills) {
				extra += 2
			}
			if curW+w+extra <= avail {
				end++
				curW += w
				expanded = true
			}
		}
		if !expanded {
			break
		}
	}

	var leftParts []string
	if start > 0 {
		leftParts = append(leftParts, m.mark("folder:prev", m.theme.MutedText.Render("◀")))
	}
	for i := start; i < end; i++ {
		leftParts = append(leftParts, m.mark(fmt.Sprintf("folder:%d", i), pills[i]))
	}
	if end < len(pills) {
		leftParts = append(leftParts, m.mark("folder:next", m.theme.MutedText.Render("▶")))
	}
	return m.joinSubBar(strings.Join(leftParts, " "), right)
}

func (m Model) renderGroupsSubBar() string {
	items := m.filteredGroups()
	pinLabel := m.tr("btn.pin")
	if len(items) > 0 && m.groupCursor < len(items) {
		fp := items[m.groupCursor].FilesPath
		if fp == "" {
			fp = "/Groups/" + items[m.groupCursor].Name
		}
		if m.isBookmarked("group", fp) {
			pinLabel = m.tr("btn.pinned")
		}
	}
	right := strings.Join([]string{
		m.mark("groups:files", m.theme.ActionChipPrimary.Render(m.tr("btn.files"))),
		m.mark("groups:bookmark", m.theme.ActionChip.Render(pinLabel)),
		m.mark("groups:browser", m.theme.ActionChip.Render(m.tr("btn.browser"))),
		m.mark("groups:members", m.theme.ActionChip.Render(m.tr("btn.members"))),
	}, " ")
	crumb := fmt.Sprintf("%s (%d)", m.tr("grp.all"), len(items))
	left := lipgloss.NewStyle().Foreground(m.theme.TabColor(tabGroups)).Bold(true).Render(truncateVisual(crumb, max(12, m.width-lipgloss.Width(right)-6)))
	return m.joinSubBar(left, right)
}

func (m Model) renderFilesSubBar() string {
	pinLabel := m.tr("btn.pin")
	targetBM := m.filePath
	if items := m.filteredFiles(); len(items) > 0 && m.fileCursor < len(items) {
		targetBM = items[m.fileCursor].Path
	}
	if m.isBookmarked("files", targetBM) {
		pinLabel = m.tr("btn.pinned")
	}
	right := strings.Join([]string{
		m.mark("file:bookmark", m.theme.ActionChip.Render(pinLabel)),
		m.mark("file:browser", m.theme.ActionChipPrimary.Render(m.tr("btn.browser"))),
		m.mark("file:download", m.theme.ActionChip.Render(m.tr("btn.download"))),
	}, " ")

	maxCrumbW := max(14, m.width-lipgloss.Width(right)-6)
	accent := lipgloss.NewStyle().Foreground(m.theme.TabColor(tabFiles)).Bold(true)
	rootChip := m.mark("crumb:/", accent.Render(m.tr("files.root")))
	usedW := lipgloss.Width(rootChip)
	leftParts := []string{rootChip}

	if trimmed := strings.Trim(m.filePath, "/"); trimmed != "" {
		var acc strings.Builder
		for seg := range strings.SplitSeq(trimmed, "/") {
			acc.WriteByte('/')
			acc.WriteString(seg)
			sep := m.theme.SubtleText.Render(" › ")
			segChip := m.mark("crumb:"+acc.String(), accent.Render(truncateVisual(seg, 18)))
			sw := lipgloss.Width(sep) + lipgloss.Width(segChip)
			if usedW+sw > maxCrumbW {
				break
			}
			usedW += sw
			leftParts = append(leftParts, sep+segChip)
		}
	}
	return m.joinSubBar(strings.Join(leftParts, ""), right)
}

func (m Model) renderTasksSubBar() string {
	defs := []struct {
		status    iserv.TaskStatus
		id, label string
	}{
		{iserv.TaskStatusCurrent, "taskstatus:current", m.tr("task.current")},
		{iserv.TaskStatusPast, "taskstatus:past", m.tr("task.past")},
		{iserv.TaskStatusAll, "taskstatus:all", m.tr("task.all")},
	}
	pills := make([]string, 0, len(defs))
	for _, d := range defs {
		p := m.theme.PillInactive.Render(d.label)
		if d.status == m.taskStatus {
			p = m.theme.PillActive.Render("✓ " + d.label)
		}
		pills = append(pills, m.mark(d.id, p))
	}
	right := m.mark("task:browser", m.theme.ActionChipPrimary.Render(m.tr("btn.browser")))
	if m.width >= 96 {
		right += "  " + m.theme.SubtleText.Render(m.tr("task.sub_hint"))
	}
	return m.joinSubBar(strings.Join(pills, " "), right)
}

func (m Model) detailActionDefs() []detailActionDef {
	switch m.activeTab {
	case tabGroups:
		if len(m.filteredGroups()) > 0 {
			return []detailActionDef{
				{"groups:files", m.tr("btn.browse_files")},
				{"groups:browser", m.tr("btn.open_browser")},
				{"groups:bookmark", m.tr("btn.pin")},
				{"groups:members", m.tr("btn.members")},
			}
		}
	case tabFiles:
		if items := m.filteredFiles(); len(items) > 0 && m.fileCursor < len(items) {
			sel := items[m.fileCursor]
			if sel.IsDir {
				return []detailActionDef{
					{"file:open", m.tr("btn.open_here")},
					{"file:browser", m.tr("btn.open_browser")},
					{"file:bookmark", m.tr("btn.pin")},
				}
			}
			openLbl := m.tr("btn.open_browser")
			if IsLinkShortcutFile(sel.Name) {
				openLbl = m.tr("btn.open_link")
			}
			return []detailActionDef{
				{"file:browser", openLbl},
				{"file:download", m.tr("btn.download")},
				{"copy:current", m.tr("btn.copy_url")},
			}
		}
		return []detailActionDef{{"file:browser", m.tr("btn.open_folder")}}
	case tabTasks:
		return []detailActionDef{
			{"task:browser", m.tr("btn.open_task")},
			{"copy:current", m.tr("btn.copy_url")},
			{"open:actions", m.tr("btn.actions")},
		}
	case tabNotifications:
		if len(m.filteredNotifications()) > 0 {
			return []detailActionDef{
				{"notif:mark", m.tr("btn.mark_read")},
				{"notif:browser", m.tr("btn.open_link")},
				{"copy:current", m.tr("btn.copy")},
			}
		}
	case tabTools:
		if m.toolSub == toolSearch && len(m.userResults) > 0 && m.userCursor < len(m.userResults) {
			return []detailActionDef{
				{"copy:current", m.tr("usr.copy_email")},
				{"tools:user_copy_all", m.tr("usr.copy_info")},
			}
		}
	default:
	}
	return nil
}

func (m Model) renderDetailActionBar(maxW int) string {
	defs := m.detailActionDefs()
	buttons := make([]string, 0, len(defs))
	usedW := 0
	for i, d := range defs {
		st := m.theme.ActionChip
		if i == 0 {
			st = m.theme.ActionChipPrimary
		}
		btn := m.mark("detail:"+d.id, st.Render(d.txt))
		bw := lipgloss.Width(btn)
		if i > 0 && maxW > 0 && usedW+2+bw > maxW {
			break
		}
		if i > 0 {
			usedW += 2
		}
		usedW += bw
		buttons = append(buttons, btn)
	}
	return strings.Join(buttons, "  ")
}

const (
	githubRepoURL   = "https://github.com/IServify/iserv-cli"
	githubShortText = "github.com/IServify/iserv-cli ↗"
	githubMiniText  = "GitHub ↗"
)

func osc8Link(url, text string) string {
	return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}

func renderGitHubLink(theme Theme, width int) string {
	label := githubShortText
	if width > 0 && width < 90 {
		label = githubMiniText
	}
	st := lipgloss.NewStyle().Foreground(theme.BrandBlue).Underline(true)
	return osc8Link(githubRepoURL, st.Render(label))
}

func (m Model) renderFooter() string {
	var pairs [][2]string
	switch m.activeTab {
	case tabGroups:
		pairs = [][2]string{{"Click/Tab", m.tr("ft.tabs")}, {"↑↓", m.tr("ft.move")}, {"Enter", m.tr("ft.files")}, {"o", m.tr("btn.browser")}, {"b", m.tr("ft.pin")}, {"y", m.tr("ft.copy")}, {"Ctrl+K", m.tr("ft.search")}, {"Space", m.tr("ft.actions")}}
	case tabFiles:
		pairs = [][2]string{{"Click/Tab", m.tr("ft.tabs")}, {"↑↓", m.tr("ft.move")}, {"Enter", m.tr("ft.open")}, {"Backspace", m.tr("ft.up")}, {"Alt+←/→", m.tr("ft.hist")}, {"d", m.tr("ft.save")}, {"b", m.tr("ft.pin")}, {"Space", m.tr("ft.actions")}}
	case tabCalendar:
		if m.calGridMode {
			pairs = [][2]string{{"↑↓←→", m.tr("ft.move")}, {"/", m.tr("ft.filter")}, {"c/e/0", m.tr("cal.source_short")}, {"v", m.tr("ft.list_view")}, {"t", m.tr("cal.today")}, {"Space", m.tr("ft.actions")}, {"q", m.tr("ft.quit")}}
		} else {
			pairs = [][2]string{{"/", m.tr("ft.filter")}, {"a/u/w/m/p", m.tr("ft.filter")}, {"c/s/e/0", m.tr("cal.source_short")}, {"v", m.tr("ft.grid_view")}, {"y", m.tr("ft.copy")}, {"Space", m.tr("ft.actions")}}
		}
	case tabTasks:
		pairs = [][2]string{{"Click/Tab", m.tr("ft.tabs")}, {"↑↓", m.tr("ft.move")}, {"←→", m.tr("ft.status")}, {"Enter", m.tr("ft.detail")}, {"y", m.tr("ft.copy")}, {"Space", m.tr("ft.actions")}, {"Ctrl+K", m.tr("ft.search")}}
	case tabNotifications:
		pairs = [][2]string{{"↑↓", m.tr("ft.move")}, {"m/Enter", m.tr("ft.mark_read")}, {"M", m.tr("ft.mark_all")}, {"←→", m.tr("ft.filter")}, {"o", m.tr("ft.open")}, {"Space", m.tr("ft.actions")}}
	case tabTools:
		pairs = [][2]string{{"←→", m.tr("ft.switch_tl")}, {"/", m.tr("ft.focus_srch")}, {"Enter", m.tr("ft.run")}, {",", m.tr("ft.settings")}, {"Ctrl+K", m.tr("ft.spotlight")}, {"Space", m.tr("ft.actions")}}
	default:
		pairs = [][2]string{{"Click/Tab", m.tr("ft.tabs")}, {"Ctrl+K", m.tr("ft.spotlight")}, {",", m.tr("ft.settings")}}
		if len(m.bookmarks) > 0 {
			pairs = append(pairs, [2]string{"Enter", m.tr("ft.open_pin")}, [2]string{"←→", m.tr("ft.select")})
		}
		pairs = append(pairs, [2]string{"y", m.tr("ft.copy")}, [2]string{"Space", m.tr("ft.actions")}, [2]string{"?", m.tr("ft.help")}, [2]string{"q", m.tr("ft.quit")})
	}

	gh := m.mark("open:github", renderGitHubLink(m.theme, m.width))
	ghW := lipgloss.Width(gh)
	innerW := max(20, m.width-2)
	maxLeftW := max(0, innerW-ghW-2)
	sep := m.theme.SubtleText.Render(" · ")

	line := ""
	for _, p := range pairs {
		item := m.theme.KeyBadge.Render(p[0]) + " " + m.theme.SubtleText.Render(p[1])
		cand := item
		if line != "" {
			cand = line + sep + item
		}
		if lipgloss.Width(cand) > maxLeftW {
			break
		}
		line = cand
	}

	gap := max(2, innerW-lipgloss.Width(line)-ghW)
	if line == "" {
		gap = max(0, innerW-ghW)
	}
	return m.theme.FooterBar.Width(max(20, m.width)).Inline(true).Render(line + strings.Repeat(" ", gap) + gh)
}

func (m Model) renderExplorerHero(tileText string, tileBg lipgloss.Color, title, subtitle string, pills []string, paneW int) string {
	tileStyle := m.theme.HeroTile(tileBg)
	if lipgloss.Width(tileText) == 1 {
		// 1-cell Nerd/Unicode glyphs need 3-cell side padding (7x3 = square) and no synthetic bold shift.
		tileStyle = lipgloss.NewStyle().Background(tileBg).Foreground(m.theme.TileFg).Padding(1, 3)
	}
	tile := tileStyle.Render(tileText)
	metaW := max(12, paneW-lipgloss.Width(tile)-8)
	l1 := lipgloss.NewStyle().Foreground(m.theme.Text).Bold(true).Render(truncateVisual(nonEmptyOrDash(title), metaW))
	l2 := m.theme.MutedText.Render(truncateVisual(nonEmptyOrDash(subtitle), metaW))
	l3 := lipgloss.NewStyle().MaxWidth(metaW).Inline(true).Render(strings.Join(pills, " "))
	return lipgloss.JoinHorizontal(lipgloss.Center, tile, "  ", lipgloss.JoinVertical(lipgloss.Left, l1, l2, l3))
}

func (m Model) renderStatPair(label1, val1, label2, val2 string, col1, col2 lipgloss.Color, availW int) string {
	cardW := max(10, (availW-5)/2)
	innerW := max(6, cardW-4)
	card := func(lbl, val string, col lipgloss.Color) string {
		return m.theme.StatCard.Width(cardW).Render(
			m.theme.SubtleText.Render(truncateVisual(lbl, innerW)) + "\n" +
				lipgloss.NewStyle().Foreground(col).Bold(true).Render(truncateVisual(nonEmptyOrDash(val), innerW)),
		)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, card(label1, val1, col1), " ", card(label2, val2, col2))
}

func (m Model) wrapStyledChips(chips []string, maxW int) string {
	if len(chips) == 0 {
		return ""
	}
	var rows []string
	curRow, curW := "", 0
	for _, ch := range chips {
		cw := lipgloss.Width(ch)
		switch {
		case curW > 0 && curW+1+cw > maxW:
			rows = append(rows, curRow)
			curRow, curW = ch, cw
		case curRow != "":
			curRow += " " + ch
			curW += 1 + cw
		default:
			curRow, curW = ch, cw
		}
	}
	if curRow != "" {
		rows = append(rows, curRow)
	}
	return strings.Join(rows, "\n")
}

func (m Model) paneTitle(text string) string {
	return lipgloss.NewStyle().Foreground(m.theme.TabColor(m.activeTab)).Bold(true).Render(text)
}

func (m Model) selectedAccentBar() string {
	return lipgloss.NewStyle().Foreground(m.theme.TabColor(m.activeTab)).Bold(true).Render("▎")
}

func (m Model) renderPaneHeader(title string, cursor, total, paneW int) string {
	avail := max(12, paneW-4)
	if total <= 0 {
		return m.paneTitle(truncateVisual(title, avail))
	}
	counter := fmt.Sprintf("%d/%d", cursor+1, total)
	left := m.paneTitle(truncateVisual(title, max(8, avail-len(counter)-2)))
	right := m.theme.SubtleText.Render(counter)
	return left + strings.Repeat(" ", max(1, avail-lipgloss.Width(left)-lipgloss.Width(right))) + right
}

func (m Model) paneStyle(focused bool, width, height int) lipgloss.Style {
	st := m.theme.Pane
	if focused {
		st = st.BorderForeground(m.theme.TabColor(m.activeTab))
	}
	return st.Width(max(16, width-2)).Height(max(6, height-2))
}

// renderPane renders content inside a bordered pane strictly bounded to width × height
// so oversized content never overflows the viewport or shifts bubblezone coordinates.
func (m Model) renderPane(focused bool, width, height int, content string) string {
	innerW := max(12, width-4)
	innerH := max(4, height-2)
	clipped := lipgloss.NewStyle().Width(innerW).MaxHeight(innerH).Render(content)
	return m.paneStyle(focused, width, height).Render(clipped)
}

func (m Model) splitDimensions() (leftW, rightW, bodyH int, stacked bool) {
	bodyH = m.bodyHeight()
	if m.width < 92 {
		w := max(24, m.width-2)
		return w, w, bodyH, true
	}
	leftW = (m.width * 44) / 100
	return leftW, m.width - leftW, bodyH, false
}

func (m Model) bodyHeight() int { return max(8, m.height-(m.bodyTopY()+1)) }

func countSuffix(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(" (%d)", n)
}

func visibleWindow(cursor, total, visible int) (int, int) {
	if total <= visible {
		return 0, total
	}
	start := max(0, cursor-visible/2)
	end := start + visible
	if end > total {
		end = total
		start = max(0, end-visible)
	}
	return start, end
}

func nonEmptyOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func truncate(s string, maxLen int) string { return truncateVisual(s, maxLen) }
