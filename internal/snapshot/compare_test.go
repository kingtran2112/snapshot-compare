package snapshot

import (
	"testing"
	"time"

	"github.com/sygnum/snapshot-compare/internal/models"
)

func TestCompareIncrementalValues(t *testing.T) {
	tests := []struct {
		name     string
		a        interface{}
		b        interface{}
		expected int
	}{
		// Nil tests
		{"nil vs nil", nil, nil, 0},
		{"nil vs int", nil, 5, -1},
		{"int vs nil", 5, nil, 1},

		// Integer tests
		{"int less", 1, 5, -1},
		{"int equal", 5, 5, 0},
		{"int greater", 10, 5, 1},

		// Int64 tests
		{"int64 less", int64(1), int64(5), -1},
		{"int64 equal", int64(5), int64(5), 0},
		{"int64 greater", int64(10), int64(5), 1},

		// Float64 tests
		{"float64 less", 1.5, 5.5, -1},
		{"float64 equal", 5.5, 5.5, 0},
		{"float64 greater", 10.5, 5.5, 1},

		// String tests (timestamps as strings)
		{"string less", "2024-01-01", "2024-01-02", -1},
		{"string equal", "2024-01-01", "2024-01-01", 0},
		{"string greater", "2024-01-02", "2024-01-01", 1},

		// UUID string tests
		{"uuid string less", "00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000002", -1},
		{"uuid string equal", "00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000001", 0},
		{"uuid string greater", "00000000-0000-0000-0000-000000000002", "00000000-0000-0000-0000-000000000001", 1},

		// Mixed types (falls back to string comparison)
		{"mixed int vs string", 5, "5", 0}, // Both convert to "5"
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compareIncrementalValues(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("compareIncrementalValues(%v, %v) = %d, expected %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestCompareSnapshots_IdenticalSnapshots(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
	})

	result, err := CompareSnapshots(before, after, false)
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if result.TotalNewRecords != 0 {
		t.Errorf("Expected 0 new records, got %d", result.TotalNewRecords)
	}

	if len(result.TablesWithNoChanges) != 1 {
		t.Errorf("Expected 1 table with no changes, got %d", len(result.TablesWithNoChanges))
	}
}

func TestCompareSnapshots_NewRecords(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
			{"id": 3, "name": "Charlie"},
			{"id": 4, "name": "Diana"},
		},
		RowCount:            4,
		MaxIncrementalValue: 4,
	})

	result, err := CompareSnapshots(before, after, false)
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if result.TotalNewRecords != 2 {
		t.Errorf("Expected 2 new records, got %d", result.TotalNewRecords)
	}

	if count, ok := result.TablesWithNewRecords["public.users"]; !ok || count != 2 {
		t.Errorf("Expected public.users to have 2 new records, got %d", count)
	}
}

func TestCompareSnapshots_VerboseMode(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
		},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
	})

	result, err := CompareSnapshots(before, after, true) // verbose = true
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if result.TotalNewRecords != 1 {
		t.Errorf("Expected 1 new record, got %d", result.TotalNewRecords)
	}

	// Check that new records data is populated in verbose mode
	records, ok := result.NewRecordsData["public.users"]
	if !ok {
		t.Error("Expected NewRecordsData to contain public.users")
	}

	if len(records) != 1 {
		t.Errorf("Expected 1 record in NewRecordsData, got %d", len(records))
	}

	if records[0]["name"] != "Bob" {
		t.Errorf("Expected new record to be Bob, got %v", records[0]["name"])
	}
}

func TestCompareSnapshots_EmptyBeforeTable(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{},
		RowCount:            0,
		MaxIncrementalValue: nil,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
			{"id": 2, "name": "Bob"},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
	})

	result, err := CompareSnapshots(before, after, false)
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if result.TotalNewRecords != 2 {
		t.Errorf("Expected 2 new records, got %d", result.TotalNewRecords)
	}
}

func TestCompareSnapshots_TableOnlyInAfter(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{{"id": 1}},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{{"id": 1}},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})
	after.AddTable(models.TableSnapshot{
		TableName:           "orders",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{{"id": 1}},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})

	result, err := CompareSnapshots(before, after, false)
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if len(result.TablesOnlyInAfter) != 1 {
		t.Errorf("Expected 1 table only in after, got %d", len(result.TablesOnlyInAfter))
	}

	if result.TablesOnlyInAfter[0] != "public.orders" {
		t.Errorf("Expected public.orders to be only in after, got %s", result.TablesOnlyInAfter[0])
	}
}

