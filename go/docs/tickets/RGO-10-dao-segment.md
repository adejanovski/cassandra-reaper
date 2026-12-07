# RGO-10: RepairSegment DAO

**Estimate:** 2d · **Depends on:** RGO-05, RGO-09 · **Spec:** Architecture → Storage; engine correctness depends on it

## Why
The repair engine's segment selection and its topology-change recovery (RGO-27) rest on this
DAO's semantics, including the conditional updates Java uses as compare-and-set.

## Scope
`internal/storage/repair_segment_dao.go`, porting `storage/repairsegment/MemoryRepairSegmentDao.java`
(`IRepairSegmentDao`):
- `addRepairSegments(builders, runId)`: append-only batch insert (see the
  `testAddRepairSegments_IsAppendOnly` expectation in `RepairRunnerSegmentSplittingTest`).
- `updateRepairSegment`, `updateRepairSegmentUnsafe`: copy the difference exactly (the safe
  variant checks a lock or state first).
- `updateRepairSegmentStateConditional(...)`: the three SQL variants
  (`UPDATE ... WHERE id = ? AND state = ?` with or without `start_time`/`end_time`). Return
  whether a row changed.
- `getRepairSegment(runId, segmentId)`, `getRepairSegmentsForRun`,
  `getSegmentsWithState(runId, state)`, `getSegmentAmountForRepairRun`,
  `getSegmentAmountForRepairRunWithState`, and `getRepairSegmentByTokenRange(...)` (exact match
  rules on start/end tokens and multi-range segments).
- `getNextFreeSegments(runId)`: NOT_STARTED segments whose replicas are disjoint from the nodes
  locked for that run. Lock keys come from RGO-11's lock manager; Java extracts the node from a
  `replica + runId` key string. Keep the same key format, or expose a cleaner
  `LockedNodesForRun(runId)` with the same result.
- Row mapping: `token_ranges` JSON (RGO-05), `replicas` JSON map, `host_id` UUID BLOB,
  `start_token`/`end_token` as decimal strings, `fail_count`.

## Tests
- Port `storage/repairsegment/MemoryRepairSegmentDaoTest.java`.
- Port the semantics checked by `CassandraRepairSegmentDaoConditionalUpdateTest.java` against
  the SQLite DAO: conditional update succeeds when the state matches and fails when it doesn't.
- The DAO tests inside `RepairRunnerSegmentSplittingTest` (`testDao*`, `testConditionalUpdateToDone_*`,
  `testAddRepairSegments_IsAppendOnly`, `testBatchSegmentCreation`) may be ported here or in RGO-29.
  Say which in the PR.

## Acceptance criteria
- Ported tests pass under `-race`, with concurrent conditional updates from several goroutines
  (only one wins).
