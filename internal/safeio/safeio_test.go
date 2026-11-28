package safeio_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IServify/iserv-go"

	"github.com/IServify/iserv-cli/internal/safeio"
)

func TestSanitizeFileNameRejectsTraversal(t *testing.T) {
	t.Parallel()

	bad := []string{"", ".", "..", "../secret.txt", `sub\..\evil.txt`, "foo\x00bar.pdf"}
	for _, name := range bad {
		if got, err := safeio.SanitizeFileName(name); !errors.Is(err, safeio.ErrInvalidFileName) {
			t.Errorf("SanitizeFileName(%q) = (%q, %v), want ErrInvalidFileName", name, got, err)
		}
	}

	got, err := safeio.SanitizeFileName("/Docs/Notes.pdf")
	if err != nil || got != "Notes.pdf" {
		t.Fatalf("SanitizeFileName(/Docs/Notes.pdf) = (%q, %v)", got, err)
	}
}

func TestWriteStreamAndExportsConfined(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	dest, n, err := safeio.WriteStream(dir, "report.txt", strings.NewReader("hello world"))
	if err != nil || n != 11 {
		t.Fatalf("WriteStream = (%q, %d, %v)", dest, n, err)
	}
	raw, err := os.ReadFile(dest)
	if err != nil || string(raw) != "hello world" {
		t.Fatalf("read back = (%q, %v)", string(raw), err)
	}

	if _, _, err := safeio.WriteStream(dir, "../escape.txt", strings.NewReader("x")); !errors.Is(err, safeio.ErrInvalidFileName) {
		t.Fatalf("expected traversal rejection, got %v", err)
	}

	icsPath, err := safeio.ExportEventsICS(dir, []iserv.CalendarEvent{
		{
			ID:       "ev-1",
			Title:    "Math, Test",
			Location: "Room 12",
			Start:    time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC),
			End:      time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC),
		},
	})
	if err != nil {
		t.Fatalf("ExportEventsICS: %v", err)
	}
	icsRaw, err := os.ReadFile(icsPath)
	if err != nil || !strings.Contains(string(icsRaw), `SUMMARY:Math\, Test`) {
		t.Fatalf("unexpected ICS content: %q (err=%v)", string(icsRaw), err)
	}

	jsonPath, err := safeio.ExportJSON(dir, "tasks", []string{"a", "b"})
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("missing json export: %v", err)
	}

	csvPath, err := safeio.ExportCSV(dir, "groups", []string{"ID", "Name"}, [][]string{{"10a", "Class 10A"}})
	if err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}
	csvRaw, err := os.ReadFile(csvPath)
	if err != nil || !strings.Contains(string(csvRaw), "10a,Class 10A") {
		t.Fatalf("unexpected csv content: %q (err=%v)", string(csvRaw), err)
	}
}
