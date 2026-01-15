package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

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

	// Get row limit from environment (default: 100, 0 = unlimited)
	rowLimit := 100
	if limitStr := os.Getenv("ROW_LIMIT"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			rowLimit = parsed
		}
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)

	fmt.Println("=== Row Limit Test ===")
	fmt.Println()
	fmt.Printf("Database: %s@%s:%s/%s\n", dbUser, dbHost, dbPort, dbName)
	fmt.Printf("Incremental Field: %s\n", incrementalField)
	fmt.Printf("Row Limit: ")
	if rowLimit == 0 {
		fmt.Println("unlimited (capture all rows)")
	} else {
		fmt.Printf("%d rows per table\n", rowLimit)
	}
	fmt.Println()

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

	// Prepare capture options with row limit
	opts := snapshot.DefaultCaptureOptions()
	opts.IncrementalField = incrementalField
	opts.RowLimit = rowLimit
	opts.MaxConcurrency = 5

	captureCount := 0
	opts.ProgressCallback = func(message string) {
		// Only show first 5 tables for cleaner output
		if captureCount < 5 {
			fmt.Println(message)
		}
		if message[0] == 0xE2 && len(message) > 2 && message[1] == 0x9C && message[2] == 0x93 {
			captureCount++
		}
	}

	// Capture snapshot
	fmt.Println("Capturing snapshot...")
	snap, err := snapshot.CaptureSnapshot(ctx, db, dbName, dbHost, opts)
	if err != nil {
		log.Fatalf("❌ Failed to capture snapshot: %v", err)
	}

	fmt.Printf("\n✓ Snapshot capture complete\n\n")

	// Display statistics
	fmt.Println("=== Snapshot Statistics ===")
	fmt.Printf("Tables captured: %d\n", snap.Metadata.TableCount)
	fmt.Printf("Total rows captured: %d\n", snap.Metadata.TotalRows)
	fmt.Printf("Row limit per table: ")
	if snap.Metadata.RowLimit == 0 {
		fmt.Println("unlimited")
	} else {
		fmt.Printf("%d\n", snap.Metadata.RowLimit)
	}
	fmt.Println()

	// Show sample table data with row counts
	fmt.Println("=== Sample Tables (first 10) ===")
	count := 0
	for tableName, tableData := range snap.Tables {
		if count >= 10 {
			break
		}
		if tableData.HasIncrementalField && tableData.Error == "" {
			limited := ""
			if rowLimit > 0 && tableData.RowCount == rowLimit {
				limited = " (limited)"
			}
			fmt.Printf("%s: %d rows%s\n", tableName, tableData.RowCount, limited)
			count++
		}
	}

	// Save to file
	fmt.Println("\nSaving snapshot to file...")
	outputDir := "./test-row-limit-snapshots"
	filepath, err := snapshot.SaveToFile(snap, outputDir)
	if err != nil {
		log.Fatalf("❌ Failed to save snapshot: %v", err)
	}

	fileInfo, err := os.Stat(filepath)
	if err == nil {
		fileSizeMB := float64(fileInfo.Size()) / 1024 / 1024
		fmt.Printf("✓ Saved to: %s\n", filepath)
		fmt.Printf("  File size: %.2f MB\n", fileSizeMB)
	}

	fmt.Println("\n=== Row Limit Test Complete ===")
	fmt.Println("\nTry different limits:")
	fmt.Println("  ROW_LIMIT=50 ./test-row-limit     # Capture 50 rows per table")
	fmt.Println("  ROW_LIMIT=0 ./test-row-limit      # Capture all rows (unlimited)")
	fmt.Println("  ROW_LIMIT=1000 ./test-row-limit   # Capture 1000 rows per table")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
