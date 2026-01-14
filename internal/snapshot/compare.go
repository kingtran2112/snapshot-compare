package snapshot

import (
	"fmt"
	"sort"

	"github.com/sygnum/snapshot-compare/internal/models"
)

// ComparisonResult represents the result of comparing two snapshots
type ComparisonResult struct {
	TablesWithNewRecords map[string]int      // table name -> count of new records
	TablesWithNoChanges  []string            // tables that had no changes
	TablesOnlyInBefore   []string            // tables only in "before" snapshot
	TablesOnlyInAfter    []string            // tables only in "after" snapshot
	SkippedTables        []string            // tables skipped in comparison
	TotalNewRecords      int                 // total count of new records across all tables
}

// CompareSnapshots compares two snapshots and identifies new records
// Returns a comparison result showing what changed between the snapshots
func CompareSnapshots(before, after *models.Snapshot) (*ComparisonResult, error) {
	// Validate snapshots
	if err := ValidateSnapshot(before); err != nil {
		return nil, fmt.Errorf("invalid 'before' snapshot: %w", err)
	}
	if err := ValidateSnapshot(after); err != nil {
		return nil, fmt.Errorf("invalid 'after' snapshot: %w", err)
	}

	// Check that both snapshots use the same incremental field
	if before.Metadata.IncrementalField != after.Metadata.IncrementalField {
		return nil, fmt.Errorf("snapshots use different incremental fields: %s vs %s",
			before.Metadata.IncrementalField, after.Metadata.IncrementalField)
	}

	result := &ComparisonResult{
		TablesWithNewRecords: make(map[string]int),
		TablesWithNoChanges:  []string{},
		TablesOnlyInBefore:   []string{},
		TablesOnlyInAfter:    []string{},
		SkippedTables:        []string{},
		TotalNewRecords:      0,
	}

	// Create maps for quick lookup
	beforeTables := make(map[string]models.TableSnapshot)
	afterTables := make(map[string]models.TableSnapshot)

	for tableName, tableData := range before.Tables {
		beforeTables[tableName] = tableData
	}

	for tableName, tableData := range after.Tables {
		afterTables[tableName] = tableData
	}

	// Find tables only in "before"
	for tableName := range beforeTables {
		if _, exists := afterTables[tableName]; !exists {
			result.TablesOnlyInBefore = append(result.TablesOnlyInBefore, tableName)
		}
	}

	// Find tables only in "after"
	for tableName := range afterTables {
		if _, exists := beforeTables[tableName]; !exists {
			result.TablesOnlyInAfter = append(result.TablesOnlyInAfter, tableName)
		}
	}

	// Compare tables that exist in both snapshots
	for tableName, afterTable := range afterTables {
		beforeTable, existsInBefore := beforeTables[tableName]

		if !existsInBefore {
			continue // Already handled in "only in after"
		}

		// Skip tables that don't have incremental field or had errors
		if !afterTable.HasIncrementalField || afterTable.Error != "" {
			result.SkippedTables = append(result.SkippedTables, tableName)
			continue
		}

		if !beforeTable.HasIncrementalField || beforeTable.Error != "" {
			result.SkippedTables = append(result.SkippedTables, tableName)
			continue
		}

		// Compare by counting new records
		newRecordCount := countNewRecords(beforeTable, afterTable, before.Metadata.IncrementalField)

		if newRecordCount > 0 {
			result.TablesWithNewRecords[tableName] = newRecordCount
			result.TotalNewRecords += newRecordCount
		} else {
			result.TablesWithNoChanges = append(result.TablesWithNoChanges, tableName)
		}
	}

	// Sort arrays for consistent output
	sort.Strings(result.TablesWithNoChanges)
	sort.Strings(result.TablesOnlyInBefore)
	sort.Strings(result.TablesOnlyInAfter)
	sort.Strings(result.SkippedTables)

	return result, nil
}

