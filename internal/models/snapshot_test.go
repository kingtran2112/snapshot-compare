package models

import (
	"sort"
	"testing"
	"time"
)

func TestNewSnapshot(t *testing.T) {
	dbName := "testdb"
	dbHost := "localhost"
	incrementalField := "created_at"

	snapshot := NewSnapshot(dbName, dbHost, incrementalField)

	if snapshot == nil {
		t.Fatal("NewSnapshot returned nil")
	}

	if snapshot.Metadata.DatabaseName != dbName {
		t.Errorf("Expected DatabaseName %s, got %s", dbName, snapshot.Metadata.DatabaseName)
	}

	if snapshot.Metadata.DatabaseHost != dbHost {
		t.Errorf("Expected DatabaseHost %s, got %s", dbHost, snapshot.Metadata.DatabaseHost)
	}

	if snapshot.Metadata.IncrementalField != incrementalField {
		t.Errorf("Expected IncrementalField %s, got %s", incrementalField, snapshot.Metadata.IncrementalField)
	}

	if snapshot.Metadata.TableCount != 0 {
		t.Errorf("Expected TableCount 0, got %d", snapshot.Metadata.TableCount)
	}

	if snapshot.Metadata.TotalRows != 0 {
		t.Errorf("Expected TotalRows 0, got %d", snapshot.Metadata.TotalRows)
	}

	if snapshot.Tables == nil {
		t.Error("Expected Tables map to be initialized")
	}

	if len(snapshot.Tables) != 0 {
		t.Errorf("Expected empty Tables map, got %d entries", len(snapshot.Tables))
	}

	// Timestamp should be recent
	if time.Since(snapshot.Metadata.Timestamp) > time.Second {
		t.Error("Timestamp should be recent")
	}
}

func TestSnapshot_AddTable(t *testing.T) {
	snapshot := NewSnapshot("testdb", "localhost", "id")

	table1 := TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Columns:             []string{"id", "name", "email"},
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice", "email": "alice@example.com"},
			{"id": 2, "name": "Bob", "email": "bob@example.com"},
		},
		RowCount:            2,
		MaxIncrementalValue: 2,
		CapturedAt:          time.Now(),
	}

	snapshot.AddTable(table1)

	if snapshot.Metadata.TableCount != 1 {
		t.Errorf("Expected TableCount 1, got %d", snapshot.Metadata.TableCount)
	}

	if snapshot.Metadata.TotalRows != 2 {
		t.Errorf("Expected TotalRows 2, got %d", snapshot.Metadata.TotalRows)
	}

	if _, exists := snapshot.Tables["public.users"]; !exists {
		t.Error("Expected table 'public.users' to exist")
	}

	// Add another table
	table2 := TableSnapshot{
		TableName:           "orders",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Columns:             []string{"id", "user_id", "total"},
		Rows: []map[string]interface{}{
			{"id": 1, "user_id": 1, "total": 100.50},
			{"id": 2, "user_id": 1, "total": 200.00},
			{"id": 3, "user_id": 2, "total": 50.00},
		},
		RowCount:            3,
		MaxIncrementalValue: 3,
		CapturedAt:          time.Now(),
	}

	snapshot.AddTable(table2)

	if snapshot.Metadata.TableCount != 2 {
		t.Errorf("Expected TableCount 2, got %d", snapshot.Metadata.TableCount)
	}

	if snapshot.Metadata.TotalRows != 5 {
		t.Errorf("Expected TotalRows 5, got %d", snapshot.Metadata.TotalRows)
	}
}

func TestSnapshot_AddSkippedTable(t *testing.T) {
	snapshot := NewSnapshot("testdb", "localhost", "id")

	snapshot.AddSkippedTable("public", "migrations", "no incremental field")
	snapshot.AddSkippedTable("public", "schema_versions", "")

	if len(snapshot.Metadata.SkippedTables) != 2 {
		t.Errorf("Expected 2 skipped tables, got %d", len(snapshot.Metadata.SkippedTables))
	}

	if snapshot.Metadata.SkippedTables[0] != "public.migrations (no incremental field)" {
		t.Errorf("Expected 'public.migrations (no incremental field)', got '%s'", snapshot.Metadata.SkippedTables[0])
	}

	if snapshot.Metadata.SkippedTables[1] != "public.schema_versions" {
		t.Errorf("Expected 'public.schema_versions', got '%s'", snapshot.Metadata.SkippedTables[1])
	}
}

func TestSnapshot_GetTableKeys(t *testing.T) {
	snapshot := NewSnapshot("testdb", "localhost", "id")

	// Add tables in non-alphabetical order
	tables := []TableSnapshot{
		{TableName: "zebra", Schema: "public", RowCount: 1},
		{TableName: "apple", Schema: "public", RowCount: 1},
		{TableName: "mango", Schema: "public", RowCount: 1},
		{TableName: "banana", Schema: "other", RowCount: 1},
	}

	for _, table := range tables {
		snapshot.AddTable(table)
	}

	keys := snapshot.GetTableKeys()

	if len(keys) != 4 {
		t.Errorf("Expected 4 keys, got %d", len(keys))
	}

	// Verify all keys are present
	keyMap := make(map[string]bool)
	for _, key := range keys {
		keyMap[key] = true
	}

	expectedKeys := []string{"public.zebra", "public.apple", "public.mango", "other.banana"}
	for _, expected := range expectedKeys {
		if !keyMap[expected] {
			t.Errorf("Expected key '%s' not found", expected)
		}
	}
}

func TestSnapshot_GetTableKeys_Sorted(t *testing.T) {
	snapshot := NewSnapshot("testdb", "localhost", "id")

	tables := []TableSnapshot{
		{TableName: "c_table", Schema: "public", RowCount: 1},
		{TableName: "a_table", Schema: "public", RowCount: 1},
		{TableName: "b_table", Schema: "public", RowCount: 1},
	}

	for _, table := range tables {
		snapshot.AddTable(table)
	}

	keys := snapshot.GetTableKeys()
	sort.Strings(keys)

	expected := []string{"public.a_table", "public.b_table", "public.c_table"}
	for i, key := range keys {
		if key != expected[i] {
			t.Errorf("Expected key at index %d to be '%s', got '%s'", i, expected[i], key)
		}
	}
}

func TestTableSnapshot_EmptyTable(t *testing.T) {
	table := TableSnapshot{
		TableName:           "empty_table",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Columns:             []string{"id", "name"},
		Rows:                []map[string]interface{}{},
		RowCount:            0,
		MaxIncrementalValue: nil,
		CapturedAt:          time.Now(),
	}

	if table.RowCount != 0 {
		t.Errorf("Expected RowCount 0, got %d", table.RowCount)
	}

	if len(table.Rows) != 0 {
		t.Errorf("Expected empty Rows, got %d rows", len(table.Rows))
	}

	if table.MaxIncrementalValue != nil {
		t.Errorf("Expected nil MaxIncrementalValue, got %v", table.MaxIncrementalValue)
	}
}

func TestTableSnapshot_WithError(t *testing.T) {
	table := TableSnapshot{
		TableName:           "error_table",
		Schema:              "public",
		HasIncrementalField: false,
		Error:               "permission denied",
		CapturedAt:          time.Now(),
	}

	if table.Error != "permission denied" {
		t.Errorf("Expected Error 'permission denied', got '%s'", table.Error)
	}

	if table.HasIncrementalField {
		t.Error("Expected HasIncrementalField to be false")
	}
}
