package main

import (
	"fmt"
	"log"
	"os"

	"github.com/sygnum/snapshot-compare/internal/snapshot"
)

func main() {
	fmt.Println("=== Phase 4 Test: Snapshot Comparison ===")
	fmt.Println()

	// Check command line arguments
	if len(os.Args) < 3 {
		fmt.Println("Usage: test-phase4 <before-snapshot.json> <after-snapshot.json>")
		fmt.Println("\nExample:")
		fmt.Println("  test-phase4 test-snapshots/snapshot-2026-01-14-105457.json test-snapshots/snapshot-2026-01-14-110000.json")
		os.Exit(1)
	}

	beforePath := os.Args[1]
	afterPath := os.Args[2]

	fmt.Printf("Loading 'before' snapshot: %s\n", beforePath)
	beforeSnapshot, err := snapshot.LoadFromFile(beforePath)
	if err != nil {
		log.Fatalf("❌ Failed to load 'before' snapshot: %v", err)
	}
	fmt.Printf("✓ Loaded 'before' snapshot (%d tables, %d total rows)\n\n",
		beforeSnapshot.Metadata.TableCount, beforeSnapshot.Metadata.TotalRows)

	fmt.Printf("Loading 'after' snapshot: %s\n", afterPath)
	afterSnapshot, err := snapshot.LoadFromFile(afterPath)
	if err != nil {
		log.Fatalf("❌ Failed to load 'after' snapshot: %v", err)
	}
	fmt.Printf("✓ Loaded 'after' snapshot (%d tables, %d total rows)\n\n",
		afterSnapshot.Metadata.TableCount, afterSnapshot.Metadata.TotalRows)

	// Perform comparison
	fmt.Println("Comparing snapshots...")
	result, err := snapshot.CompareSnapshots(beforeSnapshot, afterSnapshot, false)
	if err != nil {
		log.Fatalf("❌ Failed to compare snapshots: %v", err)
	}
	fmt.Println("✓ Comparison complete")
	fmt.Println()

	// Generate and display report
	formatOpts := snapshot.FormatOptions{
		Verbose:     false,
		DetailLimit: 10,
		MaxColWidth: 40,
	}
	report := snapshot.FormatComparisonReport(result, beforePath, afterPath, formatOpts)
	fmt.Println(report)

	// Show statistics
	fmt.Println("=== Comparison Statistics ===")
	fmt.Printf("Tables with new records: %d\n", len(result.TablesWithNewRecords))
	fmt.Printf("Tables with no changes: %d\n", len(result.TablesWithNoChanges))
	fmt.Printf("Tables only in before: %d\n", len(result.TablesOnlyInBefore))
	fmt.Printf("Tables only in after: %d\n", len(result.TablesOnlyInAfter))
	fmt.Printf("Tables skipped: %d\n", len(result.SkippedTables))
	fmt.Printf("Total new records across all tables: %d\n", result.TotalNewRecords)

	fmt.Println("\n=== Phase 4 Test Complete ===")
}
