package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type Options struct {
	Format  string
	Fields  []string
	Compact bool
}

func ResolveFormat(format string, stdout *os.File) string {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" || format == "auto" {
		if isTerminal(stdout) {
			return "table"
		}
		return "json"
	}
	if format == "jsonl" {
		return "ndjson"
	}
	return format
}

func WriteRows(w io.Writer, rows []map[string]any, opts Options) error {
	rows = projectRows(rows, opts.Fields, opts.Compact)
	switch strings.ToLower(opts.Format) {
	case "json":
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(rows)
	case "ndjson", "jsonl":
		encoder := json.NewEncoder(w)
		for _, row := range rows {
			if err := encoder.Encode(row); err != nil {
				return err
			}
		}
		return nil
	case "csv":
		return writeCSV(w, rows)
	case "table", "":
		return writeTable(w, rows)
	default:
		return fmt.Errorf("unsupported output format: %s", opts.Format)
	}
}

func WriteValue(w io.Writer, value any, format string) error {
	switch strings.ToLower(format) {
	case "json", "auto", "":
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	default:
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	}
}

func projectRows(rows []map[string]any, fields []string, compact bool) []map[string]any {
	if len(fields) == 0 && !compact {
		return rows
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		projected := map[string]any{}
		if len(fields) > 0 {
			for _, field := range fields {
				if key, ok := findKey(row, field); ok {
					projected[field] = row[key]
				}
			}
		} else {
			count := 0
			for _, key := range columnsForRows([]map[string]any{row}) {
				if strings.EqualFold(key, "links") {
					continue
				}
				projected[key] = row[key]
				count++
				if count >= 8 {
					break
				}
			}
		}
		out = append(out, projected)
	}
	return out
}

func findKey(row map[string]any, requested string) (string, bool) {
	if _, ok := row[requested]; ok {
		return requested, true
	}
	for key := range row {
		if strings.EqualFold(key, requested) {
			return key, true
		}
	}
	return "", false
}

func writeCSV(w io.Writer, rows []map[string]any) error {
	writer := csv.NewWriter(w)
	columns := columnsForRows(rows)
	if err := writer.Write(columns); err != nil {
		return err
	}
	for _, row := range rows {
		record := make([]string, 0, len(columns))
		for _, column := range columns {
			record = append(record, stringify(row[column]))
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func writeTable(w io.Writer, rows []map[string]any) error {
	if len(rows) == 0 {
		_, err := fmt.Fprintln(w, "No rows.")
		return err
	}
	columns := columnsForRows(rows)
	widths := make([]int, len(columns))
	for i, column := range columns {
		widths[i] = len(column)
	}
	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		values := make([]string, 0, len(columns))
		for i, column := range columns {
			value := truncate(stringify(row[column]), 48)
			if len(value) > widths[i] {
				widths[i] = len(value)
			}
			values = append(values, value)
		}
		tableRows = append(tableRows, values)
	}

	if _, err := fmt.Fprintln(w, renderRow(columns, widths)); err != nil {
		return err
	}
	dividers := make([]string, len(widths))
	for i, width := range widths {
		dividers[i] = strings.Repeat("-", width)
	}
	if _, err := fmt.Fprintln(w, renderRow(dividers, widths)); err != nil {
		return err
	}
	for _, row := range tableRows {
		if _, err := fmt.Fprintln(w, renderRow(row, widths)); err != nil {
			return err
		}
	}
	return nil
}

func renderRow(values []string, widths []int) string {
	cells := make([]string, 0, len(values))
	for i, value := range values {
		cells = append(cells, value+strings.Repeat(" ", widths[i]-len(value)))
	}
	return strings.TrimRight(strings.Join(cells, "  "), " ")
}

func columnsForRows(rows []map[string]any) []string {
	seen := map[string]bool{}
	var columns []string
	for _, row := range rows {
		keys := make([]string, 0, len(row))
		for key := range row {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if !seen[key] {
				seen[key] = true
				columns = append(columns, key)
			}
		}
	}
	return columns
}

func stringify(value any) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return fmt.Sprintf("%g", typed)
	case bool:
		return fmt.Sprintf("%t", typed)
	default:
		bytes, err := json.Marshal(typed)
		if err == nil {
			return string(bytes)
		}
		return fmt.Sprintf("%v", typed)
	}
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	if max <= 3 {
		return value[:max]
	}
	return value[:max-3] + "..."
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
