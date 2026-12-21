# RGO-12: Java-written `reaper.db` compatibility test

**Estimate:** 1.5d · **Depends on:** RGO-11 · **Spec:** Verification → Data compatibility test; Anti-goal "Losing clusters, schedules or run history"

## Scope
1. **Fixture generation (Java side).** A script `go/internal/storage/testdata/java-db/generate.sh`
   that starts the current Java Reaper image (SQLite storage) against a throwaway Cassandra with
   the Management API, or uses a JUnit test that drives `MemoryStorageFacade` directly. The
   second is simpler and doesn't need Cassandra; pick it unless real-run data is needed. It
   produces a `reaper.db` with:
   - 2 clusters (one with seed hosts and properties set, one with JMX credentials set, so Go
     carries them through untouched)
   - repair units covering every option: incremental, subrange incremental, nodes, datacenters,
     blacklisted tables, thread count, timeout
   - schedules: ACTIVE, PAUSED, adaptive, with run history and `last_run`
   - runs in every `RunState`, with segments in every `State`, including multi-range
     (coalesced) segments, replicas, `host_id` and fail counts
   - a `diag_event_subscription` row
   Commit the generated `reaper.db` (a few hundred KB at most) and a `golden.json` dump: the
   Java view of every entity, serialized by Java's own DAOs.
2. **Go test.** Open the fixture (a copy) with Go storage, read every entity, and compare to
   `golden.json` field by field.
3. **Round-trip test.** Go writes updates (state change, run history append, a new run with
   segments) to the copy. A Java test, run in the contract CI job (RGO-45), opens the result and
   reads it without error. This proves rollback works. If wiring Java into CI is too much for
   this ticket, write the Java side and hand it to RGO-45.
4. Check that `diag_event_subscription` rows and cluster JMX columns are byte-identical after Go has run.

## Acceptance criteria
- The Go test passes in CI.
- The fixture's regeneration steps are documented.
- Any field that cannot round-trip is a bug in RGO-07–RGO-11. Fix it there and do not paper over it here.
