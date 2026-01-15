package snapshot

import (
	"strings"
	"testing"
)

func TestFormatCellValue(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		expected string
	}{
		{"nil", nil, "<NULL>"},
		{"empty string", "", "<empty>"},
		{"normal string", "hello", "hello"},
		{"integer", 42, "42"},
		{"int64", int64(42), "42"},
		{"float64", 3.14159, "3.14"},
		{"float32", float32(3.14159), "3.14"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"empty byte slice", []byte{}, "<empty>"},
		{"short byte slice", []byte("hi"), "hi"},
		{"long byte slice", []byte("this is a very long byte slice that exceeds 20 bytes"), "<binary: 52 bytes>"},
		{"json object", map[string]interface{}{"key": "value"}, "<json>"},
		{"array empty", []interface{}{}, "<array: 0 items>"},
		{"array with items", []interface{}{1, 2, 3}, "<array: 3 items>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatCellValue(tt.value)
			if result != tt.expected {
				t.Errorf("formatCellValue(%v) = %q, expected %q", tt.value, result, tt.expected)
			}
		})
	}
}

func TestTruncateString(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		maxLen   int
		expected string
	}{
		{"empty string", "", 10, ""},
		{"short string", "hello", 10, "hello"},
		{"exact length", "hello", 5, "hello"},
		{"truncated", "hello world", 8, "hello..."},
		{"very short max", "hello", 3, "hel"},
		{"max 4", "hello world", 4, "h..."},
		// Note: truncateString works on bytes, not runes, so unicode may be split
		{"unicode", "hello world!", 10, "hello w..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateString(tt.s, tt.maxLen)
			if result != tt.expected {
				t.Errorf("truncateString(%q, %d) = %q, expected %q", tt.s, tt.maxLen, result, tt.expected)
			}
		})
	}
}

func TestCalculateColumnWidths(t *testing.T) {
	columns := []string{"id", "name", "email"}
	records := []map[string]interface{}{
		{"id": 1, "name": "Alice", "email": "alice@example.com"},
		{"id": 2, "name": "Bob", "email": "bob@example.com"},
		{"id": 100, "name": "Charlie", "email": "charlie@verylongdomain.example.com"},
	}

	widths := calculateColumnWidths(columns, records, 40)

	// id column should be at least 4 (minimum)
	if widths["id"] < 4 {
		t.Errorf("Expected id width >= 4, got %d", widths["id"])
	}

	// name column should fit "Charlie" (7 chars)
	if widths["name"] < 7 {
		t.Errorf("Expected name width >= 7, got %d", widths["name"])
	}

	// email column should be capped at 40
	if widths["email"] > 40 {
		t.Errorf("Expected email width <= 40, got %d", widths["email"])
	}
}

func TestCalculateColumnWidths_MinWidth(t *testing.T) {
	columns := []string{"a"}
	records := []map[string]interface{}{
		{"a": 1},
	}

	widths := calculateColumnWidths(columns, records, 40)

	// Minimum width should be 4
	if widths["a"] != 4 {
		t.Errorf("Expected minimum width 4, got %d", widths["a"])
	}
}

func TestFormatTableHeader(t *testing.T) {
	columns := []string{"id", "name"}
	widths := map[string]int{"id": 4, "name": 10}

	result := formatTableHeader(columns, widths)

	if !strings.Contains(result, "id") {
		t.Error("Header should contain 'id'")
	}
	if !strings.Contains(result, "name") {
		t.Error("Header should contain 'name'")
	}
	if !strings.HasPrefix(result, "|") {
		t.Error("Header should start with '|'")
	}
	if !strings.HasSuffix(result, "|") {
		t.Error("Header should end with '|'")
	}
}

func TestFormatTableSeparator(t *testing.T) {
	columns := []string{"id", "name"}
	widths := map[string]int{"id": 4, "name": 10}

	result := formatTableSeparator(columns, widths)

	if !strings.Contains(result, "-") {
		t.Error("Separator should contain dashes")
	}
	if !strings.HasPrefix(result, "|") {
		t.Error("Separator should start with '|'")
	}
	if !strings.HasSuffix(result, "|") {
		t.Error("Separator should end with '|'")
	}
}