// countNewRecords counts how many records in "after" are new compared to "before"
// A record is considered "new" if its incremental field value is greater than
// the maximum incremental field value in the "before" snapshot
func countNewRecords(before, after models.TableSnapshot, incrementalField string) int {
	// If "before" table was empty, all records in "after" are new
	if before.RowCount == 0 {
		return after.RowCount
	}

	// If "after" table is empty or same size/smaller, no new records
	if after.RowCount == 0 || after.RowCount <= before.RowCount {
		return 0
	}

	// Get the maximum incremental value from "before"
	maxBeforeValue := before.MaxIncrementalValue
	if maxBeforeValue == nil {
		// If we don't have max value, fall back to counting all records in "after"
		return after.RowCount
	}

	// Count records in "after" with incremental value > maxBeforeValue
	newCount := 0
	for _, row := range after.Rows {
		afterValue, ok := row[incrementalField]
		if !ok {
			continue
		}

		if compareIncrementalValues(afterValue, maxBeforeValue) > 0 {
			newCount++
		}
	}

	return newCount
}

// compareIncrementalValues compares two incremental field values
// Returns: -1 if a < b, 0 if a == b, 1 if a > b
func compareIncrementalValues(a, b interface{}) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	// Handle different types
	switch aVal := a.(type) {
	case int:
		if bVal, ok := b.(int); ok {
			if aVal < bVal {
				return -1
			} else if aVal > bVal {
				return 1
			}
			return 0
		}
	case int64:
		if bVal, ok := b.(int64); ok {
			if aVal < bVal {
				return -1
			} else if aVal > bVal {
				return 1
			}
			return 0
		}
	case float64:
		if bVal, ok := b.(float64); ok {
			if aVal < bVal {
				return -1
			} else if aVal > bVal {
				return 1
			}
			return 0
		}
	case string:
		if bVal, ok := b.(string); ok {
			if aVal < bVal {
				return -1
			} else if aVal > bVal {
				return 1
			}
			return 0
		}
	}

	// If types don't match or are unsupported, convert to string and compare
	aStr := fmt.Sprintf("%v", a)
	bStr := fmt.Sprintf("%v", b)
	if aStr < bStr {
		return -1
	} else if aStr > bStr {
		return 1
	}
	return 0
}

// FormatComparisonReport generates a human-readable report from comparison results
func FormatComparisonReport(result *ComparisonResult, beforePath, afterPath string) string {
	report := ""

	report += "=== Snapshot Comparison ===\n\n"
	report += fmt.Sprintf("Before: %s\n", beforePath)
	report += fmt.Sprintf("After:  %s\n\n", afterPath)

	// Summary
	report += fmt.Sprintf("Total new records: %d\n\n", result.TotalNewRecords)

	// Tables with new records
	if len(result.TablesWithNewRecords) > 0 {
		report += "NEW RECORDS:\n"

		// Sort table names for consistent output
		tableNames := make([]string, 0, len(result.TablesWithNewRecords))
		for tableName := range result.TablesWithNewRecords {
			tableNames = append(tableNames, tableName)
		}
		sort.Strings(tableNames)

		for _, tableName := range tableNames {
			count := result.TablesWithNewRecords[tableName]
			report += fmt.Sprintf("  %s: %d new record", tableName, count)
			if count != 1 {
				report += "s"
			}
			report += "\n"
		}
		report += "\n"
	}

	// Tables with no changes
	if len(result.TablesWithNoChanges) > 0 {
		report += "NO CHANGES:\n"
		report += "  " + formatTableList(result.TablesWithNoChanges) + "\n\n"
	}

	// Tables only in "before"
	if len(result.TablesOnlyInBefore) > 0 {
		report += "ONLY IN BEFORE:\n"
		report += "  " + formatTableList(result.TablesOnlyInBefore) + "\n\n"
	}

	// Tables only in "after"
	if len(result.TablesOnlyInAfter) > 0 {
		report += "ONLY IN AFTER:\n"
		report += "  " + formatTableList(result.TablesOnlyInAfter) + "\n\n"
	}

	// Skipped tables
	if len(result.SkippedTables) > 0 {
		report += "SKIPPED:\n"
		report += "  " + formatTableList(result.SkippedTables) + "\n\n"
	}

	return report
}

// formatTableList formats a list of table names for display
// If the list is long, it formats it as comma-separated on multiple lines
func formatTableList(tables []string) string {
	if len(tables) == 0 {
		return ""
	}

	maxPerLine := 5
	result := ""

	for i, table := range tables {
		if i > 0 {
			result += ", "
		}
		if i > 0 && i%maxPerLine == 0 {
			result += "\n  "
		}
		result += table
	}

	return result
}

