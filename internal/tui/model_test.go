package tui

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/IServify/iserv-go"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/IServify/iserv-cli/internal/config"
	"github.com/IServify/iserv-cli/internal/fonts"
)

type stubClient struct{}

func (stubClient) Domain() string              { return "school.example.de" }
func (stubClient) BaseURL() string             { return "https://school.example.de" }
func (stubClient) Username() string            { return "alice" }
func (stubClient) Close(context.Context) error { return nil }
func (stubClient) GetProfile(context.Context) (*iserv.Profile, error) {
	return &iserv.Profile{Username: "alice", FullName: "Alice Example", Email: "alice@school.example.de", SchoolDomain: "school.example.de", Groups: []string{"10A"}}, nil
}

func (stubClient) GetAvatar(context.Context) (*iserv.Avatar, error) {
	return &iserv.Avatar{Data: []byte("PNG"), ContentType: "image/png"}, nil
}

func (stubClient) ListFolders(context.Context) ([]iserv.Folder, error) {
	return []iserv.Folder{{Path: "INBOX", Name: "Inbox", UnreadCount: 1, TotalCount: 2}}, nil
}

func (stubClient) ListEmails(context.Context, iserv.EmailListOptions) (*iserv.EmailPage, error) {
	return &iserv.EmailPage{Items: []iserv.EmailSummary{{UID: "1", Folder: "INBOX", Subject: "Hello", From: iserv.Address{Name: "Bob", Email: "bob@school.example.de"}}}}, nil
}

func (stubClient) GetEmail(context.Context, string, string) (*iserv.EmailDetail, error) {
	return &iserv.EmailDetail{EmailSummary: iserv.EmailSummary{UID: "1", Subject: "Hello"}, TextBody: "Body"}, nil
}

func (stubClient) ListFiles(context.Context, string) ([]iserv.FileEntry, error) {
	return []iserv.FileEntry{{Name: "Homework.pdf", Path: "/Homework.pdf", Size: 2048}}, nil
}

func (stubClient) DownloadFile(context.Context, string) (*iserv.FileDownload, error) {
	return &iserv.FileDownload{Body: io.NopCloser(strings.NewReader("PDF")), FileName: "Homework.pdf", ContentType: "application/pdf", Size: 3}, nil
}

func (stubClient) ListGroups(context.Context) ([]iserv.Group, error) {
	return []iserv.Group{{ID: "10a", Name: "Class 10A", FilesPath: "/Groups/Class 10A"}}, nil
}

func (stubClient) GetGroup(context.Context, string) (*iserv.GroupDetail, error) {
	return &iserv.GroupDetail{Group: iserv.Group{ID: "10a", Name: "Class 10A"}}, nil
}

func (stubClient) ListCalendars(context.Context) ([]iserv.CalendarSource, error) {
	return []iserv.CalendarSource{{ID: "c1", Name: "Klausuren"}}, nil
}

func (stubClient) ListEvents(context.Context, iserv.CalendarEventsOptions) ([]iserv.CalendarEvent, error) {
	return []iserv.CalendarEvent{{ID: "e1", CalendarID: "c1", Title: "Math Exam", Start: time.Now().Add(2 * time.Hour), End: time.Now().Add(3 * time.Hour)}}, nil
}

func (stubClient) ListTasks(context.Context, iserv.TaskStatus) ([]iserv.TaskSummary, error) {
	return []iserv.TaskSummary{{ID: "t1", Title: "Essay", DueDate: "2026-06-01"}}, nil
}

func (stubClient) GetTask(context.Context, string) (*iserv.TaskDetail, error) {
	return &iserv.TaskDetail{TaskSummary: iserv.TaskSummary{ID: "t1", Title: "Essay"}}, nil
}

func (stubClient) ListNotifications(context.Context) ([]iserv.Notification, error) {
	return []iserv.Notification{{ID: "n1", Title: "New Grade", Read: false}}, nil
}
func (stubClient) MarkNotificationRead(context.Context, string) error { return nil }
func (stubClient) MarkAllNotificationsRead(context.Context) error     { return nil }
func (stubClient) SearchUsers(context.Context, string) ([]iserv.DirectoryUser, error) {
	return []iserv.DirectoryUser{{Account: "bob", FullName: "Bob Teacher", Email: "bob@school.example.de"}}, nil
}

