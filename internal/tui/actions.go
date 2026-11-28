package tui

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/IServify/iserv-cli/internal/config"
)

func (m Model) openActionMenu() (tea.Model, tea.Cmd) {
	items := m.buildContextActions()
	if len(items) == 0 {
		return m, nil
	}
	m.searching = false
	m.searchInput.Blur()
	m.showSettings = false
	m.showSpotlight = false
	m.showFolderPicker = false
	m.showCalSourcePicker = false
	m.actionMenuItems = items
	m.actionMenuCursor = 0
	m.showActionMenu = true
	return m, nil
}

func (m Model) buildContextActions() []actionItem {
	makeAct := func(id, kind, label, shortcut string) actionItem {
		ic, col := SemanticIcon(kind, m.theme, m.iconSet)
		return actionItem{id: id, icon: ic, iconCol: col, label: label, shortcut: shortcut}
	}

	switch m.activeTab {
	case tabEmail:
		var items []actionItem
		if len(m.filteredEmails()) > 0 {
			items = append(items,
				makeAct("email:open", "mail", m.tr("act.mail_open"), "Enter"),
				makeAct("copy:current", "copy", m.tr("act.mail_copy"), "y"),
			)
		}
		if len(m.folders) > 0 {
			items = append(items,
				makeAct("email:picker", "files", m.tr("act.mail_picker"), "f / ←"),
				makeAct("email:prev_folder", "prev", m.tr("act.mail_prev"), "["),
				makeAct("email:next_folder", "next", m.tr("act.mail_next"), "]"),
			)
		}
		return append(items,
			makeAct("open:spotlight", "search", m.tr("act.spotlight"), "Ctrl+K"),
			makeAct("refresh", "refresh", m.tr("act.refresh"), "r"),
		)

	case tabGroups:
		var items []actionItem
		if len(m.filteredGroups()) > 0 {
			items = append(items,
				makeAct("groups:files", "files", m.tr("act.grp_files"), "Enter"),
				makeAct("groups:browser", "browser", m.tr("act.grp_browser"), "o"),
				makeAct("groups:members", "groups", m.tr("act.grp_members"), "i"),
				makeAct("groups:bookmark", "bookmark", m.tr("act.toggle_bm"), "b"),
				makeAct("copy:current", "copy", m.tr("act.copy_url"), "y"),
			)
		}
		return append(items, makeAct("refresh", "refresh", m.tr("act.refresh"), "r"))

	case tabFiles:
		var items []actionItem
		if files := m.filteredFiles(); len(files) > 0 && m.fileCursor < len(files) {
			sel := files[m.fileCursor]
			ic, col, _ := FileIcon(sel, m.theme, m.iconSet)
			if sel.IsDir {
				items = append(items,
					actionItem{id: "files:open_dir", icon: ic, iconCol: col, label: m.tr("act.open_dir_here"), shortcut: "Enter"},
					makeAct("files:browser", "browser", m.tr("act.open_dir_browser"), "o"),
				)
			} else {
				openLbl := m.tr("act.open_file_browser")
				if IsLinkShortcutFile(sel.Name) {
					openLbl = m.tr("act.open_web_link")
				}
				items = append(items,
					makeAct("files:browser", "browser", openLbl, "Enter / o"),
					makeAct("files:download", "download", m.tr("act.download_file"), "d"),
				)
			}
			items = append(items,
				makeAct("file:bookmark", "bookmark", m.tr("act.toggle_bm"), "b"),
				makeAct("copy:current", "copy", m.tr("act.copy_url"), "y"),
			)
		} else {
			items = append(items, makeAct("files:browser", "browser", m.tr("act.open_dir_browser"), "o"))
		}
		if m.filePath != "/" {
			items = append(items, makeAct("files:up", "up", m.tr("act.parent_dir"), "Backspace"))
		}
		return append(items, makeAct("refresh", "refresh", m.tr("act.refresh"), "r"))

	case tabCalendar:
		return []actionItem{
			makeAct("cal:filter", "search", m.tr("act.cal_filter"), "/"),
			makeAct("cal:picker", "groups", m.tr("act.cal_picker"), "c"),
			makeAct("cal:exam", "task", m.tr("act.cal_exam"), "e"),
			makeAct("cal:source_all", "calendar", m.tr("act.cal_all_src"), "0"),
			makeAct("cal:source", "groups", m.tr("act.cal_cycle_src"), "s / S"),
			makeAct("cal:toggleview", "calendar", m.tr("act.cal_toggle_view"), "v"),
			makeAct("cal:all", "calendar", m.tr("act.cal_all"), "a"),
			makeAct("cal:upcoming", "next", m.tr("act.cal_upcoming"), "u"),
			makeAct("cal:7d", "next", m.tr("act.cal_7d"), "w"),
			makeAct("cal:30d", "next", m.tr("act.cal_30d"), "m"),
			makeAct("cal:past", "prev", m.tr("act.cal_past"), "p"),
			makeAct("cal:today", "today", m.tr("act.cal_today"), "t"),
			makeAct("cal:later", "add", m.tr("act.cal_later"), "+"),
			makeAct("copy:current", "copy", m.tr("act.cal_copy"), "y"),
			makeAct("refresh", "refresh", m.tr("act.refresh"), "r"),
		}

	case tabTasks:
		var items []actionItem
		if len(m.filteredTasks()) > 0 {
			items = append(items,
				makeAct("tasks:open", "done", m.tr("act.task_open"), "Enter"),
				makeAct("tasks:browser", "browser", m.tr("act.task_browser"), "o"),
				makeAct("copy:current", "copy", m.tr("act.task_copy"), "y"),
			)
		}
		return append(items,
			makeAct("tasks:current", "open", m.tr("act.task_current"), "c"),
			makeAct("tasks:past", "task", m.tr("act.task_past"), "p"),
			makeAct("tasks:all", "task", m.tr("act.task_all"), "a"),
			makeAct("refresh", "refresh", m.tr("act.refresh"), "r"),
		)

	case tabNotifications:
		return []actionItem{
			makeAct("notif:mark", "done", m.tr("act.notif_mark"), "m / Enter"),
			makeAct("notif:markall", "done", m.tr("act.notif_markall"), "M"),
			makeAct("notif:browser", "browser", m.tr("act.notif_browser"), "o"),
			makeAct("notif:poll", "refresh", m.tr("act.notif_poll"), "p"),
			makeAct("refresh", "refresh", m.tr("act.refresh"), "r"),
		}

	case tabTools:
		var items []actionItem
		if m.toolSub == toolSearch && len(m.userResults) > 0 && m.userCursor < len(m.userResults) {
			items = append(items,
				makeAct("copy:current", "copy", m.tr("usr.copy_email"), "y"),
				makeAct("tools:user_copy_all", "copy", m.tr("usr.copy_info"), "c"),
			)
		}
		return append(items,
			makeAct("toolsub:0", "search", m.tr("act.tool_dir"), "←/→"),
			makeAct("toolsub:1", "health", m.tr("act.tool_diag"), "←/→"),
			makeAct("toolsub:2", "export", m.tr("act.tool_export"), "←/→"),
			makeAct("open:settings", "theme", m.tr("act.settings"), ","),
			makeAct("open:spotlight", "search", m.tr("act.spotlight"), "Ctrl+K"),
		)

	default:
		var items []actionItem
		for i, bm := range m.bookmarks {
			items = append(items, makeAct(fmt.Sprintf("bookmark:%d", i), "bookmark", m.tr("act.open_pinned")+bm.Label, ""))
		}
		return append(items,
			makeAct("open:spotlight", "search", m.tr("act.spotlight"), "Ctrl+K"),
			makeAct("open:settings", "theme", m.tr("act.settings"), ","),
			makeAct("refresh", "refresh", m.tr("act.refresh"), "r"),
		)
	}
}

