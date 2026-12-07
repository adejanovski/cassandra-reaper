# RGO-40: Repair schedule endpoints

**Estimate:** 2d · **Depends on:** RGO-32, RGO-36, RGO-37 · **Spec:** REST API scope (Schedules)

## Scope
`internal/api/repair_schedule.go`, porting `resources/RepairScheduleResource.java` (790 lines)
and `validators/*` (`EditableRepairScheduleValidator`, `NullOrNotBlank`):

| Method and path | Params | Roles |
|---|---|---|
| `POST /repair_schedule` | query: `clusterName`, `keyspace`, `tables`, `owner`, `segmentCountPerNode`, `repairParallelism`, `intensity`, `incrementalRepair`, `subrangeIncrementalRepair`, `scheduleDaysBetween`, `scheduleTriggerTime`, `nodes`, `datacenters`, `blacklistedTables`, `repairThreadCount`, `force`, `timeout`, `adaptive`, `percentUnrepairedThreshold` | operator; 201 plus `Location` |
| `GET /repair_schedule` | `clusterName`, `keyspace` | user, operator |
| `GET /repair_schedule/{id}` | | user, operator |
| `GET /repair_schedule/cluster/{cluster_name}` | | user, operator |
| `PUT /repair_schedule/{id}` | `state` (ACTIVE / PAUSED) | operator |
| `PATCH /repair_schedule/{id}` | JSON body `EditableRepairSchedule` (owner, repair_parallelism, intensity, scheduled_days_between, segment_count_per_node, adaptive, percent_unrepaired_threshold, …), validated | operator |
| `POST /repair_schedule/start/{id}` | | operator; starts a run now |
| `DELETE /repair_schedule/{id}` | `owner` | operator |
| `GET /repair_schedule/{clusterName}/{id}/percent_repaired` | | user, operator; list of `PercentRepairedMetric` from RGO-11's store |

Port the `scheduleTriggerTime` parsing (format and timezone), the next-activation computation,
conflict and identical-unit detection (409 / 204 / 304 semantics: copy exactly), the adaptive and
incremental constraints, and the validator messages for PATCH. Content type for PATCH:
`application/json`. Unknown fields: match Java's `FAIL_ON_UNKNOWN_PROPERTIES` setting.

## Tests
Port `resources/RepairScheduleResourceTest.java` and `core/EditableRepairScheduleTest` (if not done
in RGO-04), plus validator tests.

## Acceptance criteria
- Ported tests pass.
- Every row has a success-code and an error-code test.
