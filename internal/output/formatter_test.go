package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/IServify/iserv-cli/internal/output"
)

func TestParseFormat(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		in      string
		want    output.Format
		wantErr bool
	}{
		{"", output.FormatTable, false},
		{"table", output.FormatTable, false},
		{"JSON", output.FormatJSON, false},
		{"plain", output.FormatPlain, false},
		{"xml", "", true},
	} {
		got, err := output.ParseFormat(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseFormat(%q) expected error", tc.in)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("ParseFormat(%q) = (%q, %v), want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestWriteRowsFormats(t *testing.T) {
	t.Parallel()

	headers := []string{"ID", "NAME"}
	rows := [][]string{{"10a", "Class 10A"}, {"10b", "Class 10B"}}
	payload := map[string]int{"count": 2}

	var tbl bytes.Buffer
	if err := output.WriteRows(&tbl, output.FormatTable, payload, headers, rows); err != nil {
		t.Fatalf("table write failed: %v", err)
	}
	if !strings.Contains(tbl.String(), "Class 10A") || !strings.Contains(tbl.String(), "----") {
		t.Errorf("unexpected table output:\n%s", tbl.String())
	}

	var plain bytes.Buffer
	if err := output.WriteRows(&plain, output.FormatPlain, payload, headers, rows); err != nil {
		t.Fatalf("plain write failed: %v", err)
	}
	if plain.String() != "10a\tClass 10A\n10b\tClass 10B\n" {
		t.Errorf("unexpected plain output: %q", plain.String())
	}

	var js bytes.Buffer
	if err := output.WriteRows(&js, output.FormatJSON, payload, headers, rows); err != nil {
		t.Fatalf("json write failed: %v", err)
	}
	var decoded map[string]int
	if err := json.Unmarshal(js.Bytes(), &decoded); err != nil || decoded["count"] != 2 {
		t.Errorf("unexpected json output: %q (err=%v)", js.String(), err)
	}
}
