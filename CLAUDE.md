# Database Snapshot Comparison Tool

## Project Purpose

A Go-based CLI tool designed to capture and compare PostgreSQL database snapshots before and after performing actions. The primary use case is to track what data changed in a database during an operation, making it easier to verify data integrity, debug issues, and understand system behavior.

## Core Concept

The tool operates in three phases:
1. **Capture "before" snapshot**: Run the tool before performing an action to capture the current state
2. **Capture "after" snapshot**: Run the tool after the action to capture the new state
3. **Compare snapshots**: Analyze what changed between the two snapshots

## Key Design Decisions

### Why Go?

- **Performance**: Database operations are I/O intensive; Go's efficient runtime handles this well
- **Goroutines**: Parallel table processing using goroutines significantly speeds up snapshot capture
- **Single binary**: Easy distribution and deployment
- **Strong typing**: Reduces bugs when handling database data structures
- **Excellent PostgreSQL support**: pgx library provides robust, performant database access

### Storage Format: JSON (Not CSV)

**Decision**: Use JSON for snapshot storage

**Detailed Reasoning**:

1. **PostgreSQL Type Complexity**
   - PostgreSQL has rich data types: JSONB, arrays, hstore, composite types, ranges
   - CSV would require complex escaping or base64 encoding for these types
   - JSON handles nested structures naturally
   - Example: A JSONB column `{"user": {"name": "John"}}` remains readable in JSON but becomes escaped mess in CSV

2. **NULL Handling**
   - JSON has native `null` representation
   - CSV has ambiguous NULL conventions: empty string? "NULL"? "\N"?
   - This matters for comparison accuracy - distinguishing NULL from empty string

3. **Metadata Storage**
   - Need to store: timestamp, database name, incremental field, PostgreSQL version, table schemas
   - JSON allows nested metadata in same file:
     ```json
     {
       "metadata": {...},
       "tables": {...}
     }
     ```
   - CSV requires separate metadata files or comments (non-standard)

4. **Type Preservation**
   - JSON distinguishes: `123` (number), `"123"` (string), `true` (boolean), `null`
   - CSV treats everything as strings
   - Important for accurate comparison (e.g., integer 0 vs string "0")

5. **Programmatic Access**
   - Tool's PRIMARY purpose is automated comparison, not human inspection
   - Go's `encoding/json` package is excellent
   - Comparing JSON structures is straightforward

6. **Future Flexibility**
   - Can add CSV export later: `snapshot-compare export --to-csv` for Excel viewing
   - JSON is the source of truth; CSV becomes a view
   - Can compress JSON (gzip) if size becomes an issue

**When CSV would be better**: If primary use case was manual inspection in Excel. But even then, large database tables (100K+ rows) crash Excel anyway.

### Incremental Field Strategy

**MVP Approach**: Single global incremental field for all tables

- User specifies one field name (e.g., "created_at" or "id")
- Tool applies this field to ALL tables
- Tables without this field are automatically skipped
- Field must be immutable or monotonically increasing

**Why this works**:
- Most databases follow naming conventions ("created_at", "id", "timestamp")
- Simple to implement and understand
- Failures are graceful (table skipped, not error)

**Future enhancement**: Per-table configuration file for mixed field names

### Comparison Strategy (MVP)

**MVP Scope**: Detect NEW records only

Why start here:
- Simplest case: compare incremental field values
- Most common use case: "What new data was inserted?"
- Establishes comparison architecture for future enhancements

**Not in MVP**:
- Modified records (requires field-by-field comparison)
- Deleted records (requires inverse logic)
- Can be added in future versions using same snapshot infrastructure

### Row Limit Strategy

**Decision**: Limit captured rows per table by default (100 rows)

**Problem**: Capturing all rows from large tables creates massive snapshot files (500+ MB) that are:
- Slow to capture (30+ seconds)
- Slow to load and compare
- Impractical for frequent use (CI/CD, development)
- Unnecessary (most comparisons only care about recent changes)

**Solution**: Configurable row limit per table

**Why 100 rows as default?**
- **Performance**: 172x smaller files (4.45 MB vs 766 MB)
- **Sufficient for comparison**: New records appear at the end (highest incremental field values)
- **Fast**: Captures in ~2 seconds vs ~30 seconds for unlimited
- **Practical**: Small enough for git, CI/CD, quick iterations

**Design Choices**:

1. **Row limit applies per table, not globally**
   - Each table gets its own 100-row sample (or configured limit)
   - Ensures fair representation across all tables
   - Small tables captured completely, large tables sampled