func matchActionHotkey(items []actionItem, key string) int {
	if key == "" {
		return -1
	}
	fallback := -1
	for i, act := range items {
		sc := strings.TrimSpace(act.shortcut)
		if sc == "" || sc == "←/→" {
			continue
		}
		if sc == "/" && key == "/" {
			return i
		}
		for tok := range strings.SplitSeq(sc, "/") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			switch strings.ToLower(tok) {
			case "enter":
				continue // Enter runs the highlighted action row
			case "ctrl+k":
				if key == "ctrl+k" {
					return i
				}
			case "backspace":
				if key == "backspace" {
					return i
				}
			case "←":
				if key == "left" {
					return i
				}
			case "→":
				if key == "right" {
					return i
				}
			default:
				if tok == key {
					return i
				}
				if fallback < 0 && strings.EqualFold(tok, key) {
					fallback = i
				}
			}
		}
	}
	return fallback
}

func (m Model) executeAction(id string) (tea.Model, tea.Cmd) {
	m.showActionMenu = false
	switch id {
	case "refresh":
		return m.refreshActiveTab()
	case "open:spotlight":
		return m.openSpotlight()
	case "open:settings":
		return m.openSettings()
	case "open:theme":
		return m.cycleTheme()
	case "open:icons":
		return m.cycleIconSet()
	case "open:install_font":
		return m.installNerdFont()
	case "open:lang":
		return m.cycleLang()
	case "copy:current":
		return m.copyCurrentTarget()
	case "email:open":
		return m.handleEmailKey("enter")
	case "email:picker":
		return m.handleEmailKey("f")
	case "email:prev_folder":
		return m.handleEmailKey("[")
	case "email:next_folder":
		return m.handleEmailKey("]")
	case "files:open_dir":
		return m.handleFilesKey("enter")
	case "files:browser":
		return m.handleFilesKey("o")
	case "files:download":
		return m.handleFilesKey("d")
	case "files:up":
		return m.handleFilesKey("backspace")
	case "file:bookmark":
		return m.toggleBookmarkForFiles()
	case "groups:files":
		return m.handleGroupsKey("enter")
	case "groups:browser":
		return m.handleGroupsKey("o")
	case "groups:members":
		return m.handleGroupsKey("i")
	case "groups:bookmark":
		return m.toggleBookmarkForGroup()
	case "cal:toggleview":
		m.calGridMode = !m.calGridMode
		return m, nil
	case "cal:all":
		m.applyCalendarFilter(calFilterAll)
		return m, nil
	case "cal:upcoming":
		m.applyCalendarFilter(calFilterUpcoming)
		return m, nil
	case "cal:7d":
		m.applyCalendarFilter(calFilterWeek)
		return m, nil
	case "cal:30d":
		m.applyCalendarFilter(calFilterMonth)
		return m, nil
	case "cal:past":
		m.applyCalendarFilter(calFilterPast)
		return m, nil
	case "cal:source":
		return m.handleCalendarKey("s")
	case "cal:picker":
		return m.handleCalendarKey("c")
	case "cal:exam":
		return m.handleCalendarKey("e")
	case "cal:source_all":
		return m.selectCalendarSource(0)
	case "cal:filter":
		return m.handleClickSpan("cal:filter")
	case "cal:today":
		return m.handleCalendarKey("t")
	case "cal:later":
		return m.handleCalendarKey("+")
	case "cal:earlier":
		return m.handleCalendarKey("-")
	case "tasks:open":
		return m.handleTasksKey("enter")
	case "tasks:browser":
		return m.handleTasksKey("o")
	case "tasks:current":
		return m.handleTasksKey("c")
	case "tasks:past":
		return m.handleTasksKey("p")
	case "tasks:all":
		return m.handleTasksKey("a")
	case "notif:mark":
		return m.handleNotificationsKey("m")
	case "notif:markall":
		return m.handleNotificationsKey("M")
	case "notif:browser":
		return m.handleNotificationsKey("o")
	case "notif:poll":
		m.autoPollNotifs = !m.autoPollNotifs
		return m, nil
	default:
		if strings.HasPrefix(id, "toolsub:") || strings.HasPrefix(id, "bookmark:") || strings.HasPrefix(id, "tools:user_") {
			return m.handleClickSpan(id)
		}
	}
	return m, nil
}

