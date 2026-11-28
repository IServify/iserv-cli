package tui

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// normalizeHotkey maps Russian ЙЦУКЕН physical keys to their QWERTY equivalents
// for command and modal navigation (never used inside text inputs).
func normalizeHotkey(key string) string {
	switch key {
	case "й":
		return "q"
	case "ц":
		return "w"
	case "у":
		return "e"
	case "к":
		return "r"
	case "е":
		return "t"
	case "Е":
		return "T"
	case "н":
		return "y"
	case "г":
		return "u"
	case "ш":
		return "i"
	case "Ш":
		return "I"
	case "щ":
		return "o"
	case "з":
		return "p"
	case "х":
		return "["
	case "ъ":
		return "]"
	case "ф":
		return "a"
	case "ы":
		return "s"
	case "Ы":
		return "S"
	case "в":
		return "d"
	case "а":
		return "f"
	case "р":
		return "h"
	case "о":
		return "j"
	case "л":
		return "k"
	case "д":
		return "l"
	case "Д":
		return "L"
	case "ч":
		return "x"
	case "с":
		return "c"
	case "м":
		return "v"
	case "и":
		return "b"
	case "т":
		return "n"
	case "Т":
		return "N"
	case "ь":
		return "m"
	case "Ь":
		return "M"
	case "б":
		return ","
	case "Н":
		return "Y"
	default:
		return key
	}
}

