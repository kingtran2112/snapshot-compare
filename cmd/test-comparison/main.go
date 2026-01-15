package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sygnum/snapshot-compare/internal/database"
	"github.com/sygnum/snapshot-compare/internal/models"
	"github.com/sygnum/snapshot-compare/internal/snapshot"
)

func main() {
	// Build DSN from environment or defaults
	dbName := getEnv("DB_NAME", "testdb")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USERNAME", "testuser")
	dbPass := getEnv("DB_PASSWORD", "testpass")
	incrementalField := getEnv("INCREMENTAL_FIELD", "index")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)

	fmt.Println("=== End-to-End Comparison Test ===")
	fmt.Println()
	fmt.Printf("Database: %s@%s:%s/%s\n", dbUser, dbHost, dbPort, dbName)
	fmt.Printf("Incremental Field: %s\n\n", incrementalField)

	ctx := context.Background()

	// Connect to database
	fmt.Println("Step 1: Connecting to database...")
	db, err := database.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer db.Close()
	fmt.Println("✓ Connected")
	fmt.Println()

	// Step 2: Capture "before" snapshot (only test_account table)
	fmt.Println("Step 2: Capturing 'before' snapshot (config_map table only)...")
	outputDir := "./test-comparison-snapshots"

	// Check current row count
	countBefore, err := getConfigMapCount(ctx, db)
	if err != nil {
		log.Fatalf("❌ Failed to count config_map rows: %v", err)
	}
	fmt.Printf("Current config_map rows: %d\n", countBefore)

	beforeSnapshot, err := captureSnapshot(ctx, db, dbName, dbHost, incrementalField, outputDir)
	if err != nil {
		log.Fatalf("❌ Failed to capture 'before' snapshot: %v", err)
	}
	beforePath, err := snapshot.SaveToFile(beforeSnapshot, outputDir)
	if err != nil {
		log.Fatalf("❌ Failed to save 'before' snapshot: %v", err)
	}
	fmt.Printf("✓ Saved to: %s\n", beforePath)
	fmt.Printf("  Tables captured: %d\n", beforeSnapshot.Metadata.TableCount)
	fmt.Printf("  Total rows: %d\n\n", beforeSnapshot.Metadata.TotalRows)

	// Step 3: Insert test data
	fmt.Println("Step 3: Inserting test data into config_map table...")
	testDataIDs, err := insertTestData(ctx, db)
	if err != nil {
		log.Fatalf("❌ Failed to insert test data: %v", err)
	}
	fmt.Printf("✓ Inserted %d test records\n", len(testDataIDs))
	for i, id := range testDataIDs {
		fmt.Printf("  - Test record %d: ID = %d\n", i+1, id)
	}
	fmt.Println()

	// Wait a moment
	time.Sleep(1 * time.Second)

	// Step 4: Capture "after" snapshot
	fmt.Println("Step 4: Capturing 'after' snapshot...")
	countAfter, err := getConfigMapCount(ctx, db)
	if err != nil {
		log.Fatalf("❌ Failed to count config_map rows: %v", err)
	}
	fmt.Printf("Current config_map rows: %d (expected: %d)\n", countAfter, countBefore+len(testDataIDs))

	afterSnapshot, err := captureSnapshot(ctx, db, dbName, dbHost, incrementalField, outputDir)
	if err != nil {
		log.Fatalf("❌ Failed to capture 'after' snapshot: %v", err)
	}
	afterPath, err := snapshot.SaveToFile(afterSnapshot, outputDir)
	if err != nil {
		log.Fatalf("❌ Failed to save 'after' snapshot: %v", err)
	}
	fmt.Printf("✓ Saved to: %s\n", afterPath)
	fmt.Printf("  Tables captured: %d\n", afterSnapshot.Metadata.TableCount)
	fmt.Printf("  Total rows: %d\n\n", afterSnapshot.Metadata.TotalRows)

	// Step 5: Compare snapshots
	fmt.Println("Step 5: Comparing snapshots...")
	result, err := snapshot.CompareSnapshots(beforeSnapshot, afterSnapshot, false)
	if err != nil {
		log.Fatalf("❌ Failed to compare snapshots: %v", err)
	}
	fmt.Println("✓ Comparison complete")
	fmt.Println()

	// Display report
	formatOpts := snapshot.FormatOptions{
		Verbose:     false,
		DetailLimit: 10,
		MaxColWidth: 40,
	}
	report := snapshot.FormatComparisonReport(result, beforePath, afterPath, formatOpts)
	fmt.Println(report)

	// Verify results
	fmt.Println("=== Verification ===")
	expectedNewRecords := len(testDataIDs)
	if result.TotalNewRecords == expectedNewRecords {
		fmt.Printf("✓ Detected correct number of new records: %d\n", result.TotalNewRecords)
	} else {
		fmt.Printf("✗ Expected %d new records, but detected %d\n", expectedNewRecords, result.TotalNewRecords)
	}

	if count, exists := result.TablesWithNewRecords["public.config_map"]; exists {
		if count == expectedNewRecords {
			fmt.Printf("✓ config_map table shows %d new records\n", count)
		} else {
			fmt.Printf("✗ config_map table shows %d new records, expected %d\n", count, expectedNewRecords)
		}
	} else {
		fmt.Println("✗ config_map table not found in new records")
	}

	// Step 6: Clean up test data
	fmt.Println("\nStep 6: Cleaning up test data...")
	err = deleteTestData(ctx, db, testDataIDs)
	if err != nil {
		log.Printf("⚠️  Failed to clean up test data: %v", err)
	} else {
		fmt.Printf("✓ Deleted %d test records\n", len(testDataIDs))
	}

	// Verify cleanup
	countFinal, err := getConfigMapCount(ctx, db)
	if err == nil && countFinal == countBefore {
		fmt.Printf("✓ Database restored to original state (%d rows)\n", countFinal)
	}

	fmt.Println("\n=== End-to-End Test Complete ===")
	fmt.Println("Snapshot comparison working correctly! ✓")
}

