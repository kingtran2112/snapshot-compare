package database

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// TableInfo contains metadata about a database table
type TableInfo struct {
	Name   string
	Schema string
	RowCount int64
}

// FieldInfo contains metadata about a table column
type FieldInfo struct {
	Name     string
	DataType string
	IsNullable bool
}

// DiscoverTables queries the database to find all user tables
// Filters out system tables (pg_*, information_schema)
// Returns a list of table names in the public schema
func (db *DB) DiscoverTables(ctx context.Context, excludeTables []string) ([]TableInfo, error) {
	query := `
		SELECT table_schema, table_name
		FROM information_schema.tables
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema')
		  AND table_type = 'BASE TABLE'
		ORDER BY table_schema, table_name
	`

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	// Create a map for quick lookup of excluded tables
	excludeMap := make(map[string]bool)
	for _, table := range excludeTables {
		excludeMap[strings.TrimSpace(strings.ToLower(table))] = true
	}

	var tables []TableInfo
	for rows.Next() {
		var schema, name string
		if err := rows.Scan(&schema, &name); err != nil {
			return nil, fmt.Errorf("failed to scan table row: %w", err)
		}

		// Skip excluded tables
		if excludeMap[strings.ToLower(name)] {
			continue
		}

		tables = append(tables, TableInfo{
			Name:   name,
			Schema: schema,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating table rows: %w", err)
	}

	return tables, nil
}

// HasField checks if a table has a specific column
// Returns true if the field exists, false otherwise
func (db *DB) HasField(ctx context.Context, schema, table, field string) (bool, error) {
	query := `
		SELECT COUNT(*) > 0
		FROM information_schema.columns
		WHERE table_schema = $1
		  AND table_name = $2
		  AND column_name = $3
	`

	var exists bool
	err := db.pool.QueryRow(ctx, query, schema, table, field).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check field existence: %w", err)
	}

	return exists, nil
}

// GetFieldInfo retrieves metadata about a specific column
// Returns information about the field's data type and nullability
func (db *DB) GetFieldInfo(ctx context.Context, schema, table, field string) (*FieldInfo, error) {
	query := `
		SELECT column_name, data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema = $1
		  AND table_name = $2
		  AND column_name = $3
	`

	var info FieldInfo
	var isNullable string
	err := db.pool.QueryRow(ctx, query, schema, table, field).Scan(&info.Name, &info.DataType, &isNullable)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("field %s not found in table %s.%s", field, schema, table)
		}
		return nil, fmt.Errorf("failed to get field info: %w", err)
	}

	info.IsNullable = (isNullable == "YES")
	return &info, nil
}

// IsFieldSuitableForComparison checks if a field type is suitable for incremental comparison
// Suitable types: integers, timestamps, dates
// Returns true if the field can be used for comparison
func IsFieldSuitableForComparison(dataType string) bool {
	dataType = strings.ToLower(dataType)

	suitableTypes := []string{
		"integer", "bigint", "smallint", "serial", "bigserial",
		"timestamp", "timestamp without time zone", "timestamp with time zone",
		"timestamptz", "date", "time",
	}

	for _, suitable := range suitableTypes {
		if strings.Contains(dataType, suitable) {
			return true
		}
	}

	return false
}

// GetTableRowCount returns the approximate number of rows in a table
// Uses pg_class statistics for fast estimation
func (db *DB) GetTableRowCount(ctx context.Context, schema, table string) (int64, error) {
	query := `
		SELECT reltuples::bigint
		FROM pg_class
		WHERE oid = ($1 || '.' || $2)::regclass
	`

	var count int64
	err := db.pool.QueryRow(ctx, query, schema, table).Scan(&count)
	if err != nil {
		// Fallback to exact count if pg_class query fails
		countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s.%s", pgx.Identifier{schema}.Sanitize(), pgx.Identifier{table}.Sanitize())
		err = db.pool.QueryRow(ctx, countQuery).Scan(&count)
		if err != nil {
			return 0, fmt.Errorf("failed to get row count: %w", err)
		}
	}

	return count, nil
}