func (m Model) handleDashboardKey(keyMsg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyMsg.String()

	if m.searching {
		switch key {
		case "ctrl+c":
			return m.quitCleanly()
		case "esc":
			m.searching = false
			m.searchInput.Blur()
			m.searchQuery = ""
			m.searchInput.SetValue("")
			m.clampCursors()
			m.resizeViewport()
			return m, nil
		case "enter":
			m.searching = false
			m.searchInput.Blur()
			m.searchQuery = strings.TrimSpace(m.searchInput.Value())
			m.clampCursors()
			m.resizeViewport()
			return m, nil
		}
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(keyMsg)
		m.searchQuery = strings.TrimSpace(m.searchInput.Value())
		m.clampCursors()
		return m, cmd
	}

	if m.showSpotlight {
		results := m.spotlightResults()
		switch key {
		case "ctrl+c":
			return m.quitCleanly()
		case "esc", "ctrl+k":
			m.showSpotlight = false
			m.spotlightInput.Blur()
			return m, nil
		case "up":
			m.spotlightCursor = clampIdx(m.spotlightCursor-1, len(results))
			return m, nil
		case "down":
			m.spotlightCursor = clampIdx(m.spotlightCursor+1, len(results))
			return m, nil
		case "enter":
			if len(results) > 0 && m.spotlightCursor < len(results) {
				return m.jumpToSpotlightItem(results[m.spotlightCursor])
			}
			m.showSpotlight = false
			m.spotlightInput.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.spotlightInput, cmd = m.spotlightInput.Update(keyMsg)
		m.spotlightCursor = clampIdx(m.spotlightCursor, len(m.spotlightResults()))
		return m, cmd
	}

	if m.activeTab == tabTools && m.toolSub == toolSearch && m.userSearchFocused {
		switch key {
		case "ctrl+c":
			return m.quitCleanly()
		case "ctrl+k":
			m.userSearchFocused = false
			m.userSearchInput.Blur()
			return m.openSpotlight()
		case "esc":
			m.userSearchFocused = false
			m.userSearchInput.Blur()
			return m, nil
		case "enter":
			q := strings.TrimSpace(m.userSearchInput.Value())
			m.userSearchFocused = false
			m.userSearchInput.Blur()
			if q != "" {
				return m.startLoading(searchUsersCmd(m.ctx, m.client, q))
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.userSearchInput, cmd = m.userSearchInput.Update(keyMsg)
		return m, cmd
	}

	key = normalizeHotkey(key)

	if m.showHelp {
		switch key {
		case "ctrl+c", "q":
			return m.quitCleanly()
		case "?", "esc", "enter":
			m.showHelp = false
		}
		return m, nil
	}

	if m.showSettings {
		if m.confirmNerdInstall {
			switch key {
			case "ctrl+c":
				return m.quitCleanly()
			case "esc", "n", "N", "q":
				m.confirmNerdInstall = false
			case "y", "Y":
				m.confirmNerdInstall = false
				return m.installNerdFont()
			case "left", "right", "h", "l", "tab":
				m.confirmNerdYes = !m.confirmNerdYes
			case "enter":
				m.confirmNerdInstall = false
				if m.confirmNerdYes {
					return m.installNerdFont()
				}
			}
			return m, nil
		}
		switch key {
		case "ctrl+c":
			return m.quitCleanly()
		case "esc", ",", "q":
			m.showSettings = false
		case "l", "right":
			m.settingsCursor = clampIdx(m.settingsCursor+1, settingsRowCount)
		case "h", "left":
			m.settingsCursor = clampIdx(m.settingsCursor-1, settingsRowCount)
		case "j", "down":
			m.settingsCursor = settingsRowStep(m.settingsCursor, 1)
		case "k", "up":
			m.settingsCursor = settingsRowStep(m.settingsCursor, -1)
		case "f", "r":
			return m.executeSettingsRow(8)
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			return m.executeSettingsRow(int(key[0] - '1'))
		case "enter":
			return m.executeSettingsRow(m.settingsCursor)
		}
		return m, nil
	}

	if m.showActionMenu {
		switch key {
		case "ctrl+c", "esc", "q", " ", "j", "down", "k", "up", "enter", "1", "2", "3", "4", "5", "6", "7", "8", "9":
			return m.handlePickerKey(key, " ", len(m.actionMenuItems), false, &m.actionMenuCursor, &m.showActionMenu, func(idx int) (tea.Model, tea.Cmd) {
				return m.executeAction(m.actionMenuItems[idx].id)
			})
		}
		if idx := matchActionHotkey(m.actionMenuItems, key); idx >= 0 {
			m.showActionMenu = false
			m.actionMenuCursor = idx
			return m.executeAction(m.actionMenuItems[idx].id)
		}
		// Global shortcuts also work cleanly directly from inside the Actions modal.
		switch key {
		case "ctrl+k":
			m.showActionMenu = false
			return m.openSpotlight()
		case ",":
			m.showActionMenu = false
			return m.openSettings()
		case "T":
			m.showActionMenu = false
			return m.cycleTheme()
		case "I":
			m.showActionMenu = false
			return m.cycleIconSet()
		case "L":
			m.showActionMenu = false
			return m.cycleLang()
		case "?":
			m.showActionMenu = false
			m.showHelp = true
			return m, nil
		}
		return m, nil
	}
	if m.showFolderPicker {
		return m.handlePickerKey(key, "f", len(m.folders), false, &m.folderPickerCursor, &m.showFolderPicker, func(idx int) (tea.Model, tea.Cmd) {
			m.folderIdx, m.focusDetail = idx, false
			return m.startLoading(fetchEmailsCmd(m.ctx, m.client, m.currentFolder()))
		})
	}
	if m.showCalSourcePicker {
		return m.handlePickerKey(key, "c", len(m.calendars)+1, true, &m.calSourcePickerCursor, &m.showCalSourcePicker, m.selectCalendarSource)
	}

	switch key {
	case "ctrl+c", "q":
		return m.quitCleanly()
	case "ctrl+k":
		return m.openSpotlight()
	case "?":
		m.showHelp = true
		return m, nil
	case ",":
		return m.openSettings()
	case " ":
		return m.openActionMenu()
	case "T":
		return m.cycleTheme()
	case "I":
		return m.cycleIconSet()
	case "L":
		return m.cycleLang()
	case "y":
		return m.copyCurrentTarget()
	case "esc":
		if m.searchQuery != "" {
			m.searchQuery = ""
			m.searchInput.SetValue("")
			m.clampCursors()
			m.resizeViewport()
		} else if m.focusDetail {
			m.focusDetail = false
		}
		return m, nil
	case "/":
		if m.activeTab == tabTools && m.toolSub == toolSearch {
			m.userSearchFocused = true
			m.userSearchInput.Focus()
			return m, textinput.Blink
		}
		if m.activeTab != tabProfile {
			m.searching = true
			m.searchInput.Focus()
			m.resizeViewport()
			return m, textinput.Blink
		}
		return m, nil
	case "1", "2", "3", "4", "5", "6", "7", "8":
		return m.switchTab(Tab(key[0] - '1'))
	case "tab":
		return m.switchTab((m.activeTab + 1) % tabCount)
	case "shift+tab":
		return m.switchTab((m.activeTab - 1 + tabCount) % tabCount)
	case "r":
		return m.refreshActiveTab()
	}

	if m.focusDetail && (m.activeTab == tabEmail || m.activeTab == tabTasks) {
		switch key {
		case "h", "left", "backspace":
			m.focusDetail = false
			return m, nil
		}
		var cmd tea.Cmd
		m.detailViewport, cmd = m.detailViewport.Update(keyMsg)
		return m, cmd
	}

	switch m.activeTab {
	case tabProfile:
		return m.handleProfileKey(key)
	case tabEmail:
		return m.handleEmailKey(key)
	case tabGroups:
		return m.handleGroupsKey(key)
	case tabFiles:
		return m.handleFilesKey(key)
	case tabCalendar:
		return m.handleCalendarKey(key)
	case tabTasks:
		return m.handleTasksKey(key)
	case tabNotifications:
		return m.handleNotificationsKey(key)
	case tabTools:
		return m.handleToolsKey(key)
	default:
	}
	return m, nil
}

func (m *Model) handlePickerKey(key, closeKey string, total int, zeroIndexed bool, cursor *int, visible *bool, onPick func(int) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		return m.quitCleanly()
	case "esc", "q", closeKey:
		*visible = false
	case "j", "down":
		*cursor = clampIdx(*cursor+1, total)
	case "k", "up":
		*cursor = clampIdx(*cursor-1, total)
	case "0":
		if zeroIndexed && total > 0 {
			*visible = false
			*cursor = 0
			return onPick(0)
		}
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(key[0] - '1')
		if zeroIndexed {
			idx = int(key[0] - '0')
		}
		if idx >= 0 && idx < total {
			*visible = false
			*cursor = idx
			return onPick(idx)
		}
	case "enter":
		*visible = false
		if total > 0 && *cursor < total {
			return onPick(*cursor)
		}
	}
	return *m, nil
}

func (m Model) handleProfileKey(key string) (tea.Model, tea.Cmd) {
	groupList := m.profileGroupList()
	if len(groupList) == 0 && len(m.bookmarks) == 0 {
		return m, nil
	}
	inGroups := m.profileFocusGroups || len(m.bookmarks) == 0
	m.profileGroupCursor = clampIdx(m.profileGroupCursor, len(groupList))
	m.bookmarkCursor = clampIdx(m.bookmarkCursor, len(m.bookmarks))

	switch key {
	case "up", "k":
		if !inGroups && len(groupList) > 0 {
			m.profileFocusGroups = true
		} else if inGroups {
			m.profileGroupCursor = clampIdx(m.profileGroupCursor-1, len(groupList))
		}
	case "down", "j":
		if inGroups && len(m.bookmarks) > 0 {
			m.profileFocusGroups = false
		} else if !inGroups {
			m.bookmarkCursor = clampIdx(m.bookmarkCursor+1, len(m.bookmarks))
		}
	case "left", "h":
		if inGroups {
			m.profileGroupCursor = clampIdx(m.profileGroupCursor-1, len(groupList))
		} else {
			m.bookmarkCursor = clampIdx(m.bookmarkCursor-1, len(m.bookmarks))
		}
	case "right", "l":
		if inGroups {
			m.profileGroupCursor = clampIdx(m.profileGroupCursor+1, len(groupList))
		} else {
			m.bookmarkCursor = clampIdx(m.bookmarkCursor+1, len(m.bookmarks))
		}
	case "enter":
		if inGroups {
			return m.openProfileGroup(m.profileGroupCursor)
		}
		return m.openBookmark(m.bookmarks[m.bookmarkCursor])
	case "x", "b", "delete", "backspace":
		if !inGroups && len(m.bookmarks) > 0 {
			return m.toggleBookmark(m.bookmarks[m.bookmarkCursor])
		}
	}
	return m, nil
}

func (m Model) handleEmailKey(key string) (tea.Model, tea.Cmd) {
	items := m.filteredEmails()
	switch key {
	case "j", "down":
		m.emailCursor = clampIdx(m.emailCursor+1, len(items))
	case "k", "up":
		m.emailCursor = clampIdx(m.emailCursor-1, len(items))
	case "l", "right":
		if m.emailDetail != nil {
			m.focusDetail = true
		} else if len(items) > 0 && m.emailCursor < len(items) {
			sel := items[m.emailCursor]
			m.focusDetail = true
			return m.startLoading(fetchEmailDetailCmd(m.ctx, m.client, sel.Folder, sel.UID))
		}
	case "h", "left", "f":
		if len(m.folders) > 0 {
			m.showFolderPicker = true
			m.folderPickerCursor = clampIdx(m.folderIdx, len(m.folders))
			return m, nil
		}
		if key == "f" {
			return m.withToast(m.tr("toast.no_folders"), true)
		}
	case "enter":
		if len(items) > 0 && m.emailCursor < len(items) {
			sel := items[m.emailCursor]
			m.focusDetail = true
			return m.startLoading(fetchEmailDetailCmd(m.ctx, m.client, sel.Folder, sel.UID))
		}
	case "]", "[":
		if len(m.folders) > 0 {
			delta := 1
			if key == "[" {
				delta = -1
			}
			m.folderIdx = (m.folderIdx + delta + len(m.folders)) % len(m.folders)
			m.folderPickerCursor, m.focusDetail = m.folderIdx, false
			return m.startLoading(fetchEmailsCmd(m.ctx, m.client, m.currentFolder()))
		}
	}
	return m, nil
}

func (m Model) handleFilesKey(key string) (tea.Model, tea.Cmd) {
	items := m.filteredFiles()
	switch key {
	case "j", "down":
		m.fileCursor = clampIdx(m.fileCursor+1, len(items))
	case "k", "up":
		m.fileCursor = clampIdx(m.fileCursor-1, len(items))
	case "b":
		return m.toggleBookmarkForFiles()
	case "alt+left":
		if m.fileHistoryIdx > 0 {
			m.fileHistoryIdx--
			m.navigatingHist = true
			return m.navigateFiles(m.fileHistory[m.fileHistoryIdx])
		}
	case "alt+right":
		if m.fileHistoryIdx+1 < len(m.fileHistory) {
			m.fileHistoryIdx++
			m.navigatingHist = true
			return m.navigateFiles(m.fileHistory[m.fileHistoryIdx])
		}
	case "enter", "right", "l":
		if len(items) > 0 && m.fileCursor < len(items) {
			sel := items[m.fileCursor]
			if sel.IsDir {
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.resizeViewport()
				return m.navigateFiles(sel.Path)
			}
			target := BuildIServFileWebURL(m.client.BaseURL(), sel.Path)
			if IsLinkShortcutFile(sel.Name) {
				return m.startLoading(openLinkFileCmd(m.ctx, m.client, m.openBrowser, sel.Path, sel.Name, target))
			}
			return m.startLoading(openBrowserCmd(m.openBrowser, target, sel.Name))
		}
	case "o":
		targetPath, label, isLink := m.filePath, m.filePath, false
		if len(items) > 0 && m.fileCursor < len(items) {
			sel := items[m.fileCursor]
			targetPath, label, isLink = sel.Path, sel.Name, !sel.IsDir && IsLinkShortcutFile(sel.Name)
		}
		target := BuildIServFileWebURL(m.client.BaseURL(), targetPath)
		if isLink {
			return m.startLoading(openLinkFileCmd(m.ctx, m.client, m.openBrowser, targetPath, label, target))
		}
		return m.startLoading(openBrowserCmd(m.openBrowser, target, label))
	case "backspace", "h", "left":
		if m.filePath != "/" {
			parent := path.Dir(strings.TrimRight(m.filePath, "/"))
			if parent == "" || parent == "." {
				parent = "/"
			}
			m.searchQuery = ""
			m.searchInput.SetValue("")
			m.resizeViewport()
			return m.navigateFiles(parent)
		}
	case "d":
		if len(items) > 0 && m.fileCursor < len(items) {
			sel := items[m.fileCursor]
			if sel.IsDir {
				return m.withToast(m.tr("toast.select_file_dl"), true)
			}
			return m.startLoading(downloadFileCmd(m.ctx, m.client, m.downloadsDir, sel.Path))
		}
	}
	return m, nil
}

func (m Model) handleGroupsKey(key string) (tea.Model, tea.Cmd) {
	items := m.filteredGroups()
	switch key {
	case "j", "down":
		m.groupCursor = clampIdx(m.groupCursor+1, len(items))
	case "k", "up":
		m.groupCursor = clampIdx(m.groupCursor-1, len(items))
	case "b":
		return m.toggleBookmarkForGroup()
	case "enter", "right", "l":
		if len(items) > 0 && m.groupCursor < len(items) {
			sel := items[m.groupCursor]
			target := sel.FilesPath
			if target == "" {
				target = "/Groups/" + sel.Name
			}
			m.activeTab, m.searchQuery = tabFiles, ""
			m.searchInput.SetValue("")
			m.resizeViewport()
			return m.navigateFiles(target)
		}
	case "o":
		if len(items) > 0 && m.groupCursor < len(items) {
			sel := items[m.groupCursor]
			tp := sel.FilesPath
			if tp == "" {
				tp = "/Groups/" + sel.Name
			}
			return m.startLoading(openBrowserCmd(m.openBrowser, BuildIServFileWebURL(m.client.BaseURL(), tp), sel.Name))
		}
	case "i":
		if len(items) > 0 && m.groupCursor < len(items) {
			return m.startLoading(fetchGroupDetailCmd(m.ctx, m.client, items[m.groupCursor].ID))
		}
	}
	return m, nil
}

func (m Model) handleCalendarKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "v":
		m.calGridMode, m.calDayEvCursor = !m.calGridMode, 0
		return m, nil
	case "c":
		m.showCalSourcePicker = true
		m.calSourcePickerCursor = clampIdx(m.calSourceIdx, len(m.calendars)+1)
		return m, nil
	case "0":
		return m.selectCalendarSource(0)
	case "e":
		return m.toggleExamCalendarSource()
	case "+", "n":
		m.calEnd = m.calEnd.AddDate(0, 6, 0)
		return m.startLoading(fetchEventsCmd(m.ctx, m.client, m.calStart, m.calEnd))
	case "-", "b":
		m.calStart = m.calStart.AddDate(0, -6, 0)
		return m.startLoading(fetchEventsCmd(m.ctx, m.client, m.calStart, m.calEnd))
	}

	if m.calGridMode {
		switch key {
		case "left", "h":
			m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, 0, -1), 0
		case "right", "l":
			m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, 0, 1), 0
		case "up":
			m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, 0, -7), 0
		case "down":
			m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, 0, 7), 0
		case "j":
			m.calDayEvCursor = clampIdx(m.calDayEvCursor+1, len(m.eventsOnDate(m.calGridDate)))
		case "k":
			m.calDayEvCursor = clampIdx(m.calDayEvCursor-1, len(m.eventsOnDate(m.calGridDate)))
		case "[":
			m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, -1, 0), 0
		case "]":
			m.calGridDate, m.calDayEvCursor = m.calGridDate.AddDate(0, 1, 0), 0
		case "t":
			now := time.Now()
			m.calGridDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			m.calDayEvCursor = 0
		case "s", "S":
			if n := len(m.calendars) + 1; n > 1 {
				d := 1
				if key == "S" {
					d = -1
				}
				return m.selectCalendarSource((m.calSourceIdx + d + n) % n)
			}
		}
		return m, nil
	}

	items := m.filteredEvents()
	switch key {
	case "j", "down":
		m.eventCursor = clampIdx(m.eventCursor+1, len(items))
	case "k", "up":
		m.eventCursor = clampIdx(m.eventCursor-1, len(items))
	case "right", "l":
		m.applyCalendarFilter((m.calFilter + 1) % 5)
	case "left", "h":
		m.applyCalendarFilter((m.calFilter + 4) % 5)
	case "a":
		m.applyCalendarFilter(calFilterAll)
	case "u":
		m.applyCalendarFilter(calFilterUpcoming)
	case "w":
		m.applyCalendarFilter(calFilterWeek)
	case "m":
		m.applyCalendarFilter(calFilterMonth)
	case "p":
		m.applyCalendarFilter(calFilterPast)
	case "s", "]", "S", "[":
		if n := len(m.calendars) + 1; n > 1 {
			d := 1
			if key == "S" || key == "[" {
				d = -1
			}
			return m.selectCalendarSource((m.calSourceIdx + d + n) % n)
		}
	case "t":
		if m.calFilter == calFilterPast {
			m.calFilter = calFilterAll
		}
		m.eventCursor = m.firstUpcomingEventIdx()
	}
	return m, nil
}

