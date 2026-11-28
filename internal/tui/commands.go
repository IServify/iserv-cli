package tui

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/IServify/iserv-go"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/fonts"
	"github.com/IServify/iserv-cli/internal/safeio"
)

const (
	requestTimeout         = 25 * time.Second
	calendarRequestTimeout = 45 * time.Second
	calendarChunkDuration  = 180 * 24 * time.Hour
	notifPollInterval      = 60 * time.Second
	clockTickInterval      = 30 * time.Second
)

// IServClient aliases the shared consumer interface for TUI callers and tests.
type IServClient = client.IServClient

// ConnectFunc aliases the shared connection factory.
type ConnectFunc = client.ConnectFunc

// FontInstallerFunc downloads and installs the Symbols Nerd Font fallback archive.
type FontInstallerFunc func(context.Context) (fonts.InstallResult, error)

// diagProbe captures live module connectivity, status, and response latency.
type diagProbe struct {
	Module  string
	Icon    string
	Latency time.Duration
	Status  string // "OK", "Empty", "Error"
	Detail  string
}

type (
	loginResultMsg struct {
		client IServClient
		domain string
		user   string
		err    error
	}
	profileLoadedMsg struct {
		profile *iserv.Profile
		err     error
	}
	foldersLoadedMsg struct {
		folders []iserv.Folder
		err     error
	}
	emailsLoadedMsg struct {
		folder string
		page   *iserv.EmailPage
		err    error
	}
	emailDetailLoadedMsg struct {
		uid    string
		detail *iserv.EmailDetail
		err    error
	}
	filesLoadedMsg struct {
		seq     int
		path    string
		entries []iserv.FileEntry
		err     error
	}
	fileDownloadedMsg struct {
		destPath string
		bytes    int64
		err      error
	}
	browserOpenedMsg struct {
		target string
		label  string
		err    error
	}
	groupsLoadedMsg struct {
		groups []iserv.Group
		err    error
	}
	groupDetailLoadedMsg struct {
		detail *iserv.GroupDetail
		err    error
	}
	calendarsLoadedMsg struct {
		sources []iserv.CalendarSource
		err     error
	}
	eventsLoadedMsg struct {
		start  time.Time
		end    time.Time
		events []iserv.CalendarEvent
		err    error
	}
	tasksLoadedMsg struct {
		status iserv.TaskStatus
		tasks  []iserv.TaskSummary
		err    error
	}
	taskDetailLoadedMsg struct {
		id     string
		detail *iserv.TaskDetail
		err    error
	}
	notificationsLoadedMsg struct {
		items []iserv.Notification
		err   error
	}
	notificationMarkedMsg struct {
		id      string
		markAll bool
		err     error
	}
	notifPollTickMsg     struct{}
	clockTickMsg         struct{}
	usersSearchResultMsg struct {
		query string
		users []iserv.DirectoryUser
		err   error
	}
	diagnosticsResultMsg struct{ results []diagProbe }
	exportCompletedMsg   struct {
		path  string
		count int
		err   error
	}
	clipboardCopiedMsg struct {
		label string
		err   error
	}
	fontInstalledMsg struct {
		res fonts.InstallResult
		err error
	}
	toastClearMsg struct{ seq int }
)

func withTimeout(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, d)
}

func loginCmd(parent context.Context, connect ConnectFunc, domain, username, password string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		c, err := connect(ctx, domain, username, password)
		return loginResultMsg{client: c, domain: domain, user: username, err: err}
	}
}

func fetchProfileCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		p, err := c.GetProfile(ctx)
		return profileLoadedMsg{profile: p, err: err}
	}
}

func fetchFoldersCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		folders, err := c.ListFolders(ctx)
		return foldersLoadedMsg{folders: folders, err: err}
	}
}

const defaultEmailPageSize = 50

func fetchEmailsCmd(parent context.Context, c IServClient, folder string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		page, err := c.ListEmails(ctx, iserv.EmailListOptions{Folder: folder, Limit: defaultEmailPageSize, OrderBy: "date", OrderDir: "desc"})
		return emailsLoadedMsg{folder: folder, page: page, err: err}
	}
}

func fetchEmailDetailCmd(parent context.Context, c IServClient, folder, uid string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		detail, err := c.GetEmail(ctx, folder, uid)
		return emailDetailLoadedMsg{uid: uid, detail: detail, err: err}
	}
}

func fetchFilesCmd(parent context.Context, c IServClient, dirPath string, seq int) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		entries, err := c.ListFiles(ctx, dirPath)
		return filesLoadedMsg{seq: seq, path: dirPath, entries: entries, err: err}
	}
}

