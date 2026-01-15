package snapshot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sygnum/snapshot-compare/internal/models"
)

func TestGenerateFilename(t *testing.T) {
	timestamp := time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC)
	expected := "snapshot-2024-01-15-103045.json"

	result := GenerateFilename(timestamp)
	if result != expected {
		t.Errorf("GenerateFilename(%v) = %s, expected %s", timestamp, result, expected)
	}
}

func TestParseFilenameTimestamp(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		wantErr  bool
		expected time.Time
	}{
		{
			name:     "valid filename",
			filename: "snapshot-2024-01-15-103045.json",
			wantErr:  false,
			expected: time.Date(2024, 1, 15, 10, 30, 45, 0, time.Local),
		},
		{
			name:     "invalid filename",
			filename: "invalid.json",
			wantErr:  true,
		},
		{
			name:     "missing extension",
			filename: "snapshot-2024-01-15-103045",
			wantErr:  true,
		},
		{
			name:     "wrong prefix",
			filename: "backup-2024-01-15-103045.json",
			wantErr:  true,
		},
		{
			name:     "too short",
			filename: "snapshot.json",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseFilenameTimestamp(tt.filename)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			if !result.Equal(tt.expected) {
				t.Errorf("ParseFilenameTimestamp(%s) = %v, expected %v", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestValidateSnapshot(t *testing.T) {
	tests := []struct {
		name     string
		snapshot *models.Snapshot
		wantErr  bool
	}{
		{
			name:     "nil snapshot",
			snapshot: nil,
			wantErr:  true,
		},
		{
			name: "empty database name",
			snapshot: &models.Snapshot{
				Metadata: models.SnapshotMetadata{
					DatabaseName:     "",
					IncrementalField: "id",
					Timestamp:        time.Now(),
				},
				Tables: make(map[string]models.TableSnapshot),
			},
			wantErr: true,
		},
		{
			name: "empty incremental field",
			snapshot: &models.Snapshot{
				Metadata: models.SnapshotMetadata{
					DatabaseName:     "testdb",
					IncrementalField: "",
					Timestamp:        time.Now(),
				},
				Tables: make(map[string]models.TableSnapshot),
			},
			wantErr: true,
		},
		{
			name: "zero timestamp",
			snapshot: &models.Snapshot{
				Metadata: models.SnapshotMetadata{
					DatabaseName:     "testdb",
					IncrementalField: "id",
					Timestamp:        time.Time{},
				},
				Tables: make(map[string]models.TableSnapshot),
			},
			wantErr: true,
		},
		{
			name: "nil tables",
			snapshot: &models.Snapshot{
				Metadata: models.SnapshotMetadata{
					DatabaseName:     "testdb",
					IncrementalField: "id",
					Timestamp:        time.Now(),
				},
				Tables: nil,
			},
			wantErr: true,
		},
		{
			name: "valid snapshot",
			snapshot: &models.Snapshot{
				Metadata: models.SnapshotMetadata{
					DatabaseName:     "testdb",
					IncrementalField: "id",
					Timestamp:        time.Now(),
				},
				Tables: make(map[string]models.TableSnapshot),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSnapshot(tt.snapshot)
			if tt.wantErr && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestSaveAndLoadSnapshot(t *testing.T) {
	// Create a temporary directory for the test
	tempDir, err := os.MkdirTemp("", "snapshot-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a test snapshot
	original := models.NewSnapshot("testdb", "localhost", "id")
	original.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Columns:             []string{"id", "name", "email"},
		Rows: []map[string]interface{}{
			{"id": float64(1), "name": "Alice", "email": "alice@example.com"},
			{"id": float64(2), "name": "Bob", "email": "bob@example.com"},
		},
		RowCount:            2,
		MaxIncrementalValue: float64(2),
		CapturedAt:          time.Now(),
	})

	// Save the snapshot
	savedPath, err := SaveToFile(original, tempDir)
	if err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(savedPath); os.IsNotExist(err) {
		t.Errorf("Saved file does not exist: %s", savedPath)
	}

	// Load the snapshot
	loaded, err := LoadFromFile(savedPath)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	// Verify loaded data matches original
	if loaded.Metadata.DatabaseName != original.Metadata.DatabaseName {
		t.Errorf("DatabaseName mismatch: got %s, expected %s",
			loaded.Metadata.DatabaseName, original.Metadata.DatabaseName)
	}

	if loaded.Metadata.IncrementalField != original.Metadata.IncrementalField {
		t.Errorf("IncrementalField mismatch: got %s, expected %s",
			loaded.Metadata.IncrementalField, original.Metadata.IncrementalField)
	}

	if loaded.Metadata.TableCount != original.Metadata.TableCount {
		t.Errorf("TableCount mismatch: got %d, expected %d",
			loaded.Metadata.TableCount, original.Metadata.TableCount)
	}

	// Verify table data
	usersTable, ok := loaded.Tables["public.users"]
	if !ok {
		t.Error("Expected public.users table to exist")
	}

	if usersTable.RowCount != 2 {
		t.Errorf("RowCount mismatch: got %d, expected 2", usersTable.RowCount)
	}

	if len(usersTable.Rows) != 2 {
		t.Errorf("Rows length mismatch: got %d, expected 2", len(usersTable.Rows))
	}
}

func TestLoadFromFile_NonExistent(t *testing.T) {
	_, err := LoadFromFile("/nonexistent/path/snapshot.json")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestLoadFromFile_InvalidJSON(t *testing.T) {
	// Create a temporary file with invalid JSON
	tempDir, err := os.MkdirTemp("", "snapshot-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	invalidPath := filepath.Join(tempDir, "invalid.json")
	err = os.WriteFile(invalidPath, []byte("not valid json"), 0644)
	if err != nil {
		t.Fatalf("Failed to write invalid file: %v", err)
	}

	_, err = LoadFromFile(invalidPath)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestGetSnapshotSize(t *testing.T) {
	snapshot := models.NewSnapshot("testdb", "localhost", "id")
	snapshot.AddTable(models.TableSnapshot{
		TableName:           "users",
		Schema:              "public",
		IncrementalField:    "id",
		HasIncrementalField: true,
		Rows: []map[string]interface{}{
			{"id": 1, "name": "Alice"},
		},
		RowCount: 1,
	})

	size, err := GetSnapshotSize(snapshot)
	if err != nil {
		t.Fatalf("GetSnapshotSize failed: %v", err)
	}

	if size <= 0 {
		t.Errorf("Expected positive size, got %d", size)
	}

	// Size should be reasonable (not too large for this small snapshot)
	if size > 10000 {
		t.Errorf("Size seems too large for small snapshot: %d", size)
	}
}

func TestSaveToFile_CreatesDirectory(t *testing.T) {
	// Create a temporary base directory
	tempDir, err := os.MkdirTemp("", "snapshot-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create path with nested directories that don't exist
	nestedDir := filepath.Join(tempDir, "nested", "path", "snapshots")

	snapshot := models.NewSnapshot("testdb", "localhost", "id")

	savedPath, err := SaveToFile(snapshot, nestedDir)
	if err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(nestedDir); os.IsNotExist(err) {
		t.Error("Expected nested directory to be created")
	}

	// Verify file exists
	if _, err := os.Stat(savedPath); os.IsNotExist(err) {
		t.Errorf("Saved file does not exist: %s", savedPath)
	}
}