2. **Ordered by incremental field (descending)**
   - `ORDER BY incremental_field DESC` ensures we get the most recent records first
   - Most relevant for detecting new changes
   - Consistent sorting for comparison

3. **Configurable via `--row-limit` flag**
   - Default: 100 (balance of size/performance/usefulness)
   - 0 = unlimited (capture everything)
   - Any positive integer = that many rows per table

4. **Stored in snapshot metadata**
   - `RowLimit` field in JSON metadata
   - Users can see how snapshot was captured
   - Validation: don't compare unlimited vs limited snapshots (future enhancement)

**When to use different limits**:

- **100 (default)**: Development, CI/CD, frequent comparisons
- **500-1000**: More history, batch operations, longer time windows
- **0 (unlimited)**: Full audits, compliance, archival, small databases

**Trade-offs**:

Pros:
- Much faster captures
- Smaller files (easier to store, share, version control)
- More practical for continuous use
- Still captures new records (main use case)

Cons:
- Won't detect changes to older records (mitigated: sorted by incremental field)
- Might miss some new records if table has > limit new records (rare, can increase limit)
- Adds complexity (configurable option)

**Future Enhancements**:
- Per-table row limits (different limits for different tables)
- Smart limits based on table size (e.g., small tables = all rows, large tables = 100)
- Warning when comparing snapshots with different limits
- Pagination for very large tables (stream instead of load all)

## Architecture Overview

### Project Structure

```
snapshot-compare/
├── cmd/snapshot-compare/    # CLI entry point (main.go)
├── internal/
│   ├── config/             # Configuration structures
│   ├── database/           # PostgreSQL connection and queries
│   ├── snapshot/           # Snapshot capture, storage, comparison
│   └── models/             # Data structures
├── pkg/cli/                # CLI commands (capture, compare)
├── CLAUDE.md               # This file
├── README.md               # User documentation
└── go.mod                  # Dependencies
```

### Data Flow

```
Capture Command:
PostgreSQL DB → Discover Tables → Check Incremental Field → Fetch Data (goroutines) → JSON File

Compare Command:
Before JSON + After JSON → Load & Parse → Compare by Incremental Field → Report
```

### Concurrency Model

- One goroutine per table during capture
- Use `errgroup` for coordinated error handling
- Bounded concurrency (max N tables at once) to avoid overwhelming database
- Progress reporting to show which tables are being processed

## Development Workflow

### Progress Tracking

**IMPORTANT**: All project progress is tracked in the `PROGRESS.md` file.

- Every phase of development must be tracked in PROGRESS.md
- Update checkboxes `[ ]` to `[x]` as tasks are completed
- Keep the "Current Status" and "Next Steps" sections up to date
- After completing each phase, commit the changes with a descriptive message

### Git Commit Strategy

- Commit after completing each major phase (not individual tasks)
- Use clear, descriptive commit messages that explain what was accomplished
- Example commit messages:
  - "Setup project structure and dependencies"
  - "Implement database connection and table discovery"
  - "Add snapshot capture with concurrent processing"
  - "Implement snapshot comparison logic"
- Include both code changes and PROGRESS.md updates in each commit
- This creates a clear history of development milestones
- Keep commit messages professional and concise without any additional attribution lines

### Phase Completion Checklist

When finishing a phase:
1. Mark all completed tasks in PROGRESS.md
2. Update "Current Status" section
3. Update "Next Steps" section
4. Test that the phase functionality works
5. Commit with message: "Phase N: [description]"

## Development Guidelines

### Code Style

- Follow standard Go conventions (gofmt, golint)
- Use meaningful variable names (no single-letter except in very short loops)
- Prefer explicit error handling over panics
- Add comments for public APIs and complex logic

### Error Handling

- Return errors, don't panic
- Wrap errors with context: `fmt.Errorf("failed to capture table %s: %w", table, err)`
- Distinguish between fatal errors (stop everything) and skippable errors (log and continue)
- User-friendly error messages (not just stack traces)

### Testing Strategy

1. **Unit tests**: Test comparison logic with mock data
2. **Integration tests**: Use test PostgreSQL database (Docker)
3. **Table-driven tests**: Test various data types, NULL values, edge cases
4. **Performance tests**: Verify goroutine efficiency with large datasets

### Dependencies

Keep dependencies minimal:
- `github.com/spf13/cobra` - Industry standard CLI framework
- `github.com/jackc/pgx/v5` - Best PostgreSQL driver (pure Go, excellent performance)
- `github.com/stretchr/testify` - Testing assertions
- `golang.org/x/sync/errgroup` - Coordinated goroutines

