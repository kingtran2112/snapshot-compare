package snapshot

import (
	"fmt"
	"sort"
	"strings"
)

// FormatOptions controls how comparison reports are displayed
type FormatOptions struct {
	Verbose     bool // Show detailed record data
	DetailLimit int  // Max records to show per table (0 = unlimited)
	MaxColWidth int  // Max column width before truncation
}

// formatRecordsTable formats a list of records as a text table
// Returns a formatted string with table headers, separators, and data rows
func formatRecordsTable(tableName string, records []map[string]interface{}, columns []string, limit int) string {
	if len(records) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  Table: %s\n", tableName))

	// Determine which records to show
	recordsToShow := records
	hasMore := false
	if limit > 0 && len(records) > limit {
		recordsToShow = records[:limit]
		hasMore = true
	}

	// If no columns specified, extract from first record
	if len(columns) == 0 {
		for col := range recordsToShow[0] {
			columns = append(columns, col)
		}
		sort.Strings(columns)
	}

	// Calculate column widths
	colWidths := calculateColumnWidths(columns, recordsToShow, 40)

	// Print header
	sb.WriteString("  ")
	sb.WriteString(formatTableHeader(columns, colWidths))
	sb.WriteString("\n  ")
	sb.WriteString(formatTableSeparator(columns, colWidths))
	sb.WriteString("\n")

	// Print rows
	for _, record := range recordsToShow {
		sb.WriteString("  ")
		sb.WriteString(formatTableRow(record, columns, colWidths))
		sb.WriteString("\n")
	}

	// Print "and N more" if truncated
	if hasMore {
		remaining := len(records) - limit
		sb.WriteString(fmt.Sprintf("  ... and %d more record", remaining))
		if remaining != 1 {
			sb.WriteString("s")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// calculateColumnWidths determines optimal width for each column
// Takes into account column names and data values, with a maximum width constraint
func calculateColumnWidths(columns []string, records []map[string]interface{}, maxWidth int) map[string]int {
	widths := make(map[string]int)

	// Start with column name lengths
	for _, col := range columns {
		widths[col] = len(col)
	}

	// Check data widths
	for _, record := range records {
		for _, col := range columns {
			value := record[col]
			strValue := formatCellValue(value)
			valueLen := len(strValue)
			if valueLen > widths[col] {
				widths[col] = valueLen
			}
		}
	}

	// Apply max width constraint
	for col := range widths {
		if widths[col] > maxWidth {
			widths[col] = maxWidth
		}
		// Minimum width of 4
		if widths[col] < 4 {
			widths[col] = 4
		}
	}

	return widths
}

// formatTableHeader creates the table header line with column names
func formatTableHeader(columns []string, widths map[string]int) string {
	var parts []string
	for _, col := range columns {
		width := widths[col]
		parts = append(parts, fmt.Sprintf("%-*s", width, truncateString(col, width)))
	}
	return "| " + strings.Join(parts, " | ") + " |"
}

// formatTableSeparator creates the separator line with dashes
func formatTableSeparator(columns []string, widths map[string]int) string {
	var parts []string
	for _, col := range columns {
		width := widths[col]
		parts = append(parts, strings.Repeat("-", width))
	}
	return "|-" + strings.Join(parts, "-|-") + "-|"
}

// formatTableRow formats a single data row
func formatTableRow(record map[string]interface{}, columns []string, widths map[string]int) string {
	var parts []string
	for _, col := range columns {
		value := record[col]
		strValue := formatCellValue(value)
		width := widths[col]
		parts = append(parts, fmt.Sprintf("%-*s", width, truncateString(strValue, width)))
	}
	return "| " + strings.Join(parts, " | ") + " |"
}

// formatCellValue converts a cell value to string for display
// Handles NULL, empty strings, and complex types appropriately
func formatCellValue(value interface{}) string {
	if value == nil {
		return "<NULL>"
	}

	switch v := value.(type) {
	case string:
		if v == "" {
			return "<empty>"
		}
		return v
	case []byte:
		// Handle byte arrays (common for binary data)
		if len(v) == 0 {
			return "<empty>"
		}
		if len(v) > 20 {
			return fmt.Sprintf("<binary: %d bytes>", len(v))
		}
		return string(v)
	case map[string]interface{}:
		// JSON/JSONB objects
		return "<json>"
	case []interface{}:
		// Arrays
		return fmt.Sprintf("<array: %d items>", len(v))
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		// Format floats with reasonable precision
		return fmt.Sprintf("%.2f", v)
	case float32:
		return fmt.Sprintf("%.2f", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// truncateString truncates a string to maxLen, adding "..." if truncated
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
