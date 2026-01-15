package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sygnum/snapshot-compare/internal/database"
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

	fmt.Println("=== Phase 3 Test: Snapshot Capture ===")
	fmt.Println()
	fmt.Printf("Database: %s@%s:%s/%s\n", dbUser, dbHost, dbPort, dbName)
	fmt.Printf("Incremental Field: %s\n", incrementalField)
	fmt.Printf("Output Directory: ./test-snapshots\n\n")

	ctx := context.Background()

	// Connect to database
	fmt.Println("Connecting to database...")
	db, err := database.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer db.Close()
	fmt.Println("✓ Connected successfully")
	fmt.Println()

	// Prepare capture options
	opts := snapshot.DefaultCaptureOptions()
	opts.IncrementalField = incrementalField
	opts.MaxConcurrency = 5 // Process 5 tables at once

	// Custom progress callback
	capturedCount := 0
	skippedCount := 0
	errorCount := 0

	opts.ProgressCallback = func(message string) {
		fmt.Println(message)
		if len(message) > 0 {
			if message[0] == 0xE2 { // UTF-8 multi-byte character
				if len(message) > 2 {
					// Check for ✓ (0xE2 0x9C 0x93)
					if message[1] == 0x9C && message[2] == 0x93 {
						capturedCount++
					// Check for ⊘ (0xE2 0x8A 0x98)
					} else if message[1] == 0x8A && message[2] == 0x98 {
						skippedCount++
					// Check for ✗ (0xE2 0x9C 0x97)
					} else if message[1] == 0x9C && message[2] == 0x97 {
						errorCount++
					}
				}
			}
		}
	}

	// Capture snapshot
	fmt.Println("Starting snapshot capture...")
	fmt.Println("=" + repeat("-", 70))
	startTime := time.Now()

	snap, err := snapshot.CaptureSnapshot(ctx, db, dbName, dbHost, opts)
	if err != nil {
		log.Fatalf("❌ Failed to capture snapshot: %v", err)
	}

	elapsed := time.Since(startTime)
	fmt.Println("=" + repeat("-", 70))
	fmt.Printf("\n✓ Snapshot capture complete in %v\n\n", elapsed)

	// Display statistics
	fmt.Println("=== Snapshot Statistics ===")
	fmt.Printf("Total tables discovered: %d\n", capturedCount+skippedCount+errorCount)
	fmt.Printf("Tables captured: %d\n", capturedCount)
	fmt.Printf("Tables skipped: %d\n", skippedCount)
	fmt.Printf("Tables with errors: %d\n", errorCount)
	fmt.Printf("Total rows captured: %d\n", snap.Metadata.TotalRows)
	fmt.Println()

	// Show some skipped tables
	if len(snap.Metadata.SkippedTables) > 0 {
		fmt.Printf("Skipped tables (%d):\n", len(snap.Metadata.SkippedTables))
		maxShow := 10
		if len(snap.Metadata.SkippedTables) < maxShow {
			maxShow = len(snap.Metadata.SkippedTables)
		}
		for i := 0; i < maxShow; i++ {
			fmt.Printf("  - %s\n", snap.Metadata.SkippedTables[i])
		}
		if len(snap.Metadata.SkippedTables) > maxShow {
			fmt.Printf("  ... and %d more\n", len(snap.Metadata.SkippedTables)-maxShow)
		}
		fmt.Println()
	}

	// Save to file
	fmt.Println("Saving snapshot to file...")
	outputDir := "./test-snapshots"
	filepath, err := snapshot.SaveToFile(snap, outputDir)
	if err != nil {
		log.Fatalf("❌ Failed to save snapshot: %v", err)
	}

	fmt.Printf("✓ Snapshot saved to: %s\n\n", filepath)

	// Show file size
	fileInfo, err := os.Stat(filepath)
	if err == nil {
		fileSizeMB := float64(fileInfo.Size()) / 1024 / 1024
		fmt.Printf("File size: %.2f MB\n", fileSizeMB)
	}

	// Show sample table data
	fmt.Println("\n=== Sample Captured Tables ===")
	count := 0
	for tableName, tableData := range snap.Tables {
		if count >= 5 {
			break
		}
		if tableData.HasIncrementalField && tableData.Error == "" {
			fmt.Printf("\nTable: %s\n", tableName)
			fmt.Printf("  Rows: %d\n", tableData.RowCount)
			fmt.Printf("  Columns: %d\n", len(tableData.Columns))
			fmt.Printf("  Max %s value: %v\n", incrementalField, tableData.MaxIncrementalValue)
			if tableData.RowCount > 0 {
				fmt.Printf("  Captured at: %s\n", tableData.CapturedAt.Format("15:04:05"))
			}
			count++
		}
	}

	fmt.Println("\n=== Phase 3 Test Complete ===")
	fmt.Println("Snapshot capture working correctly! ✓")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func repeat(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
