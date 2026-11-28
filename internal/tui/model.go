// Package tui implements the interactive Bubble Tea terminal interface for IServ.
package tui

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"

	"github.com/IServify/iserv-cli/internal/config"
	"github.com/IServify/iserv-cli/internal/fonts"
	"github.com/IServify/iserv-cli/internal/safeio"
)

const (
	// MinTermWidth is the minimum terminal column count required to render the TUI.
	MinTermWidth = 100
	// MinTermHeight is the minimum terminal row count required to render the TUI.
	MinTermHeight = 25
)

type screenMode int

const (
	screenLogin screenMode = iota
	screenDashboard
)

// Tab identifies one of the 8 IServ workspace tabs.
type Tab int

const (
	tabProfile       Tab = iota // 1
	tabEmail                    // 2
	tabGroups                   // 3
	tabFiles                    // 4
	tabCalendar                 // 5
	tabTasks                    // 6
	tabNotifications            // 7
	tabTools                    // 8
	tabCount
)

type toolSubTab int

const (
	toolSearch toolSubTab = iota
	toolDiagnostics
	toolExport
	toolCount
)

type calTimeFilter int

const (
	calFilterAll calTimeFilter = iota
	calFilterUpcoming
	calFilterWeek
	calFilterMonth
	calFilterPast
)

func (f calTimeFilter) label(lang string) string {
	switch f {
	case calFilterUpcoming:
		return tr(lang, "cal.upcoming")
	case calFilterWeek:
		return "7d"
	case calFilterMonth:
		return "30d"
	case calFilterPast:
		return tr(lang, "cal.past")
	default:
		return tr(lang, "cal.all")
	}
}

type actionItem struct {
	id, icon, label, shortcut string
	iconCol                   lipgloss.Color
}

type spotlightItem struct {
	icon, kind, title, subtitle, path, id string
	iconCol                               lipgloss.Color
	targetTab                             Tab
	index                                 int
	cached                                bool
	isDir                                 bool
}

// Options configures the initial state and dependencies of the Bubble Tea [Model].
type Options struct {
	Context          context.Context
	Domain           string
	Username         string
	Password         string
	InitialTheme     string
	InitialIconSet   string
	InitialLang      string
	InitialBookmarks []config.Bookmark
	DownloadsDir     string
	ExportsDir       string
	Connect          ConnectFunc
	SaveCfg          func(config.SavedConfig) error
	LoadSpotlight    func(domain, user string) []config.SpotlightEntry
	SaveSpotlight    func(domain, user string, entries []config.SpotlightEntry) error
	OpenBrowser      func(string) error
	CopyClipboard    func(string) error
	InstallFont      FontInstallerFunc
	HasNerdFont      func() bool
}

// Model is the root Bubble Tea model for iserv-cli.
type Model struct {
	ctx           context.Context
	zones         *zone.Manager
	mode          screenMode
	themeName     string
	theme         Theme
	iconSet       string
	lang          string
	connect       ConnectFunc
	saveCfg       func(config.SavedConfig) error
	loadSpotlight func(domain, user string) []config.SpotlightEntry
	saveSpotlight func(domain, user string, entries []config.SpotlightEntry) error
	openBrowser   func(string) error
	copyClipboard func(string) error
	installFont   FontInstallerFunc
	hasNerdFont   func() bool
	downloadsDir  string
	exportsDir    string

	login   LoginModel
	client  IServClient
	spinner spinner.Model

	width  int
	height int

	activeTab             Tab
	showHelp              bool
	showSettings          bool
	settingsCursor        int
	confirmNerdInstall    bool
	confirmNerdYes        bool
	fontJustInstalled     bool
	showFolderPicker      bool
	folderPickerCursor    int
	showCalSourcePicker   bool
	calSourcePickerCursor int
	showActionMenu        bool
	actionMenuCursor      int
	actionMenuItems       []actionItem
	showSpotlight         bool
	spotlightInput        textinput.Model
	spotlightCursor       int
	spotlightCache        []config.SpotlightEntry
	focusDetail           bool
	loadingCount          int

	searching   bool
	searchInput textinput.Model
	searchQuery string

	toastSeq   int
	toastText  string
	toastIsErr bool

	profile         *iserv.Profile
	folders         []iserv.Folder
	folderIdx       int
	emails          []iserv.EmailSummary
	emailPage       *iserv.EmailPage
	emailCursor     int
	emailDetail     *iserv.EmailDetail
	emailsLoaded    bool
	filePath        string
	files           []iserv.FileEntry
	fileCursor      int
	filesLoaded     bool
	filesLoading    bool
	filesReqSeq     int
	fileHistory     []string
	fileHistoryIdx  int
	navigatingHist  bool
	groups          []iserv.Group
	groupCursor     int
	groupDetail     *iserv.GroupDetail
	groupsLoaded    bool
	calendars       []iserv.CalendarSource
	events          []iserv.CalendarEvent
	eventCursor     int
	calStart        time.Time
	calEnd          time.Time
	calFilter       calTimeFilter
	calSourceIdx    int
	calGridMode     bool
	calGridDate     time.Time
	calDayEvCursor  int
	calLoaded       bool
	taskStatus      iserv.TaskStatus
	tasks           []iserv.TaskSummary
	taskCursor      int
	taskDetail      *iserv.TaskDetail
	tasksLoaded     bool
	notifications   []iserv.Notification
	notifCursor     int
	notifUnreadOnly bool
	notifLoaded     bool
	seenNotifIDs    map[string]struct{}
	autoPollNotifs  bool

	toolSub           toolSubTab
	userSearchInput   textinput.Model
	userSearchFocused bool
	userResults       []iserv.DirectoryUser
	userCursor        int
	diagResults       []diagProbe
	exportCursor      int

	bookmarks             []config.Bookmark
	bookmarkCursor        int
	profileGroupCursor    int
	profileFocusGroups    bool
	pendingSelectFilePath string

	detailViewport viewport.Model

	autoLogin bool
	initDom   string
	initUser  string
	initPass  string
}

