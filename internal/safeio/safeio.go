// Package safeio provides path-traversal-hardened file download and data export
// helpers confined to target directories using Go 1.24+ [os.OpenRoot].
package safeio

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IServify/iserv-go"
)

const (
	// DefaultDownloadsDir is the default directory for downloaded WebDAV files.
	DefaultDownloadsDir = "downloads"
	// DefaultExportsDir is the default directory for exported ICS/JSON/CSV files.
	DefaultExportsDir = "exports"
)

// ErrInvalidFileName indicates a file name that is empty or attempts directory traversal.
var ErrInvalidFileName = errors.New("invalid or unsafe file name")

// SanitizeFileName extracts a safe base file name stripped of path separators
// and control characters. Returns [ErrInvalidFileName] if no safe base name exists.
func SanitizeFileName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, "\x00\r\n") {
		return "", ErrInvalidFileName
	}
	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	for seg := range strings.SplitSeq(normalized, "/") {
		if seg == ".." {
			return "", ErrInvalidFileName
		}
	}
	base := filepath.Base(normalized)
	if base == "" || base == "." || base == ".." || base == "/" || strings.ContainsAny(base, `/\`) {
		return "", ErrInvalidFileName
	}
	return base, nil
}

// WriteStream writes r into baseDir/fileName using [os.OpenRoot] confinement and
// owner-only 0600 permissions, returning the resulting file path and byte count.
func WriteStream(baseDir, rawFileName string, r io.Reader) (string, int64, error) {
	if r == nil {
		return "", 0, errors.New("source reader must not be nil")
	}
	name, err := SanitizeFileName(rawFileName)
	if err != nil {
		return "", 0, fmt.Errorf("validating file name %q: %w", rawFileName, err)
	}
	if err := os.MkdirAll(baseDir, 0o750); err != nil {
		return "", 0, fmt.Errorf("creating directory %q: %w", baseDir, err)
	}
	root, err := os.OpenRoot(baseDir)
	if err != nil {
		return "", 0, fmt.Errorf("opening confined root %q: %w", baseDir, err)
	}
	defer func() { _ = root.Close() }()

	f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", 0, fmt.Errorf("creating %q in %q: %w", name, baseDir, err)
	}
	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		return "", n, fmt.Errorf("writing %q: %w", name, copyErr)
	}
	if closeErr != nil {
		return "", n, fmt.Errorf("closing %q: %w", name, closeErr)
	}
	return filepath.Join(baseDir, name), n, nil
}

// WriteBytes writes data to baseDir/fileName inside an [os.Root] with 0600 permissions.
func WriteBytes(baseDir, rawFileName string, data []byte) (string, error) {
	dest, _, err := WriteStream(baseDir, rawFileName, strings.NewReader(string(data)))
	return dest, err
}

// ExportEventsICS writes calendar events as an RFC 5545 .ics file inside dir.
func ExportEventsICS(dir string, events []iserv.CalendarEvent) (string, error) {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultExportsDir
	}
	now := time.Now()
	name := fmt.Sprintf("iserv-calendar-%s.ics", now.Format("20060102-150405"))

	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//iserv-cli//Calendar Export//EN\r\n")
	nowUTC := now.UTC().Format("20060102T150405Z")

	for i, ev := range events {
		uid := ev.ID
		if uid == "" {
			uid = fmt.Sprintf("iserv-%d-%d@iserv-cli", ev.Start.Unix(), i)
		}
		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString("UID:" + escapeICS(uid) + "\r\n")
		b.WriteString("DTSTAMP:" + nowUTC + "\r\n")
		if ev.AllDay {
			end := ev.End
			if end.IsZero() || !end.After(ev.Start) {
				end = ev.Start.Add(24 * time.Hour)
			}
			b.WriteString("DTSTART;VALUE=DATE:" + ev.Start.Local().Format("20060102") + "\r\n")
			b.WriteString("DTEND;VALUE=DATE:" + end.Local().Format("20060102") + "\r\n")
		} else {
			end := ev.End
			if end.IsZero() {
				end = ev.Start.Add(time.Hour)
			}
			b.WriteString("DTSTART:" + ev.Start.UTC().Format("20060102T150405Z") + "\r\n")
			b.WriteString("DTEND:" + end.UTC().Format("20060102T150405Z") + "\r\n")
		}
		b.WriteString("SUMMARY:" + escapeICS(ev.Title) + "\r\n")
		if ev.Location != "" {
			b.WriteString("LOCATION:" + escapeICS(ev.Location) + "\r\n")
		}
		if ev.Description != "" {
			b.WriteString("DESCRIPTION:" + escapeICS(ev.Description) + "\r\n")
		}
		b.WriteString("END:VEVENT\r\n")
	}
	b.WriteString("END:VCALENDAR\r\n")

	return WriteBytes(dir, name, []byte(b.String()))
}

// ExportJSON writes indented JSON data inside dir using [os.OpenRoot] confinement.
func ExportJSON(dir, prefix string, data any) (string, error) {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultExportsDir
	}
	cleanPrefix, err := SanitizeFileName(prefix)
	if err != nil {
		return "", fmt.Errorf("invalid export prefix %q: %w", prefix, err)
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encoding export json: %w", err)
	}
	name := fmt.Sprintf("%s-%s.json", cleanPrefix, time.Now().Format("20060102-150405"))
	return WriteBytes(dir, name, raw)
}

// ExportCSV writes UTF-8 CSV rows inside dir using [os.OpenRoot] confinement.
func ExportCSV(dir, prefix string, headers []string, rows [][]string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultExportsDir
	}
	cleanPrefix, err := SanitizeFileName(prefix)
	if err != nil {
		return "", fmt.Errorf("invalid export prefix %q: %w", prefix, err)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("creating export directory %q: %w", dir, err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", fmt.Errorf("opening confined root %q: %w", dir, err)
	}
	defer func() { _ = root.Close() }()

	name := fmt.Sprintf("%s-%s.csv", cleanPrefix, time.Now().Format("20060102-150405"))
	f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("creating csv %q: %w", name, err)
	}
	w := csv.NewWriter(f)
	if len(headers) > 0 {
		if err := w.Write(headers); err != nil {
			_ = f.Close()
			return "", fmt.Errorf("writing csv headers: %w", err)
		}
	}
	for _, r := range rows {
		if err := w.Write(r); err != nil {
			_ = f.Close()
			return "", fmt.Errorf("writing csv row: %w", err)
		}
	}
	w.Flush()
	flushErr := w.Error()
	closeErr := f.Close()
	if flushErr != nil {
		return "", fmt.Errorf("flushing csv: %w", flushErr)
	}
	if closeErr != nil {
		return "", fmt.Errorf("closing csv: %w", closeErr)
	}
	return filepath.Join(dir, name), nil
}

func escapeICS(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`;`, `\;`,
		`,`, `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
		"\r", "",
	)
	return r.Replace(s)
}
