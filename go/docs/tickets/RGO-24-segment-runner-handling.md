# RGO-24: SegmentRunner, status handling, timeouts, intensity delay

**Estimate:** 2d · **Depends on:** RGO-23 · **Spec:** Anti-goals (intensity, failures, hangs)

## Scope
Second half of `service/SegmentRunner.java` (lines ~540–909):
- `handle(repairNo, status, progress, message, proxy)`: the `RepairStatusHandler`
  implementation. Port the ProgressEventType state machine: START → RUNNING bookkeeping;
  SUCCESS / ERROR / ABORT / COMPLETE transitions; the segment DONE or postponed with fail count;
  `failedSegments` handling; the condition signalled to wake `processTriggeredSegment`. Handle
  out-of-order notifications as Java does.
- `handleJmxNotificationForCassandra22`: Java still routes the Cassandra 2.2 path through here,
  and the HTTP proxy may deliver `status` as empty. Port the branch structure as is, with the
  JMX naming, so `outOfOrder*Cass22` tests port 1:1. Add a comment that only the
  `progress` path is reachable via the Management API, unless reading the code shows otherwise.
- `tryClearSnapshots(message)`: called when repair fails because of snapshots. The snapshot
  feature is dropped, but this is repair behavior. Keep it if it calls a proxy method that the
  Management API client covers (`clearSnapshots`). If it does, add that operation to RGO-13's
  trimmed spec. If not, keep a no-op with a log line and explain in the PR. Resolve with the
  reviewer, since `clearSnapshotTest` / `clearSnapshotFailTest` depend on it.
- `intensityBasedDelayMillis(intensity)`: the post-segment delay
  `(duration / intensity) - duration`, and error handling when the duration can't be computed.
  The `RepairRunner` reads this delay; check how it's applied.
- `postponeCurrentSegment`

## Tests
Port the remaining `SegmentRunnerTest` cases: `successTest`, `failureTest`,
`outOfOrderSuccessCass22Test`, `outOfOrderFailureTestCass22`, `testIntensityBasedDelayIsApplied`,
`testIntensityBasedDelayExceptionHandling`, `failComputingIntensityDelayTest`, `clearSnapshotTest`,
`clearSnapshotFailTest`.

## Acceptance criteria
- All 14 `SegmentRunnerTest` cases, across RGO-23 and this ticket, pass under `-race`.