// NewModel initializes the iserv-cli Bubble Tea model with safe defaults.
func NewModel(opts Options) Model {
	theme := ThemeByName(cmp.Or(opts.InitialTheme, "Catppuccin"))
	iconSet := ResolveIconSet(opts.InitialIconSet)
	lang := NormalizeLang(opts.InitialLang)
	zm := zone.New()

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(theme.Cyan)

	newInput := func(prompt, placeholder string, width int) textinput.Model {
		in := textinput.New()
		in.Prompt = prompt
		in.Placeholder = placeholder
		in.PromptStyle = theme.SectionLabel
		in.TextStyle = theme.RowNormal
		in.Width = width
		return in
	}

	nowLocal := time.Now()
	todayLocal := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, nowLocal.Location())
	nowDay := time.Now().UTC().Truncate(24 * time.Hour)

	saveFn := opts.SaveCfg
	if saveFn == nil {
		saveFn = config.SaveSaved
	}
	loadSpotFn := opts.LoadSpotlight
	if loadSpotFn == nil {
		loadSpotFn = config.LoadSpotlightCache
	}
	saveSpotFn := opts.SaveSpotlight
	if saveSpotFn == nil {
		saveSpotFn = config.SaveSpotlightCache
	}
	openFn := opts.OpenBrowser
	if openFn == nil {
		openFn = OpenInBrowser
	}
	copyFn := opts.CopyClipboard
	if copyFn == nil {
		copyFn = CopyToClipboard
	}
	installFn := opts.InstallFont
	if installFn == nil {
		installFn = fonts.InstallSymbolsNerdFont
	}
	hasNerdFn := opts.HasNerdFont
	if hasNerdFn == nil {
		hasNerdFn = fonts.HasNerdFont
	}

	loginModel := NewLoginModel(opts.Domain, opts.Username, opts.Password, theme, zm)
	loginModel.lang = lang
	loginModel.width = 118
	loginModel.height = 34

	baseCtx := opts.Context
	if baseCtx == nil {
		baseCtx = context.Background()
	}

	return Model{
		ctx:             baseCtx,
		zones:           zm,
		mode:            screenLogin,
		themeName:       theme.Name,
		theme:           theme,
		iconSet:         iconSet,
		lang:            lang,
		connect:         opts.Connect,
		saveCfg:         saveFn,
		loadSpotlight:   loadSpotFn,
		saveSpotlight:   saveSpotFn,
		openBrowser:     openFn,
		copyClipboard:   copyFn,
		installFont:     installFn,
		hasNerdFont:     hasNerdFn,
		downloadsDir:    cmp.Or(opts.DownloadsDir, safeio.DefaultDownloadsDir),
		exportsDir:      cmp.Or(opts.ExportsDir, safeio.DefaultExportsDir),
		login:           loginModel,
		spinner:         sp,
		width:           118,
		height:          34,
		activeTab:       tabProfile,
		searchInput:     newInput("/ ", "filter...", 40),
		spotlightInput:  newInput("> ", "Search across mail, groups, files, calendar, tasks, users...", 52),
		userSearchInput: newInput("@ ", "Search school users by name or email (Enter to search)...", 48),
		filePath:        "/",
		calStart:        nowDay.AddDate(0, -6, 0),
		calEnd:          nowDay.AddDate(1, 0, 0),
		calFilter:       calFilterAll,
		calGridDate:     todayLocal,
		taskStatus:      iserv.TaskStatusCurrent,
		seenNotifIDs:    make(map[string]struct{}),
		autoPollNotifs:  true,
		bookmarks:       slices.Clone(opts.InitialBookmarks),
		detailViewport:  viewport.New(50, 20),
		autoLogin:       opts.Domain != "" && opts.Username != "" && opts.Password != "",
		initDom:         opts.Domain,
		initUser:        opts.Username,
		initPass:        opts.Password,
	}
}

