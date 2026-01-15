package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/sygnum/snapshot-compare/internal/database"
	"github.com/sygnum/snapshot-compare/internal/snapshot"
)

var (
	captureDSN            string
	captureIncrementalField string
	captureOutputDir      string
	captureRowLimit       int
	captureExcludeTables  string
)

var captureCmd = &cobra.Command{
	Use:   "capture",
	Short: "Capture a database snapshot",
	Long: `Capture the current state of all tables in a PostgreSQL database.

The snapshot is saved as a JSON file with a timestamp-based filename.
Tables are processed concurrently for optimal performance.`,
	Example: `  # Basic usage
  snapshot-compare capture \
    --dsn "postgres://user:pass@localhost:5432/mydb" \
    --incremental-field "created_at"

  # With custom row limit
  snapshot-compare capture \
    --dsn "postgres://user:pass@localhost:5432/mydb" \
    --incremental-field "id" \
    --row-limit 500

  # Exclude specific tables
  snapshot-compare capture \
    --dsn "postgres://user:pass@localhost:5432/mydb" \
    --incremental-field "created_at" \
    --exclude-tables "logs,temp_data,cache"`,
	RunE: runCapture,
}

func init() {
	captureCmd.Flags().StringVar(&captureDSN, "dsn", "", "PostgreSQL connection string (required)")
	captureCmd.Flags().StringVar(&captureIncrementalField, "incremental-field", "", "Field name to track changes (e.g., created_at, id) (required)")
	captureCmd.Flags().StringVar(&captureOutputDir, "output-dir", "./snapshots", "Directory to save snapshots")
	captureCmd.Flags().IntVar(&captureRowLimit, "row-limit", 100, "Maximum rows to capture per table (0 = unlimited)")
	captureCmd.Flags().StringVar(&captureExcludeTables, "exclude-tables", "", "Comma-separated list of tables to skip")

	captureCmd.MarkFlagRequired("dsn")
	captureCmd.MarkFlagRequired("incremental-field")
}

func runCapture(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Parse DSN to extract database name and host
	dbName, dbHost, err := parseDSN(captureDSN)
	if err != nil {
		return fmt.Errorf("failed to parse DSN: %w", err)
	}

	// Connect to database
	fmt.Println("Connecting to database...")
	db, err := database.Connect(ctx, captureDSN)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()
	fmt.Println("✓ Connected successfully")
	fmt.Println()

	// Prepare capture options
	opts := snapshot.DefaultCaptureOptions()
	opts.IncrementalField = captureIncrementalField
	opts.RowLimit = captureRowLimit
	opts.MaxConcurrency = 5

	// Parse excluded tables
	if captureExcludeTables != "" {
		opts.ExcludeTables = strings.Split(captureExcludeTables, ",")
		for i := range opts.ExcludeTables {
			opts.ExcludeTables[i] = strings.TrimSpace(opts.ExcludeTables[i])
		}
	}

	// Progress callback
	opts.ProgressCallback = func(message string) {
		fmt.Println(message)
	}

	// Capture snapshot
	fmt.Println("Capturing snapshot...")
	snap, err := snapshot.CaptureSnapshot(ctx, db, dbName, dbHost, opts)
	if err != nil {
		return fmt.Errorf("failed to capture snapshot: %w", err)
	}

	fmt.Println()

	// Save to file
	fmt.Println("Saving snapshot...")
	filepath, err := snapshot.SaveToFile(snap, captureOutputDir)
	if err != nil {
		return fmt.Errorf("failed to save snapshot: %w", err)
	}

	// Display statistics
	fmt.Printf("\n✓ Snapshot saved: %s\n\n", filepath)
	fmt.Println("=== Snapshot Statistics ===")
	fmt.Printf("Tables captured: %d\n", snap.Metadata.TableCount)
	fmt.Printf("Total rows: %d\n", snap.Metadata.TotalRows)
	fmt.Printf("Row limit: ")
	if snap.Metadata.RowLimit == 0 {
		fmt.Println("unlimited")
	} else {
		fmt.Printf("%d per table\n", snap.Metadata.RowLimit)
	}

	if len(snap.Metadata.SkippedTables) > 0 {
		fmt.Printf("\nSkipped tables: %d\n", len(snap.Metadata.SkippedTables))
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
	}

	// Show file size
	if fileInfo, err := os.Stat(filepath); err == nil {
		fileSizeMB := float64(fileInfo.Size()) / 1024 / 1024
		fmt.Printf("\nFile size: %.2f MB\n", fileSizeMB)
	}

	return nil
}

// parseDSN extracts database name and host from a PostgreSQL connection string
func parseDSN(dsn string) (dbName, dbHost string, err error) {
	// Simple parsing - format: postgres://user:pass@host:port/dbname
	// Extract database name (after last /)
	if idx := strings.LastIndex(dsn, "/"); idx != -1 {
		dbName = strings.Split(dsn[idx+1:], "?")[0]
	}

	// Extract host (between @ and :)
	if idx := strings.Index(dsn, "@"); idx != -1 {
		remaining := dsn[idx+1:]
		if colonIdx := strings.Index(remaining, ":"); colonIdx != -1 {
			dbHost = remaining[:colonIdx]
		}
	}

	if dbName == "" {
		dbName = "unknown"
	}
	if dbHost == "" {
		dbHost = "localhost"
	}

	return dbName, dbHost, nil
}
