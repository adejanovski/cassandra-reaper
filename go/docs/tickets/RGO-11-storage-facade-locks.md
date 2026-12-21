# RGO-11: Storage facade, replica locks, percent-repaired store

**Estimate:** 1.5d · **Depends on:** RGO-10 · **Spec:** Architecture → Storage, Architecture → Repair engine ("locks ... collapse to in-process mutual exclusion")

## Scope
1. `storage.Storage`: the Go equivalent of `IStorageDao` / `MemoryStorageFacade`. It exposes the
   DAOs and:
   - `LockRunningRepairsForNodes(runID, segmentID, replicas) bool`
   - `RenewRunningRepairsForNodes(...) bool`
   - `ReleaseRunningRepairsForNodes(...) bool`
   - `GetLockedSegmentsForRun(runID) set`
   - `GetLockedNodesForRun(runID) set` (used by RGO-10)
   - `IsStorageConnected() bool`
   - `Close()`
2. Port `storage/memory/ReplicaLockManagerWithTtl.java` (209 lines) as is: per-run replica
   locks with TTL (default lead TTL 90 000 ms, `MemoryStorageFacade.DEFAULT_LEAD_TTL`),
   `cleanupExpiredLocks`, and the run→segments index. These locks are **not** multi-instance
   coordination. They stop two segments of the same run from hitting one replica, so they stay.
   Use the injected clock for TTL.
3. Percent-repaired metrics store: port `storage/metrics/MemoryMetricsDao.java`
   (`getPercentRepairedMetrics(cluster, scheduleId, since)`, `storePercentRepairedMetric`).
   Java keeps these **in memory**, not in SQLite. Keep that behavior.
4. Drop `IDistributedStorage`, `IOperationsDao`, `ISnapshotDao`, and `IEventsDao` (the
   diag-event table stays in the schema, untouched).

## Tests
- Port `storage/memory/ReplicaLockManagerWithTtlTest.java` with the fake clock.
- Port the non-EclipseStore parts of `storage/MemoryStorageFacadeTest.java`.

## Acceptance criteria
- Ported tests pass under `-race`.
- `Storage` is the only type the engine and API use for persistence. They never touch `*sql.DB` directly.