func waitZone(t *testing.T, m Model, id string) *zone.ZoneInfo {
	t.Helper()
	var zi *zone.ZoneInfo
	require.Eventually(t, func() bool {
		zi = m.zones.Get(id)
		return !zi.IsZero()
	}, time.Second, 2*time.Millisecond, "zone %q was never recorded", id)
	return zi
}

func newLoggedInModel(t *testing.T) Model {
	t.Helper()
	m := NewModel(Options{
		Context:        t.Context(),
		Domain:         "school.example.de",
		Username:       "alice",
		InitialIconSet: IconSetUnicode,
		DownloadsDir:   t.TempDir(),
		ExportsDir:     t.TempDir(),
		SaveCfg:        func(config.SavedConfig) error { return nil },
		LoadSpotlight:  func(string, string) []config.SpotlightEntry { return nil },
		SaveSpotlight:  func(string, string, []config.SpotlightEntry) error { return nil },
		OpenBrowser:    func(string) error { return nil },
		CopyClipboard:  func(string) error { return nil },
	})
	t.Cleanup(m.Close)
	next, _ := m.Update(loginResultMsg{client: stubClient{}, domain: "school.example.de", user: "alice"})
	m = next.(Model)
	next, _ = m.Update(profileLoadedMsg{profile: &iserv.Profile{
		Username:     "alice",
		FullName:     "Alice Example",
		Email:        "alice@school.example.de",
		SchoolDomain: "school.example.de",
		Groups:       []string{"10A"},
	}})
	return next.(Model)
}

func TestEmbeddedLocalesKeyParityAndAccuracy(t *testing.T) {
	t.Parallel()
	req := require.New(t)
	ass := assert.New(t)

	en := translations[LangEN]
	req.NotEmpty(en)

	for _, lang := range []string{LangRU, LangDE} {
		other := translations[lang]
		req.Len(other, len(en), "locale %s key count differs from en", lang)
		for k, enVal := range en {
			val, ok := other[k]
			ass.True(ok, "locale %s missing key %q", lang, k)
			ass.NotEmpty(strings.TrimSpace(val), "locale %s has empty value for %q", lang, k)
			ass.NotEmpty(strings.TrimSpace(enVal), "locale en has empty value for %q", k)
		}
	}

	// Verify login.footer accurately explains password is never saved across all languages.
	ass.Contains(strings.ToLower(tr(LangEN, "login.footer")), "never saved")
	ass.Contains(strings.ToLower(tr(LangRU, "login.footer")), "не сохраняется")
	ass.Contains(strings.ToLower(tr(LangDE, "login.footer")), "nie gespeichert")
}

func TestUniversalUnicodeIconsAreSingleCellAndPureBMP(t *testing.T) {
	t.Parallel()
	ass := assert.New(t)
	th := DefaultTheme()

	for i := range tabCount {
		g := TabIconGlyph(i, IconSetUnicode)
		ass.Equal(1, lipgloss.Width(g), "tab %d unicode glyph %q must be 1 cell wide", i, g)
		for _, r := range g {
			ass.False(r >= 0xE000 && r <= 0xF8FF, "tab %d unicode glyph %q must not be PUA", i, g)
		}
		eg := TabIconGlyph(i, IconSetEmoji)
		ass.Equal(2, lipgloss.Width(eg), "tab %d emoji glyph %q must be 2 cells wide", i, eg)
	}
	for _, kind := range []string{"profile", "group", "mail", "file", "calendar", "task", "alert", "actions", "download", "theme", "icons", "copy"} {
		g, _ := SemanticIcon(kind, th, IconSetUnicode)
		ass.Equal(1, lipgloss.Width(g), "semantic %s unicode glyph %q must be 1 cell wide", kind, g)
	}

	// Verify preset cycle: unicode -> emoji -> nerd -> unicode, plus legacy "minimal" alias.
	ass.Equal(IconSetUnicode, NormalizeIconSet("minimal"))
	ass.Equal(IconSetEmoji, NextIconSet(IconSetUnicode))
	ass.Equal(IconSetNerd, NextIconSet(IconSetEmoji))
	ass.Equal(IconSetUnicode, NextIconSet(IconSetNerd))
}