func TestFormatTableRow(t *testing.T) {
	columns := []string{"id", "name"}
	widths := map[string]int{"id": 4, "name": 10}
	record := map[string]interface{}{
		"id":   1,
		"name": "Alice",
	}

	result := formatTableRow(record, columns, widths)

	if !strings.Contains(result, "1") {
		t.Error("Row should contain '1'")
	}
	if !strings.Contains(result, "Alice") {
		t.Error("Row should contain 'Alice'")
	}
	if !strings.HasPrefix(result, "|") {
		t.Error("Row should start with '|'")
	}
	if !strings.HasSuffix(result, "|") {
		t.Error("Row should end with '|'")
	}
}

func TestFormatRecordsTable(t *testing.T) {
	records := []map[string]interface{}{
		{"id": 1, "name": "Alice"},
		{"id": 2, "name": "Bob"},
	}
	columns := []string{"id", "name"}

	result := formatRecordsTable("public.users", records, columns, 10)

	if !strings.Contains(result, "public.users") {
		t.Error("Table should contain table name")
	}
	if !strings.Contains(result, "Alice") {
		t.Error("Table should contain 'Alice'")
	}
	if !strings.Contains(result, "Bob") {
		t.Error("Table should contain 'Bob'")
	}
}

func TestFormatRecordsTable_WithLimit(t *testing.T) {
	records := []map[string]interface{}{
		{"id": 1, "name": "Alice"},
		{"id": 2, "name": "Bob"},
		{"id": 3, "name": "Charlie"},
		{"id": 4, "name": "Diana"},
		{"id": 5, "name": "Eve"},
	}
	columns := []string{"id", "name"}

	result := formatRecordsTable("public.users", records, columns, 2)

	if !strings.Contains(result, "Alice") {
		t.Error("Table should contain 'Alice'")
	}
	if !strings.Contains(result, "Bob") {
		t.Error("Table should contain 'Bob'")
	}
	if strings.Contains(result, "Charlie") {
		t.Error("Table should NOT contain 'Charlie' (limited to 2)")
	}
	if !strings.Contains(result, "and 3 more records") {
		t.Error("Table should contain '... and 3 more records'")
	}
}

func TestFormatRecordsTable_Empty(t *testing.T) {
	records := []map[string]interface{}{}
	columns := []string{"id", "name"}

	result := formatRecordsTable("public.users", records, columns, 10)

	if result != "" {
		t.Errorf("Expected empty string for empty records, got %q", result)
	}
}

func TestFormatRecordsTable_ExtractColumns(t *testing.T) {
	records := []map[string]interface{}{
		{"id": 1, "name": "Alice", "email": "alice@example.com"},
	}

	// Pass empty columns to test auto-extraction
	result := formatRecordsTable("public.users", records, nil, 10)

	// Should contain all columns (sorted alphabetically)
	if !strings.Contains(result, "email") {
		t.Error("Table should contain 'email' column")
	}
	if !strings.Contains(result, "id") {
		t.Error("Table should contain 'id' column")
	}
	if !strings.Contains(result, "name") {
		t.Error("Table should contain 'name' column")
	}
}

func TestFormatOptions(t *testing.T) {
	opts := FormatOptions{
		Verbose:     true,
		DetailLimit: 5,
		MaxColWidth: 30,
	}

	if !opts.Verbose {
		t.Error("Expected Verbose to be true")
	}
	if opts.DetailLimit != 5 {
		t.Errorf("Expected DetailLimit 5, got %d", opts.DetailLimit)
	}
	if opts.MaxColWidth != 30 {
		t.Errorf("Expected MaxColWidth 30, got %d", opts.MaxColWidth)
	}
}

func TestFormatTableRow_NullValue(t *testing.T) {
	columns := []string{"id", "name"}
	widths := map[string]int{"id": 6, "name": 10}
	record := map[string]interface{}{
		"id":   1,
		"name": nil, // NULL value
	}

	result := formatTableRow(record, columns, widths)

	if !strings.Contains(result, "<NULL>") {
		t.Error("Row should contain '<NULL>' for nil value")
	}
}

func TestFormatTableRow_EmptyString(t *testing.T) {
	columns := []string{"id", "name"}
	widths := map[string]int{"id": 7, "name": 10}
	record := map[string]interface{}{
		"id":   1,
		"name": "", // Empty string
	}

	result := formatTableRow(record, columns, widths)

	if !strings.Contains(result, "<empty>") {
		t.Error("Row should contain '<empty>' for empty string")
	}
}
