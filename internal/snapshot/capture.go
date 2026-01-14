package snapshot

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/sygnum/snapshot-compare/internal/database"
	"github.com/sygnum/snapshot-compare/internal/models"
)

// CaptureOptions contains configuration for snapshot capture
type CaptureOptions struct {
	IncrementalField string
	ExcludeTables    []string
	MaxConcurrency   int
	RowLimit         int // Maximum rows to capture per table (0 = unlimited)
	ProgressCallback func(message string)
}

// DefaultCaptureOptions returns default options for snapshot capture
func DefaultCaptureOptions() *CaptureOptions {
	return &CaptureOptions{
		MaxConcurrency: 5,   // Process 5 tables concurrently by default
		RowLimit:       100, // Capture 100 rows per table by default
		ProgressCallback: func(message string) {
			fmt.Println(message)
		},
	}
}

// CaptureSnapshot captures a complete database snapshot
func CaptureSnapshot(ctx context.Context, db *database.DB, dbName, dbHost string, opts *CaptureOptions) (*models.Snapshot, error) {
	if opts == nil {
		opts = DefaultCaptureOptions()
	}

	// Create new snapshot
	snapshot := models.NewSnapshot(dbName, dbHost, opts.IncrementalField)
	snapshot.Metadata.ExcludedTables = opts.ExcludeTables
	snapshot.Metadata.RowLimit = opts.RowLimit

	// Get PostgreSQL version
	if version, err := db.Pool().Exec(ctx, "SELECT version()"); err == nil {
		snapshot.Metadata.PostgresVersion = version.String()
	}

	// Discover tables
	opts.ProgressCallback("Discovering tables...")
	tables, err := db.DiscoverTables(ctx, opts.ExcludeTables)
	if err != nil {
		return nil, fmt.Errorf("failed to discover tables: %w", err)
	}

	if len(tables) == 0 {
		return nil, fmt.Errorf("no tables found in database")
	}

	opts.ProgressCallback(fmt.Sprintf("Found %d tables", len(tables)))

	// Capture tables concurrently with bounded concurrency
	opts.ProgressCallback("Capturing snapshots...")
	if err := captureTables(ctx, db, tables, snapshot, opts); err != nil {
		return nil, fmt.Errorf("failed to capture tables: %w", err)
	}

	return snapshot, nil
}

// captureTables captures all tables concurrently with bounded parallelism
func captureTables(ctx context.Context, db *database.DB, tables []database.TableInfo, snapshot *models.Snapshot, opts *CaptureOptions) error {
	// Create errgroup for concurrent execution with bounded concurrency
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(opts.MaxConcurrency)

	// Mutex to protect snapshot writes
	var mu sync.Mutex

	// Launch a goroutine for each table
	for _, table := range tables {
		table := table // Capture loop variable

		g.Go(func() error {
			// Check if context is cancelled
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			// Check if table has the incremental field
			hasField, err := db.HasField(ctx, table.Schema, table.Name, opts.IncrementalField)
			if err != nil {
				return fmt.Errorf("failed to check field in %s.%s: %w", table.Schema, table.Name, err)
			}

			if !hasField {
				// Skip tables without incremental field
				mu.Lock()
				snapshot.AddSkippedTable(table.Schema, table.Name, "no incremental field")
				mu.Unlock()
				opts.ProgressCallback(fmt.Sprintf("⊘ %s.%s (skipped: no incremental field)", table.Schema, table.Name))
				return nil
			}

			// Validate field type
			fieldInfo, err := db.GetFieldInfo(ctx, table.Schema, table.Name, opts.IncrementalField)
			if err != nil {
				return fmt.Errorf("failed to get field info for %s.%s: %w", table.Schema, table.Name, err)
			}

			if !database.IsFieldSuitableForComparison(fieldInfo.DataType) {
				mu.Lock()
				snapshot.AddSkippedTable(table.Schema, table.Name, fmt.Sprintf("unsuitable field type: %s", fieldInfo.DataType))
				mu.Unlock()
				opts.ProgressCallback(fmt.Sprintf("⊘ %s.%s (skipped: unsuitable type %s)", table.Schema, table.Name, fieldInfo.DataType))
				return nil
			}

			// Fetch table data (with optional row limit)
			startTime := time.Now()
			var tableData *database.TableData

			if opts.RowLimit > 0 {
				// Fetch limited rows
				tableData, err = db.FetchTableDataWithLimit(ctx, table.Schema, table.Name, opts.IncrementalField, opts.RowLimit)
			} else {
				// Fetch all rows (no limit)
				tableData, err = db.FetchTableData(ctx, table.Schema, table.Name, opts.IncrementalField)
			}
			elapsed := time.Since(startTime)

			if err != nil {
				// Record error but don't fail entire snapshot
				mu.Lock()
				snapshot.AddTable(models.TableSnapshot{
					TableName:           table.Name,
					Schema:              table.Schema,
					IncrementalField:    opts.IncrementalField,
					HasIncrementalField: true,
					Error:               err.Error(),
					CapturedAt:          time.Now(),
				})
				mu.Unlock()
				opts.ProgressCallback(fmt.Sprintf("✗ %s.%s (error: %v)", table.Schema, table.Name, err))
				return nil // Don't fail entire capture
			}

			// Get max incremental value
			maxValue, _ := db.GetMaxIncrementalValue(ctx, table.Schema, table.Name, opts.IncrementalField)

			// Add to snapshot
			mu.Lock()
			snapshot.AddTable(models.TableSnapshot{
				TableName:           tableData.TableName,
				Schema:              tableData.Schema,
				IncrementalField:    tableData.IncrementalField,
				HasIncrementalField: true,
				Columns:             tableData.Columns,
				Rows:                tableData.Rows,
				RowCount:            tableData.RowCount,
				MaxIncrementalValue: maxValue,
				CapturedAt:          time.Now(),
			})
			mu.Unlock()

			opts.ProgressCallback(fmt.Sprintf("✓ %s.%s (%d rows, %v)", table.Schema, table.Name, tableData.RowCount, elapsed))

			return nil
		})
	}

	// Wait for all goroutines to complete
	if err := g.Wait(); err != nil {
		return err
	}

	return nil
}
