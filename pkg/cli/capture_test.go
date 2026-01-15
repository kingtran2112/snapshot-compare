package cli

import (
	"testing"
)

func TestParseDSN(t *testing.T) {
	tests := []struct {
		name           string
		dsn            string
		expectedDBName string
		expectedHost   string
	}{
		{
			name:           "standard format",
			dsn:            "postgres://user:pass@localhost:5432/mydb",
			expectedDBName: "mydb",
			expectedHost:   "localhost",
		},
		{
			name:           "with query params",
			dsn:            "postgres://user:pass@localhost:5432/mydb?sslmode=disable",
			expectedDBName: "mydb",
			expectedHost:   "localhost",
		},
		{
			name:           "different host",
			dsn:            "postgres://user:pass@db.example.com:5432/production",
			expectedDBName: "production",
			expectedHost:   "db.example.com",
		},
		{
			name:           "IP address host",
			dsn:            "postgres://user:pass@192.168.1.100:5432/testdb",
			expectedDBName: "testdb",
			expectedHost:   "192.168.1.100",
		},
		{
			name:           "default port",
			dsn:            "postgres://user:pass@myhost:5432/dbname",
			expectedDBName: "dbname",
			expectedHost:   "myhost",
		},
		{
			name:           "missing database",
			dsn:            "postgres://user:pass@localhost:5432/",
			expectedDBName: "unknown",
			expectedHost:   "localhost",
		},
		{
			name:           "empty string",
			dsn:            "",
			expectedDBName: "unknown",
			expectedHost:   "localhost",
		},
		{
			name:           "just database name",
			dsn:            "postgres:///mydb",
			expectedDBName: "mydb",
			expectedHost:   "localhost",
		},
		{
			name:           "complex password with @",
			dsn:            "postgres://user:p%40ssword@localhost:5432/mydb",
			expectedDBName: "mydb",
			expectedHost:   "localhost",
		},
		{
			name:           "non-standard port",
			dsn:            "postgres://admin:secret@prod-server:15432/analytics",
			expectedDBName: "analytics",
			expectedHost:   "prod-server",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbName, dbHost, err := parseDSN(tt.dsn)

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if dbName != tt.expectedDBName {
				t.Errorf("parseDSN(%q) dbName = %q, expected %q",
					tt.dsn, dbName, tt.expectedDBName)
			}

			if dbHost != tt.expectedHost {
				t.Errorf("parseDSN(%q) dbHost = %q, expected %q",
					tt.dsn, dbHost, tt.expectedHost)
			}
		})
	}
}

func TestCaptureCmd_Flags(t *testing.T) {
	// Test that capture command has expected flags
	flags := captureCmd.Flags()

	// Check DSN flag
	dsnFlag := flags.Lookup("dsn")
	if dsnFlag == nil {
		t.Error("Expected 'dsn' flag to exist")
	}

	// Check incremental-field flag
	incFieldFlag := flags.Lookup("incremental-field")
	if incFieldFlag == nil {
		t.Error("Expected 'incremental-field' flag to exist")
	}

	// Check output-dir flag with default
	outputDirFlag := flags.Lookup("output-dir")
	if outputDirFlag == nil {
		t.Error("Expected 'output-dir' flag to exist")
	}
	if outputDirFlag.DefValue != "./snapshots" {
		t.Errorf("Expected output-dir default './snapshots', got %q", outputDirFlag.DefValue)
	}

	// Check row-limit flag with default
	rowLimitFlag := flags.Lookup("row-limit")
	if rowLimitFlag == nil {
		t.Error("Expected 'row-limit' flag to exist")
	}
	if rowLimitFlag.DefValue != "100" {
		t.Errorf("Expected row-limit default '100', got %q", rowLimitFlag.DefValue)
	}

	// Check exclude-tables flag
	excludeFlag := flags.Lookup("exclude-tables")
	if excludeFlag == nil {
		t.Error("Expected 'exclude-tables' flag to exist")
	}
}

func TestCaptureCmd_Usage(t *testing.T) {
	if captureCmd.Use != "capture" {
		t.Errorf("Expected Use 'capture', got %q", captureCmd.Use)
	}

	if captureCmd.Short == "" {
		t.Error("Expected Short description to be set")
	}

	if captureCmd.Long == "" {
		t.Error("Expected Long description to be set")
	}

	if captureCmd.Example == "" {
		t.Error("Expected Example to be set")
	}
}