func (m Model) copyCurrentTarget() (tea.Model, tea.Cmd) {
	var text, label string
	switch m.activeTab {
	case tabProfile:
		if m.profile != nil {
			text = firstNonEmpty(m.profile.Email, m.profile.Username)
			label = text
		}
	case tabEmail:
		if items := m.filteredEmails(); len(items) > 0 && m.emailCursor < len(items) {
			em := items[m.emailCursor]
			text = fmt.Sprintf("%s — %s <%s>", em.Subject, em.From.Name, em.From.Email)
			label = truncate(em.Subject, 32)
		}
	case tabGroups:
		if items := m.filteredGroups(); len(items) > 0 && m.groupCursor < len(items) {
			sel := items[m.groupCursor]
			fp := sel.FilesPath
			if fp == "" {
				fp = "/Groups/" + sel.Name
			}
			text, label = BuildIServFileWebURL(m.client.BaseURL(), fp), sel.Name+" URL"
		}
	case tabFiles:
		if items := m.filteredFiles(); len(items) > 0 && m.fileCursor < len(items) {
			sel := items[m.fileCursor]
			text, label = BuildIServFileWebURL(m.client.BaseURL(), sel.Path), sel.Name+" URL"
		} else {
			text, label = BuildIServFileWebURL(m.client.BaseURL(), m.filePath), m.filePath
		}
	case tabCalendar:
		if items := m.filteredEvents(); len(items) > 0 && m.eventCursor < len(items) {
			ev := items[m.eventCursor]
			text = fmt.Sprintf("%s · %s · %s", ev.Title, ev.Start.Local().Format("02.01.2006 15:04"), ev.Location)
			label = truncate(ev.Title, 32)
		}
	case tabTasks:
		if items := m.filteredTasks(); len(items) > 0 && m.taskCursor < len(items) {
			t := items[m.taskCursor]
			text = t.Title
			if t.URL != "" {
				text = ResolveIServURL(m.client.BaseURL(), t.URL)
			}
			label = truncate(t.Title, 32)
		}
	case tabNotifications:
		if items := m.filteredNotifications(); len(items) > 0 && m.notifCursor < len(items) {
			n := items[m.notifCursor]
			text = n.Title + ": " + n.Message
			if n.URL != "" {
				text = ResolveIServURL(m.client.BaseURL(), n.URL)
			}
			label = truncate(n.Title, 32)
		}
	case tabTools:
		if m.toolSub == toolSearch && len(m.userResults) > 0 && m.userCursor < len(m.userResults) {
			u := m.userResults[m.userCursor]
			text = firstNonEmpty(u.Email, u.Account)
			label = text
		}
	default:
	}
	if text == "" {
		return m.withToast(m.tr("toast.nothing_copy"), true)
	}
	return m, copyClipboardCmd(m.copyClipboard, text, label)
}

