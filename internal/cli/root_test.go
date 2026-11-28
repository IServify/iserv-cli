package cli_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IServify/iserv-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/IServify/iserv-cli/internal/cli"
	"github.com/IServify/iserv-cli/internal/client"
	"github.com/IServify/iserv-cli/internal/config"
)

type fakeClient struct {
	markReadID string
	markedAll  bool
}

func (f *fakeClient) Domain() string              { return "school.example.de" }
func (f *fakeClient) BaseURL() string             { return "https://school.example.de" }
func (f *fakeClient) Username() string            { return "alice" }
func (f *fakeClient) Close(context.Context) error { return nil }
func (f *fakeClient) GetProfile(context.Context) (*iserv.Profile, error) {
	return &iserv.Profile{
		Username:     "alice",
		FullName:     "Alice Example",
		Email:        "alice@school.example.de",
		SchoolDomain: "school.example.de",
		Groups:       []string{"10A"},
	}, nil
}

func (f *fakeClient) GetAvatar(context.Context) (*iserv.Avatar, error) {
	return &iserv.Avatar{Data: []byte("PNG"), ContentType: "image/png"}, nil
}

func (f *fakeClient) ListFolders(context.Context) ([]iserv.Folder, error) {
	return []iserv.Folder{{Path: "INBOX", Name: "Inbox", UnreadCount: 1, TotalCount: 2}}, nil
}

func (f *fakeClient) ListEmails(context.Context, iserv.EmailListOptions) (*iserv.EmailPage, error) {
	return &iserv.EmailPage{
		Items: []iserv.EmailSummary{{UID: "101", Folder: "INBOX", Subject: "Welcome", From: iserv.Address{Name: "Teacher", Email: "t@school.example.de"}}},
		Meta:  iserv.PageMeta{Limit: 20, Total: 1},
	}, nil
}

func (f *fakeClient) GetEmail(context.Context, string, string) (*iserv.EmailDetail, error) {
	return &iserv.EmailDetail{
		EmailSummary: iserv.EmailSummary{UID: "101", Folder: "INBOX", Subject: "Welcome", From: iserv.Address{Name: "Teacher", Email: "t@school.example.de"}},
		TextBody:     "Hello class!",
	}, nil
}

func (f *fakeClient) ListFiles(context.Context, string) ([]iserv.FileEntry, error) {
	return []iserv.FileEntry{{Name: "notes.txt", Path: "/notes.txt", Size: 12}}, nil
}

func (f *fakeClient) DownloadFile(context.Context, string) (*iserv.FileDownload, error) {
	return &iserv.FileDownload{
		Body:        io.NopCloser(strings.NewReader("hello file")),
		FileName:    "notes.txt",
		ContentType: "text/plain",
		Size:        10,
	}, nil
}

func (f *fakeClient) ListGroups(context.Context) ([]iserv.Group, error) {
	return []iserv.Group{{ID: "10a", Name: "Class 10A", MemberCount: 24, FilesPath: "/Groups/Class 10A"}}, nil
}

func (f *fakeClient) GetGroup(context.Context, string) (*iserv.GroupDetail, error) {
	return &iserv.GroupDetail{
		Group:   iserv.Group{ID: "10a", Name: "Class 10A"},
		Members: []iserv.GroupMember{{Username: "alice", FullName: "Alice Example", Role: "Student"}},
	}, nil
}

func (f *fakeClient) ListCalendars(context.Context) ([]iserv.CalendarSource, error) {
	return []iserv.CalendarSource{{ID: "cal-1", Name: "School"}}, nil
}

func (f *fakeClient) ListEvents(context.Context, iserv.CalendarEventsOptions) ([]iserv.CalendarEvent, error) {
	return []iserv.CalendarEvent{{
		ID:         "ev-1",
		CalendarID: "cal-1",
		Title:      "Physics Lab",
		Location:   "Lab 2",
		Start:      time.Date(2026, 5, 10, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, 5, 10, 10, 0, 0, 0, time.UTC),
	}}, nil
}

func (f *fakeClient) ListTasks(context.Context, iserv.TaskStatus) ([]iserv.TaskSummary, error) {
	return []iserv.TaskSummary{{ID: "42", Title: "Algebra Sheet", DueDate: "2026-05-15"}}, nil
}

func (f *fakeClient) GetTask(context.Context, string) (*iserv.TaskDetail, error) {
	return &iserv.TaskDetail{
		TaskSummary: iserv.TaskSummary{ID: "42", Title: "Algebra Sheet", DueDate: "2026-05-15"},
		Author:      "Mr. Euler",
		Description: "Solve 1-10",
	}, nil
}

func (f *fakeClient) ListNotifications(context.Context) ([]iserv.Notification, error) {
	return []iserv.Notification{{ID: "n-1", Module: "exercise", Title: "New task", Read: false}}, nil
}

func (f *fakeClient) MarkNotificationRead(_ context.Context, id string) error {
	f.markReadID = id
	return nil
}

func (f *fakeClient) MarkAllNotificationsRead(context.Context) error {
	f.markedAll = true
	return nil
}

func (f *fakeClient) SearchUsers(context.Context, string) ([]iserv.DirectoryUser, error) {
	return []iserv.DirectoryUser{{Account: "bob", FullName: "Bob Teacher", Email: "bob@school.example.de", Role: "Teacher"}}, nil
}

func newTestDeps(t *testing.T, fc *fakeClient) (cli.Dependencies, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	deps := cli.Dependencies{
		Stdout:        &stdout,
		Stderr:        &stderr,
		DefaultCfgDir: t.TempDir(),
		LoadSaved:     func() config.SavedConfig { return config.SavedConfig{} },
		SaveSaved:     func(config.SavedConfig) error { return nil },
		Connect: func(context.Context, string, string, string) (client.IServClient, error) {
			return fc, nil
		},
	}
	return deps, &stdout
}

