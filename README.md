# Database Snapshot Compare

A Go-based CLI tool for capturing and comparing PostgreSQL database snapshots. Track what data changed in your database during operations like migrations, API calls, or manual interventions.

## Overview

`snapshot-compare` helps you answer the question: "What data changed in my database?"

The tool operates in three simple steps:
1. Capture a "before" snapshot
2. Perform your database operation
3. Capture an "after" snapshot and compare

## Features

- **Fast parallel processing**: Uses goroutines to capture multiple tables simultaneously
- **JSON storage**: Preserves PostgreSQL data types accurately
- **Incremental field tracking**: Detects new records using fields like `created_at` or `id`
- **Graceful handling**: Tables without the incremental field are automatically skipped
- **Simple CLI**: Easy-to-use commands with clear output

## Installation

### Prerequisites

- Go 1.21 or later
- PostgreSQL database access

### Build from source

```bash
git clone https://github.com/sygnum/snapshot-compare.git
cd snapshot-compare
go build -o snapshot-compare cmd/snapshot-compare/main.go
```

## Quick Start

### 1. Capture "before" snapshot

```bash
./snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --output-dir ./snapshots
```

Output:
```
Discovering tables...
Found 12 tables
Capturing snapshots...
✓ users (1,234 rows)
✓ orders (5,678 rows)
✓ products (890 rows)
...
Snapshot saved: ./snapshots/snapshot-2026-01-14-100000.json
```

### 2. Perform your database operation

Run your migration, execute API calls, or make manual database changes.

### 3. Capture "after" snapshot

```bash
./snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --output-dir ./snapshots
```

### 4. Compare snapshots

```bash
./snapshot-compare compare \
  --before ./snapshots/snapshot-2026-01-14-100000.json \
  --after ./snapshots/snapshot-2026-01-14-100530.json
```

Output (default):
```
=== Snapshot Comparison ===

NEW RECORDS:
  users: 5 new records
  orders: 12 new records
  audit_log: 17 new records

NO CHANGES:
  products, categories, settings

SKIPPED (no incremental field):
  migrations, schema_versions
```

### Verbose Mode

Use the `--verbose` or `-v` flag to see detailed record data in a table format:

```bash
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  --verbose
```

Output (verbose):
```
=== Snapshot Comparison ===

NEW RECORDS:
  users: 5 new records

  Table: users
  | id   | email                 | name         | created_at                  |
  |------|-----------------------|--------------|----------------------------|
  | 1001 | alice@example.com     | Alice Smith  | 2026-01-14 10:05:23.123456 |
  | 1002 | bob@example.com       | Bob Jones    | 2026-01-14 10:05:24.234567 |
  | 1003 | charlie@example.com   | Charlie Lee  | 2026-01-14 10:05:25.345678 |
  | 1004 | diana@example.com     | Diana Prince | 2026-01-14 10:05:26.456789 |
  | 1005 | eve@example.com       | Eve Adams    | 2026-01-14 10:05:27.567890 |

  orders: 12 new records

  Table: orders
  | id   | user_id | total  | status   | created_at                  |
  |------|---------|--------|----------|----------------------------|
  | 5001 | 1001    | 123.45 | pending  | 2026-01-14 10:05:28.123456 |
  | 5002 | 1002    | 456.78 | pending  | 2026-01-14 10:05:29.234567 |
  ...
  ... and 2 more records

NO CHANGES:
  products, categories, settings
```

**Verbose Mode Features:**
- Displays actual record data in an aligned text table format
- Shows column names and values for each new record
- NULL values displayed as `<NULL>`, empty strings as `<empty>`
- Long values automatically truncated (max 40 characters per column)
- By default, shows first 10 records per table (use `--detail-limit` to adjust)
- Use `--detail-limit 0` to show all new records (no limit)

## Command Reference

### `capture` - Capture a database snapshot

Captures the current state of all tables in the database.

**Flags:**
- `--dsn` (required): PostgreSQL connection string
- `--incremental-field` (required): Field name to track changes (e.g., `created_at`, `id`)
- `--output-dir` (optional): Directory to save snapshots (default: `./snapshots`)
- `--row-limit` (optional): Maximum rows to capture per table (default: `100`, `0` = unlimited)
- `--exclude-tables` (optional): Comma-separated list of tables to skip

**Examples:**

```bash
# Basic usage
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at"

# Exclude specific tables
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "id" \
  --exclude-tables "logs,temp_data,cache"

# Custom output directory
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --output-dir /path/to/snapshots

# Capture all rows (unlimited)
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --row-limit 0

# Capture 500 rows per table
snapshot-compare capture \
  --dsn "postgres://user:pass@localhost:5432/mydb" \
  --incremental-field "created_at" \
  --row-limit 500
```

### `compare` - Compare two snapshots

Compares two snapshot files and reports what changed.

