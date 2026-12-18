# RGO-09: RepairRun and RepairSchedule DAOs

**Estimate:** 2d · **Depends on:** RGO-08 · **Spec:** Architecture → Storage

## Scope
`internal/storage/repair_run_dao.go` and `internal/storage/repair_schedule_dao.go`.

From `storage/repairrun/MemoryRepairRunDao.java` (`IRepairRunDao`):
`addRepairRun(builder, segments)` (inserts the run, then its segments through the segment DAO;
keep the ordering and transactionality), `updateRepairRun(run[, updateRepairState])`,
`getRepairRun`, `getRepairRunsForCluster(name, limit)` (ordered by `creation_time DESC`),
`getRepairRunsForClusterPrioritiseRunning`, `getRepairRunsForUnit`, `getRepairRunsWithState`,
`getRepairRunIdsForCluster` (a sorted set; copy the UUID ordering Java uses, which may be
time-based UUID ordering), `deleteRepairRun` (cascade to segments), and `getClusterRunStatuses`
(builds `RepairRunStatus`; take its fields from RGO-37 or return a raw struct that RGO-37 renders).

From `storage/repairschedule/MemoryRepairScheduleDao.java` (`IRepairScheduleDao`):
`addRepairSchedule`, `getRepairSchedule`, `getRepairSchedulesForCluster(name[, incremental])`,
`getRepairSchedulesForKeyspace`, `getRepairSchedulesForClusterAndKeyspace`,
`getAllRepairSchedules`, `updateRepairSchedule`, `getClusterScheduleStatuses`, and
`deleteRepairSchedule` (Java may mark the schedule DELETED rather than removing the row; copy
exactly).

Encoding details: `run_history` is a JSON array of UUIDs and `last_run` a UUID BLOB; `tables` is
a JSON set; `adaptive`/`adaptive_schedule` are 0/1; `intensity` is REAL; `repair_parallelism` is
stored by name.

## Tests
Port `storage/repairrun/MemoryRepairRunDaoTest.java` and
`storage/repairschedule/MemoryRepairScheduleDaoTest.java`.

## Acceptance criteria
- Ported tests pass.
- List orderings match Java for equal timestamps, with an explicit test. The UI and
  `reaper-client-go` see these orderings.