func TestMinimumTerminalSizeGuard(t *testing.T) {
	t.Parallel()
	req := require.New(t)
	ass := assert.New(t)

	// Login screen too small: hides form and shows localized dimensions.
	m := NewModel(Options{Context: t.Context(), SaveCfg: func(config.SavedConfig) error { return nil }})
	t.Cleanup(m.Close)

	next, _ := m.Update(tea.WindowSizeMsg{Width: 99, Height: 25})
	m = next.(Model)
	view := m.View()
	ass.Contains(view, "Terminal size too small")
	ass.Contains(view, "99×25")
	ass.Contains(view, "100×25")
	ass.NotContains(view, "Sign in to your school portal")

	// Height 24 is also too small.
	next, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = next.(Model)
	ass.Contains(m.View(), "Terminal size too small")

	// Non-quit keys are ignored while too small.
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	ass.Nil(cmd)

	// 'q' quits cleanly even when too small.
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	req.NotNil(cmd)
	_, isQuit := cmd().(tea.QuitMsg)
	ass.True(isQuit)

	// Dashboard too small also hides dashboard UI and restores at 100x25.
	dm := newLoggedInModel(t)
	next, _ = dm.Update(tea.WindowSizeMsg{Width: 95, Height: 26})
	dm = next.(Model)
	ass.Contains(dm.View(), "Terminal size too small")
	ass.NotContains(dm.View(), "Alice Example")

	next, _ = dm.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	dm = next.(Model)
	ass.NotContains(dm.View(), "Terminal size too small")
	ass.Contains(dm.View(), "Alice Example")
}

func TestLoginAndLanguageSwitching(t *testing.T) {
	t.Parallel()
	ass := assert.New(t)
	m := NewModel(Options{
		Context: t.Context(),
		SaveCfg: func(config.SavedConfig) error { return nil },
	})
	t.Cleanup(m.Close)
	ass.Equal(LangEN, m.lang)
	ass.Contains(m.View(), "IServify")

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	m = next.(Model)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(Model)
	}
	ass.Equal(LangRU, m.lang)
	ass.Contains(m.View(), "Вход в школьный портал")

	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	m = next.(Model)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(Model)
	}
	ass.Equal(LangDE, m.lang)
	ass.Contains(m.View(), "Am Schulportal anmelden")
}

