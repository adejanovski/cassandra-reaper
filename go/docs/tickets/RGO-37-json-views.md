# RGO-37: JSON view models

**Estimate:** 2d · **Depends on:** RGO-04 · **Spec:** Goal 3 (JSON field names and shapes); Must-not-break list

## Why
`reaper-client-go` and the UI parse these shapes. A renamed field, a changed date format, or
`null` vs absent breaks them silently.

## Scope
Package `internal/api/view`. Port with exact Jackson output:
- `resources/view/RepairRunStatus.java` (and `dateTimeToIso8601`): fields `cause`, `owner`, `id`,
  `cluster_name`, `column_families`, `keyspace_name`, `state`, `creation_time`, `start_time`,
  `end_time`, `pause_time`, `current_time`, `intensity`, `incremental_repair`,
  `subrange_incremental_repair`, `total_segments`, `repair_parallelism`, `segments_repaired`,
  `last_event`, `duration`, `estimated_time_of_arrival`, `nodes`, `datacenters`,
  `blacklisted_tables`, `repair_thread_count`, `repair_unit_id`, `segment_timeout`,
  `adaptive_schedule`. Copy the computed fields: `duration` (the human-readable format from
  Java's `DurationFormatUtils` or equivalent), ETA, and `current_time`.
- `resources/view/RepairScheduleStatus.java`: every `@JsonProperty`, including
  `scheduled_days_between`, `next_activation`, `run_history`, `percent_unrepaired_threshold`,
  `adaptive`, `segment_count_per_node`.
- `resources/view/ClusterStatus.java`: the shape `GET /cluster/{name}` returns, including
  `nodes_status` and the repair run and schedule lists.
- `resources/view/NodesStatus.java`: may be done in RGO-15. Reuse it, and make sure the JSON matches.
- The segment JSON returned by `GET /repair_run/{id}/segments`. Java serializes `RepairSegment`
  directly: check its Jackson annotations, `tokenRange` vs `tokenRanges`, and `replicas`.
- The cluster JSON returned by `GET /cluster` (a list of names) and by `POST/PUT /cluster`.
- `RepairRun`/`RepairSchedule` JSON wherever a resource returns the core object directly.

Rules to verify against Java captures, not assumptions:
- Date format: `ISODateTimeFormat.dateTimeNoMillis()` in UTC (`2026-12-07T10:00:00Z`), and `null`
  vs absent for missing dates.
- Jackson includes nulls by default. Check whether Dropwizard's `ObjectMapper` is configured
  otherwise.
- Enum values as names; UUIDs as lowercase strings.
- Number formatting for `intensity` (`0.9` vs `0.90`) and float rendering in general. Go's
  `encoding/json` writes `0.9`, as does Jackson. Test 1.0, which Jackson renders as `1.0` and Go
  as `1`. **Use a custom marshaller so doubles render as Jackson does.**
- Field order doesn't matter to JSON parsers, but keep Java's order anyway, to make contract
  diffs readable.

## Tests
- Port `resources/view/RepairRunStatusTest`, `RepairScheduleStatusTest`, `NodesStatusTest`, and
  `NodesStatusHttpTest`.
- Golden tests: Java-captured JSON for each view type (commit under `testdata/`). The Go output
  must be JSON-equal, and equal after normalising whitespace and key order.

## Acceptance criteria
- Golden tests pass, including null, empty, and float edge cases.
