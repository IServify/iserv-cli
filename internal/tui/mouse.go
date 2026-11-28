package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Button == tea.MouseButtonWheelUp {
		return m.handleWheel(-1, msg.X)
	}
	if msg.Button == tea.MouseButtonWheelDown {
		return m.handleWheel(1, msg.X)
	}
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return m, nil
	}
	if m.showHelp {
		m.showHelp = false
		return m, nil
	}

	if handled, model, cmd := m.handleModalMouse(msg); handled {
		return model, cmd
	}

	// Global chrome, sub-bar & detail action chips (detail buttons use "detail:" prefix to prevent zone ID collisions).
	staticIDs := []string{
		"open:github", "open:alerts", "open:spotlight", "open:settings", "profile:settings", "tools:settings", "open:actions",
		"open:theme", "open:icons", "open:install_font", "open:lang", "copy:current",
		"mail:picker", "folder:prev", "folder:next",
		"file:open", "file:browser", "file:download", "file:bookmark",
		"groups:files", "groups:browser", "groups:members", "groups:bookmark",
		"calview:list", "calview:grid", "calgrid:prev", "calgrid:next",
		"cal:picker", "cal:filter", "cal:exam", "cal:today", "cal:source", "cal:source_all",
		"taskstatus:current", "taskstatus:past", "taskstatus:all", "task:browser",
		"notif:unread", "notif:all", "notif:mark", "notif:markall", "notif:browser", "notif:poll",
		"tools:user_search", "tools:user_copy_all", "tools:export_run", "tools:diag_run",
	}
	for _, id := range staticIDs {
		if m.hit(msg, id) || m.hit(msg, "detail:"+id) {
			return m.handleClickSpan(id)
		}
	}

	// Workspace tabs.
	for i := range tabCount {
		if m.hit(msg, fmt.Sprintf("tab:%d", i)) {
			return m.switchTab(i)
		}
	}

	// Tab-specific dynamic zones.
	switch m.activeTab {
	case tabProfile:
		for i := range m.profileGroupList() {
			if m.hit(msg, fmt.Sprintf("profilegroup:%d", i)) {
				m.profileFocusGroups = true
				return m.openProfileGroup(i)
			}
		}
		for i, bm := range m.bookmarks {
			if m.hit(msg, fmt.Sprintf("bookmark:%d", i)) {
				m.bookmarkCursor = i
				return m.openBookmark(bm)
			}
		}
		return m, nil

	case tabEmail:
		for i := range m.folders {
			if m.hit(msg, fmt.Sprintf("folder:%d", i)) {
				return m.handleClickSpan(fmt.Sprintf("folder:%d", i))
			}
		}

	case tabFiles:
		if m.hit(msg, "crumb:/") {
			return m.navigateFiles("/")
		}
		if trimmed := strings.Trim(m.filePath, "/"); trimmed != "" {
			var acc strings.Builder
			for seg := range strings.SplitSeq(trimmed, "/") {
				acc.WriteByte('/')
				acc.WriteString(seg)
				if m.hit(msg, "crumb:"+acc.String()) {
					return m.navigateFiles(acc.String())
				}
			}
		}

	case tabCalendar:
		for i := range 5 {
			if m.hit(msg, fmt.Sprintf("calfilter:%d", i)) {
				m.applyCalendarFilter(calTimeFilter(i))
				return m, nil
			}
		}
		for i := range m.calendars {
			if m.hit(msg, fmt.Sprintf("calsrc:%d", i+1)) {
				return m.selectCalendarSource(i + 1)
			}
		}
		if m.calGridMode {
			ref := m.calGridDate
			if ref.IsZero() {
				ref = time.Now()
			}
			for _, c := range monthGridCells(ref) {
				id := fmt.Sprintf("calday:%04d-%02d-%02d", c.date.Year(), int(c.date.Month()), c.date.Day())
				if m.hit(msg, id) {
					m.calGridDate = c.date
					m.calDayEvCursor = 0
					return m, nil
				}
			}
			return m, nil
		}

	case tabTools:
		for i := range toolCount {
			if m.hit(msg, fmt.Sprintf("toolsub:%d", i)) {
				return m.switchToolSubTab(i)
			}
		}
	default:
	}

	if m.hit(msg, "detail:pane") && (m.activeTab == tabEmail || m.activeTab == tabTasks) {
		m.focusDetail = true
		return m, nil
	}

	return m.handleListRowClick(msg)
}