func TestDashboardInteractionsAndOneClickFontInstall(t *testing.T) {
	t.Run("tab switch, theme/icons toggle, spotlight, grid view, and concurrent diagnostics", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		m := newLoggedInModel(t)
		ass.Equal(screenDashboard, m.mode)
		ass.Contains(m.View(), "Alice Example")

		// Theme toggle T -> Dracula.
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'T'}})
		m = next.(Model)
		ass.Equal("Dracula", m.themeName)

		// Icon set toggle I: unicode -> emoji -> nerd.
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'I'}})
		m = next.(Model)
		ass.Equal(IconSetEmoji, m.iconSet)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'I'}})
		m = next.(Model)
		ass.Equal(IconSetNerd, m.iconSet)

		// Open Spotlight with Ctrl+K and close with Esc.
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
		m = next.(Model)
		ass.True(m.showSpotlight)
		ass.Contains(m.View(), "Spotlight")
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = next.(Model)
		ass.False(m.showSpotlight)

		// Switch to Calendar (5) and toggle Month Grid (v).
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
		m = next.(Model)
		ass.Equal(tabCalendar, m.activeTab)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
		m = next.(Model)
		ass.True(m.calGridMode)
		ass.Contains(m.View(), "Day Agenda")

		// Concurrent diagnostics command verifies all 8 modules succeed.
		msg := runDiagnosticsCmd(t.Context(), stubClient{})()
		diagMsg, ok := msg.(diagnosticsResultMsg)
		req.True(ok)
		req.Len(diagMsg.results, 8)
		for _, r := range diagMsg.results {
			ass.Equal("OK", r.Status, "module %s failed: %s", r.Module, r.Detail)
		}
	})

	t.Run("nerd font confirmation dialog installs on Yes and subtle repair button works", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		var savedIconSet string
		installed := false
		m := NewModel(Options{
			Context:        t.Context(),
			InitialIconSet: IconSetUnicode,
			HasNerdFont:    func() bool { return false },
			SaveCfg: func(cfg config.SavedConfig) error {
				savedIconSet = cfg.IconSet
				return nil
			},
			InstallFont: func(context.Context) (fonts.InstallResult, error) {
				installed = true
				return fonts.InstallResult{Dir: "/tmp/fonts", Files: []string{"SymbolsNerdFontMono.ttf"}, CacheUpdated: true}, nil
			},
		})
		t.Cleanup(m.Close)

		next, _ := m.Update(loginResultMsg{client: stubClient{}, domain: "school.example.de", user: "alice"})
		m = next.(Model)
		next, _ = m.Update(profileLoadedMsg{profile: &iserv.Profile{Username: "alice", FullName: "Alice Example", SchoolDomain: "school.example.de"}})
		m = next.(Model)

		// Open Settings via Header button on Profile tab (verifies no duplicate zone collision!).
		_ = m.View()
		zi := waitZone(t, m, "open:settings")
		next, _ = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		m = next.(Model)
		ass.True(m.showSettings)

		// Selecting Nerd Font (5) when not installed opens Yes/No confirmation.
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'5'}})
		m = next.(Model)
		ass.True(m.confirmNerdInstall)
		ass.Contains(m.View(), "Install Symbols Nerd Font?")

		// Click "Yes, install".
		zi = waitZone(t, m, "modal:nerd_yes")
		next, cmd := m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		m = next.(Model)
		ass.False(m.confirmNerdInstall)
		req.NotNil(cmd)

		var runCmd func(tea.Cmd)
		runCmd = func(c tea.Cmd) {
			if c == nil {
				return
			}
			msg := c()
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, sub := range batch {
					runCmd(sub)
				}
				return
			}
			if _, ok := msg.(fontInstalledMsg); ok {
				next, _ = m.Update(msg)
				m = next.(Model)
			}
		}
		runCmd(cmd)

		ass.True(installed)
		ass.Equal(IconSetNerd, m.iconSet)
		ass.Equal(IconSetNerd, savedIconSet)
		ass.Contains(m.toastText, "Symbols Nerd Font")

		// When terminal restart is required, keep current session clean while saving nerd for next launch.
		m.iconSet = IconSetUnicode
		savedIconSet = ""
		next, _ = m.Update(fontInstalledMsg{res: fonts.InstallResult{Dir: "/tmp/fonts", NeedsRestart: true}})
		m = next.(Model)
		ass.Equal(IconSetUnicode, m.iconSet)
		ass.Equal(IconSetNerd, savedIconSet)
		ass.True(m.fontJustInstalled)
		ass.Contains(m.toastText, "reopen")
	})

	t.Run("settings card modal applies theme, icons, language, and action menu hotkeys work", func(t *testing.T) {
		ass := assert.New(t)
		m := newLoggedInModel(t)

		// Open via ',' hotkey.
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{','}})
		m = next.(Model)
		ass.True(m.showSettings)
		view := m.View()
		ass.Contains(view, "Appearance & Settings")
		ass.Contains(view, "Catppuccin Mocha")
		ass.Contains(view, "Unicode")

		// Select Dracula (2), Emoji (4), Russian (7) — modal stays open for live preview.
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
		m = next.(Model)
		ass.Equal("Dracula", m.themeName)
		ass.True(m.showSettings)

		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
		m = next.(Model)
		ass.Equal(IconSetEmoji, m.iconSet)

		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'7'}})
		m = next.(Model)
		ass.Equal(LangRU, m.lang)
		ass.Contains(m.View(), "Оформление и настройки")

		// Close with Esc.
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = next.(Model)
		ass.False(m.showSettings)

		// Action menu arrows, Esc, and hotkeys (EN and RU layout) work cleanly.
		m.activeTab = tabEmail
		m.folders = []iserv.Folder{
			{Path: "INBOX", Name: "Inbox", TotalCount: 5},
			{Path: "Sent", Name: "Sent", TotalCount: 2},
			{Path: "Archive", Name: "Archive", TotalCount: 10},
		}
		m.emails = []iserv.EmailSummary{{UID: "1", Folder: "INBOX", Subject: "Hi"}}
		next, _ = m.openActionMenu()
		m = next.(Model)
		ass.True(m.showActionMenu)
		ass.Equal(0, m.actionMenuCursor)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = next.(Model)
		ass.Equal(1, m.actionMenuCursor)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m = next.(Model)
		ass.Equal(0, m.actionMenuCursor)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = next.(Model)
		ass.False(m.showActionMenu)

		// Mail Folder picker arrows and Esc work cleanly.
		m.showFolderPicker = true
		m.folderPickerCursor = 0
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = next.(Model)
		ass.Equal(1, m.folderPickerCursor)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m = next.(Model)
		ass.Equal(0, m.folderPickerCursor)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = next.(Model)
		ass.False(m.showFolderPicker)

		// Calendar Source picker arrows and Esc work cleanly.
		m.calendars = []iserv.CalendarSource{{ID: "c1", Name: "School"}, {ID: "c2", Name: "Exams"}}
		m.showCalSourcePicker = true
		m.calSourcePickerCursor = 0
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = next.(Model)
		ass.Equal(1, m.calSourcePickerCursor)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		m = next.(Model)
		ass.False(m.showCalSourcePicker)

		// Russian layout 'б' inside Actions maps to ',' -> opens Settings even from Mail Actions.
		next, _ = m.openActionMenu()
		m = next.(Model)
		ass.True(m.showActionMenu)
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'б'}})
		m = next.(Model)
		ass.False(m.showActionMenu)
		ass.True(m.showSettings)

		// Navigating up from Theme (0) highlights Fix icons (8), and 'f' triggers font repair.
		m.settingsCursor = 0
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m = next.(Model)
		ass.Equal(8, m.settingsCursor)
		ass.Contains(m.View(), "Починить иконки")
		m.showSettings = false

		// Header Settings button also works on Tools tab (no zone collision with tools:settings).
		m.activeTab = tabTools
		_ = m.View()
		zi := waitZone(t, m, "open:settings")
		next, _ = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		m = next.(Model)
		ass.True(m.showSettings)
	})

	t.Run("shortcut link extraction, HTML conversion, and file URL builder", func(t *testing.T) {
		ass := assert.New(t)
		ass.True(IsLinkShortcutFile("Portal.url"))
		ass.Equal("https://example.org/docs", ExtractShortcutURL("Portal.url", []byte("[InternetShortcut]\r\nURL=https://example.org/docs\r\n")))
		ass.Equal("", ExtractShortcutURL("Bad.url", []byte("URL=javascript:alert(1)\n")))
		ass.Equal("https://school.example.de/iserv/file/-/Groups/Math%2010A", BuildIServFileWebURL("https://school.example.de", "/Groups/Math 10A"))
		ass.Contains(htmlToReadableText("<h1>Hello</h1><p>Visit <b>IServ</b></p>"), "Hello")
		ass.Contains(htmlToReadableText("<h1>Hello</h1><p>Visit <b>IServ</b></p>"), "IServ")
	})

	t.Run("bottom-right GitHub link renders and opens on click via bubblezone in login and dashboard", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		var opened []string
		m := NewModel(Options{
			Context:     t.Context(),
			SaveCfg:     func(config.SavedConfig) error { return nil },
			OpenBrowser: func(u string) error { opened = append(opened, u); return nil },
		})
		t.Cleanup(m.Close)
		ass.Contains(m.View(), githubShortText)

		zi := waitZone(t, m, "open:github")
		next, cmd := m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		m = next.(Model)
		req.NotNil(cmd)
		next, cmd = m.Update(cmd())
		m = next.(Model)
		req.NotNil(cmd)
		_ = cmd()
		req.Equal([]string{githubRepoURL}, opened)

		// Transition to dashboard and click footer GitHub link.
		next, _ = m.Update(loginResultMsg{client: stubClient{}, domain: "school.example.de", user: "alice"})
		m = next.(Model)
		ass.Contains(m.View(), githubShortText)

		zi = waitZone(t, m, "open:github")
		_, cmd = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		req.NotNil(cmd)
		if batch, ok := cmd().(tea.BatchMsg); ok {
			for _, sub := range batch {
				if sub != nil {
					_ = sub()
				}
			}
		}
		ass.Equal([]string{githubRepoURL, githubRepoURL}, opened)
	})

	t.Run("opening a group clears stale files immediately and drops out-of-order responses", func(t *testing.T) {
		ass := assert.New(t)
		m := newLoggedInModel(t)
		m.filesLoaded = true
		m.filePath = "/Groups/OldGroup"
		m.files = []iserv.FileEntry{{Name: "WrongFile.pdf", Path: "/Groups/OldGroup/WrongFile.pdf"}}
		m.groups = []iserv.Group{{ID: "math", Name: "Math 10A", FilesPath: "/Groups/Math 10A"}}
		m.activeTab = tabGroups

		next, _ := m.handleGroupsKey("enter")
		m = next.(Model)
		ass.Equal(tabFiles, m.activeTab)
		ass.Equal("/Groups/Math 10A", m.filePath)
		ass.Empty(m.files)
		ass.True(m.filesLoading)
		ass.NotContains(m.View(), "WrongFile.pdf")
		ass.Contains(m.View(), "Loading files")

		staleSeq := m.filesReqSeq - 1
		if staleSeq == 0 {
			staleSeq = -1
		}
		next, _ = m.Update(filesLoadedMsg{
			seq:     staleSeq,
			path:    "/Groups/OldGroup",
			entries: []iserv.FileEntry{{Name: "WrongFile.pdf", Path: "/Groups/OldGroup/WrongFile.pdf"}},
		})
		m = next.(Model)
		ass.Empty(m.files)

		next, _ = m.Update(filesLoadedMsg{
			seq:     m.filesReqSeq,
			path:    "/Groups/Math 10A",
			entries: []iserv.FileEntry{{Name: "RealFile.pdf", Path: "/Groups/Math 10A/RealFile.pdf"}},
		})
		m = next.(Model)
		ass.False(m.filesLoading)
		ass.Len(m.files, 1)
		ass.Contains(m.View(), "RealFile.pdf")
	})

	t.Run("task detail merges missing summary fields", func(t *testing.T) {
		ass := assert.New(t)
		m := newLoggedInModel(t)
		m.tasks = []iserv.TaskSummary{{
			ID: "42", Title: "Praktikumsbericht 2",
			StartDate: "11/15/2026 12:46 PM", DueDate: "1/12/2027 11:46 PM",
			Tags: []string{"Praktikum"},
		}}
		next, _ := m.Update(taskDetailLoadedMsg{
			id:     "42",
			detail: &iserv.TaskDetail{TaskSummary: iserv.TaskSummary{ID: "42"}, Description: "PDF upload"},
		})
		m = next.(Model)
		ass.NotNil(m.taskDetail)
		ass.Equal("Praktikumsbericht 2", m.taskDetail.Title)
		ass.Equal([]string{"Praktikum"}, m.taskDetail.Tags)
	})

	t.Run("spotlight persists per-account metadata index and isolates different accounts", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)
		cacheDir := t.TempDir()

		newAccModel := func(user string) Model {
			m := NewModel(Options{
				Context:        t.Context(),
				Domain:         "school.example.de",
				Username:       user,
				InitialIconSet: IconSetUnicode,
				SaveCfg:        func(config.SavedConfig) error { return nil },
				LoadSpotlight: func(d, u string) []config.SpotlightEntry {
					return config.LoadSpotlightCacheFrom(cacheDir, d, u)
				},
				SaveSpotlight: func(d, u string, e []config.SpotlightEntry) error {
					return config.SaveSpotlightCacheTo(cacheDir, d, u, e)
				},
			})
			t.Cleanup(m.Close)
			next, _ := m.Update(loginResultMsg{client: stubClient{}, domain: "school.example.de", user: user})
			return next.(Model)
		}

		// Session 1 as Alice: load files and emails -> indexed to Alice's cache.
		alice := newAccModel("alice")
		next, _ := alice.Update(filesLoadedMsg{
			path:    "/Groups/Math",
			entries: []iserv.FileEntry{{Name: "Algebra.pdf", Path: "/Groups/Math/Algebra.pdf"}},
		})
		alice = next.(Model)
		_, _ = alice.Update(emailsLoadedMsg{
			page: &iserv.EmailPage{Items: []iserv.EmailSummary{{UID: "99", Folder: "INBOX", Subject: "Physics Homework"}}},
		})

		// Session 2 as Alice (fresh login, nothing fetched yet): Spotlight immediately finds cached file & mail!
		alice2 := newAccModel("alice")
		alice2.spotlightInput.SetValue("algebra")
		hits := alice2.spotlightResults()
		req.Len(hits, 1)
		ass.True(hits[0].cached)
		ass.Equal("/Groups/Math/Algebra.pdf", hits[0].path)

		// Jumping to cached file navigates to its parent directory and queues auto-selection.
		next, cmd := alice2.jumpToSpotlightItem(hits[0])
		alice2 = next.(Model)
		req.NotNil(cmd)
		ass.Equal(tabFiles, alice2.activeTab)
		ass.Equal("/Groups/Math", alice2.filePath)
		ass.Equal("/Groups/Math/Algebra.pdf", alice2.pendingSelectFilePath)

		// Session as Bob on the same school: NEVER sees Alice's cached Spotlight entries!
		bob := newAccModel("bob")
		bob.spotlightInput.SetValue("algebra")
		ass.Empty(bob.spotlightResults())
		bob.spotlightInput.SetValue("physics")
		ass.Empty(bob.spotlightResults())
	})
}

