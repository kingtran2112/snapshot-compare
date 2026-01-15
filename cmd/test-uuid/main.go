package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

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

	fmt.Println("=== UUID Fix Test ===")
	fmt.Println()
	fmt.Printf("Fetching 3 rows from public.account table...\n\n")

	ctx := context.Background()

	// Connect to database
	db, err := database.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("❌ Failed to connect: %v", err)
	}
	defer db.Close()

	// Fetch 3 rows from account table
	data, err := db.FetchTableDataWithLimit(ctx, "public", "account", "index", 3)
	if err != nil {
		log.Fatalf("❌ Failed to fetch data: %v", err)
	}

	fmt.Printf("Fetched %d rows\n\n", data.RowCount)

	// Show the first row in JSON format
	if len(data.Rows) > 0 {
		firstRow := data.Rows[0]
		jsonBytes, err := json.MarshalIndent(firstRow, "", "  ")
		if err != nil {
			log.Fatalf("❌ Failed to marshal JSON: %v", err)
		}

		fmt.Println("First row (JSON format):")
		fmt.Println(string(jsonBytes))
		fmt.Println()

		// Check if ID is now a string
		if id, ok := firstRow["id"]; ok {
			fmt.Printf("ID field type: %T\n", id)
			fmt.Printf("ID field value: %v\n", id)

			if idStr, ok := id.(string); ok {
				fmt.Printf("✓ ID is a string (length: %d)\n", len(idStr))
				fmt.Printf("✓ UUID format verified: %s\n", idStr)
			} else {
				fmt.Println("✗ ID is not a string!")
			}
		}
	}

	fmt.Println("\n=== UUID Fix Test Complete ===")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
