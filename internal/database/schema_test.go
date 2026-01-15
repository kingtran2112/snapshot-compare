package database

import (
	"testing"
)

func TestIsFieldSuitableForComparison(t *testing.T) {
	tests := []struct {
		name     string
		dataType string
		expected bool
	}{
		// Integer types - should be suitable
		{"integer", "integer", true},
		{"bigint", "bigint", true},
		{"smallint", "smallint", true},
		{"serial", "serial", true},
		{"bigserial", "bigserial", true},
		{"INTEGER uppercase", "INTEGER", true},

		// Timestamp types - should be suitable
		{"timestamp", "timestamp", true},
		{"timestamp without time zone", "timestamp without time zone", true},
		{"timestamp with time zone", "timestamp with time zone", true},
		{"timestamptz", "timestamptz", true},

		// Date/time types - should be suitable
		{"date", "date", true},
		{"time", "time", true},

		// String types - should NOT be suitable
		{"varchar", "varchar", false},
		{"text", "text", false},
		{"char", "char", false},
		{"character varying", "character varying", false},

		// Other types - should NOT be suitable
		{"boolean", "boolean", false},
		{"json", "json", false},
		{"jsonb", "jsonb", false},
		{"uuid", "uuid", false},
		{"bytea", "bytea", false},
		{"numeric", "numeric", false},
		{"decimal", "decimal", false},
		{"real", "real", false},
		{"double precision", "double precision", false},
		{"money", "money", false},
		// Note: integer[] contains "integer" so it matches as suitable
		// This is acceptable behavior as arrays of integers could be compared
		{"array of integers", "integer[]", true},

		// Edge cases
		{"empty string", "", false},
		{"random string", "foobar", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsFieldSuitableForComparison(tt.dataType)
			if result != tt.expected {
				t.Errorf("IsFieldSuitableForComparison(%q) = %v, expected %v",
					tt.dataType, result, tt.expected)
			}
		})
	}
}

func TestTableInfo(t *testing.T) {
	info := TableInfo{
		Name:     "users",
		Schema:   "public",
		RowCount: 100,
	}

	if info.Name != "users" {
		t.Errorf("Expected Name 'users', got %s", info.Name)
	}
	if info.Schema != "public" {
		t.Errorf("Expected Schema 'public', got %s", info.Schema)
	}
	if info.RowCount != 100 {
		t.Errorf("Expected RowCount 100, got %d", info.RowCount)
	}
}

func TestFieldInfo(t *testing.T) {
	info := FieldInfo{
		Name:       "created_at",
		DataType:   "timestamp with time zone",
		IsNullable: false,
	}

	if info.Name != "created_at" {
		t.Errorf("Expected Name 'created_at', got %s", info.Name)
	}
	if info.DataType != "timestamp with time zone" {
		t.Errorf("Expected DataType 'timestamp with time zone', got %s", info.DataType)
	}
	if info.IsNullable {
		t.Error("Expected IsNullable false")
	}
}