No ORMs - use SQL directly for clarity and performance.

## Usage Examples

### Basic Workflow

```bash
# Step 1: Capture before state
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --output-dir ./snapshots

# Output: Created snapshot: ./snapshots/snapshot-2026-01-14-100000.json

# Step 2: Perform your action (run migration, API call, manual insert, etc.)
# ...

# Step 3: Capture after state
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --output-dir ./snapshots

# Output: Created snapshot: ./snapshots/snapshot-2026-01-14-100530.json

# Step 4: Compare
snapshot-compare compare \
  --before ./snapshots/snapshot-2026-01-14-100000.json \
  --after ./snapshots/snapshot-2026-01-14-100530.json

# Output:
# === Snapshot Comparison ===
#
# NEW RECORDS:
#   users: 5 new records
#   orders: 12 new records
#   audit_log: 17 new records
#
# NO CHANGES:
#   products, categories, settings
#
# SKIPPED (no incremental field):
#   migrations, schema_versions
```

### Advanced Options

```bash
# Exclude specific tables
snapshot-compare capture \
  --dsn "postgres://..." \
  --incremental-field "id" \
  --exclude-tables "logs,temp_data,cache"

# Save comparison report to file
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  --output report.txt

# Verbose mode: Show detailed record data
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  --verbose

# Verbose with custom detail limit
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  -v \
  --detail-limit 20
```

### Verbose Mode for Detailed Record Display

**Feature**: The compare command supports a `--verbose` (or `-v`) flag that displays detailed record data for new records in a formatted text table.

**Implementation Details**:
- Located in `internal/snapshot/format.go` - dedicated formatting utilities
- `FormatOptions` struct controls display behavior
- Records formatted as aligned text tables with proper column widths
- NULL values display as `<NULL>`, empty strings as `<empty>`
- Long values truncated at 40 characters with "..."
- Complex types (JSONB, arrays) shown with descriptive summaries

**Performance**:
- All row data already loaded from JSON snapshot files
- Verbose flag only affects display, not data loading
- Minimal performance impact - just formats data already in memory
- Memory usage bounded by capture row-limit (default 100 rows per table)

**Usage**:
- Default: Shows counts only (backward compatible)
- `--verbose`: Shows first 10 records per table with full details
- `--detail-limit N`: Shows first N records per table
- `--detail-limit 0`: Shows all new records (unlimited)

## Common Use Cases

1. **Database Migration Validation**
   - Capture before migration
   - Run migration
   - Capture after migration
   - Verify expected data changes occurred

2. **API Testing**
   - Capture before API call
   - Execute API endpoint
   - Capture after API call
   - Verify database side effects

3. **Debugging Production Issues**
   - Capture state before problematic operation
   - Reproduce issue
   - Capture state after
   - Analyze what data changed unexpectedly

4. **Data Pipeline Verification**
   - Capture before ETL job
   - Run ETL
   - Capture after ETL
   - Verify data was transformed correctly

## Limitations & Future Enhancements

### Current Limitations (MVP)

- PostgreSQL only (no MySQL, SQLite, etc.)
- Single global incremental field
- Detects only NEW records (not modified or deleted)
- No per-table configuration
- No snapshot retention management

### Planned Enhancements

1. **Multi-database support**: MySQL, SQLite, SQL Server
2. **Full comparison**: Detect modifications and deletions
3. **Per-table config**: Different incremental fields per table
4. **Smart field detection**: Auto-detect suitable fields (created_at, id, etc.)
5. **CSV export**: Optional CSV output for manual inspection
6. **Web UI**: Browser-based comparison viewer
7. **Retention policies**: Auto-cleanup old snapshots
8. **Notifications**: Email/Slack alerts for unexpected changes

## Contributing

When extending this tool:
- Maintain backward compatibility for JSON snapshot format
- Add version field to metadata for future schema changes
- Write tests for new comparison logic
- Update CLAUDE.md and README.md with new features
- Consider performance impact (large tables, many goroutines)

## Troubleshooting

### "Table skipped: no incremental field"
- Table doesn't have the specified incremental field
- Either add the field to table or use different field name

### "Connection timeout"
- Database unreachable or credentials wrong
- Check DSN format: `postgres://user:pass@host:port/dbname`

### "Out of memory"
- Capturing very large tables
- Future: Add pagination or streaming capture

### "Permission denied"
- Database user needs SELECT permission on all tables
- Grant: `GRANT SELECT ON ALL TABLES IN SCHEMA public TO username;`
