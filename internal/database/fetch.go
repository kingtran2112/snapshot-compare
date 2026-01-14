package database

import (
	"context"
	"encoding/hex"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// TableData represents the data fetched from a table
type TableData struct {
	TableName        string                   `json:"table_name"`
	Schema           string                   `json:"schema"`
	IncrementalField string                   `json:"incremental_field"`
	Columns          []string                 `json:"columns"`
	Rows             []map[string]interface{} `json:"rows"`
	RowCount         int                      `json:"row_count"`
}

// PostgreSQL type OIDs
const (
	pgTypeUUID = 2950 // UUID type OID
)

// convertToJSONFriendly converts PostgreSQL values to JSON-friendly formats
// Handles special cases like UUIDs (byte arrays) -> strings based on the field's PostgreSQL type
func convertToJSONFriendly(value interface{}, oid uint32) interface{} {
	if value == nil {
		return nil
	}

	// Handle byte arrays based on PostgreSQL type
	switch v := value.(type) {
	case [16]byte:
		// If it's a UUID type, convert to standard UUID string format
		if oid == pgTypeUUID {
			return formatUUID(v[:])
		}
		// Otherwise, convert to hex string
		return hex.EncodeToString(v[:])
	case []byte:
		// If it's a UUID type and exactly 16 bytes, convert to UUID string
		if oid == pgTypeUUID && len(v) == 16 {
			return formatUUID(v)
		}
		// For other byte arrays, convert to hex string
		return hex.EncodeToString(v)
	default:
		return value
	}
}

// formatUUID formats a 16-byte array as a UUID string
func formatUUID(b []byte) string {
	if len(b) != 16 {
		return hex.EncodeToString(b)
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// FetchTableData retrieves all data from a table, ordered by the incremental field in descending order (most recent first)
// Returns structured data ready for JSON serialization
func (db *DB) FetchTableData(ctx context.Context, schema, table, incrementalField string) (*TableData, error) {
	// Build query with proper identifier quoting
	query := fmt.Sprintf(
		`SELECT * FROM %s.%s ORDER BY %s DESC`,
		pgx.Identifier{schema}.Sanitize(),
		pgx.Identifier{table}.Sanitize(),
		pgx.Identifier{incrementalField}.Sanitize(),
	)

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query table %s.%s: %w", schema, table, err)
	}
	defer rows.Close()

	// Get column names and types from field descriptions
	fieldDescriptions := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescriptions))
	columnOIDs := make([]uint32, len(fieldDescriptions))
	for i, fd := range fieldDescriptions {
		columns[i] = string(fd.Name)
		columnOIDs[i] = fd.DataTypeOID
	}

	// Fetch all rows
	var data []map[string]interface{}
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = convertToJSONFriendly(values[i], columnOIDs[i])
		}
		data = append(data, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return &TableData{
		TableName:        table,
		Schema:           schema,
		IncrementalField: incrementalField,
		Columns:          columns,
		Rows:             data,
		RowCount:         len(data),
	}, nil
}

// FetchTableDataWithLimit retrieves a limited number of rows from a table, ordered by the incremental field in descending order (most recent first)
// Useful for testing or when dealing with very large tables
func (db *DB) FetchTableDataWithLimit(ctx context.Context, schema, table, incrementalField string, limit int) (*TableData, error) {
	// Build query with LIMIT clause
	query := fmt.Sprintf(
		`SELECT * FROM %s.%s ORDER BY %s DESC LIMIT %d`,
		pgx.Identifier{schema}.Sanitize(),
		pgx.Identifier{table}.Sanitize(),
		pgx.Identifier{incrementalField}.Sanitize(),
		limit,
	)

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query table %s.%s: %w", schema, table, err)
	}
	defer rows.Close()

	// Get column names and types from field descriptions
	fieldDescriptions := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescriptions))
	columnOIDs := make([]uint32, len(fieldDescriptions))
	for i, fd := range fieldDescriptions {
		columns[i] = string(fd.Name)
		columnOIDs[i] = fd.DataTypeOID
	}

	// Fetch rows
	var data []map[string]interface{}
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = convertToJSONFriendly(values[i], columnOIDs[i])
		}
		data = append(data, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return &TableData{
		TableName:        table,
		Schema:           schema,
		IncrementalField: incrementalField,
		Columns:          columns,
		Rows:             data,
		RowCount:         len(data),
	}, nil
}

// GetMaxIncrementalValue returns the maximum value of the incremental field in a table
// Used for quick comparison without fetching all data
func (db *DB) GetMaxIncrementalValue(ctx context.Context, schema, table, incrementalField string) (interface{}, error) {
	query := fmt.Sprintf(
		`SELECT MAX(%s) FROM %s.%s`,
		pgx.Identifier{incrementalField}.Sanitize(),
		pgx.Identifier{schema}.Sanitize(),
		pgx.Identifier{table}.Sanitize(),
	)

	var maxValue interface{}
	err := db.pool.QueryRow(ctx, query).Scan(&maxValue)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // Table is empty
		}
		return nil, fmt.Errorf("failed to get max value: %w", err)
	}

	return maxValue, nil
}