**Flags:**
- `--before` (required): Path to the "before" snapshot JSON file
- `--after` (required): Path to the "after" snapshot JSON file
- `--output` (optional): Save comparison report to a file
- `--verbose` / `-v` (optional): Show detailed record data for new records
- `--detail-limit` (optional): Maximum records to display per table in verbose mode (default: 10, 0 = unlimited)

**Examples:**

```bash
# Basic comparison (shows counts only)
snapshot-compare compare \
  --before ./snapshots/snapshot-2026-01-14-100000.json \
  --after ./snapshots/snapshot-2026-01-14-100530.json

# Verbose comparison (shows detailed record data)
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  --verbose

# Verbose with custom detail limit (show 20 records per table)
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  -v \
  --detail-limit 20

# Show all new records (no limit)
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  --verbose \
  --detail-limit 0

# Save report to file
snapshot-compare compare \
  --before snapshot1.json \
  --after snapshot2.json \
  --output report.txt
```

## Use Cases

### Database Migration Validation

```bash
# Before migration
snapshot-compare capture --dsn "..." --incremental-field "created_at"

# Run migration
./run-migration.sh

# After migration
snapshot-compare capture --dsn "..." --incremental-field "created_at"

# Compare
snapshot-compare compare --before snapshot1.json --after snapshot2.json
```

### API Testing

Verify that your API endpoints have the expected side effects on the database:

```bash
# Before API call
snapshot-compare capture --dsn "..." --incremental-field "id"

# Execute API request
curl -X POST http://localhost:8080/api/users -d '{"name":"John"}'

# After API call
snapshot-compare capture --dsn "..." --incremental-field "id"

# Verify changes
snapshot-compare compare --before snapshot1.json --after snapshot2.json
```

### Debugging Production Issues

Capture database state before and after a problematic operation to understand what changed:

```bash
snapshot-compare capture --dsn "..." --incremental-field "created_at"
# Reproduce the issue
snapshot-compare capture --dsn "..." --incremental-field "created_at"
snapshot-compare compare --before snapshot1.json --after snapshot2.json
```

## Connection String Format

PostgreSQL connection strings follow this format:

```
postgres://username:password@hostname:port/database?sslmode=disable
```

Examples:
- `postgres://admin:secret@localhost:5432/myapp`
- `postgres://user:pass@db.example.com:5432/production?sslmode=require`

## Incremental Field Guidelines

The incremental field should be:
- **Immutable**: Values never change once set (e.g., `created_at`, `id`)
- **Monotonically increasing**: New records have higher values (timestamps, auto-increment IDs)
- **Present in most tables**: Tables without this field are automatically skipped

Good choices:
- `created_at` (timestamp)
- `id` (auto-increment integer)
- `inserted_at` (timestamp)

Bad choices:
- `updated_at` (changes on updates)
- `status` (changes frequently)
- `name` (not monotonic)

## Row Limit Configuration

By default, snapshots capture **100 rows per table** to keep file sizes manageable and improve performance.

### Why Limit Rows?

- **Smaller snapshots**: 100 rows = ~4 MB vs unlimited = ~766 MB (172x smaller)
- **Faster captures**: Less data to fetch and serialize
- **Sufficient for comparison**: New records are typically at the end (highest incremental field values)
- **More practical**: Large files are slow to load and compare

### When to Use Different Limits

**Default (100 rows)**: Best for most use cases
- Quick snapshots for CI/CD pipelines
- Frequent comparisons during development
- Detecting recent changes only

**Higher limit (500-1000 rows)**: When you need more history
- Capturing more context around changes
- Verifying batch operations
- Longer time windows between snapshots

**Unlimited (0)**: When you need complete data
- Full database audits
- Regulatory compliance snapshots
- Archival purposes
- Small databases (< 10K total rows)

### Performance Impact

| Row Limit | Total Rows | File Size | Capture Time |
|-----------|------------|-----------|--------------|
| 100 (default) | 2,922 | 4.45 MB | ~2 seconds |
| 500 | ~15,000 | ~20 MB | ~5 seconds |
| 0 (unlimited) | 531,773 | 766 MB | ~30 seconds |

*Based on a 70-table database with mixed table sizes*

## Current Limitations

- **PostgreSQL only**: No support for MySQL, SQLite, or other databases (yet)
- **NEW records only**: Only detects newly inserted records, not modifications or deletions
- **Single incremental field**: One field name applies to all tables

## Troubleshooting

### "Connection timeout" or "Connection refused"

Check that:
- PostgreSQL is running
- Connection string is correct
- Host and port are accessible
- Firewall allows the connection

### "Table skipped: no incremental field"

This is normal. Tables without the specified incremental field are automatically skipped. Either:
- Add the field to those tables, or
- Use a different field name that exists in more tables

### "Permission denied"

The database user needs SELECT permission on all tables:

```sql
GRANT SELECT ON ALL TABLES IN SCHEMA public TO your_username;
```

## Contributing

Contributions are welcome! Please see [CLAUDE.md](CLAUDE.md) for detailed architecture and development guidelines.

## License

MIT License - see LICENSE file for details