func (m Model) handleTasksKey(key string) (tea.Model, tea.Cmd) {
	items := m.filteredTasks()
	switch key {
	case "j", "down":
		m.taskCursor = clampIdx(m.taskCursor+1, len(items))
	case "k", "up":
		m.taskCursor = clampIdx(m.taskCursor-1, len(items))
	case "right", "l":
		return m.startLoading(fetchTasksCmd(m.ctx, m.client, nextTaskStatus(m.taskStatus, 1)))
	case "left", "h":
		return m.startLoading(fetchTasksCmd(m.ctx, m.client, nextTaskStatus(m.taskStatus, -1)))
	case "enter":
		if len(items) > 0 && m.taskCursor < len(items) {
			m.focusDetail = true
			return m.startLoading(fetchTaskDetailCmd(m.ctx, m.client, items[m.taskCursor].ID))
		}
	case "o":
		if len(items) > 0 && m.taskCursor < len(items) {
			sel := items[m.taskCursor]
			if sel.URL == "" {
				return m.withToast(m.tr("toast.no_task_url"), true)
			}
			return m.startLoading(openBrowserCmd(m.openBrowser, ResolveIServURL(m.client.BaseURL(), sel.URL), sel.Title))
		}
	case "c":
		return m.startLoading(fetchTasksCmd(m.ctx, m.client, iserv.TaskStatusCurrent))
	case "p":
		return m.startLoading(fetchTasksCmd(m.ctx, m.client, iserv.TaskStatusPast))
	case "a":
		return m.startLoading(fetchTasksCmd(m.ctx, m.client, iserv.TaskStatusAll))
	}
	return m, nil
}

