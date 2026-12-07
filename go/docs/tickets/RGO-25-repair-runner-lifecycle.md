# RGO-25: RepairRunner, lifecycle, end states, retry, adaptive, metrics

**Estimate:** 2d · **Depends on:** RGO-24 · **Spec:** Anti-goals (adaptive schedules, run states), Architecture → Metrics

## Scope
`internal/service/repair_runner.go`, part 1 of `service/RepairRunner.java` (1798 lines).
Translate:
- constructors / `create`, `getClusterName`, `isRunning`, `getRepairRunId`, `getCluster`
- `run()` (lines 252–311): the per-tick entry point, and its error and finally handling
- `getRunningRepairRunIds`, `isAllowedToRun`: the `maxParallelRepairs` cap per cluster
- `start()`, `updateClusterNodeList()`
- `endRepairRun()`: the DONE transition, the `millisSinceLastRepair` gauge, the
  `RepairManager.repairDone.DONE` counter, `updateScheduleMetricsIfScheduled`,
  `maybeAdaptRepairSchedule`, `schedulingManager.maybeRegisterRepairRunCompleted`, and
  `killAndCleanupRunner`
- `maybeScheduleRetryOnError()` (`scheduleRetryOnError` / `scheduleRetryDelay`)
- adaptive: `maybeAdaptRepairSchedule`, `tuneAdaptiveRepair(percentExtendedSegments, maxSegmentDuration)`,
  `reduceSegmentsPerNodeToScheduleForUnit`, `raiseTimeoutOfUnit`,
  `addSegmentsPerNodeToScheduleForUnit`, `getScheduleForRun`
- `handleResult(segmentId)`, `updateLastEvent`, `killAndCleanupRunner`
- `registerMetric`, `metricName(...)` (the two variants), the `segmentsDone`/`segmentsTotal`/
  `repairProgress` gauges, and the `PrometheusMetricsFilter.ignoreMetric` calls. The Go
  equivalent is a hook in RGO-41.

**RepairManager surface needed here.** RepairRunner calls into RepairManager: `scheduleRetry`,
`submitSegment`, `removeRunner`, the runner registry. Implement those parts of
`internal/service/repair_manager.go` in this ticket: the scheduled executor with
`REAPER_REPAIR_RUN_THREADS` workers, scheduling at `repairManagerSchedulingIntervalSeconds`, and
the runner map. Leave the rest to RGO-30.

`startNextSegment` and below are RGO-26, and topology is RGO-27. Stub them with a `TODO(RGO-26)`
so this ticket compiles.

## Tests
Port these `RepairRunnerTest` cases: `adaptiveRepairReduceSegmentsTest`, `adaptiveRepairAddSegmentsTest`,
`adaptiveRepairRaiseTimeoutTest`, `notAdaptiveScheduleTest`, `isAllowedToRunTest`,
`isNotAllowedToRunTest`, `testGetRunningRepairRunIds`, `testGetRunningRepairRunIdsEmpty`.

## Acceptance criteria
- Listed cases pass under `-race`.
- Metric names registered match Java (string-compare test).