// Close releases background zone-tracking resources held by the model.
func (m Model) Close() {
	if m.zones != nil {
		m.zones.Close()
	}
}

func (m Model) mark(id, content string) string {
	if m.zones == nil || id == "" || content == "" {
		return content
	}
	return m.zones.Mark(id, content)
}

func (m Model) hit(msg tea.MouseMsg, id string) bool {
	return m.zones != nil && m.zones.Get(id).InBounds(msg)
}

func (m Model) isTooSmall() bool {
	return (m.width > 0 && m.width < MinTermWidth) || (m.height > 0 && m.height < MinTermHeight)
}

// Init starts auto-login when credentials are pre-supplied, or blinks the login cursor.
func (m Model) Init() tea.Cmd {
	if m.autoLogin && m.connect != nil {
		m.login.loading = true
		return tea.Batch(
			m.login.spinner.Tick,
			loginCmd(m.ctx, m.connect, m.initDom, m.initUser, m.initPass),
		)
	}
	return textinput.Blink
}

// View renders the too-small warning, login screen, or authenticated dashboard.
func (m Model) View() string {
	if m.isTooSmall() {
		return m.renderTooSmallView()
	}
	var out string
	if m.mode == screenLogin {
		out = m.login.View(m.width, m.height)
	} else {
		out = m.renderDashboard()
	}
	if m.zones != nil {
		return m.zones.Scan(out)
	}
	return out
}

// Update processes global lifecycle, login, and dashboard messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.login.width = msg.Width
		m.login.height = msg.Height
		m.resizeViewport()
		return m, nil

	case toastClearMsg:
		if msg.seq == m.toastSeq {
			m.toastText = ""
			m.resizeViewport()
		}
		return m, nil

	case clockTickMsg:
		if m.mode == screenDashboard {
			return m, clockTickCmd()
		}
		return m, nil

	case fontInstalledMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast(fmt.Sprintf(m.tr("toast.font_failed"), msg.err), true)
		}
		m.fontJustInstalled = true
		if msg.res.NeedsRestart {
			// Save "nerd" for the next terminal launch without turning the still-open
			// terminal into missing-glyph boxes before it reloads fonts.
			m.persistConfigWithIconSet(m.domain(), m.username(), IconSetNerd)
			return m.withToast(m.tr("toast.font_installed_restart"), false)
		}
		m.iconSet = IconSetNerd
		m.persistConfig(m.domain(), m.username())
		m.resizeViewport()
		return m.withToast(m.tr("toast.font_installed"), false)

	case loginLangChangedMsg:
		m.lang = NormalizeLang(msg.lang)
		m.login.lang = m.lang
		m.persistConfig(m.domain(), m.username())
		return m, nil

	case loginOpenURLMsg:
		return m, openBrowserCmd(m.openBrowser, msg.url, msg.label)

	case loginSubmitMsg:
		cmd := m.login.setLoading(true)
		return m, tea.Batch(cmd, loginCmd(m.ctx, m.connect, msg.domain, msg.username, msg.password))

	case loginResultMsg:
		if msg.err != nil {
			m.login.setError(msg.err)
			return m, nil
		}
		m.login.setLoading(false)
		m.client = msg.client
		m.mode = screenDashboard
		m.persistConfig(msg.domain, msg.user)
		if m.loadSpotlight != nil {
			m.spotlightCache = m.loadSpotlight(msg.domain, msg.user)
		} else {
			m.spotlightCache = nil
		}
		m.loadingCount += 2
		toastCmd := m.setToast(fmt.Sprintf(m.tr("toast.signed_in"), m.client.Username(), m.client.Domain()), false)
		m.resizeViewport()
		return m, tea.Batch(
			m.spinner.Tick,
			fetchProfileCmd(m.ctx, m.client),
			fetchNotificationsCmd(m.ctx, m.client),
			notifPollTickCmd(),
			clockTickCmd(),
			toastCmd,
		)
	}

	if m.isTooSmall() {
		if k, ok := msg.(tea.KeyMsg); ok {
			if s := k.String(); s == "ctrl+c" || s == "q" {
				return m.quitCleanly()
			}
			return m, nil
		}
		if _, ok := msg.(tea.MouseMsg); ok {
			return m, nil
		}
	}

	if m.mode == screenLogin {
		var cmd tea.Cmd
		m.login, cmd = m.login.Update(msg)
		return m, cmd
	}
	return m.updateDashboard(msg)
}

