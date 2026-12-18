# RGO-04: Core domain model

**Estimate:** 2d · **Depends on:** RGO-01 · **Spec:** Architecture → Repair engine (the engine works on these types)

## Why
The engine, storage, and API all share these types. They must carry the same fields, defaults,
invariants, and enum orders as Java, because the engine port relies on them line by line.

## Scope
Package `internal/core`. Port these files from `src/server/src/main/java/io/cassandrareaper/core/`:

| Java | Notes |
|---|---|
| `Cluster.java`, `ClusterProperties.java` | Keep `State {UNKNOWN, ACTIVE, UNREACHABLE}`, `toSymbolicName`, seed host handling. Drop JMX credentials but keep `jmx_username`/`jmx_password` columns round-tripping unchanged in storage (RGO-08). Keep `DEFAULT_JMX_PORT` only if JSON exposes `jmx_port`. |
| `RepairUnit.java` | Builder semantics, equality used by `getRepairUnit(Builder)`, defaults. |
| `RepairRun.java` | `RunState` **in this exact order**: RUNNING, PAUSED, NOT_STARTED, ERROR, DONE, ABORTED, DELETED. The order is used to sort runs for the UI. Keep `isActive()`, `isTerminated()` and the other helpers, plus the `with()` copy-builder and its validation (e.g. which state transitions require which timestamps). |
| `RepairSegment.java` | `State` order NOT_STARTED, RUNNING, DONE, STARTED (do not reorder). Keep the builder and `with()`, token ranges, replicas map, `hostID`, fail count. |
| `RepairSchedule.java`, `EditableRepairSchedule.java` | `State {ACTIVE, PAUSED, DELETED}`, run history, adaptive, `percentUnrepairedThreshold`, `nextActivation`. |
| `RepairType.java` | SUBRANGE_FULL, INCREMENTAL, SUBRANGE_INCREMENTAL; `getRepairType()` returns the lowercase name. |
| `Segment.java` | Depends on `RingRange`. Define the type here and implement it in RGO-05, or move both into RGO-05. Keep it in one place. |
| `Node.java`, `Table.java` | |
| `PercentRepairedMetric.java` | Used by Heart and the percent_repaired endpoint. |
| `CompactionStats.java`, `Compaction.java` | Only the fields the engine reads (pending compactions). |
| `GenericMetric.java` | Needed by the metrics proxy (RGO-17). |
| `RepairParallelism` | Java uses `org.apache.cassandra.repair.RepairParallelism` (SEQUENTIAL, PARALLEL, DATACENTER_AWARE). Recreate it here with the same names. |

Do not port: `Snapshot`, `DiagEventSubscription` (but keep its table untouched), `JmxCredentials`,
`JmxStat`, `ThreadPoolStat`, `DroppedMessages`, `MetricsHistogram`.

Also port `ReaperException` as a Go error type (`core.ReaperError`) carrying a message and a cause.

### Design notes
- Java immutables with builders become Go structs with value semantics, plus a `With...` copy
  helper where Java uses `with()`. Validation in Java `build()` methods (Preconditions) becomes
  a `Build() (T, error)` or a panic; follow what callers expect. A Java `IllegalStateException`
  that callers catch must become an error.
- Use `time.Time` with millisecond truncation everywhere: SQLite stores millis, and JSON uses
  seconds or ISO without millis.
- UUIDs: a 16-byte `[16]byte` type with `String()` and parsing, written here so it adds no
  dependency. Must accept the same forms Java's `UUID.fromString` accepts in path params.
- Tokens: `*big.Int`.
- Do not add JSON tags here. API JSON lives in view models (RGO-37), and storage JSON in RGO-07.

## Tests
Port `src/server/src/test/java/io/cassandrareaper/core/ClusterTest.java`,
`RepairRunTest.java` and `EditableRepairScheduleTest.java`. Add a test asserting the enum orders.

## Acceptance criteria
- All listed types exist, with field-for-field parity documented in a comment table at the top of each file.
- Ported core tests pass.
