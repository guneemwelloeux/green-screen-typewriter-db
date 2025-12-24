# Storage Index Design

## Overview

The storage backend now maintains an index file (`.index.json`) that tracks all document IDs in the collection. This makes `List()` operations fast and makes it easier to implement other storage backends.

## Index File Format

```json
{
  "ids": [
    "uuid-1",
    "uuid-2",
    "uuid-3"
  ]
}
```

**Location:** `data/.index.json` (hidden file)

## Key Features

### 1. Automatic Index Management

The index is automatically maintained:
- **On Save:** ID is added to index (idempotent - won't duplicate)
- **On Delete:** ID is removed from index
- **On Init:** Index is created from existing files if missing

### 2. Thread-Safe Operations

Uses `sync.RWMutex` to protect index operations:
- Multiple readers can read simultaneously
- Writers have exclusive access
- Prevents race conditions

### 3. Atomic Writes

Index updates are atomic:
```go
1. Write to .index.json.tmp
2. Rename to .index.json (atomic on most filesystems)
3. Clean up temp file on error
```

### 4. Self-Healing

If index doesn't exist on startup:
- Scans directory for existing files
- Builds index from discovered files
- Creates `.index.json`

### 5. Rebuild Capability

```go
storage.RebuildIndex() // Manually rebuild from disk
```

Useful if:
- Index gets corrupted
- Files added/removed outside the app
- Index out of sync

## Performance Benefits

**Before (directory scan):**
- O(n) filesystem operations for List()
- Slow on network filesystems
- Very slow on cloud storage (S3)

**After (index):**
- O(1) to read index file
- Single file read for List()
- Fast even on slow storage

## Implementation for Other Backends

The index pattern makes other backends easier:

### S3 Storage Example

```go
type S3Storage struct {
    bucket string
    index  *Index  // Same index structure!
}

func (s *S3Storage) List() ([]string, error) {
    // Just read index from S3 - don't list objects!
    return s.readIndexFromS3()
}

func (s *S3Storage) Save(id string, content []byte) error {
    // Upload object
    s3.PutObject(...)

    // Update index
    s.addToIndex(id)
    s.uploadIndexToS3()
}
```

### Database Storage Example

```go
type PostgresStorage struct {
    db *sql.DB
}

// No index file needed - database has its own indexing!
func (p *PostgresStorage) List() ([]string, error) {
    return p.db.Query("SELECT id FROM documents")
}
```

## Error Handling

Index operations are non-critical:
- Save/Delete succeed even if index update fails
- Warnings logged but operations continue
- Index can be rebuilt if corrupted

**Philosophy:** Data integrity > Index integrity

## Concurrency Notes

**Current Implementation:**
- Safe for concurrent reads
- Safe for concurrent writes (mutex protected)
- Single process only (file-based locking not implemented)

**For Production:**
Consider adding:
- File locking for multi-process safety
- Compare-and-swap for distributed systems
- Version numbers for conflict detection

## Migration from Old Version

No migration needed:
1. Old data directory without index
2. App starts up
3. `initializeIndex()` scans directory
4. Index created automatically
5. Future operations use index

Seamless upgrade! ✅