func (m Model) updateDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		if m.loadingCount > 0 {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case notifPollTickMsg:
		if m.client != nil && m.autoPollNotifs {
			return m, tea.Batch(fetchNotificationsCmd(m.ctx, m.client), notifPollTickCmd())
		}
		return m, nil

	case profileLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Profile: "+msg.err.Error(), true)
		}
		m.profile = msg.profile
		return m, nil

	case foldersLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Folders: "+msg.err.Error(), true)
		}
		prevPath := ""
		if len(m.folders) > 0 && m.folderIdx < len(m.folders) {
			prevPath = m.folders[m.folderIdx].Path
		}
		m.folders = msg.folders
		m.folderIdx = 0
		for i, f := range m.folders {
			if (prevPath != "" && f.Path == prevPath) || (prevPath == "" && strings.EqualFold(f.Path, "INBOX")) {
				m.folderIdx = i
				break
			}
		}
		m.folderPickerCursor = clampIdx(m.folderIdx, len(m.folders))
		return m, nil

	case emailsLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Emails: "+msg.err.Error(), true)
		}
		m.emailsLoaded = true
		m.emailPage = msg.page
		if msg.page != nil {
			m.emails = msg.page.Items
		} else {
			m.emails = nil
		}
		m.emailCursor = 0
		m.emailDetail = nil
		m.detailViewport.SetContent(m.theme.MutedText.Render(m.tr("mail.select")))
		m.indexEmailsForSpotlight(m.emails)
		return m, nil

	case emailDetailLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Message: "+msg.err.Error(), true)
		}
		m.emailDetail = msg.detail
		m.detailViewport.SetContent(m.formatEmailDetailForViewport(msg.detail, m.detailViewport.Width))
		m.detailViewport.GotoTop()
		return m, nil

	case filesLoadedMsg:
		m.decLoading()
		if msg.seq != 0 && msg.seq != m.filesReqSeq {
			return m, nil
		}
		m.filesLoading = false
		if msg.err != nil {
			m.navigatingHist = false
			m.pendingSelectFilePath = ""
			return m.withToast("Files: "+msg.err.Error(), true)
		}
		m.filesLoaded = true
		m.filePath = msg.path
		m.files = msg.entries
		m.fileCursor = 0
		if m.pendingSelectFilePath != "" {
			for i, f := range m.files {
				if f.Path == m.pendingSelectFilePath {
					m.fileCursor = i
					break
				}
			}
			m.pendingSelectFilePath = ""
		}
		if !m.navigatingHist {
			if len(m.fileHistory) == 0 || m.fileHistoryIdx >= len(m.fileHistory) || m.fileHistory[m.fileHistoryIdx] != msg.path {
				if m.fileHistoryIdx+1 < len(m.fileHistory) {
					m.fileHistory = m.fileHistory[:m.fileHistoryIdx+1]
				}
				m.fileHistory = append(m.fileHistory, msg.path)
				m.fileHistoryIdx = len(m.fileHistory) - 1
			}
		}
		m.navigatingHist = false
		m.indexFilesForSpotlight(m.files)
		return m, nil

	case fileDownloadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast(fmt.Sprintf(m.tr("toast.download_failed"), msg.err), true)
		}
		return m.withToast(fmt.Sprintf(m.tr("toast.saved"), msg.destPath, formatBytes(msg.bytes)), false)

	case browserOpenedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast(fmt.Sprintf(m.tr("toast.open_failed"), msg.err), true)
		}
		return m.withToast(fmt.Sprintf(m.tr("toast.opened"), cmp.Or(msg.label, msg.target)), false)

	case clipboardCopiedMsg:
		if msg.err != nil {
			return m.withToast(fmt.Sprintf(m.tr("toast.copy_failed"), msg.err), true)
		}
		return m.withToast(fmt.Sprintf(m.tr("toast.copied"), msg.label), false)

	case exportCompletedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast(fmt.Sprintf(m.tr("toast.export_failed"), msg.err), true)
		}
		return m.withToast(fmt.Sprintf(m.tr("toast.export_done"), msg.count, msg.path), false)

	case groupsLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Groups: "+msg.err.Error(), true)
		}
		m.groupsLoaded = true
		m.groups = msg.groups
		m.groupCursor = 0
		m.indexGroupsForSpotlight(m.groups)
		return m, nil

	case groupDetailLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Group info: "+msg.err.Error(), true)
		}
		m.groupDetail = msg.detail
		return m, nil

	case calendarsLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Calendars: "+msg.err.Error(), true)
		}
		m.calendars = msg.sources
		if m.calSourceIdx > len(m.calendars) {
			m.calSourceIdx = 0
		}
		m.clampCursors()
		return m, nil

	case eventsLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Events: "+msg.err.Error(), true)
		}
		m.calLoaded = true
		if !msg.start.IsZero() {
			m.calStart = msg.start
		}
		if !msg.end.IsZero() {
			m.calEnd = msg.end
		}
		m.events = msg.events
		m.eventCursor = m.firstUpcomingEventIdx()
		m.indexEventsForSpotlight(m.events)
		return m, nil

	case tasksLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Tasks: "+msg.err.Error(), true)
		}
		m.tasksLoaded = true
		m.taskStatus = msg.status
		m.tasks = msg.tasks
		m.taskCursor = 0
		m.taskDetail = nil
		m.detailViewport.SetContent(m.theme.MutedText.Render(m.tr("task.select")))
		m.indexTasksForSpotlight(m.tasks)
		return m, nil

	case taskDetailLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Task detail: "+msg.err.Error(), true)
		}
		detail := mergeTaskSummaryFallback(msg.detail, m.tasks)
		m.taskDetail = detail
		m.detailViewport.SetContent(m.formatTaskDetailForViewport(detail, m.detailViewport.Width))
		m.detailViewport.GotoTop()
		return m, nil

	case notificationsLoadedMsg:
		m.decLoading()
		if msg.err != nil {
			if m.activeTab == tabNotifications {
				return m.withToast("Alerts: "+msg.err.Error(), true)
			}
			return m, nil
		}
		wasLoaded := m.notifLoaded
		m.notifLoaded = true
		m.notifications = msg.items
		m.clampCursors()
		m.indexNotificationsForSpotlight(m.notifications)
		var newUnreadTitle string
		for _, n := range msg.items {
			key := notifSeenKey(n)
			if _, seen := m.seenNotifIDs[key]; wasLoaded && !n.Read && !seen && newUnreadTitle == "" {
				newUnreadTitle = n.Title
			}
			m.seenNotifIDs[key] = struct{}{}
		}
		if wasLoaded && newUnreadTitle != "" {
			return m.withToast(fmt.Sprintf(m.tr("toast.new_alert"), truncate(newUnreadTitle, 44)), false)
		}
		return m, nil

	case notificationMarkedMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Alerts: "+msg.err.Error(), true)
		}
		if msg.markAll {
			for i := range m.notifications {
				m.notifications[i].Read = true
			}
			return m.withToast(m.tr("toast.all_read"), false)
		}
		for i := range m.notifications {
			if m.notifications[i].ID == msg.id {
				m.notifications[i].Read = true
				break
			}
		}
		m.clampCursors()
		return m.withToast(m.tr("toast.one_read"), false)

	case usersSearchResultMsg:
		m.decLoading()
		if msg.err != nil {
			return m.withToast("Search users: "+msg.err.Error(), true)
		}
		m.userResults = m.mergeLocalDirectoryUsers(msg.query, msg.users)
		m.userCursor = 0
		m.indexUsersForSpotlight(m.userResults)
		if len(m.userResults) == 0 {
			return m.withToast(fmt.Sprintf(m.tr("toast.no_users"), msg.query), false)
		}
		return m, nil

	case diagnosticsResultMsg:
		m.decLoading()
		m.diagResults = msg.results
		return m, nil

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tea.KeyMsg:
		return m.handleDashboardKey(msg)
	}

	if m.focusDetail {
		var cmd tea.Cmd
		m.detailViewport, cmd = m.detailViewport.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) switchTab(t Tab) (tea.Model, tea.Cmd) {
	m.activeTab = t
	m.focusDetail = false
	m.showSettings = false
	m.showFolderPicker = false
	m.showCalSourcePicker = false
	m.showActionMenu = false
	m.showSpotlight = false
	m.userSearchFocused = false
	m.userSearchInput.Blur()
	m.searching = false
	m.searchInput.Blur()
	m.searchQuery = ""
	m.searchInput.SetValue("")
	m.resizeViewport()

	switch t {
	case tabProfile:
		if m.profile == nil {
			return m.startLoading(fetchProfileCmd(m.ctx, m.client))
		}
	case tabEmail:
		if m.emailDetail != nil {
			m.detailViewport.SetContent(m.formatEmailDetailForViewport(m.emailDetail, m.detailViewport.Width))
		} else {
			m.detailViewport.SetContent(m.theme.MutedText.Render(m.tr("mail.select")))
		}
		if !m.emailsLoaded {
			return m.startLoading(fetchFoldersCmd(m.ctx, m.client), fetchEmailsCmd(m.ctx, m.client, m.currentFolder()))
		}
	case tabGroups:
		if !m.groupsLoaded {
			return m.startLoading(fetchGroupsCmd(m.ctx, m.client))
		}
	case tabFiles:
		if !m.filesLoaded {
			return m.navigateFiles(m.filePath)
		}
	case tabCalendar:
		if !m.calLoaded {
			return m.startLoading(fetchCalendarsCmd(m.ctx, m.client), fetchEventsCmd(m.ctx, m.client, m.calStart, m.calEnd))
		}
	case tabTasks:
		if m.taskDetail != nil {
			m.detailViewport.SetContent(m.formatTaskDetailForViewport(m.taskDetail, m.detailViewport.Width))
		} else {
			m.detailViewport.SetContent(m.theme.MutedText.Render(m.tr("task.select")))
		}
		if !m.tasksLoaded {
			return m.startLoading(fetchTasksCmd(m.ctx, m.client, m.taskStatus))
		}
	case tabNotifications:
		if !m.notifLoaded {
			return m.startLoading(fetchNotificationsCmd(m.ctx, m.client))
		}
	case tabTools:
		if m.toolSub == toolDiagnostics && len(m.diagResults) == 0 && m.client != nil {
			return m.startLoading(runDiagnosticsCmd(m.ctx, m.client))
		}
	default:
	}
	return m, nil
}

