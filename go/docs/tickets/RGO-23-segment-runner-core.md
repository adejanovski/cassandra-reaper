# RGO-23: SegmentRunner, lifecycle, trigger, postpone, abort

**Estimate:** 2d · **Depends on:** RGO-22 · **Spec:** Architecture → Repair engine; Anti-goals (failures, timeouts, busy hosts)

## Scope
`internal/service/segment_runner.go`, first half of `service/SegmentRunner.java` (909 lines).
Translate lines 1–540:
- `create(...)`, its preconditions, and the `alreadyRunningSegmentRunnerCreationFailure` rule
- `postponeSegment`, `postpone` (fail count, state reset, the `postpone` metric named by
  `metricNameForPostpone`), `abort` (static and instance)
- `parseRepairId(message)`
- `run()` and `runRepair()`: lock replicas through storage (RGO-11), check the segment is still
  NOT_STARTED, connect to a coordinator, check `canRepair` conditions (busy hosts, pending
  compactions above `maxPendingCompactions`, already-running repairs), set the segment
  RUNNING, call `triggerRepair` with the right `RepairType` (subrange full / incremental /
  subrange incremental) and token ranges, then wait.
- `processTriggeredSegment`: the wait loop and the timeout (`hangingRepairTimeoutMins` and the
  unit's `timeout`). The Java `SimpleCondition` (`service/SimpleCondition.java`, port it) becomes
  a channel or `sync.Cond` with the same timeout semantics.
- `takeLead`, `renewLead`, `releaseLead`: on single-instance SQLite storage these use the
  replica locks of RGO-11. Translate only the non-distributed branches. `countRunningReapers()`
  returns 1.
- metric name helpers (`metricNameForRepairing`, `metricNameForRunRepair`) and `getOpenFilesAmount`
  (the `openFiles` histogram; read `/proc/self/fd` on Linux, 0 elsewhere).

Logging: keep the info-level messages about segment start and finish, and postpone reasons.
Operators grep for them.

## Tests
Port these `SegmentRunnerTest` cases: `parseRepairIdTest`, `alreadyRunningSegmentRunnerCreationFailure`,
`triggerFailureTest`, `nothingToRepairTest`, `timeoutTest`. The rest go in RGO-24.

## Acceptance criteria
- Listed cases pass under `-race`.
- No goroutine leaks (use `go.uber.org/goleak` in tests only, or a hand-written check).