func (m Model) handleModalMouse(msg tea.MouseMsg) (bool, tea.Model, tea.Cmd) {
	switch {
	case m.showSettings:
		if m.confirmNerdInstall {
			if m.hit(msg, "modal:nerd_yes") {
				m.confirmNerdInstall = false
				next, cmd := m.installNerdFont()
				return true, next, cmd
			}
			if m.hit(msg, "modal:nerd_no") || !m.hit(msg, "modal:box") {
				m.confirmNerdInstall = false
			}
			return true, m, nil
		}
		if m.hit(msg, "modal:repair_font") {
			next, cmd := m.installNerdFont()
			return true, next, cmd
		}
		for i := range settingsRowCount {
			if m.hit(msg, fmt.Sprintf("modalrow:%d", i)) {
				next, cmd := m.executeSettingsRow(i)
				return true, next, cmd
			}
		}
		if !m.hit(msg, "modal:box") {
			m.showSettings = false
		}
		return true, m, nil

	case m.showSpotlight:
		results := m.spotlightResults()
		for i := range results {
			if m.hit(msg, fmt.Sprintf("modalrow:%d", i)) {
				next, cmd := m.jumpToSpotlightItem(results[i])
				return true, next, cmd
			}
		}
		if !m.hit(msg, "modal:box") {
			m.showSpotlight = false
			m.spotlightInput.Blur()
		}
		return true, m, nil

	case m.showActionMenu:
		for i, act := range m.actionMenuItems {
			if m.hit(msg, fmt.Sprintf("modalrow:%d", i)) {
				m.actionMenuCursor = i
				next, cmd := m.executeAction(act.id)
				return true, next, cmd
			}
		}
		if !m.hit(msg, "modal:box") {
			m.showActionMenu = false
		}
		return true, m, nil

	case m.showFolderPicker:
		for i := range m.folders {
			if m.hit(msg, fmt.Sprintf("modalrow:%d", i)) {
				m.folderIdx, m.folderPickerCursor = i, i
				m.showFolderPicker, m.focusDetail = false, false
				next, cmd := m.startLoading(fetchEmailsCmd(m.ctx, m.client, m.currentFolder()))
				return true, next, cmd
			}
		}
		if !m.hit(msg, "modal:box") {
			m.showFolderPicker = false
		}
		return true, m, nil

	case m.showCalSourcePicker:
		for i := range len(m.calendars) + 1 {
			if m.hit(msg, fmt.Sprintf("modalrow:%d", i)) {
				m.showCalSourcePicker = false
				next, cmd := m.selectCalendarSource(i)
				return true, next, cmd
			}
		}
		if !m.hit(msg, "modal:box") {
			m.showCalSourcePicker = false
		}
		return true, m, nil
	}
	return false, m, nil
}

func (m Model) handleListRowClick(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch m.activeTab {
	case tabEmail:
		items := m.filteredEmails()
		for i, sel := range items {
			if !m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
				continue
			}
			m.focusDetail = false
			wasSel := m.emailCursor == i
			m.emailCursor = i
			if wasSel || m.emailDetail == nil {
				return m.startLoading(fetchEmailDetailCmd(m.ctx, m.client, sel.Folder, sel.UID))
			}
			return m, nil
		}
	case tabGroups:
		for i := range m.filteredGroups() {
			if m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
				wasSel := m.groupCursor == i
				m.groupCursor = i
				if wasSel {
					return m.handleGroupsKey("enter")
				}
				return m, nil
			}
		}
	case tabFiles:
		for i := range m.filteredFiles() {
			if m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
				wasSel := m.fileCursor == i
				m.fileCursor = i
				if wasSel {
					return m.handleFilesKey("enter")
				}
				return m, nil
			}
		}
	case tabCalendar:
		for i := range m.filteredEvents() {
			if m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
				m.eventCursor = i
				return m, nil
			}
		}
	case tabTasks:
		items := m.filteredTasks()
		for i, t := range items {
			if !m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
				continue
			}
			m.focusDetail = false
			wasSel := m.taskCursor == i
			m.taskCursor = i
			if wasSel || m.taskDetail == nil {
				return m.startLoading(fetchTaskDetailCmd(m.ctx, m.client, t.ID))
			}
			return m, nil
		}
	case tabNotifications:
		items := m.filteredNotifications()
		for i, n := range items {
			if m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
				wasSel := m.notifCursor == i
				m.notifCursor = i
				if wasSel && !n.Read && n.ID != "" {
					return m.startLoading(markNotificationReadCmd(m.ctx, m.client, n.ID))
				}
				return m, nil
			}
		}
	case tabTools:
		switch m.toolSub {
		case toolSearch:
			for i := range m.userResults {
				if m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
					m.userCursor = i
					m.userSearchFocused = false
					m.userSearchInput.Blur()
					return m, nil
				}
			}
		case toolExport:
			for i := range m.exportPresets() {
				if m.hit(msg, fmt.Sprintf("listrow:%d", i)) {
					wasSel := m.exportCursor == i
					m.exportCursor = i
					if wasSel {
						return m.runSelectedExport()
					}
					return m, nil
				}
			}
		default:
		}
	default:
	}
	return m, nil
}