func (m Model) refreshActiveTab() (tea.Model, tea.Cmd) {
	switch m.activeTab {
	case tabProfile:
		return m.startLoading(fetchProfileCmd(m.ctx, m.client))
	case tabEmail:
		return m.startLoading(fetchFoldersCmd(m.ctx, m.client), fetchEmailsCmd(m.ctx, m.client, m.currentFolder()))
	case tabGroups:
		return m.startLoading(fetchGroupsCmd(m.ctx, m.client))
	case tabFiles:
		return m.navigateFiles(m.filePath)
	case tabCalendar:
		return m.startLoading(fetchCalendarsCmd(m.ctx, m.client), fetchEventsCmd(m.ctx, m.client, m.calStart, m.calEnd))
	case tabTasks:
		return m.startLoading(fetchTasksCmd(m.ctx, m.client, m.taskStatus))
	case tabNotifications:
		return m.startLoading(fetchNotificationsCmd(m.ctx, m.client))
	case tabTools:
		if m.toolSub == toolDiagnostics {
			return m.startLoading(runDiagnosticsCmd(m.ctx, m.client))
		}
		if m.toolSub == toolSearch {
			if q := strings.TrimSpace(m.userSearchInput.Value()); q != "" {
				return m.startLoading(searchUsersCmd(m.ctx, m.client, q))
			}
		}
	default:
	}
	return m, nil
}

