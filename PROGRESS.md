# Database Snapshot Comparison Tool - Development Progress

## Phase 0: Version Control & Documentation ✅ COMPLETED

- [x] Initialize git repository in snapshot-compare directory
- [x] Create .gitignore file
- [x] Create CLAUDE.md with complete project documentation
- [x] Create initial commit with documentation

## Phase 1: Go Project Setup ✅ COMPLETED

- [x] Initialize Go module (`go mod init github.com/sygnum/snapshot-compare`)
- [x] Create project directory structure (cmd/, internal/, pkg/)
- [x] Add dependencies (cobra, pgx, testify, errgroup)
- [x] Write README.md with usage instructions
- [x] Commit: "Setup project structure and dependencies"

## Phase 2: Core Database Operations ✅ COMPLETED

- [x] Implement PostgreSQL connection manager (`internal/database/postgres.go`)
  - [x] Connection pooling
  - [x] DSN parsing
  - [x] Connection validation
- [x] Implement table discovery (`internal/database/schema.go`)
  - [x] Query information_schema for all tables
  - [x] Filter system tables
- [x] Implement incremental field validation
  - [x] Check if field exists in each table
  - [x] Validate field type is suitable for comparison
- [x] Implement data fetching (`internal/database/fetch.go`)
  - [x] Fetch table data ordered by incremental field
  - [x] Handle PostgreSQL data types
  - [x] Get max incremental value for comparison

## Phase 3: Snapshot Capture ✅ COMPLETED

- [x] Define snapshot data structures (`internal/models/snapshot.go`)
  - [x] Snapshot struct with metadata
  - [x] TableSnapshot struct
  - [x] SnapshotMetadata struct
- [x] Implement JSON serialization/deserialization (`internal/snapshot/storage.go`)
  - [x] Save snapshot to JSON file
  - [x] Load snapshot from JSON file
  - [x] Handle complex PostgreSQL types
- [x] Implement snapshot file naming convention
  - [x] Timestamp-based naming (YYYY-MM-DD-HHMMSS)
  - [x] Output directory creation
- [x] Implement concurrent table snapshot capture (`internal/snapshot/capture.go`)
  - [x] Goroutine per table
  - [x] Bounded concurrency (max 5 tables at once)
  - [x] Error aggregation with errgroup
- [x] Add progress indicators
  - [x] Show which tables are being processed
  - [x] Show row counts and timing

## Phase 4: Snapshot Comparison

- [ ] Load two snapshots from JSON files (`internal/snapshot/compare.go`)
- [ ] Implement comparison logic for NEW records only
  - [ ] Compare by incremental field values
  - [ ] Identify records in "after" not in "before"
  - [ ] Handle NULL values correctly
- [ ] Generate comparison report
  - [ ] Table-by-table breakdown
  - [ ] Count of new records per table
  - [ ] List of skipped tables
  - [ ] Summary statistics
- [ ] Output results in human-readable format
  - [ ] Clear section headers
  - [ ] Formatted output

## Phase 5: CLI Interface

- [ ] Setup cobra CLI framework
  - [ ] Root command (`pkg/cli/root.go`)
  - [ ] Version flag
  - [ ] Help text
- [ ] Implement "capture" command (`pkg/cli/capture.go`)
  - [ ] `--dsn` flag (database connection string)
  - [ ] `--incremental-field` flag (required)
  - [ ] `--output-dir` flag (default: ./snapshots)
  - [ ] `--exclude-tables` flag (optional, comma-separated)
  - [ ] Validation of required flags
- [ ] Implement "compare" command (`pkg/cli/compare.go`)
  - [ ] `--before` flag (path to before snapshot)
  - [ ] `--after` flag (path to after snapshot)
  - [ ] `--output` flag (optional, save report to file)
  - [ ] Validation of file paths
- [ ] Main entry point (`cmd/snapshot-compare/main.go`)
  - [ ] Initialize CLI
  - [ ] Execute root command
- [ ] Add help text and usage examples

## Phase 6: Testing & Polish

- [ ] Unit tests for comparison logic
  - [ ] Test with sample data
  - [ ] Test with NULL values
  - [ ] Test edge cases (empty tables, no changes)
- [ ] Integration tests with test PostgreSQL database
  - [ ] Setup test database with Docker
  - [ ] Test full capture-compare workflow
  - [ ] Test concurrent table processing
- [ ] Error handling and validation
  - [ ] Connection errors
  - [ ] Invalid DSN
  - [ ] Missing files
  - [ ] Invalid JSON
- [ ] Add logging for debugging
  - [ ] Debug mode flag
  - [ ] Log file output
- [ ] Performance testing
  - [ ] Test with large datasets (10,000+ rows)
  - [ ] Verify goroutine efficiency
  - [ ] Memory usage profiling

## Documentation

- [ ] Complete README.md
  - [ ] Installation instructions
  - [ ] Quick start guide
  - [ ] Usage examples
  - [ ] Configuration options
  - [ ] Troubleshooting
- [ ] Add code comments for public APIs
- [ ] Document all exported types and functions
- [ ] Add inline comments for complex logic

## Success Criteria

- [ ] Tool can connect to PostgreSQL database
- [ ] Tool discovers all tables automatically
- [ ] Tool captures snapshots using goroutines for parallel table processing
- [ ] Snapshots stored in well-structured JSON format
- [ ] Comparison correctly identifies new records based on incremental field
- [ ] Tables without incremental field are gracefully skipped
- [ ] Clear, actionable comparison reports
- [ ] Good error messages for common issues
- [ ] Documentation is clear and complete

## Dependencies to Add

```bash
go get github.com/spf13/cobra@latest
go get github.com/jackc/pgx/v5@latest
go get github.com/stretchr/testify@latest
go get golang.org/x/sync/errgroup@latest
```

## Current Status

**Last Updated:** 2026-01-14

**Current Phase:** Phase 3 Complete - Ready for Phase 4

**Next Steps:**
1. Load two snapshots from JSON files
2. Implement comparison logic for NEW records only
3. Generate comparison report
4. Output results in human-readable format