func TestSubcommandsEndToEnd(t *testing.T) {
	t.Run("version json output", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		deps, stdout := newTestDeps(t, &fakeClient{})
		err := cli.Execute(t.Context(), []string{"version", "--output", "json"}, deps)
		req.NoError(err)

		var parsed map[string]string
		req.NoError(json.Unmarshal(stdout.Bytes(), &parsed))
		ass.NotEmpty(parsed["go_version"])
		ass.NotEmpty(parsed["platform"])
	})

	t.Run("bare invocation launches TUI runner", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		fc := &fakeClient{}
		deps, _ := newTestDeps(t, fc)
		called := false
		deps.RunTUI = func(_ context.Context, cfg config.AppConfig, _ config.SavedConfig, _ client.ConnectFunc, _ func(config.SavedConfig) error) error {
			called = true
			ass.Equal("Dracula", cfg.Theme)
			return nil
		}
		err := cli.Execute(t.Context(), []string{"--theme", "Dracula"}, deps)
		req.NoError(err)
		ass.True(called)
	})

	t.Run("missing credentials returns exit code 2", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		deps, _ := newTestDeps(t, &fakeClient{})
		err := cli.Execute(t.Context(), []string{"profile"}, deps)
		req.Error(err)
		ass.Equal(cli.ExitUsage, cli.ExitCode(err))
	})

	t.Run("profile, mail, groups, tasks, notifications, directory, health", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		fc := &fakeClient{}
		baseFlags := []string{"--domain", "school.example.de", "--username", "alice", "--password", "secret"}

		runCmd := func(args ...string) string {
			deps, stdout := newTestDeps(t, fc)
			fullArgs := append(append([]string{}, baseFlags...), args...)
			req.NoError(cli.Execute(t.Context(), fullArgs, deps))
			return stdout.String()
		}

		out := runCmd("profile", "--output", "json")
		ass.Contains(out, `"Alice Example"`)

		out = runCmd("mail", "folders", "--output", "plain")
		ass.Contains(out, "INBOX\tInbox\t1\t2")

		out = runCmd("mail", "list")
		ass.Contains(out, "Welcome")

		out = runCmd("mail", "show", "101")
		ass.Contains(out, "Hello class!")

		out = runCmd("groups", "list")
		ass.Contains(out, "Class 10A")

		out = runCmd("groups", "show", "10a")
		ass.Contains(out, "Alice Example")

		out = runCmd("tasks", "list", "--status", "all")
		ass.Contains(out, "Algebra Sheet")

		out = runCmd("tasks", "show", "42")
		ass.Contains(out, "Mr. Euler")

		out = runCmd("notifications", "list", "--unread")
		ass.Contains(out, "New task")

		_ = runCmd("notifications", "read", "n-1")
		ass.Equal("n-1", fc.markReadID)

		_ = runCmd("notifications", "read", "--all")
		ass.True(fc.markedAll)

		out = runCmd("directory", "search", "bob")
		ass.Contains(out, "Bob Teacher")

		out = runCmd("health", "--output", "json")
		var probes []cli.HealthProbe
		req.NoError(json.Unmarshal([]byte(out), &probes))
		ass.Len(probes, 8)
		ass.Equal("OK", probes[0].Status)
	})

	t.Run("files download and calendar export use safeio dirs", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		dlDir := t.TempDir()
		expDir := t.TempDir()
		fc := &fakeClient{}

		deps, stdout := newTestDeps(t, fc)
		err := cli.Execute(t.Context(), []string{
			"--domain", "school.example.de",
			"--username", "alice",
			"--password", "secret",
			"--downloads-dir", dlDir,
			"files", "download", "/notes.txt",
		}, deps)
		req.NoError(err)
		ass.Contains(stdout.String(), "notes.txt")
		raw, err := os.ReadFile(dlDir + "/notes.txt")
		req.NoError(err)
		ass.Equal("hello file", string(raw))

		deps2, stdout2 := newTestDeps(t, fc)
		err = cli.Execute(t.Context(), []string{
			"--domain", "school.example.de",
			"--username", "alice",
			"--password", "secret",
			"--exports-dir", expDir,
			"calendar", "events", "--export", "ics",
		}, deps2)
		req.NoError(err)
		ass.Contains(stdout2.String(), "Exported 1 events")
	})

	t.Run("context canceled maps to exit code 130", func(t *testing.T) {
		ass := assert.New(t)
		ass.Equal(cli.ExitInterrupt, cli.ExitCode(context.Canceled))
	})

	t.Run("install-fonts downloads archive and saves icon_set=nerd", func(t *testing.T) {
		req := require.New(t)
		ass := assert.New(t)

		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("SymbolsNerdFontMono-Regular.ttf")
		req.NoError(err)
		_, err = w.Write([]byte("TTF"))
		req.NoError(err)
		req.NoError(zw.Close())

		srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			_, _ = rw.Write(buf.Bytes())
		}))
		defer srv.Close()

		fontDir := t.TempDir()
		var saved config.SavedConfig
		deps, stdout := newTestDeps(t, &fakeClient{})
		deps.SaveSaved = func(cfg config.SavedConfig) error { saved = cfg; return nil }

		err = cli.Execute(t.Context(), []string{"install-fonts", "--url", srv.URL, "--dir", fontDir, "--output", "json"}, deps)
		req.NoError(err)
		ass.Contains(stdout.String(), "SymbolsNerdFontMono-Regular.ttf")
		ass.Equal("nerd", saved.IconSet)
		_, statErr := os.Stat(filepath.Join(fontDir, "SymbolsNerdFontMono-Regular.ttf"))
		ass.NoError(statErr)
	})
}