func (m Model) openSpotlight() (tea.Model, tea.Cmd) {
	m.searching = false
	m.searchInput.Blur()
	m.showSpotlight = true
	m.showSettings = false
	m.showActionMenu = false
	m.showFolderPicker = false
	m.showCalSourcePicker = false
	m.spotlightCursor = 0
	m.spotlightInput.SetValue("")
	m.spotlightInput.Focus()
	return m, textinput.Blink
}

func (m Model) openSettings() (tea.Model, tea.Cmd) {
	m.searching = false
	m.searchInput.Blur()
	m.showSettings = true
	m.confirmNerdInstall = false
	m.confirmNerdYes = true
	m.showHelp = false
	m.showActionMenu = false
	m.showSpotlight = false
	m.showFolderPicker = false
	m.showCalSourcePicker = false
	return m, nil
}

func (m Model) applyTheme(name string) (tea.Model, tea.Cmd) {
	m.theme = ThemeByName(name)
	m.themeName = m.theme.Name
	m.login.theme = m.theme
	m.persistConfig(m.domain(), m.username())
	m.resizeViewport()
	return m.withToast(fmt.Sprintf(m.tr("toast.theme"), m.themeName), false)
}

func (m Model) applyIconSet(set string) (tea.Model, tea.Cmd) {
	m.iconSet = ResolveIconSet(set)
	m.persistConfig(m.domain(), m.username())
	m.resizeViewport()
	return m.withToast(fmt.Sprintf(m.tr("toast.icons"), IconSetLabel(m.iconSet)), false)
}

