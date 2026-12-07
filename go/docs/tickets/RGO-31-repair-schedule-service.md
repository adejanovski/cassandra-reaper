# RGO-31: RepairScheduleService

**Estimate:** 2d · **Depends on:** RGO-22 · **Spec:** Architecture → Repair engine, Metrics

## Scope
`internal/service/repair_schedule_service.go`, translating `service/RepairScheduleService.java` (431 lines):
- `conflictingRepairSchedule(cluster, unitBuilder)`, `identicalRepairUnit(cluster, unitBuilder)`
- `storeNewRepairSchedule(...)`: all parameters, including adaptive and `percentUnrepairedThreshold`,
  with validation.
- `deleteRepairSchedule(id)`
- metrics: `registerRepairScheduleMetrics` (at startup for all schedules), `registerScheduleMetrics`,
  `unregisterScheduleMetrics`, the `millisSinceLastRepairForSchedule` gauge,
  `getUnfulfilledRepairSchedule` (the gauge logic: 10% grace, days-between, states, last run
  lookup), `findLastCompletedRepairRun`, `updateScheduleMetricsAfterRepair`, and `metricName`.
  Metric names: `io.cassandrareaper.service.RepairScheduleService.<metric>.<cluster>.<keyspace>.<scheduleId>`,
  which RGO-41 maps to labels.

## Tests
Port all 25 cases of `RepairScheduleServiceTest` (`testGetUnfulfilledRepairSchedule_*` and
`testMetricInitialization_*`), with the fake clock.

## Acceptance criteria
- 25/25 pass.