func (m Model) handleWheel(delta, mouseX int) (tea.Model, tea.Cmd) {
	switch {
	case m.showSettings:
		m.settingsCursor = clampIdx(m.settingsCursor+delta, settingsRowCount)
		return m, nil
	case m.showSpotlight:
		m.spotlightCursor = clampIdx(m.spotlightCursor+delta, len(m.spotlightResults()))
		return m, nil
	case m.showActionMenu:
		m.actionMenuCursor = clampIdx(m.actionMenuCursor+delta, len(m.actionMenuItems))
		return m, nil
	case m.showFolderPicker:
		m.folderPickerCursor = clampIdx(m.folderPickerCursor+delta, len(m.folders))
		return m, nil
	case m.showCalSourcePicker:
		m.calSourcePickerCursor = clampIdx(m.calSourcePickerCursor+delta, len(m.calendars)+1)
		return m, nil
	}

	leftW, _, _, stacked := m.splitDimensions()
	if !stacked && mouseX >= leftW && (m.activeTab == tabEmail || m.activeTab == tabTasks) {
		if delta < 0 {
			m.detailViewport.ScrollUp(3)
		} else {
			m.detailViewport.ScrollDown(3)
		}
		return m, nil
	}

	switch m.activeTab {
	case tabProfile:
		m.bookmarkCursor = clampIdx(m.bookmarkCursor+delta, len(m.bookmarks))
	case tabEmail:
		m.emailCursor = clampIdx(m.emailCursor+delta, len(m.filteredEmails()))
	case tabGroups:
		m.groupCursor = clampIdx(m.groupCursor+delta, len(m.filteredGroups()))
	case tabFiles:
		m.fileCursor = clampIdx(m.fileCursor+delta, len(m.filteredFiles()))
	case tabCalendar:
		if m.calGridMode {
			m.calGridDate = m.calGridDate.AddDate(0, 0, delta*7)
			m.calDayEvCursor = 0
		} else {
			m.eventCursor = clampIdx(m.eventCursor+delta, len(m.filteredEvents()))
		}
	case tabTasks:
		m.taskCursor = clampIdx(m.taskCursor+delta, len(m.filteredTasks()))
	case tabNotifications:
		m.notifCursor = clampIdx(m.notifCursor+delta, len(m.filteredNotifications()))
	case tabTools:
		switch m.toolSub {
		case toolSearch:
			m.userCursor = clampIdx(m.userCursor+delta, len(m.userResults))
		case toolExport:
			m.exportCursor = clampIdx(m.exportCursor+delta, len(m.exportPresets()))
		default:
		}
	default:
	}
	return m, nil
}