func (m Model) copySelectedUserInfo() (tea.Model, tea.Cmd) {
	if len(m.userResults) == 0 || m.userCursor >= len(m.userResults) {
		return m, nil
	}
	u := m.userResults[m.userCursor]
	info := firstNonEmpty(u.FullName, u.Account)
	if u.Email != "" {
		info += " <" + u.Email + ">"
	}
	var meta []string
	if u.Department != "" {
		meta = append(meta, u.Department)
	}
	if u.Role != "" {
		meta = append(meta, u.Role)
	}
	if len(meta) > 0 {
		info += " (" + strings.Join(meta, ", ") + ")"
	}
	return m, copyClipboardCmd(m.copyClipboard, info, firstNonEmpty(u.FullName, u.Account))
}

func (m Model) toggleBookmark(bm config.Bookmark) (tea.Model, tea.Cmd) {
	for i, existing := range m.bookmarks {
		if existing.Path == bm.Path && existing.Kind == bm.Kind {
			m.bookmarks = append(m.bookmarks[:i], m.bookmarks[i+1:]...)
			m.bookmarkCursor = clampIdx(m.bookmarkCursor, len(m.bookmarks))
			m.persistConfig(m.domain(), m.username())
			return m.withToast(fmt.Sprintf(m.tr("toast.bm_removed"), bm.Label), false)
		}
	}
	m.bookmarks = append(m.bookmarks, bm)
	m.persistConfig(m.domain(), m.username())
	return m.withToast(fmt.Sprintf(m.tr("toast.bm_added"), bm.Label), false)
}

func (m Model) isBookmarked(kind, targetPath string) bool {
	for _, b := range m.bookmarks {
		if b.Kind == kind && b.Path == targetPath {
			return true
		}
	}
	return false
}

func (m Model) toggleBookmarkForFiles() (tea.Model, tea.Cmd) {
	target, label, isFile := m.filePath, path.Base(m.filePath), false
	if label == "/" || label == "." || label == "" {
		label = m.tr("files.root")
	}
	if items := m.filteredFiles(); len(items) > 0 && m.fileCursor < len(items) {
		target, label, isFile = items[m.fileCursor].Path, items[m.fileCursor].Name, !items[m.fileCursor].IsDir
	}
	return m.toggleBookmark(config.Bookmark{Label: label, Kind: "files", Path: target, IsFile: isFile})
}

func (m Model) toggleBookmarkForGroup() (tea.Model, tea.Cmd) {
	items := m.filteredGroups()
	if len(items) == 0 || m.groupCursor >= len(items) {
		return m, nil
	}
	sel := items[m.groupCursor]
	fp := sel.FilesPath
	if fp == "" {
		fp = "/Groups/" + sel.Name
	}
	return m.toggleBookmark(config.Bookmark{Label: sel.Name, Kind: "group", Path: fp})
}

func (m Model) openBookmark(bm config.Bookmark) (tea.Model, tea.Cmd) {
	target := strings.TrimSpace(bm.Path)
	if target == "" {
		target = "/"
	}
	m.activeTab, m.focusDetail = tabFiles, false
	m.showFolderPicker, m.showActionMenu, m.showSpotlight, m.searching = false, false, false, false
	m.searchQuery = ""
	m.searchInput.SetValue("")
	m.resizeViewport()
	if bm.IsFile {
		parent := path.Dir(strings.TrimRight(target, "/"))
		if parent == "" || parent == "." {
			parent = "/"
		}
		m.pendingSelectFilePath = target
		return m.navigateFiles(parent)
	}
	m.pendingSelectFilePath = ""
	return m.navigateFiles(target)
}

func (m Model) profileGroupList() []string {
	if m.profile != nil && len(m.profile.Groups) > 0 {
		return m.profile.Groups
	}
	if len(m.groups) > 0 {
		out := make([]string, 0, len(m.groups))
		for _, g := range m.groups {
			out = append(out, g.Name)
		}
		return out
	}
	return nil
}

