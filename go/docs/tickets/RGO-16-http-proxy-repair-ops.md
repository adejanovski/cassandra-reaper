# RGO-16: HTTP management proxy, repair trigger, job poller, notifications

**Estimate:** 2d · **Depends on:** RGO-15 · **Spec:** Anti-goals (repair behavior), Architecture → Management API client

## Why
This is how a segment's repair is started and how Reaper learns that it finished. The segment
runner's timing and state transitions depend on the notification semantics matching Java exactly.

## Scope
Port from `HttpCassandraManagementProxy.java`:
- `triggerRepair(keyspace, parallelism, columnFamilies, repairType, datacenters, handler, associatedTokens, repairThreadCount) (int, error)`:
  - Build `RepairRequest`: `fullRepair = repairType.isFull()`, keyspace, tables, parallelism by
    name, `repairThreadCount`, and `associatedTokens` **only when `repairType.isSubrange()`**,
    otherwise an empty list (commit 41d76351). Tokens are sent as int64 (`longValue()`). Note
    that `datacenters` is not sent; keep it that way.
  - `repairNo = parseInt(jobId[7:])` (jobId is `repair-N`). Register the handler, a
    per-repair single-thread executor (in Go, a goroutine reading from a buffered channel, which
    preserves per-repair ordering), and a `JobStatusTracker{latestNotificationCount}`.
- `removeRepairStatusHandler(repairNo)`: remove from the tracker first, then the handler, then
  stop the executor. Copy the ordering comment.
- `cancelAllRepairs` → `deleteRepairsV2`.
- Job poller: `scheduleJobPoller(pollInterval)` uses fixed delay, initial delay
  `2*pollInterval`, then every `pollInterval` ms. Find the interval value in the connection
  factory. For each tracked job, `getJobStatus(id)`:
  - skip with a warning on `statusChanges == nil`
  - dispatch only the new `statusChanges[current:available]` in order, incrementing the count
    after each
  - skip malformed ids (`repair-` prefix)
  - unknown `ProgressEventType` → warn and skip
  - a missing executor or handler (concurrent removal) → warn and skip
  - a `RuntimeException` on one entry → warn and continue with the others
- `dispatchNotification` calls `RepairStatusHandler.handle(repairNo, Optional.empty(),
  Optional.of(progressType), message, this)`. Copy the exact arguments from the Java code after
  line 700.
- Port `management/RepairStatusHandler.java` as a Go interface, and `ProgressEventType` (START,
  PROGRESS, ERROR, ABORT, SUCCESS, COMPLETE, NOTIFICATION) as a Go enum in `internal/management`.

## Tests
- Port the trigger, poller, and notification cases of `HttpCassandraManagementProxyTest`.
- `-race` test: 50 concurrent repairs, with notifications arriving out of order across repairs
  but in order within each repair. Check per-repair ordering and that removal during dispatch
  causes no panic.
- Test that subrange vs non-subrange requests send or omit tokens.

## Acceptance criteria
- Ported cases pass under `-race`.
- Requests sent to a recording `httptest.Server` have bodies that match Java's byte for byte,
  as JSON-equal. Capture Java's bodies once.
