package models

import (
	"time"
)

// Snapshot represents a complete database snapshot at a point in time
type Snapshot struct {
	Metadata SnapshotMetadata       `json:"metadata"`
	Tables   map[string]TableSnapshot `json:"tables"`
}

// SnapshotMetadata contains information about when and how the snapshot was taken
type SnapshotMetadata struct {
	Timestamp        time.Time `json:"timestamp"`
	DatabaseName     string    `json:"database_name"`
	DatabaseHost     string    `json:"database_host"`
	IncrementalField string    `json:"incremental_field"`
	PostgresVersion  string    `json:"postgres_version,omitempty"`
	TableCount       int       `json:"table_count"`
	TotalRows        int64     `json:"total_rows"`
	RowLimit         int       `json:"row_limit"` // Max rows per table (0 = unlimited)
	SkippedTables    []string  `json:"skipped_tables,omitempty"`
	ExcludedTables   []string  `json:"excluded_tables,omitempty"`
}

// TableSnapshot represents the data captured from a single table
type TableSnapshot struct {
	TableName        string                   `json:"table_name"`
	Schema           string                   `json:"schema"`
	IncrementalField string                   `json:"incremental_field"`
	HasIncrementalField bool                  `json:"has_incremental_field"`
	Columns          []string                 `json:"columns"`
	Rows             []map[string]interface{} `json:"rows"`
	RowCount         int                      `json:"row_count"`
	MaxIncrementalValue interface{}           `json:"max_incremental_value,omitempty"`
	CapturedAt       time.Time                `json:"captured_at"`
	Error            string                   `json:"error,omitempty"`
}

// NewSnapshot creates a new empty snapshot with metadata
func NewSnapshot(dbName, dbHost, incrementalField string) *Snapshot {
	return &Snapshot{
		Metadata: SnapshotMetadata{
			Timestamp:        time.Now(),
			DatabaseName:     dbName,
			DatabaseHost:     dbHost,
			IncrementalField: incrementalField,
			TableCount:       0,
			TotalRows:        0,
			SkippedTables:    []string{},
			ExcludedTables:   []string{},
		},
		Tables: make(map[string]TableSnapshot),
	}
}

// AddTable adds a table snapshot to the main snapshot
func (s *Snapshot) AddTable(table TableSnapshot) {
	tableName := table.Schema + "." + table.TableName
	s.Tables[tableName] = table
	s.Metadata.TableCount++
	s.Metadata.TotalRows += int64(table.RowCount)
}

// AddSkippedTable records a table that was skipped
func (s *Snapshot) AddSkippedTable(schema, tableName, reason string) {
	fullName := schema + "." + tableName
	if reason != "" {
		fullName += " (" + reason + ")"
	}
	s.Metadata.SkippedTables = append(s.Metadata.SkippedTables, fullName)
}

// GetTableKeys returns all table keys (schema.table_name) in sorted order
func (s *Snapshot) GetTableKeys() []string {
	keys := make([]string, 0, len(s.Tables))
	for key := range s.Tables {
		keys = append(keys, key)
	}
	return keys
}