func (m Model) applyLang(lang string) (tea.Model, tea.Cmd) {
	m.lang = NormalizeLang(lang)
	m.login.lang = m.lang
	m.persistConfig(m.domain(), m.username())
	m.resizeViewport()
	return m.withToast(fmt.Sprintf(m.tr("toast.lang_changed"), LangLabel(m.lang)), false)
}

func (m Model) nerdFontReady() bool {
	if m.fontJustInstalled {
		return true
	}
	return m.hasNerdFont != nil && m.hasNerdFont()
}

func (m Model) executeSettingsRow(idx int) (tea.Model, tea.Cmd) {
	m.settingsCursor = clampIdx(idx, settingsRowCount)
	switch idx {
	case 0:
		return m.applyTheme("Catppuccin")
	case 1:
		return m.applyTheme("Dracula")
	case 2:
		return m.applyIconSet(IconSetUnicode)
	case 3:
		return m.applyIconSet(IconSetEmoji)
	case 4:
		if !m.nerdFontReady() {
			m.confirmNerdInstall = true
			m.confirmNerdYes = true
			return m, nil
		}
		return m.applyIconSet(IconSetNerd)
	case 5:
		return m.applyLang(LangEN)
	case 6:
		return m.applyLang(LangRU)
	case 7:
		return m.applyLang(LangDE)
	case 8:
		return m.installNerdFont()
	}
	return m, nil
}

func (m Model) cycleTheme() (tea.Model, tea.Cmd) {
	return m.applyTheme(NextThemeName(m.themeName))
}

func (m Model) cycleIconSet() (tea.Model, tea.Cmd) {
	return m.applyIconSet(NextIconSet(m.iconSet))
}

func (m Model) cycleLang() (tea.Model, tea.Cmd) {
	return m.applyLang(NextLang(m.lang))
}

func (m Model) installNerdFont() (tea.Model, tea.Cmd) {
	toastCmd := m.setToastWithResize(m.tr("toast.font_installing"), false)
	next, loadCmd := m.startLoading(installFontCmd(m.ctx, m.installFont))
	return next, tea.Batch(toastCmd, loadCmd)
}

func (m Model) domain() string {
	if m.client != nil {
		return m.client.Domain()
	}
	return m.initDom
}

func (m Model) username() string {
	if m.client != nil {
		return m.client.Username()
	}
	return m.initUser
}

func (m Model) persistConfig(dom, user string) {
	m.persistConfigWithIconSet(dom, user, m.iconSet)
}

func (m Model) persistConfigWithIconSet(dom, user, iconSet string) {
	if m.saveCfg == nil {
		return
	}
	if err := m.saveCfg(config.SavedConfig{
		Domain:    dom,
		Username:  user,
		ThemeName: m.themeName,
		IconSet:   iconSet,
		Language:  m.lang,
		Bookmarks: m.bookmarks,
	}); err != nil {
		return
	}
}

func (m Model) navigateFiles(target string) (tea.Model, tea.Cmd) {
	if strings.TrimSpace(target) == "" {
		target = "/"
	}
	m.filesReqSeq++
	if target != m.filePath || !m.filesLoaded {
		m.filePath = target
		m.files = nil
		m.fileCursor = 0
	}
	m.filesLoading = true
	return m.startLoading(fetchFilesCmd(m.ctx, m.client, target, m.filesReqSeq))
}

func mergeTaskSummaryFallback(detail *iserv.TaskDetail, summaries []iserv.TaskSummary) *iserv.TaskDetail {
	if detail == nil {
		return nil
	}
	cp := *detail
	for _, s := range summaries {
		if s.ID != cp.ID {
			continue
		}
		cp.Title = cmp.Or(cp.Title, s.Title)
		cp.StartDate = cmp.Or(cp.StartDate, s.StartDate)
		cp.DueDate = cmp.Or(cp.DueDate, s.DueDate)
		cp.URL = cmp.Or(cp.URL, s.URL)
		if len(cp.Tags) == 0 && len(s.Tags) > 0 {
			cp.Tags = slices.Clone(s.Tags)
		}
		cp.Done = cp.Done || s.Done
		cp.Reviewed = cp.Reviewed || s.Reviewed
		cp.Overdue = cp.Overdue || s.Overdue
		break
	}
	return &cp
}

func (m Model) startLoading(cmds ...tea.Cmd) (tea.Model, tea.Cmd) {
	wasZero := m.loadingCount == 0
	m.loadingCount += len(cmds)
	if wasZero {
		cmds = append([]tea.Cmd{m.spinner.Tick}, cmds...)
	}
	return m, tea.Batch(cmds...)
}

