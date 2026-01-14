package database

import (
	"context"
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

// FetchTableData retrieves all data from a table, ordered by the incremental field
// Returns structured data ready for JSON serialization
func (db *DB) FetchTableData(ctx context.Context, schema, table, incrementalField string) (*TableData, error) {
	// Build query with proper identifier quoting
	query := fmt.Sprintf(
		`SELECT * FROM %s.%s ORDER BY %s`,
		pgx.Identifier{schema}.Sanitize(),
		pgx.Identifier{table}.Sanitize(),
		pgx.Identifier{incrementalField}.Sanitize(),
	)

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query table %s.%s: %w", schema, table, err)
	}
	defer rows.Close()

	// Get column names from field descriptions
	fieldDescriptions := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescriptions))
	for i, fd := range fieldDescriptions {
		columns[i] = string(fd.Name)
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
			row[col] = values[i]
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

// FetchTableDataWithLimit retrieves a limited number of rows from a table
// Useful for testing or when dealing with very large tables
func (db *DB) FetchTableDataWithLimit(ctx context.Context, schema, table, incrementalField string, limit int) (*TableData, error) {
	// Build query with LIMIT clause
	query := fmt.Sprintf(
		`SELECT * FROM %s.%s ORDER BY %s LIMIT %d`,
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

	// Get column names
	fieldDescriptions := rows.FieldDescriptions()
	columns := make([]string, len(fieldDescriptions))
	for i, fd := range fieldDescriptions {
		columns[i] = string(fd.Name)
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
			row[col] = values[i]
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