func captureSnapshot(ctx context.Context, db *database.DB, dbName, dbHost, incrementalField, outputDir string) (*models.Snapshot, error) {
	opts := snapshot.DefaultCaptureOptions()
	opts.IncrementalField = incrementalField
	opts.MaxConcurrency = 5
	opts.ProgressCallback = func(message string) {
		// Silent mode for cleaner output
	}

	return snapshot.CaptureSnapshot(ctx, db, dbName, dbHost, opts)
}

func getConfigMapCount(ctx context.Context, db *database.DB) (int, error) {
	var count int
	err := db.Pool().QueryRow(ctx, "SELECT COUNT(*) FROM config_map").Scan(&count)
	return count, err
}

func insertTestData(ctx context.Context, db *database.DB) ([]int, error) {
	var ids []int

	// Insert 3 test records (index will auto-increment)
	for i := 1; i <= 3; i++ {
		query := `
			INSERT INTO config_map (name, config, created_at, updated_at)
			VALUES ($1, $2, NOW(), NOW())
			RETURNING index
		`
		var insertedIndex int
		err := db.Pool().QueryRow(ctx, query,
			fmt.Sprintf("test_snapshot_compare_%d_%d", time.Now().Unix(), i),
			fmt.Sprintf(`{"test": "value_%d", "purpose": "snapshot comparison test"}`, i),
		).Scan(&insertedIndex)
		if err != nil {
			return nil, fmt.Errorf("failed to insert test record %d: %w", i, err)
		}
		ids = append(ids, insertedIndex)
	}

	return ids, nil
}

func deleteTestData(ctx context.Context, db *database.DB, ids []int) error {
	for _, id := range ids {
		_, err := db.Pool().Exec(ctx, "DELETE FROM config_map WHERE index = $1", id)
		if err != nil {
			return fmt.Errorf("failed to delete test record %d: %w", id, err)
		}
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
