package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/sygnum/snapshot-compare/internal/models"
)

// SaveToFile saves a snapshot to a JSON file with a timestamped filename
// Returns the path to the created file
func SaveToFile(snapshot *models.Snapshot, outputDir string) (string, error) {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate filename with timestamp
	filename := GenerateFilename(snapshot.Metadata.Timestamp)
	filepath := filepath.Join(outputDir, filename)

	// Marshal snapshot to JSON with indentation for readability
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal snapshot to JSON: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write snapshot file: %w", err)
	}

	return filepath, nil
}

// LoadFromFile loads a snapshot from a JSON file
func LoadFromFile(filepath string) (*models.Snapshot, error) {
	// Read file
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read snapshot file: %w", err)
	}

	// Unmarshal JSON
	var snapshot models.Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, fmt.Errorf("failed to unmarshal snapshot JSON: %w", err)
	}

	return &snapshot, nil
}

// GenerateFilename creates a filename using the timestamp
// Format: snapshot-YYYY-MM-DD-HHMMSS.json
func GenerateFilename(timestamp time.Time) string {
	return fmt.Sprintf("snapshot-%s.json", timestamp.Format("2006-01-02-150405"))
}

// ParseFilenameTimestamp extracts the timestamp from a snapshot filename
// Returns zero time if the filename doesn't match the expected format
func ParseFilenameTimestamp(filename string) (time.Time, error) {
	// Expected format: snapshot-2006-01-02-150405.json
	const prefix = "snapshot-"
	const suffix = ".json"
	const layout = "2006-01-02-150405"

	if len(filename) < len(prefix)+len(suffix)+len(layout) {
		return time.Time{}, fmt.Errorf("invalid snapshot filename format: too short")
	}

	if filename[:len(prefix)] != prefix {
		return time.Time{}, fmt.Errorf("invalid snapshot filename format: missing prefix")
	}

	if filename[len(filename)-len(suffix):] != suffix {
		return time.Time{}, fmt.Errorf("invalid snapshot filename format: missing suffix")
	}

	timestampStr := filename[len(prefix) : len(filename)-len(suffix)]
	t, err := time.ParseInLocation(layout, timestampStr, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid snapshot filename format: %w", err)
	}

	return t, nil
}

// ValidateSnapshot performs basic validation on a snapshot
func ValidateSnapshot(snapshot *models.Snapshot) error {
	if snapshot == nil {
		return fmt.Errorf("snapshot is nil")
	}

	if snapshot.Metadata.DatabaseName == "" {
		return fmt.Errorf("database name is empty")
	}

	if snapshot.Metadata.IncrementalField == "" {
		return fmt.Errorf("incremental field is empty")
	}

	if snapshot.Metadata.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is zero")
	}

	if snapshot.Tables == nil {
		return fmt.Errorf("tables map is nil")
	}

	return nil
}

// GetSnapshotSize returns the approximate size of the snapshot in bytes
func GetSnapshotSize(snapshot *models.Snapshot) (int64, error) {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal snapshot: %w", err)
	}
	return int64(len(data)), nil
}