func (m Model) handleNotificationsKey(key string) (tea.Model, tea.Cmd) {
	items := m.filteredNotifications()
	switch key {
	case "j", "down":
		m.notifCursor = clampIdx(m.notifCursor+1, len(items))
	case "k", "up":
		m.notifCursor = clampIdx(m.notifCursor-1, len(items))
	case "u", "left", "right", "h", "l":
		m.notifUnreadOnly = !m.notifUnreadOnly
		m.clampCursors()
	case "p":
		m.autoPollNotifs = !m.autoPollNotifs
		return m.withToast(fmt.Sprintf(m.tr("toast.poll_toggled"), m.autoPollNotifs), false)
	case "enter", "m":
		if len(items) > 0 && m.notifCursor < len(items) {
			sel := items[m.notifCursor]
			if sel.ID == "" {
				return m.withToast(m.tr("toast.no_notif_id"), true)
			}
			return m.startLoading(markNotificationReadCmd(m.ctx, m.client, sel.ID))
		}
	case "M":
		if len(m.notifications) > 0 {
			return m.startLoading(markAllNotificationsReadCmd(m.ctx, m.client))
		}
	case "o":
		if len(items) > 0 && m.notifCursor < len(items) {
			sel := items[m.notifCursor]
			if sel.URL == "" {
				return m.withToast(m.tr("toast.no_notif_url"), true)
			}
			return m.startLoading(openBrowserCmd(m.openBrowser, ResolveIServURL(m.client.BaseURL(), sel.URL), sel.Title))
		}
	}
	return m, nil
}

