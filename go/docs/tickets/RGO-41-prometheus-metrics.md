# RGO-41: Prometheus metrics with Java-compatible names

**Estimate:** 2d · **Depends on:** RGO-35, RGO-30, RGO-31 · **Spec:** Architecture → Metrics

## Why
Dashboards and alerts (k8ssandra ships Grafana dashboards) query the names Java exports today
through Dropwizard and `simpleclient_dropwizard` with a custom sample builder. Repair metric names
and labels must stay identical.

## Scope
Package `internal/metrics`.
1. **Registry facade with Dropwizard semantics.** The engine registers metrics by dotted
   Dropwizard name (`io.cassandrareaper.service.RepairRunner.segmentsDone.<cluster>.<ks>.<runId>`),
   as in Java. The facade provides `Gauge(name, func() float64)`, `Counter(name)`,
   `Timer(name)`, `Histogram(name)`, `Remove(name)`, `Names()` (used by
   `SchedulingManager.cleanupMetricsRegistry`), and `Ignore(name)` / `Unignore(name)`
   (`PrometheusMetricsFilter`).
2. **Prometheus exposition** on the admin port at `/prometheusMetrics`, via a custom
   `prometheus.Collector` that converts the facade's metrics the way `DropwizardExports` does with
   `PrometheusMetricsConfiguration.getCustomSampleMethodBuilder()`:
   - Mapper configs from `metrics/PrometheusMetricsConfiguration.java`. Copy every one:
     `RepairRunner.segmentsDone|segmentsTotal|millisSinceLastRepair|repairProgress.*.*.*`
     → labels `cluster`, `keyspace`, `repairid` (plus legacy `runid` on `millisSinceLastRepair`);
     `RepairScheduleService.millisSinceLastRepairForSchedule|unfulfilledRepairSchedule.*.*.*`
     → `cluster`, `keyspace`, `scheduleid`;
     `SegmentRunner.repairing|postpone|runRepair.*.*.*` → copy their labels. Read the whole
     file; the list above may be incomplete.
   - Unmapped names: sanitise as the simpleclient does (non-`[a-zA-Z0-9:_]` → `_`).
   - Type conversion as `DropwizardExports` does it: gauge → gauge; counter → gauge (simpleclient
     0.x) or counter (check the version in the pom); timer → summary in **seconds** with quantiles
     0.5, 0.75, 0.95, 0.98, 0.99, 0.999 plus `_count`; histogram → summary; meter → `_total`.
     **Capture `/prometheusMetrics` from Java during a repair** and match names, types, label
     sets, and units, so the guesses above don't stand.
   - Filter out metrics in the ignore set.
3. **Runtime metrics.** Add `collectors.NewGoCollector()` and `NewProcessCollector()`. Java's
   `jvm_*` metrics disappear; document it in the release notes draft (`go/docs/release-notes.md`).
4. **Inventory.** `go/docs/metrics.md` lists every metric name Java exports in a k8ssandra
   deployment (taken from the capture), with the Go status: same, removed (with reason, e.g. Heart
   thread-pool gauges, JMX, Dropwizard Jetty/JVM metrics), or new.
5. Wire the remaining registrations into the engine: RepairRunner and SegmentRunner (RGO-23–26),
   RepairScheduleService (RGO-31), the connection counters (RGO-18), and the `RepairManager.repairDone.DONE`
   counter. Remove any stubs left by earlier tickets.

## Tests
- Unit tests for the name mapping (each mapper config, plus sanitisation).
- A golden test: a registry populated like a running repair produces exposition text equal to a
  committed Java capture, after filtering out JVM and Jetty families.

## Acceptance criteria
- `go/docs/metrics.md` exists and is reviewed.
- The golden test passes.
