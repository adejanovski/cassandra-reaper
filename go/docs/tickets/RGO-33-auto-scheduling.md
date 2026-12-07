# RGO-33: ClusterRepairScheduler and AutoSchedulingManager

**Estimate:** 1.5d · **Depends on:** RGO-32 · **Spec:** Anti-goals ("auto-scheduling")

## Scope
- `internal/service/cluster_repair_scheduler.go` (`service/ClusterRepairScheduler.java`, 210 lines):
  `scheduleRepairs(cluster)`, `nextActivationStartDate(index)` (spread over
  `scheduleSpreadPeriod` from `timeBeforeFirstSchedule`), `deleteRepairSchedule(cluster, keyspace)`
  for keyspaces that no longer exist, `keyspaceCandidateForRepair` (system keyspaces excluded,
  `excludedKeyspaces`, keyspaces with no tables), and `createRepairSchedule` (adaptive,
  incremental, percent-unrepaired threshold from the auto-scheduling config).
  Copy the exact list of system keyspaces.
- `internal/service/auto_scheduling_manager.go` (`service/AutoSchedulingManager.java`, 82 lines):
  `start` only when `REAPER_AUTO_SCHEDULING_ENABLED`, initial delay `initialDelayPeriod`, period
  `periodBetweenPolls`. `run()` iterates clusters and skips `excludedClusters`. A failure on one
  cluster does not stop the others.

## Tests
Port `ClusterRepairSchedulerTest` (8 cases) and `AutoSchedulingManagerTest` (2 cases).

## Acceptance criteria
- 10/10 pass.