func TestCompareSnapshots_TableOnlyInBefore(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{{"id": 1}},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})
	before.AddTable(models.TableSnapshot{
		TableName:           "old_table",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{{"id": 1}},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows:                []map[string]interface{}{{"id": 1}},
		RowCount:            1,
		MaxIncrementalValue: 1,
	})

	result, err := CompareSnapshots(before, after, false)
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if len(result.TablesOnlyInBefore) != 1 {
		t.Errorf("Expected 1 table only in before, got %d", len(result.TablesOnlyInBefore))
	}

	if result.TablesOnlyInBefore[0] != "public.old_table" {
		t.Errorf("Expected public.old_table to be only in before, got %s", result.TablesOnlyInBefore[0])
	}
}

func TestCompareSnapshots_DifferentIncrementalFields(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	after := createTestSnapshot("testdb", "localhost", "created_at")

	_, err := CompareSnapshots(before, after, false)
	if err == nil {
		t.Error("Expected error for different incremental fields")
	}
}

func TestCompareSnapshots_InvalidSnapshots(t *testing.T) {
	tests := []struct {
		name   string
		before *models.Snapshot
		after  *models.Snapshot
	}{
		{"nil before", nil, createTestSnapshot("testdb", "localhost", "id")},
		{"nil after", createTestSnapshot("testdb", "localhost", "id"), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CompareSnapshots(tt.before, tt.after, false)
			if err == nil {
				t.Error("Expected error for invalid snapshot")
			}
		})
	}
}

func TestCompareSnapshots_SkippedTables(t *testing.T) {
	before := createTestSnapshot("testdb", "localhost", "id")
	before.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		HasIncrementalField: false, // No incremental field
		Rows:                []map[string]interface{}{},
		RowCount:            0,
	})

	after := createTestSnapshot("testdb", "localhost", "id")
	after.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		HasIncrementalField: false, // No incremental field
		Rows:                []map[string]interface{}{},
		RowCount:            0,
	})

	result, err := CompareSnapshots(before, after, false)
	if err != nil {
		t.Fatalf("CompareSnapshots failed: %v", err)
	}

	if len(result.SkippedTables) != 1 {
		t.Errorf("Expected 1 skipped table, got %d", len(result.SkippedTables))
	}
}

func TestCountNewRecords(t *testing.T) {
	before := models.TableSnapshot{
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1},
			{"id": 2},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
	}

	after := models.TableSnapshot{
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1},
			{"id": 2},
			{"id": 3},
			{"id": 4},
			{"id": 5},
		},
		RowCount:            5,
		MaxIncrementalValue: 5,
	}

	count := countNewRecords(before, after, "id")
	if count != 3 {
		t.Errorf("Expected 3 new records, got %d", count)
	}
}

func TestFormatTableList(t *testing.T) {
	tests := []struct {
		name     string
		tables   []string
		expected string
	}{
		{"empty", []string{}, ""},
		{"single", []string{"users"}, "users"},
		{"two", []string{"users", "orders"}, "users, orders"},
		{"five", []string{"a", "b", "c", "d", "e"}, "a, b, c, d, e"},
		{"six (wraps)", []string{"a", "b", "c", "d", "e", "f"}, "a, b, c, d, e, \n  f"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatTableList(tt.tables)
			if result != tt.expected {
				t.Errorf("formatTableList(%v) = %q, expected %q", tt.tables, result, tt.expected)
			}
		})
	}
}

// Helper function to create test snapshots
func createTestSnapshot(dbName, dbHost, incrementalField string) *models.Snapshot {
	return &models.Snapshot{
		Metadata: models.SnapshotMetadata{
			Timestamp:        time.Now(),
			DatabaseName:     dbName,
			DatabaseHost:     dbHost,
			IncrementalField: incrementalField,
			TableCount:       0,
			TotalRows:        0,
			SkippedTables:    []string{},
			ExcludedTables:   []string{},
		},
		Tables: make(map[string]models.TableSnapshot),
	}
}