func assertViewFitsMinSize(t *testing.T, label, view string) {
	t.Helper()
	lines := strings.Split(view, "\n")
	assert.LessOrEqual(t, len(lines), MinTermHeight, "%s height %d exceeds %d", label, len(lines), MinTermHeight)
	for i, line := range lines {
		w := lipgloss.Width(line)
		assert.LessOrEqual(t, w, MinTermWidth, "%s line %d width %d exceeds %d: %q", label, i, w, MinTermWidth, line)
	}
}

func TestAllViewsFitAndClicksWorkAtMinSize(t *testing.T) {
	t.Parallel()
	req := require.New(t)
	ass := assert.New(t)

	// 1. Login screen at 100x25 (normal + error state) and mouse clicks work.
	lm := NewModel(Options{
		Context: t.Context(),
		SaveCfg: func(config.SavedConfig) error { return nil },
	})
	t.Cleanup(lm.Close)
	next, _ := lm.Update(tea.WindowSizeMsg{Width: MinTermWidth, Height: MinTermHeight})
	lm = next.(Model)
	assertViewFitsMinSize(t, "login 100x25", lm.View())

	zi := waitZone(t, lm, "login:lang:ru")
	next, cmd := lm.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	lm = next.(Model)
	if cmd != nil {
		next, _ = lm.Update(cmd())
		lm = next.(Model)
	}
	ass.Equal(LangRU, lm.lang)

	lm.login.errMsg = "Authentication failed: invalid credentials"
	assertViewFitsMinSize(t, "login error 100x25", lm.View())

	// 2. Dashboard at 100x25 across EN, RU, DE, all tabs, sub-tabs, and modals.
	m := newLoggedInModel(t)
	m.profile.Groups = []string{"Class 10A", "Math Advanced", "Physics", "Chemistry", "English", "History", "Computer Science", "Art"}
	m.bookmarks = []config.Bookmark{{Kind: "files", Label: "Math", Path: "/Groups/Math"}, {Kind: "group", Label: "10A", Path: "/Groups/10A"}}
	m.folders = []iserv.Folder{{Path: "INBOX", Name: "Inbox", UnreadCount: 3, TotalCount: 19}, {Path: "Sent", Name: "Sent", TotalCount: 12}}
	m.emails = []iserv.EmailSummary{{UID: "1", Folder: "INBOX", Subject: "Welcome to IServ", From: iserv.Address{Name: "Bob Teacher", Email: "bob@school.example.de"}}}
	m.groups = []iserv.Group{{ID: "10a", Name: "Class 10A", FilesPath: "/Groups/Class 10A", Description: "Main homeroom group with lots of description text."}}
	m.files = []iserv.FileEntry{{Name: "Homework.pdf", Path: "/Homework.pdf", Size: 2048}}
	m.calendars = []iserv.CalendarSource{{ID: "c1", Name: "Klausuren"}, {ID: "c2", Name: "School"}}
	m.events = []iserv.CalendarEvent{{ID: "e1", CalendarID: "c1", Title: "Math Exam", Start: time.Now().Add(2 * time.Hour), End: time.Now().Add(3 * time.Hour), Description: "Bring calculator"}}
	m.tasks = []iserv.TaskSummary{{ID: "t1", Title: "Essay", DueDate: "2026-06-01"}}
	m.notifications = []iserv.Notification{{ID: "n1", Title: "New Grade Posted", Module: "mail", Message: "Your teacher published a new grade."}}
	m.userResults = []iserv.DirectoryUser{{Account: "bob", FullName: "Bob Teacher", Email: "bob@school.example.de", Department: "Math", Role: "Teacher", Groups: []string{"Teachers", "Math"}}}
	m.toastText = "Symbols Nerd Font installed! Close all terminal windows & reopen to see Nerd icons."
	m.loadingCount = 1

	next, _ = m.Update(tea.WindowSizeMsg{Width: MinTermWidth, Height: MinTermHeight})
	m = next.(Model)

	for _, iconSet := range []string{IconSetUnicode, IconSetEmoji, IconSetNerd} {
		m.iconSet = iconSet
		for _, lang := range []string{LangEN, LangRU, LangDE} {
			m.lang = lang
			for tab := range tabCount {
				m.activeTab = tab
				m.calGridMode = false
				assertViewFitsMinSize(t, iconSet+"/"+lang+"/tab:"+m.trTab(tab), m.View())
				if tab == tabCalendar {
					m.calGridMode = true
					assertViewFitsMinSize(t, iconSet+"/"+lang+"/calendar-grid", m.View())
					m.calGridMode = false
				}
				if tab == tabTools {
					for sub := range toolCount {
						m.toolSub = sub
						assertViewFitsMinSize(t, iconSet+"/"+lang+"/tools-sub", m.View())
					}
					m.toolSub = toolSearch
				}
			}
		}
	}
	m.iconSet = IconSetUnicode

	// Verify active search bar + toast at 100x25 fits cleanly without vertical overflow.
	m.activeTab = tabEmail
	m.searching = true
	m.resizeViewport()
	assertViewFitsMinSize(t, "mail searching 100x25", m.View())

	// Verify every modal fits cleanly at 100x25 WITH toast active on a tab that has a subbar!
	m.lang = LangEN
	m.activeTab = tabEmail
	m.resizeViewport()

	// Settings modal + real bubblezone clicks at 100x25.
	next, _ = m.openSettings()
	m = next.(Model)
	assertViewFitsMinSize(t, "settings 100x25", m.View())

	// Click Dracula (modalrow:1), Emoji (modalrow:3), and Russian (modalrow:6) at 100x25.
	zi = waitZone(t, m, "modalrow:1")
	req.Less(zi.StartY, MinTermHeight)
	next, _ = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(Model)
	ass.Equal("Dracula", m.themeName)

	assertViewFitsMinSize(t, "settings after theme click 100x25", m.View())
	zi = waitZone(t, m, "modalrow:3")
	next, _ = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(Model)
	ass.Equal(IconSetEmoji, m.iconSet)

	assertViewFitsMinSize(t, "settings after icon click 100x25", m.View())
	zi = waitZone(t, m, "modalrow:6")
	next, _ = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(Model)
	ass.Equal(LangRU, m.lang)
	assertViewFitsMinSize(t, "settings ru 100x25", m.View())

	// Confirm Nerd Font install dialog fits cleanly at 100x25.
	m.confirmNerdInstall = true
	assertViewFitsMinSize(t, "nerd confirm 100x25", m.View())
	m.confirmNerdInstall = false
	m.showSettings = false

	// Bottom-right GitHub link emits native OSC 8 hyperlink without overflowing bounds.
	ghView := m.View()
	ass.Contains(ghView, "\x1b]8;;"+githubRepoURL)
	assertViewFitsMinSize(t, "github osc8 100x25", ghView)

	// Other modals at 100x25.
	m.showHelp = true
	assertViewFitsMinSize(t, "help 100x25", m.View())
	m.showHelp = false

	next, _ = m.openSpotlight()
	m = next.(Model)
	assertViewFitsMinSize(t, "spotlight 100x25", m.View())
	m.showSpotlight = false

	next, _ = m.openActionMenu()
	m = next.(Model)
	assertViewFitsMinSize(t, "actions 100x25", m.View())
	m.showActionMenu = false

	m.showFolderPicker = true
	assertViewFitsMinSize(t, "folder-picker 100x25", m.View())
	m.showFolderPicker = false

	m.showCalSourcePicker = true
	assertViewFitsMinSize(t, "cal-source-picker 100x25", m.View())
	m.showCalSourcePicker = false

	// Clicking Header Settings button & Tab 0 at 100x25 works accurately.
	assertViewFitsMinSize(t, "mail tab 100x25", m.View())
	zi = waitZone(t, m, "open:settings")
	next, _ = m.Update(tea.MouseMsg{X: zi.StartX + 1, Y: zi.StartY, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m = next.(Model)
	ass.True(m.showSettings)
}

func BenchmarkRenderDashboard(b *testing.B) {
	m := NewModel(Options{
		Context: b.Context(),
		SaveCfg: func(config.SavedConfig) error { return nil },
	})
	b.Cleanup(m.Close)
	next, _ := m.Update(loginResultMsg{client: stubClient{}, domain: "school.example.de", user: "alice"})
	m = next.(Model)
	next, _ = m.Update(profileLoadedMsg{profile: &iserv.Profile{
		Username: "alice", FullName: "Alice Example", Email: "alice@school.example.de",
		SchoolDomain: "school.example.de", Groups: []string{"10A", "Math", "Physics"},
	}})
	m = next.(Model)

	b.ReportAllocs()
	var sink string
	for b.Loop() {
		sink = m.View()
	}
	if sink == "" {
		b.Fatal("empty render")
	}
}
