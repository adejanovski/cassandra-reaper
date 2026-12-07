# RGO-07: SQLite bootstrap, migrations, encodings

**Estimate:** 1.5d · **Depends on:** RGO-01 · **Spec:** Constraints (SQLite path, schema), Architecture → Storage, "rollback to Java stays possible"

## Why
Go must open a `reaper.db` written by Java, and Java must still open it after Go has run.

## Scope
Package `internal/storage`.

1. **Open.** `Open(dir string) (*DB, error)`:
   - An empty `dir` means in-memory (`file::memory:?cache=private` semantics, one DB per open).
     Tests use this.
   - Otherwise create `dir` if missing and open `dir/reaper.db` with `modernc.org/sqlite`.
   - Java uses one connection in autocommit mode (`MemoryStorageFacade`). Use
     `db.SetMaxOpenConns(1)` to keep the same serialization semantics, unless a later ticket
     proves concurrency is safe. Document the choice.
   - PRAGMAs: check which ones Java sets (none beyond the driver defaults, as far as we know).
     Turn on `foreign_keys` **only if** the Java SQLite JDBC driver does, since cascade deletes
     on `repair_segment` depend on it. Verify by reading `sqlite-jdbc` defaults and
     testing against a Java-written DB. A mismatch here changes delete behavior.
2. **Migrations.** Port `storage/sqlite/SqliteMigrationManager.java`:
   - `schema_version(version, applied_at)` table; current version is `MAX(version)`.
   - Migration file naming: Java hard-codes `/db/sqlite/%03d_init_schema.sql`. Mirror the same
     naming, and apply files with a version above the current one in order, inside the same
     transaction semantics as Java. Record `applied_at` in epoch millis.
   - Go embeds a **copy** of `src/server/src/main/resources/db/sqlite/*.sql` under
     `internal/storage/migrations/`. `go:embed` cannot read outside the module. Add a test that
     fails when the copy differs byte-for-byte from the Java originals (test path
     `../../../src/server/src/main/resources/db/sqlite`), so the shared directory stays the
     source of truth.
   - `Migrate(db)` is also what the `schema-migration` subcommand runs (RGO-43).
3. **Encodings** (`internal/storage/encode.go`):
   - UUID ↔ 16-byte BLOB, big-endian most-significant then least-significant bits
     (`UuidUtil.toBytes/fromBytes`). An invalid length reads as NULL/absent, as in Java.
   - Timestamps: INTEGER epoch millis, NULL for absent (`SqliteHelper.toEpochMilli/fromEpochMilli`).
     Also `LocalDate` helpers if any DAO uses them (`toEpochMilliFromLocalDate`).
   - JSON columns: string sets/lists as JSON arrays, string maps as JSON objects, run history as a
     JSON array of UUID strings, token ranges as in RGO-05 (`SqliteHelper.toJson/fromJson`,
     `fromJsonStringCollection`, `JsonParseUtils`). Check how Java writes an empty set, `[]` or
     NULL, and match it exactly.
   - Booleans as 0/1. Enums as `name()` strings (states are stored by name, not ordinal).
   - `SqliteHelper.toLong` tolerance for INTEGER vs REAL vs NULL values.

## Tests
- Byte-equality test for migration files.
- Round-trip tests for each encoder, with golden values captured from Java.
- Opening an existing DB at version 1 is a no-op. Opening an empty file creates the schema.
- Port the relevant cases from `src/server/src/test/java/io/cassandrareaper/storage/sqlite/`.

## Out of scope
EclipseStore migration (dropped). Guard against EclipseStore data in RGO-03.