func (m Model) handleClickSpan(id string) (tea.Model, tea.Cmd) {
	switch {
	case id == "open:actions":
		return m.openActionMenu()
	case id == "open:settings" || id == "profile:settings" || id == "tools:settings":
		return m.openSettings()
	case id == "open:github":
		return m.startLoading(openBrowserCmd(m.openBrowser, githubRepoURL, "GitHub"))
	case id == "open:spotlight":
		return m.openSpotlight()
	case id == "open:alerts":
		return m.switchTab(tabNotifications)
	case id == "open:theme":
		return m.cycleTheme()
	case id == "open:icons":
		return m.cycleIconSet()
	case id == "open:install_font":
		return m.installNerdFont()
	case id == "open:lang":
		return m.cycleLang()
	case strings.HasPrefix(id, "profilegroup:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(id, "profilegroup:")); err == nil {
			m.profileFocusGroups = true
			return m.openProfileGroup(idx)
		}
	case strings.HasPrefix(id, "bookmark:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(id, "bookmark:")); err == nil && idx >= 0 && idx < len(m.bookmarks) {
			m.bookmarkCursor = idx
			return m.openBookmark(m.bookmarks[idx])
		}
	case id == "copy:current":
		return m.copyCurrentTarget()
	case id == "mail:picker":
		return m.executeAction("email:picker")
	case id == "folder:prev":
		return m.executeAction("email:prev_folder")
	case id == "folder:next":
		return m.executeAction("email:next_folder")
	case strings.HasPrefix(id, "folder:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(id, "folder:")); err == nil && idx >= 0 && idx < len(m.folders) {
			m.folderIdx, m.folderPickerCursor, m.focusDetail = idx, idx, false
			return m.startLoading(fetchEmailsCmd(m.ctx, m.client, m.currentFolder()))
		}
	case strings.HasPrefix(id, "crumb:"):
		return m.navigateFiles(strings.TrimPrefix(id, "crumb:"))
	case id == "file:open":
		return m.executeAction("files:open_dir")
	case id == "file:browser":
		return m.executeAction("files:browser")
	case id == "file:download":
		return m.executeAction("files:download")
	case id == "file:bookmark":
		return m.toggleBookmarkForFiles()
	case id == "groups:files", id == "groups:browser", id == "groups:members":
		return m.executeAction(id)
	case id == "groups:bookmark":
		return m.toggleBookmarkForGroup()
	case id == "calview:list":
		m.calGridMode = false
	case id == "calview:grid":
		m.calGridMode, m.calDayEvCursor = true, 0
	case id == "calgrid:prev":
		m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, -1, 0), 0
	case id == "calgrid:next":
		m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, 1, 0), 0
	case id == "cal:source", id == "cal:picker", id == "cal:exam", id == "cal:today", id == "cal:later", id == "cal:earlier":
		return m.executeAction(id)
	case id == "cal:source_all":
		return m.selectCalendarSource(0)
	case id == "cal:filter":
		if m.searchQuery != "" {
			m.searchQuery = ""
			m.searchInput.SetValue("")
			m.clampCursors()
			m.resizeViewport()
			return m, nil
		}
		m.searching = true
		m.searchInput.Focus()
		m.resizeViewport()
		return m, textinput.Blink
	case id == "taskstatus:current":
		return m.executeAction("tasks:current")
	case id == "taskstatus:past":
		return m.executeAction("tasks:past")
	case id == "taskstatus:all":
		return m.executeAction("tasks:all")
	case id == "task:browser":
		return m.executeAction("tasks:browser")
	case id == "notif:unread":
		m.notifUnreadOnly = true
		m.clampCursors()
	case id == "notif:all":
		m.notifUnreadOnly = false
		m.clampCursors()
	case id == "notif:mark":
		return m.handleNotificationsKey("m")
	case id == "notif:markall":
		return m.handleNotificationsKey("M")
	case id == "notif:browser":
		return m.handleNotificationsKey("o")
	case id == "notif:poll":
		m.autoPollNotifs = !m.autoPollNotifs
	case strings.HasPrefix(id, "toolsub:"):
		if idx, err := strconv.Atoi(strings.TrimPrefix(id, "toolsub:")); err == nil && idx >= 0 && idx < int(toolCount) {
			return m.switchToolSubTab(toolSubTab(idx))
		}
	case id == "tools:diag_run":
		return m.startLoading(runDiagnosticsCmd(m.ctx, m.client))
	case id == "tools:user_search":
		m.userSearchFocused = true
		m.userSearchInput.Focus()
		return m, textinput.Blink
	case id == "tools:user_copy_all":
		return m.copySelectedUserInfo()
	case id == "tools:export_run":
		return m.runSelectedExport()
	}
	return m, nil
}
