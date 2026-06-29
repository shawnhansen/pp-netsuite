package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteRowsCSV(t *testing.T) {
	var buf bytes.Buffer
	rows := []map[string]any{{"id": "1", "name": "A"}}
	if err := WriteRows(&buf, rows, Options{Format: "csv"}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "id,name") || !strings.Contains(got, "1,A") {
		t.Fatalf("unexpected csv: %q", got)
	}
}
