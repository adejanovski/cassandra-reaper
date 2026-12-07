# RGO-30: RepairManager

**Estimate:** 2d · **Depends on:** RGO-26 · **Spec:** Architecture → Repair engine; Open question (concurrency caps)

## Scope
Complete `internal/service/repair_manager.go` (`service/RepairManager.java`, 581 lines). RGO-25
already did the executor, runner registry, `scheduleRetry`, `submitSegment`, and `removeRunner`.
- `create(...)`: two constructors. Keep `repairRunThreads` and `maxParallelRepairs` as given
  (README "Open decisions").
- `resumeRunningRepairRuns()`: on startup, resume RUNNING runs and handle PAUSED ones. Drop the
  leader-election paths (`takeLead`/`renewLead`/`releaseLead` and their timers and counters,
  which are distributed-only), but keep the single-instance branches of
  `abortAllRunningSegmentsWithNoLeader` ("no repair runner and no distributed storage" → abort),
  `abortAllRunningSegmentsInKnownPausedRepairRuns`, `resumeUnknownPausedRepairRuns`,
  `abortSegmentsWithNoLeader[Incremental|NonIncremental]`, and `repairUnitIsNonSubrangeIncremental`.
  Comment each dropped branch with `// dropped: distributed-only`.
- `abortSegment(runId, segmentId)`, `abortSegments(segments, run)`
- `startRepairRun(run)`: NOT_STARTED and PAUSED → RUNNING, with the state checks and error messages.
- `startRunner`, `countRepairRunnersForCluster`, `pauseRepairRun`, `abortRepairRun`
- `updateRepairRunIntensity(run, intensity)`: only allowed in certain states. Copy them.
- `clearAllRepairRunners`, `close()`: cancel the runners' contexts and wait for goroutines with a
  timeout, matching Dropwizard's lifecycle stop.

## Tests
Port `RepairManagerTest` (6 cases): `abortRunningSegmentWithNoLeader` and
`doNotAbortRunningSegmentWithLeader` are distributed-only, so skip them with a reason unless they
reduce to the single-instance path. Port `doNotAbortRunningSegmentWithRepairRunnerAndNoDistributedStorage`,
`abortRunningSegmentWithNoRepairRunnerAndNoDistributedStorage`, `updateRepairRunIntensityTest`,
and `countRepairRunnersPerClusterTest`.

## Acceptance criteria
- Ported cases pass under `-race`.
- On restart with a RUNNING run in the DB, the run resumes and its RUNNING segments are aborted,
  then retried. Integration test using a file DB.