func (m Model) openProfileGroup(idx int) (tea.Model, tea.Cmd) {
	groupList := m.profileGroupList()
	if idx < 0 || idx >= len(groupList) {
		return m, nil
	}
	m.profileGroupCursor = idx
	name := groupList[idx]
	target := "/Groups/" + name
	for _, g := range m.groups {
		if strings.EqualFold(g.Name, name) && strings.TrimSpace(g.FilesPath) != "" {
			target = g.FilesPath
			break
		}
	}
	m.activeTab, m.focusDetail = tabFiles, false
	m.showFolderPicker, m.showActionMenu, m.showSpotlight, m.searching = false, false, false, false
	m.searchQuery, m.pendingSelectFilePath = "", ""
	m.searchInput.SetValue("")
	m.resizeViewport()
	return m.navigateFiles(target)
}

func (m Model) findExamCalendarIdx() int {
	for i, c := range m.calendars {
		low := strings.ToLower(c.Name + " " + c.ID)
		for _, kw := range []string{"exam", "klausur", "prüfung", "pruefung", "klassenarbeit", "test"} {
			if strings.Contains(low, kw) {
				return i + 1
			}
		}
	}
	return 0
}

func (m Model) selectCalendarSource(idx int) (tea.Model, tea.Cmd) {
	if idx < 0 || idx >= len(m.calendars)+1 {
		return m, nil
	}
	m.calSourceIdx, m.calDayEvCursor = idx, 0
	m.clampCursors()
	name := m.tr("cal.all_sources")
	if idx > 0 {
		name = m.calendars[idx-1].Name
	}
	return m.withToast(m.tr("cal.calendar")+": "+name, false)
}

func (m Model) toggleExamCalendarSource() (tea.Model, tea.Cmd) {
	idx := m.findExamCalendarIdx()
	if idx == 0 {
		return m.withToast(m.tr("toast.no_exam_cal"), true)
	}
	if m.calSourceIdx == idx {
		return m.selectCalendarSource(0)
	}
	return m.selectCalendarSource(idx)
}

type exportPreset struct{ id, kind, label, desc string }

func (m Model) exportPresets() []exportPreset {
	return []exportPreset{
		{"cal:ics", "calendar", m.tr("exp.cal_ics"), m.tr("exp.cal_ics_desc")},
		{"cal:json", "calendar", m.tr("exp.cal_json"), m.tr("exp.cal_json_desc")},
		{"mail:json", "mail", m.tr("exp.mail_json"), m.tr("exp.mail_json_desc")},
		{"groups:csv", "groups", m.tr("exp.groups_csv"), m.tr("exp.groups_csv_desc")},
		{"tasks:json", "tasks", m.tr("exp.tasks_json"), m.tr("exp.tasks_json_desc")},
		{"users:csv", "user", m.tr("exp.users_csv"), m.tr("exp.users_csv_desc")},
	}
}

func (m Model) runSelectedExport() (tea.Model, tea.Cmd) {
	opts := m.exportPresets()
	if m.exportCursor < 0 || m.exportCursor >= len(opts) {
		return m, nil
	}
	switch opts[m.exportCursor].id {
	case "cal:ics":
		return m.startLoading(exportEventsICSCmd(m.exportsDir, m.events))
	case "cal:json":
		return m.startLoading(exportJSONCmd(m.exportsDir, "iserv-calendar", len(m.events), m.events))
	case "mail:json":
		return m.startLoading(exportJSONCmd(m.exportsDir, "iserv-mail", len(m.emails), m.emails))
	case "groups:csv":
		rows := make([][]string, 0, len(m.groups))
		for _, g := range m.groups {
			rows = append(rows, []string{g.ID, g.Name, g.Account, g.Owner, strconv.Itoa(g.MemberCount), g.FilesPath})
		}
		return m.startLoading(exportCSVCmd(m.exportsDir, "iserv-groups", []string{"ID", "Name", "Account", "Owner", "Members", "FilesPath"}, rows))
	case "tasks:json":
		return m.startLoading(exportJSONCmd(m.exportsDir, "iserv-tasks", len(m.tasks), m.tasks))
	case "users:csv":
		rows := make([][]string, 0, len(m.userResults))
		for _, u := range m.userResults {
			rows = append(rows, []string{u.Account, u.FullName, u.Email, u.Role, u.Department})
		}
		return m.startLoading(exportCSVCmd(m.exportsDir, "iserv-users", []string{"Account", "FullName", "Email", "Role", "Department"}, rows))
	}
	return m, nil
}

