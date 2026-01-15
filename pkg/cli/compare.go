package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/sygnum/snapshot-compare/internal/snapshot"
)

var (
	compareBeforePath  string
	compareAfterPath   string
	compareOutputPath  string
	compareVerbose     bool
	compareDetailLimit int
)

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Compare two database snapshots",
	Long: `Compare two snapshot files and identify what changed.

Reports new records by comparing the incremental field values between
the "before" and "after" snapshots.

Use --verbose to see detailed record data for each new record.`,
	Example: `  # Basic comparison (shows counts only)
  snapshot-compare compare \
    --before ./snapshots/snapshot-2026-01-14-100000.json \
    --after ./snapshots/snapshot-2026-01-14-100530.json

  # Verbose comparison (shows actual record data)
  snapshot-compare compare \
    --before snapshot1.json \
    --after snapshot2.json \
    --verbose

  # Verbose with custom detail limit
  snapshot-compare compare \
    --before snapshot1.json \
    --after snapshot2.json \
    --verbose \
    --detail-limit 20

  # Show all new records (no limit)
  snapshot-compare compare \
    --before snapshot1.json \
    --after snapshot2.json \
    -v \
    --detail-limit 0

  # Save report to file
  snapshot-compare compare \
    --before snapshot1.json \
    --after snapshot2.json \
    --output report.txt`,
	RunE: runCompare,
}

func init() {
	compareCmd.Flags().StringVar(&compareBeforePath, "before", "", "Path to 'before' snapshot JSON file (required)")
	compareCmd.Flags().StringVar(&compareAfterPath, "after", "", "Path to 'after' snapshot JSON file (required)")
	compareCmd.Flags().StringVar(&compareOutputPath, "output", "", "Save comparison report to file (optional)")
	compareCmd.Flags().BoolVarP(&compareVerbose, "verbose", "v", false, "Show detailed record data for new records")
	compareCmd.Flags().IntVar(&compareDetailLimit, "detail-limit", 10, "Max records to show per table in verbose mode (0 = unlimited)")

	compareCmd.MarkFlagRequired("before")
	compareCmd.MarkFlagRequired("after")
}

func runCompare(cmd *cobra.Command, args []string) error {
	// Load "before" snapshot
	fmt.Printf("Loading 'before' snapshot: %s\n", compareBeforePath)
	beforeSnapshot, err := snapshot.LoadFromFile(compareBeforePath)
	if err != nil {
		return fmt.Errorf("failed to load 'before' snapshot: %w", err)
	}
	fmt.Printf("✓ Loaded 'before' snapshot (%d tables, %d total rows)\n\n",
		beforeSnapshot.Metadata.TableCount, beforeSnapshot.Metadata.TotalRows)

	// Load "after" snapshot
	fmt.Printf("Loading 'after' snapshot: %s\n", compareAfterPath)
	afterSnapshot, err := snapshot.LoadFromFile(compareAfterPath)
	if err != nil {
		return fmt.Errorf("failed to load 'after' snapshot: %w", err)
	}
	fmt.Printf("✓ Loaded 'after' snapshot (%d tables, %d total rows)\n\n",
		afterSnapshot.Metadata.TableCount, afterSnapshot.Metadata.TotalRows)

	// Perform comparison
	fmt.Println("Comparing snapshots...")
	result, err := snapshot.CompareSnapshots(beforeSnapshot, afterSnapshot, compareVerbose)
	if err != nil {
		return fmt.Errorf("failed to compare snapshots: %w", err)
	}
	fmt.Println("✓ Comparison complete")
	fmt.Println()

	// Generate report with format options
	formatOpts := snapshot.FormatOptions{
		Verbose:     compareVerbose,
		DetailLimit: compareDetailLimit,
		MaxColWidth: 40,
	}
	report := snapshot.FormatComparisonReport(result, compareBeforePath, compareAfterPath, formatOpts)

	// Output report
	if compareOutputPath != "" {
		// Save to file
		if err := os.WriteFile(compareOutputPath, []byte(report), 0644); err != nil {
			return fmt.Errorf("failed to write report to file: %w", err)
		}
		fmt.Printf("✓ Report saved to: %s\n\n", compareOutputPath)
	}

	// Always print to console
	fmt.Println(report)

	// Show summary statistics
	fmt.Println("=== Summary ===")
	fmt.Printf("Tables with new records: %d\n", len(result.TablesWithNewRecords))
	fmt.Printf("Tables with no changes: %d\n", len(result.TablesWithNoChanges))
	fmt.Printf("Total new records: %d\n", result.TotalNewRecords)

	if len(result.TablesOnlyInBefore) > 0 {
		fmt.Printf("Tables only in before: %d\n", len(result.TablesOnlyInBefore))
	}
	if len(result.TablesOnlyInAfter) > 0 {
		fmt.Printf("Tables only in after: %d\n", len(result.TablesOnlyInAfter))
	}
	if len(result.SkippedTables) > 0 {
		fmt.Printf("Tables skipped: %d\n", len(result.SkippedTables))
	}

	return nil
}