func downloadFileCmd(parent context.Context, c IServClient, downloadsDir, remotePath string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, 60*time.Second)
		defer cancel()
		dl, err := c.DownloadFile(ctx, remotePath)
		if err != nil {
			return fileDownloadedMsg{err: err}
		}
		defer func() { _ = dl.Body.Close() }()
		dest, n, err := safeio.WriteStream(cmp.Or(downloadsDir, safeio.DefaultDownloadsDir), dl.FileName, dl.Body)
		return fileDownloadedMsg{destPath: dest, bytes: n, err: err}
	}
}

func openBrowserCmd(opener func(string) error, target, label string) tea.Cmd {
	return func() tea.Msg {
		if opener == nil {
			return browserOpenedMsg{target: target, label: label, err: fmt.Errorf("browser opener is not configured")}
		}
		return browserOpenedMsg{target: target, label: label, err: opener(target)}
	}
}

func installFontCmd(parent context.Context, installer FontInstallerFunc) tea.Cmd {
	return func() tea.Msg {
		if installer == nil {
			installer = fonts.InstallSymbolsNerdFont
		}
		ctx, cancel := withTimeout(parent, 60*time.Second)
		defer cancel()
		res, err := installer(ctx)
		return fontInstalledMsg{res: res, err: err}
	}
}

func fetchGroupsCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		groups, err := c.ListGroups(ctx)
		return groupsLoadedMsg{groups: groups, err: err}
	}
}

func fetchGroupDetailCmd(parent context.Context, c IServClient, id string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		detail, err := c.GetGroup(ctx, id)
		return groupDetailLoadedMsg{detail: detail, err: err}
	}
}

func fetchCalendarsCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		sources, err := c.ListCalendars(ctx)
		return calendarsLoadedMsg{sources: sources, err: err}
	}
}

func fetchEventsCmd(parent context.Context, c IServClient, start, end time.Time) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, calendarRequestTimeout)
		defer cancel()

		if !end.After(start) {
			events, err := c.ListEvents(ctx, iserv.CalendarEventsOptions{Start: start, End: end})
			return eventsLoadedMsg{start: start, end: end, events: events, err: err}
		}

		seen := make(map[string]struct{})
		var merged []iserv.CalendarEvent
		succeeded := 0
		var lastErr error

		for cur := start; cur.Before(end); {
			chunkEnd := cur.Add(calendarChunkDuration)
			if chunkEnd.After(end) {
				chunkEnd = end
			}
			events, err := c.ListEvents(ctx, iserv.CalendarEventsOptions{Start: cur, End: chunkEnd})
			if err != nil {
				lastErr = err
			} else {
				succeeded++
				for _, ev := range events {
					k := calendarEventDedupKey(ev)
					if _, dup := seen[k]; dup {
						continue
					}
					seen[k] = struct{}{}
					merged = append(merged, ev)
				}
			}
			if !chunkEnd.After(cur) {
				break
			}
			cur = chunkEnd
		}

		if succeeded == 0 && lastErr != nil {
			return eventsLoadedMsg{start: start, end: end, err: lastErr}
		}
		slices.SortStableFunc(merged, func(a, b iserv.CalendarEvent) int {
			if c := a.Start.Compare(b.Start); c != 0 {
				return c
			}
			if c := a.End.Compare(b.End); c != 0 {
				return c
			}
			return cmp.Compare(a.Title, b.Title)
		})
		return eventsLoadedMsg{start: start, end: end, events: merged}
	}
}

func calendarEventDedupKey(ev iserv.CalendarEvent) string {
	if ev.ID != "" {
		return fmt.Sprintf("%s|%s|%d|%s", ev.ID, ev.CalendarID, ev.Start.Unix(), ev.Title)
	}
	return fmt.Sprintf("%s|%d|%d|%s", ev.CalendarID, ev.Start.Unix(), ev.End.Unix(), ev.Title)
}

func fetchTasksCmd(parent context.Context, c IServClient, status iserv.TaskStatus) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		tasks, err := c.ListTasks(ctx, status)
		return tasksLoadedMsg{status: status, tasks: tasks, err: err}
	}
}

func fetchTaskDetailCmd(parent context.Context, c IServClient, id string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		detail, err := c.GetTask(ctx, id)
		return taskDetailLoadedMsg{id: id, detail: detail, err: err}
	}
}

func fetchNotificationsCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		items, err := c.ListNotifications(ctx)
		return notificationsLoadedMsg{items: items, err: err}
	}
}

func markNotificationReadCmd(parent context.Context, c IServClient, id string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		return notificationMarkedMsg{id: id, err: c.MarkNotificationRead(ctx, id)}
	}
}

func markAllNotificationsReadCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		return notificationMarkedMsg{markAll: true, err: c.MarkAllNotificationsRead(ctx)}
	}
}

func notifPollTickCmd() tea.Cmd {
	return tea.Tick(notifPollInterval, func(time.Time) tea.Msg { return notifPollTickMsg{} })
}

func clockTickCmd() tea.Cmd {
	return tea.Tick(clockTickInterval, func(time.Time) tea.Msg { return clockTickMsg{} })
}

