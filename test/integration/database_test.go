//go:build integration
// +build integration

// Integration tests require a PostgreSQL database connection.
// Run with: go test -tags=integration ./test/integration/...
//
// Set environment variables:
//   DB_NAME     - Database name (default: testdb)
//   DB_HOST     - Database host (default: 127.0.0.1)
//   DB_PORT     - Database port (default: 5432)
//   DB_USERNAME - Database user (default: testuser)
//   DB_PASSWORD - Database password (default: testpass)

package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/sygnum/snapshot-compare/internal/database"
	"github.com/sygnum/snapshot-compare/internal/snapshot"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDSN() string {
	dbName := getEnv("DB_NAME", "testdb")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USERNAME", "testuser")
	dbPass := getEnv("DB_PASSWORD", "testpass")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)
}

func TestDatabaseConnection(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Verify connection is alive
	if err := db.Ping(ctx); err != nil {
		t.Errorf("Ping failed: %v", err)
	}

	// Check pool stats
	stats := db.Stats()
	if stats.MaxConns() == 0 {
		t.Error("Expected MaxConns > 0")
	}
}

func TestDiscoverTables(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	tables, err := db.DiscoverTables(ctx, []string{})
	if err != nil {
		t.Fatalf("Failed to discover tables: %v", err)
	}

	t.Logf("Found %d tables", len(tables))

	// Verify tables have schema and name
	for _, table := range tables {
		if table.Schema == "" {
			t.Error("Table schema should not be empty")
		}
		if table.Name == "" {
			t.Error("Table name should not be empty")
		}
	}
}

func TestDiscoverTablesWithExclusions(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// First get all tables
	allTables, err := db.DiscoverTables(ctx, []string{})
	if err != nil {
		t.Fatalf("Failed to discover tables: %v", err)
	}

	if len(allTables) == 0 {
		t.Skip("No tables found in database")
	}

	// Exclude the first table
	excludeTable := allTables[0].Name
	filteredTables, err := db.DiscoverTables(ctx, []string{excludeTable})
	if err != nil {
		t.Fatalf("Failed to discover tables with exclusions: %v", err)
	}

	if len(filteredTables) >= len(allTables) {
		t.Errorf("Expected fewer tables after exclusion, got %d vs %d",
			len(filteredTables), len(allTables))
	}

	// Verify excluded table is not in result
	for _, table := range filteredTables {
		if table.Name == excludeTable {
			t.Errorf("Excluded table %s should not be in results", excludeTable)
		}
	}
}

func TestHasField(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	tables, err := db.DiscoverTables(ctx, []string{})
	if err != nil || len(tables) == 0 {
		t.Skip("No tables found to test")
	}

	table := tables[0]

	// Test for a common field that might exist
	commonFields := []string{"id", "created_at", "updated_at"}

	for _, field := range commonFields {
		exists, err := db.HasField(ctx, table.Schema, table.Name, field)
		if err != nil {
			t.Logf("Error checking field %s: %v", field, err)
			continue
		}
		t.Logf("Table %s.%s has field %s: %v", table.Schema, table.Name, field, exists)
	}

	// Test for a field that definitely doesn't exist
	exists, err := db.HasField(ctx, table.Schema, table.Name, "nonexistent_field_xyz_12345")
	if err != nil {
		t.Errorf("HasField for nonexistent field should not error: %v", err)
	}
	if exists {
		t.Error("Expected nonexistent field to return false")
	}
}

func TestFetchTableData(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	tables, err := db.DiscoverTables(ctx, []string{})
	if err != nil || len(tables) == 0 {
		t.Skip("No tables found to test")
	}

	// Find a table with an 'id' field
	for _, table := range tables {
		hasID, _ := db.HasField(ctx, table.Schema, table.Name, "id")
		if !hasID {
			continue
		}

		data, err := db.FetchTableDataWithLimit(ctx, table.Schema, table.Name, "id", 5)
		if err != nil {
			t.Logf("Failed to fetch data from %s.%s: %v", table.Schema, table.Name, err)
			continue
		}

		t.Logf("Fetched %d rows from %s.%s", data.RowCount, table.Schema, table.Name)

		if len(data.Columns) == 0 {
			t.Error("Expected at least one column")
		}

		// Verify row count matches rows length
		if data.RowCount != len(data.Rows) {
			t.Errorf("RowCount %d != len(Rows) %d", data.RowCount, len(data.Rows))
		}

		// Verify incremental field is set
		if data.IncrementalField != "id" {
			t.Errorf("Expected IncrementalField 'id', got %s", data.IncrementalField)
		}

		return // Test passed
	}

	t.Skip("No tables with 'id' field found")
}

func TestSnapshotCapture(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	dbName := getEnv("DB_NAME", "testdb")
	dbHost := getEnv("DB_HOST", "127.0.0.1")

	opts := snapshot.DefaultCaptureOptions()
	opts.IncrementalField = "id"
	opts.RowLimit = 10
	opts.MaxConcurrency = 3

	capturedTables := 0
	opts.ProgressCallback = func(message string) {
		t.Logf("Progress: %s", message)
		capturedTables++
	}

	start := time.Now()
	snap, err := snapshot.CaptureSnapshot(ctx, db, dbName, dbHost, opts)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Failed to capture snapshot: %v", err)
	}

	t.Logf("Snapshot captured in %v", elapsed)
	t.Logf("Tables: %d, Rows: %d", snap.Metadata.TableCount, snap.Metadata.TotalRows)

	// Verify metadata
	if snap.Metadata.DatabaseName != dbName {
		t.Errorf("Expected DatabaseName %s, got %s", dbName, snap.Metadata.DatabaseName)
	}

	if snap.Metadata.IncrementalField != "id" {
		t.Errorf("Expected IncrementalField 'id', got %s", snap.Metadata.IncrementalField)
	}

	if snap.Metadata.RowLimit != 10 {
		t.Errorf("Expected RowLimit 10, got %d", snap.Metadata.RowLimit)
	}
}

func TestSnapshotSaveAndLoad(t *testing.T) {
	ctx := context.Background()
	dsn := getDSN()

	db, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	dbName := getEnv("DB_NAME", "testdb")
	dbHost := getEnv("DB_HOST", "127.0.0.1")

	opts := snapshot.DefaultCaptureOptions()
	opts.IncrementalField = "id"
	opts.RowLimit = 5
	opts.MaxConcurrency = 2

	snap, err := snapshot.CaptureSnapshot(ctx, db, dbName, dbHost, opts)
	if err != nil {
		t.Fatalf("Failed to capture snapshot: %v", err)
	}

	// Save to temp directory
	tempDir := t.TempDir()
	savedPath, err := snapshot.SaveToFile(snap, tempDir)
	if err != nil {
		t.Fatalf("Failed to save snapshot: %v", err)
	}

	t.Logf("Saved snapshot to: %s", savedPath)

	// Load the snapshot
	loaded, err := snapshot.LoadFromFile(savedPath)
	if err != nil {
		t.Fatalf("Failed to load snapshot: %v", err)
	}

	// Verify loaded matches original
	if loaded.Metadata.TableCount != snap.Metadata.TableCount {
		t.Errorf("TableCount mismatch: loaded %d, original %d",
			loaded.Metadata.TableCount, snap.Metadata.TableCount)
	}

	if loaded.Metadata.TotalRows != snap.Metadata.TotalRows {
		t.Errorf("TotalRows mismatch: loaded %d, original %d",
			loaded.Metadata.TotalRows, snap.Metadata.TotalRows)
	}
}
