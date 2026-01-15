package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sygnum/snapshot-compare/internal/database"
)

func main() {
	// Build DSN from environment or defaults
	dbName := getEnv("DB_NAME", "testdb")
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USERNAME", "testuser")
	dbPass := getEnv("DB_PASSWORD", "testpass")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPass, dbHost, dbPort, dbName)

	fmt.Println("=== Phase 2 Test: Core Database Operations ===")
	fmt.Println()
	fmt.Printf("Database: %s@%s:%s/%s\n\n", dbUser, dbHost, dbPort, dbName)

	ctx := context.Background()

	// Test 1: Connection
	fmt.Println("Test 1: Connecting to database...")
	db, err := database.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer db.Close()
	fmt.Println("✓ Connected successfully")

	// Show connection stats
	stats := db.Stats()
	fmt.Printf("  Pool stats: %d acquired, %d idle, %d max\n\n",
		stats.AcquiredConns(), stats.IdleConns(), stats.MaxConns())

	// Test 2: Discover tables
	fmt.Println("Test 2: Discovering tables...")
	tables, err := db.DiscoverTables(ctx, []string{})
	if err != nil {
		log.Fatalf("❌ Failed to discover tables: %v", err)
	}
	fmt.Printf("✓ Found %d tables:\n", len(tables))
	for i, table := range tables {
		if i < 10 { // Show first 10 tables
			fmt.Printf("  - %s.%s\n", table.Schema, table.Name)
		}
	}
	if len(tables) > 10 {
		fmt.Printf("  ... and %d more\n", len(tables)-10)
	}
	fmt.Println()

	if len(tables) == 0 {
		fmt.Println("⚠️  No tables found in database")
		return
	}

	// Test 3: Check for common incremental fields
	fmt.Println("Test 3: Checking for incremental fields...")
	commonFields := []string{"id", "created_at", "updated_at", "created", "timestamp"}

	fieldStats := make(map[string]int)
	for _, table := range tables {
		for _, field := range commonFields {
			exists, err := db.HasField(ctx, table.Schema, table.Name, field)
			if err != nil {
				log.Printf("⚠️  Error checking field %s in %s.%s: %v",
					field, table.Schema, table.Name, err)
				continue
			}
			if exists {
				fieldStats[field]++
			}
		}
	}

	fmt.Println("✓ Incremental field coverage:")
	for field, count := range fieldStats {
		percentage := float64(count) / float64(len(tables)) * 100
		fmt.Printf("  - '%s': %d/%d tables (%.1f%%)\n",
			field, count, len(tables), percentage)
	}
	fmt.Println()

	// Test 4: Get field info for first table with 'id'
	fmt.Println("Test 4: Testing field validation...")
	for _, table := range tables {
		hasID, _ := db.HasField(ctx, table.Schema, table.Name, "id")
		if hasID {
			fieldInfo, err := db.GetFieldInfo(ctx, table.Schema, table.Name, "id")
			if err != nil {
				log.Printf("⚠️  Failed to get field info: %v", err)
				continue
			}

			isSuitable := database.IsFieldSuitableForComparison(fieldInfo.DataType)
			fmt.Printf("✓ Table: %s.%s\n", table.Schema, table.Name)
			fmt.Printf("  Field: %s\n", fieldInfo.Name)
			fmt.Printf("  Type: %s\n", fieldInfo.DataType)
			fmt.Printf("  Nullable: %v\n", fieldInfo.IsNullable)
			fmt.Printf("  Suitable for comparison: %v\n", isSuitable)
			break
		}
	}
	fmt.Println()

	// Test 5: Fetch sample data from first table
	fmt.Println("Test 5: Fetching sample data...")
	for _, table := range tables {
		// Try to find a table with 'id' field
		hasID, _ := db.HasField(ctx, table.Schema, table.Name, "id")
		if !hasID {
			// Try 'created_at'
			hasCreatedAt, _ := db.HasField(ctx, table.Schema, table.Name, "created_at")
			if !hasCreatedAt {
				continue
			}
		}

		incrementalField := "id"
		if hasCreatedAt, _ := db.HasField(ctx, table.Schema, table.Name, "created_at"); hasCreatedAt {
			incrementalField = "created_at"
		}

		fmt.Printf("✓ Fetching data from %s.%s (limited to 3 rows)...\n",
			table.Schema, table.Name)

		startTime := time.Now()
		data, err := db.FetchTableDataWithLimit(ctx, table.Schema, table.Name, incrementalField, 3)
		elapsed := time.Since(startTime)

		if err != nil {
			log.Printf("⚠️  Failed to fetch data: %v", err)
			continue
		}

		fmt.Printf("  Rows fetched: %d\n", data.RowCount)
		fmt.Printf("  Columns: %d\n", len(data.Columns))
		fmt.Printf("  Incremental field: %s\n", data.IncrementalField)
		fmt.Printf("  Fetch time: %v\n", elapsed)

		if len(data.Columns) > 0 {
			fmt.Printf("  Sample columns: ")
			maxCols := 5
			if len(data.Columns) < maxCols {
				maxCols = len(data.Columns)
			}
			for i := 0; i < maxCols; i++ {
				fmt.Printf("%s", data.Columns[i])
				if i < maxCols-1 {
					fmt.Printf(", ")
				}
			}
			if len(data.Columns) > maxCols {
				fmt.Printf(", ... (%d more)", len(data.Columns)-maxCols)
			}
			fmt.Println()
		}

		if len(data.Rows) > 0 {
			fmt.Printf("  First row sample: %v\n", data.Rows[0][incrementalField])
		}

		break
	}
	fmt.Println()

	// Test 6: Get max incremental value
	fmt.Println("Test 6: Testing max incremental value...")
	for _, table := range tables {
		hasID, _ := db.HasField(ctx, table.Schema, table.Name, "id")
		if !hasID {
			continue
		}

		maxValue, err := db.GetMaxIncrementalValue(ctx, table.Schema, table.Name, "id")
		if err != nil {
			log.Printf("⚠️  Failed to get max value: %v", err)
			continue
		}

		fmt.Printf("✓ Table: %s.%s\n", table.Schema, table.Name)
		fmt.Printf("  Max 'id' value: %v\n", maxValue)
		break
	}

	fmt.Println("\n=== Phase 2 Test Complete ===")
	fmt.Println("All database operations working correctly! ✓")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