func (m *Model) decLoading() {
	if m.loadingCount > 0 {
		m.loadingCount--
	}
}

func (m *Model) setToast(text string, isErr bool) tea.Cmd {
	m.toastSeq++
	m.toastText = text
	m.toastIsErr = isErr
	return clearToastAfterCmd(m.toastSeq, 4*time.Second)
}

func (m Model) withToast(text string, isErr bool) (tea.Model, tea.Cmd) {
	cmd := m.setToastWithResize(text, isErr)
	return m, cmd
}

func (m *Model) setToastWithResize(text string, isErr bool) tea.Cmd {
	cmd := m.setToast(text, isErr)
	m.resizeViewport()
	return cmd
}

func (m Model) quitCleanly() (tea.Model, tea.Cmd) {
	if m.client != nil {
		parent := m.ctx
		if parent == nil {
			parent = context.Background()
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 3*time.Second)
		defer cancel()
		if err := m.client.Close(ctx); err != nil {
			return m, tea.Quit
		}
	}
	return m, tea.Quit
}

func (m *Model) resizeViewport() {
	_, rightW, bodyH, _ := m.splitDimensions()
	m.searchInput.Width = max(16, m.width-10)
	m.detailViewport.Width = max(20, rightW-4)
	m.detailViewport.Height = max(4, bodyH-5)
	if m.activeTab == tabEmail && m.emailDetail != nil {
		m.detailViewport.SetContent(m.formatEmailDetailForViewport(m.emailDetail, m.detailViewport.Width))
	} else if m.activeTab == tabTasks && m.taskDetail != nil {
		m.detailViewport.SetContent(m.formatTaskDetailForViewport(m.taskDetail, m.detailViewport.Width))
	}
}

func (m Model) hasSubBar() bool { return m.activeTab != tabProfile }

func (m Model) bodyTopY() int {
	y := 3
	if m.hasSubBar() {
		y++
	}
	if m.toastText != "" {
		y++
	}
	if m.searching {
		y += 3
	} else if m.searchQuery != "" {
		y++
	}
	return y
}

func (m Model) currentFolder() string {
	if len(m.folders) > 0 && m.folderIdx < len(m.folders) {
		return m.folders[m.folderIdx].Path
	}
	return "INBOX"
}

func (m Model) unreadNotificationCount() int {
	cnt := 0
	for _, n := range m.notifications {
		if !n.Read {
			cnt++
		}
	}
	return cnt
}

func (m Model) calendarSourceName(id string) string {
	if id == "" {
		return ""
	}
	for _, c := range m.calendars {
		if c.ID == id || strings.EqualFold(c.Name, id) {
			return c.Name
		}
	}
	return id
}

func (m *Model) clampCursors() {
	m.emailCursor = clampIdx(m.emailCursor, len(m.filteredEmails()))
	m.fileCursor = clampIdx(m.fileCursor, len(m.filteredFiles()))
	m.groupCursor = clampIdx(m.groupCursor, len(m.filteredGroups()))
	m.eventCursor = clampIdx(m.eventCursor, len(m.filteredEvents()))
	m.taskCursor = clampIdx(m.taskCursor, len(m.filteredTasks()))
	m.notifCursor = clampIdx(m.notifCursor, len(m.filteredNotifications()))
	m.folderPickerCursor = clampIdx(m.folderPickerCursor, len(m.folders))
	m.actionMenuCursor = clampIdx(m.actionMenuCursor, len(m.actionMenuItems))
	m.spotlightCursor = clampIdx(m.spotlightCursor, len(m.spotlightResults()))
	m.userCursor = clampIdx(m.userCursor, len(m.userResults))
	m.exportCursor = clampIdx(m.exportCursor, len(m.exportPresets()))
	m.bookmarkCursor = clampIdx(m.bookmarkCursor, len(m.bookmarks))
	m.profileGroupCursor = clampIdx(m.profileGroupCursor, len(m.profileGroupList()))
}

func clampIdx(idx, length int) int {
	if length <= 0 || idx < 0 {
		return 0
	}
	if idx >= length {
		return length - 1
	}
	return idx
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func notifSeenKey(n iserv.Notification) string {
	if n.ID != "" {
		return n.ID
	}
	return n.Title + "|" + n.Message + "|" + n.URL
}

func nextTaskStatus(cur iserv.TaskStatus, delta int) iserv.TaskStatus {
	order := []iserv.TaskStatus{iserv.TaskStatusCurrent, iserv.TaskStatusPast, iserv.TaskStatusAll}
	idx := max(slices.Index(order, cur), 0)
	return order[(idx+delta+len(order))%len(order)]
}