func searchUsersCmd(parent context.Context, c IServClient, query string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := withTimeout(parent, requestTimeout)
		defer cancel()
		users, err := c.SearchUsers(ctx, query)
		return usersSearchResultMsg{query: query, users: users, err: err}
	}
}

func runDiagnosticsCmd(parent context.Context, c IServClient) tea.Cmd {
	return func() tea.Msg {
		type probeSpec struct {
			mod, icon string
			fn        func(context.Context) (int, error)
		}
		specs := []probeSpec{
			{"Profile", "profile", func(ctx context.Context) (int, error) {
				p, err := c.GetProfile(ctx)
				if err != nil || p == nil {
					return 0, err
				}
				return 1, nil
			}},
			{"Mail Folders", "mail", func(ctx context.Context) (int, error) { f, err := c.ListFolders(ctx); return len(f), err }},
			{"Groups", "groups", func(ctx context.Context) (int, error) { g, err := c.ListGroups(ctx); return len(g), err }},
			{"Files (/)", "files", func(ctx context.Context) (int, error) { e, err := c.ListFiles(ctx, "/"); return len(e), err }},
			{"Calendars", "calendar", func(ctx context.Context) (int, error) { cal, err := c.ListCalendars(ctx); return len(cal), err }},
			{"Tasks", "tasks", func(ctx context.Context) (int, error) {
				t, err := c.ListTasks(ctx, iserv.TaskStatusCurrent)
				return len(t), err
			}},
			{"Notifications", "alerts", func(ctx context.Context) (int, error) { n, err := c.ListNotifications(ctx); return len(n), err }},
			{"Directory", "directory", func(ctx context.Context) (int, error) { u, err := c.SearchUsers(ctx, "a"); return len(u), err }},
		}

		results := make([]diagProbe, len(specs))
		var wg sync.WaitGroup
		for i, sp := range specs {
			wg.Go(func() {
				start := time.Now()
				ctx, cancel := withTimeout(parent, 8*time.Second)
				count, err := sp.fn(ctx)
				cancel()
				dur := time.Since(start)
				switch {
				case err != nil:
					results[i] = diagProbe{Module: sp.mod, Icon: sp.icon, Latency: dur, Status: "Error", Detail: err.Error()}
				case count == 0:
					results[i] = diagProbe{Module: sp.mod, Icon: sp.icon, Latency: dur, Status: "Empty", Detail: "0 entries"}
				default:
					results[i] = diagProbe{Module: sp.mod, Icon: sp.icon, Latency: dur, Status: "OK", Detail: fmt.Sprintf("%d items", count)}
				}
			})
		}
		wg.Wait()
		return diagnosticsResultMsg{results: results}
	}
}

func exportEventsICSCmd(dir string, events []iserv.CalendarEvent) tea.Cmd {
	return func() tea.Msg {
		p, err := safeio.ExportEventsICS(dir, events)
		return exportCompletedMsg{path: p, count: len(events), err: err}
	}
}

func exportJSONCmd(dir, prefix string, count int, data any) tea.Cmd {
	return func() tea.Msg {
		p, err := safeio.ExportJSON(dir, prefix, data)
		return exportCompletedMsg{path: p, count: count, err: err}
	}
}

func exportCSVCmd(dir, prefix string, headers []string, rows [][]string) tea.Cmd {
	return func() tea.Msg {
		p, err := safeio.ExportCSV(dir, prefix, headers, rows)
		return exportCompletedMsg{path: p, count: len(rows), err: err}
	}
}

func copyClipboardCmd(fn func(string) error, text, label string) tea.Cmd {
	return func() tea.Msg {
		if fn == nil {
			return clipboardCopiedMsg{label: label, err: fmt.Errorf("clipboard helper not configured")}
		}
		return clipboardCopiedMsg{label: label, err: fn(text)}
	}
}

func clearToastAfterCmd(seq int, d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return toastClearMsg{seq: seq} })
}

func openLinkFileCmd(parent context.Context, c IServClient, opener func(string) error, remotePath, fileName, fallbackWebURL string) tea.Cmd {
	return func() tea.Msg {
		if opener == nil {
			return browserOpenedMsg{target: fallbackWebURL, label: fileName, err: fmt.Errorf("browser opener is not configured")}
		}
		target := ""
		if c != nil {
			ctx, cancel := withTimeout(parent, requestTimeout)
			dl, err := c.DownloadFile(ctx, remotePath)
			if err == nil && dl != nil && dl.Body != nil {
				raw, readErr := io.ReadAll(io.LimitReader(dl.Body, maxLinkFileBytes))
				_ = dl.Body.Close()
				if readErr == nil {
					target = ExtractShortcutURL(fileName, raw)
				}
			}
			cancel()
		}
		label := target
		if target == "" {
			target = fallbackWebURL
			label = fileName
		}
		return browserOpenedMsg{target: target, label: label, err: opener(target)}
	}
}