func (m Model) handleToolsKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "h":
		return m.switchToolSubTab((m.toolSub - 1 + toolCount) % toolCount)
	case "right", "l":
		return m.switchToolSubTab((m.toolSub + 1) % toolCount)
	}
	switch m.toolSub {
	case toolSearch:
		switch key {
		case "j", "down":
			m.userCursor = clampIdx(m.userCursor+1, len(m.userResults))
		case "k", "up":
			m.userCursor = clampIdx(m.userCursor-1, len(m.userResults))
		case "enter":
			m.userSearchFocused = true
			m.userSearchInput.Focus()
			return m, textinput.Blink
		case "c":
			return m.copySelectedUserInfo()
		}
	case toolDiagnostics:
		if key == "enter" {
			return m.startLoading(runDiagnosticsCmd(m.ctx, m.client))
		}
	case toolExport:
		opts := m.exportPresets()
		switch key {
		case "j", "down":
			m.exportCursor = clampIdx(m.exportCursor+1, len(opts))
		case "k", "up":
			m.exportCursor = clampIdx(m.exportCursor-1, len(opts))
		case "enter":
			return m.runSelectedExport()
		}
	default:
	}
	return m, nil
}

func (m Model) switchToolSubTab(sub toolSubTab) (tea.Model, tea.Cmd) {
	m.toolSub = sub
	m.userSearchFocused = false
	m.userSearchInput.Blur()
	if sub == toolDiagnostics && len(m.diagResults) == 0 && m.client != nil {
		return m.startLoading(runDiagnosticsCmd(m.ctx, m.client))
	}
	return m, nil
}