func (m *Model) mergeAndSaveSpotlight(entries []config.SpotlightEntry) {
	if len(entries) == 0 {
		return
	}
	m.spotlightCache = config.MergeSpotlightEntries(m.spotlightCache, entries, 400)
	if m.saveSpotlight != nil {
		if err := m.saveSpotlight(m.domain(), m.username(), m.spotlightCache); err != nil {
			return
		}
	}
}

func (m *Model) indexEmailsForSpotlight(emails []iserv.EmailSummary) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(emails))
	for _, em := range emails {
		entries = append(entries, config.SpotlightEntry{
			Kind:      "Mail",
			Title:     nonEmptyOrDash(em.Subject),
			Subtitle:  firstNonEmpty(em.From.Name, em.From.Email),
			Path:      firstNonEmpty(em.Folder, m.currentFolder()),
			ID:        em.UID,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func (m *Model) indexGroupsForSpotlight(groups []iserv.Group) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(groups))
	for _, g := range groups {
		fp := g.FilesPath
		if fp == "" {
			fp = "/Groups/" + g.Name
		}
		entries = append(entries, config.SpotlightEntry{
			Kind:      "Group",
			Title:     g.Name,
			Subtitle:  g.Description,
			Path:      fp,
			ID:        g.ID,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func (m *Model) indexFilesForSpotlight(files []iserv.FileEntry) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(files))
	for _, f := range files {
		kind := "File"
		if f.IsDir {
			kind = "Folder"
		}
		entries = append(entries, config.SpotlightEntry{
			Kind:      kind,
			Title:     f.Name,
			Subtitle:  f.Path,
			Path:      f.Path,
			IsDir:     f.IsDir,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func (m *Model) indexEventsForSpotlight(events []iserv.CalendarEvent) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(events))
	for _, ev := range events {
		entries = append(entries, config.SpotlightEntry{
			Kind:      "Event",
			Title:     ev.Title,
			Subtitle:  ev.Start.Local().Format("02.01.2006 15:04"),
			ID:        ev.ID,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func (m *Model) indexTasksForSpotlight(tasks []iserv.TaskSummary) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(tasks))
	for _, t := range tasks {
		entries = append(entries, config.SpotlightEntry{
			Kind:      "Task",
			Title:     t.Title,
			Subtitle:  t.DueDate,
			ID:        t.ID,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func (m *Model) indexNotificationsForSpotlight(items []iserv.Notification) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(items))
	for _, n := range items {
		entries = append(entries, config.SpotlightEntry{
			Kind:      "Alert",
			Title:     n.Title,
			Subtitle:  n.Module,
			ID:        n.ID,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func (m *Model) indexUsersForSpotlight(users []iserv.DirectoryUser) {
	now := time.Now().Unix()
	entries := make([]config.SpotlightEntry, 0, len(users))
	for _, u := range users {
		entries = append(entries, config.SpotlightEntry{
			Kind:      "User",
			Title:     firstNonEmpty(u.FullName, u.Account),
			Subtitle:  u.Email,
			ID:        u.Account,
			UpdatedAt: now,
		})
	}
	m.mergeAndSaveSpotlight(entries)
}

func spotlightDedupKey(tab Tab, pathVal, id, title string) string {
	if pathVal != "" && (tab == tabFiles || tab == tabGroups) {
		return fmt.Sprintf("%d|p:%s", tab, strings.ToLower(pathVal))
	}
	if id != "" {
		return fmt.Sprintf("%d|i:%s|%s", tab, strings.ToLower(pathVal), strings.ToLower(id))
	}
	return fmt.Sprintf("%d|t:%s", tab, strings.ToLower(strings.TrimSpace(title)))
}

func (m Model) spotlightResults() []spotlightItem {
	q := strings.ToLower(strings.TrimSpace(m.spotlightInput.Value()))
	var items []spotlightItem
	seen := make(map[string]struct{}, 64)
	addLive := func(it spotlightItem) {
		seen[spotlightDedupKey(it.targetTab, it.path, it.id, it.title)] = struct{}{}
		items = append(items, it)
	}

	bmIc, bmCol := SemanticIcon("bookmark", m.theme, m.iconSet)
	for i, bm := range m.bookmarks {
		tab := tabFiles
		if bm.Kind == "group" {
			tab = tabGroups
		}
		addLive(spotlightItem{icon: bmIc, iconCol: bmCol, kind: "Bookmark", title: bm.Label, subtitle: bm.Path, targetTab: tab, index: i, path: bm.Path})
	}
	mailIc, mailCol := SemanticIcon("mail", m.theme, m.iconSet)
	for i, em := range m.emails {
		addLive(spotlightItem{icon: mailIc, iconCol: mailCol, kind: "Mail", title: nonEmptyOrDash(em.Subject), subtitle: firstNonEmpty(em.From.Name, em.From.Email), targetTab: tabEmail, index: i, path: em.Folder, id: em.UID})
	}
	grpIc, grpCol := SemanticIcon("group", m.theme, m.iconSet)
	for i, g := range m.groups {
		fp := g.FilesPath
		if fp == "" {
			fp = "/Groups/" + g.Name
		}
		addLive(spotlightItem{icon: grpIc, iconCol: grpCol, kind: "Group", title: g.Name, subtitle: g.Description, targetTab: tabGroups, index: i, path: fp, id: g.ID})
	}
	for i, f := range m.files {
		ic, col, kindLbl := FileIcon(f, m.theme, m.iconSet)
		addLive(spotlightItem{icon: ic, iconCol: col, kind: kindLbl, title: f.Name, subtitle: f.Path, targetTab: tabFiles, index: i, path: f.Path, isDir: f.IsDir})
	}
	calIc, calCol := SemanticIcon("calendar", m.theme, m.iconSet)
	for i, ev := range m.events {
		addLive(spotlightItem{icon: calIc, iconCol: calCol, kind: "Event", title: ev.Title, subtitle: ev.Start.Local().Format("02.01.2006 15:04"), targetTab: tabCalendar, index: i, id: ev.ID})
	}
	taskIc, taskCol := SemanticIcon("task", m.theme, m.iconSet)
	for i, t := range m.tasks {
		addLive(spotlightItem{icon: taskIc, iconCol: taskCol, kind: "Task", title: t.Title, subtitle: t.DueDate, targetTab: tabTasks, index: i, id: t.ID})
	}
	for i, n := range m.notifications {
		ic, col := NotifIcon(n.Module, n.Read, m.theme, m.iconSet)
		addLive(spotlightItem{icon: ic, iconCol: col, kind: "Alert", title: n.Title, subtitle: n.Message, targetTab: tabNotifications, index: i, id: n.ID})
	}
	usrIc, usrCol := SemanticIcon("user", m.theme, m.iconSet)
	for i, u := range m.userResults {
		addLive(spotlightItem{icon: usrIc, iconCol: usrCol, kind: "User", title: firstNonEmpty(u.FullName, u.Account), subtitle: u.Email, targetTab: tabTools, index: i, id: u.Account})
	}

	// Append per-account persisted metadata index entries (paths/titles/IDs only) for
	// modules and visited directories that haven't been re-fetched in this session yet.
	for _, ce := range m.spotlightCache {
		var it spotlightItem
		switch ce.Kind {
		case "Mail":
			it = spotlightItem{icon: mailIc, iconCol: mailCol, kind: "Mail", title: ce.Title, subtitle: ce.Subtitle, path: ce.Path, id: ce.ID, targetTab: tabEmail, index: -1, cached: true}
		case "Group":
			it = spotlightItem{icon: grpIc, iconCol: grpCol, kind: "Group", title: ce.Title, subtitle: ce.Subtitle, path: ce.Path, id: ce.ID, targetTab: tabGroups, index: -1, cached: true}
		case "Folder", "File":
			ic, col, kindLbl := FileIcon(iserv.FileEntry{Name: ce.Title, Path: ce.Path, IsDir: ce.IsDir}, m.theme, m.iconSet)
			it = spotlightItem{icon: ic, iconCol: col, kind: kindLbl, title: ce.Title, subtitle: ce.Path, path: ce.Path, targetTab: tabFiles, index: -1, cached: true, isDir: ce.IsDir}
		case "Event":
			it = spotlightItem{icon: calIc, iconCol: calCol, kind: "Event", title: ce.Title, subtitle: ce.Subtitle, id: ce.ID, targetTab: tabCalendar, index: -1, cached: true}
		case "Task":
			it = spotlightItem{icon: taskIc, iconCol: taskCol, kind: "Task", title: ce.Title, subtitle: ce.Subtitle, id: ce.ID, targetTab: tabTasks, index: -1, cached: true}
		case "Alert":
			ic, col := NotifIcon(ce.Subtitle, false, m.theme, m.iconSet)
			it = spotlightItem{icon: ic, iconCol: col, kind: "Alert", title: ce.Title, subtitle: ce.Subtitle, id: ce.ID, targetTab: tabNotifications, index: -1, cached: true}
		case "User":
			it = spotlightItem{icon: usrIc, iconCol: usrCol, kind: "User", title: ce.Title, subtitle: ce.Subtitle, id: ce.ID, targetTab: tabTools, index: -1, cached: true}
		default:
			continue
		}
		if _, dup := seen[spotlightDedupKey(it.targetTab, it.path, it.id, it.title)]; dup {
			continue
		}
		seen[spotlightDedupKey(it.targetTab, it.path, it.id, it.title)] = struct{}{}
		items = append(items, it)
	}

	if q == "" {
		if len(items) > 20 {
			return items[:20]
		}
		return items
	}
	var filtered []spotlightItem
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.kind+" "+it.title+" "+it.subtitle+" "+it.path), q) {
			filtered = append(filtered, it)
		}
	}
	return filtered
}

func (m Model) jumpToSpotlightItem(it spotlightItem) (tea.Model, tea.Cmd) {
	m.showSpotlight = false
	m.spotlightInput.Blur()
	m.searchQuery = ""
	m.searchInput.SetValue("")

	if it.kind == "Bookmark" && it.index >= 0 && it.index < len(m.bookmarks) {
		return m.openBookmark(m.bookmarks[it.index])
	}
	if it.cached {
		return m.jumpToCachedSpotlightItem(it)
	}
	switch it.targetTab {
	case tabEmail:
		m.activeTab = tabEmail
		m.emailCursor = clampIdx(it.index, len(m.emails))
		m.resizeViewport()
		if it.index >= 0 && it.index < len(m.emails) {
			sel := m.emails[it.index]
			return m.startLoading(fetchEmailDetailCmd(m.ctx, m.client, sel.Folder, sel.UID))
		}
	case tabGroups:
		m.activeTab, m.groupCursor = tabGroups, clampIdx(it.index, len(m.groups))
		m.resizeViewport()
	case tabFiles:
		m.activeTab, m.fileCursor = tabFiles, clampIdx(it.index, len(m.files))
		m.resizeViewport()
	case tabCalendar:
		m.activeTab, m.calFilter, m.calGridMode = tabCalendar, calFilterAll, false
		m.eventCursor = clampIdx(it.index, len(m.events))
		m.resizeViewport()
	case tabTasks:
		m.activeTab = tabTasks
		m.taskCursor = clampIdx(it.index, len(m.tasks))
		m.resizeViewport()
		if it.index >= 0 && it.index < len(m.tasks) {
			return m.startLoading(fetchTaskDetailCmd(m.ctx, m.client, m.tasks[it.index].ID))
		}
	case tabNotifications:
		m.activeTab, m.notifUnreadOnly = tabNotifications, false
		m.notifCursor = clampIdx(it.index, len(m.notifications))
		m.resizeViewport()
	case tabTools:
		m.activeTab, m.toolSub = tabTools, toolSearch
		m.userCursor = clampIdx(it.index, len(m.userResults))
		m.resizeViewport()
	default:
	}
	return m, nil
}

func (m Model) jumpToCachedSpotlightItem(it spotlightItem) (tea.Model, tea.Cmd) {
	switch it.targetTab {
	case tabFiles:
		m.activeTab, m.focusDetail = tabFiles, false
		m.resizeViewport()
		target := strings.TrimSpace(it.path)
		if target == "" {
			target = "/"
		}
		if it.isDir {
			m.pendingSelectFilePath = ""
			return m.navigateFiles(target)
		}
		parent := path.Dir(strings.TrimRight(target, "/"))
		if parent == "" || parent == "." {
			parent = "/"
		}
		m.pendingSelectFilePath = target
		return m.navigateFiles(parent)

	case tabGroups:
		if it.path != "" {
			m.activeTab, m.focusDetail = tabFiles, false
			m.resizeViewport()
			return m.navigateFiles(it.path)
		}
		return m.switchTab(tabGroups)

	case tabEmail:
		m.activeTab, m.focusDetail = tabEmail, false
		m.resizeViewport()
		folder := firstNonEmpty(it.path, m.currentFolder(), "INBOX")
		cmds := []tea.Cmd{fetchFoldersCmd(m.ctx, m.client), fetchEmailsCmd(m.ctx, m.client, folder)}
		if it.id != "" {
			cmds = append(cmds, fetchEmailDetailCmd(m.ctx, m.client, folder, it.id))
		}
		return m.startLoading(cmds...)

	case tabCalendar:
		return m.switchTab(tabCalendar)

	case tabTasks:
		m.activeTab, m.focusDetail = tabTasks, false
		m.resizeViewport()
		cmds := []tea.Cmd{fetchTasksCmd(m.ctx, m.client, m.taskStatus)}
		if it.id != "" {
			cmds = append(cmds, fetchTaskDetailCmd(m.ctx, m.client, it.id))
		}
		return m.startLoading(cmds...)

	case tabNotifications:
		return m.switchTab(tabNotifications)

	case tabTools:
		m.activeTab, m.toolSub = tabTools, toolSearch
		m.userSearchInput.SetValue(it.title)
		m.resizeViewport()
		if q := strings.TrimSpace(it.title); q != "" {
			return m.startLoading(searchUsersCmd(m.ctx, m.client, q))
		}
	default:
	}
	return m, nil
}
