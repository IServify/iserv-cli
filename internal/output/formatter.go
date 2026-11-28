// Package output formats CLI command results as human-readable tables,
// machine-readable JSON, or script-friendly tab-separated plain lines.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

// Format identifies the CLI output rendering format.
type Format string

const (
	// FormatTable renders aligned columns using [tabwriter.Writer].
	FormatTable Format = "table"
	// FormatJSON renders pretty-printed JSON to stdout.
	FormatJSON Format = "json"
	// FormatPlain renders headerless tab-separated rows for shell pipelines.
	FormatPlain Format = "plain"
)

// ParseFormat validates and normalizes a user-supplied --output flag value.
func ParseFormat(raw string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", string(FormatTable):
		return FormatTable, nil
	case string(FormatJSON):
		return FormatJSON, nil
	case string(FormatPlain):
		return FormatPlain, nil
	default:
		return "", fmt.Errorf("unsupported output format %q (expected: table, json, plain)", raw)
	}
}

// IsTerminal reports whether w is backed by an interactive terminal character device.
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// WriteJSON encodes v as indented JSON to w.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WriteRows renders tabular data to w according to format.
// For [FormatJSON], jsonData is encoded instead of headers/rows.
func WriteRows(w io.Writer, format Format, jsonData any, headers []string, rows [][]string) error {
	switch format {
	case FormatJSON:
		return WriteJSON(w, jsonData)
	case FormatPlain:
		for _, r := range rows {
			if _, err := fmt.Fprintln(w, strings.Join(r, "\t")); err != nil {
				return err
			}
		}
		return nil
	default:
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		if len(headers) > 0 {
			if _, err := fmt.Fprintln(tw, strings.Join(headers, "\t")); err != nil {
				return err
			}
			seps := make([]string, len(headers))
			for i, h := range headers {
				seps[i] = strings.Repeat("-", max(3, len(h)))
			}
			if _, err := fmt.Fprintln(tw, strings.Join(seps, "\t")); err != nil {
				return err
			}
		}
		for _, r := range rows {
			if _, err := fmt.Fprintln(tw, strings.Join(r, "\t")); err != nil {
				return err
			}
		}
		return tw.Flush()
	}
}
