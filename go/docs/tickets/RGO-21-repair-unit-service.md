# RGO-21: RepairUnitService

**Estimate:** 1.5d · **Depends on:** RGO-20 · **Spec:** Architecture → Repair engine

## Scope
`internal/service/repair_unit_service.go`, translating `service/RepairUnitService.java` (322 lines)
method by method, following the porting rules in README:
- `create(context)`, `getOrCreateRepairUnit(cluster, builder[, force])`
- `getTablesToRepair(cluster, unit)`: blacklist handling, TWCS/DTCS auto-blacklisting when
  `blacklistTwcsTables`, and the "all tables removed" failure. Keep the exact error messages:
  the API returns them.
- conflict and identity detection between units: `conflictingUnits`, `identicalUnits`, or
  whatever the Java names are, including the DC and node resolution through ClusterFacade and
  their failure fallbacks.
- `unitConflicts(schedule)`
- the incremental repair version gate (Cassandra < 2.1 refused; unknown version handling)
- `findBlacklistedCompactionStrategyTables`
- missing live nodes / unknown tables validation

## Tests
Port all of `RepairUnitServiceTest` (26 cases): getTablesToRepair*, conflicting*/identical*,
unknownTablesTest, missingLiveNodesTest, createRepairUnitIncr*, unitScheduleConflictsTest,
findBlacklistedCompactionStrategyTablesTest.

## Acceptance criteria
- 26/26 cases pass, or are skipped with a recorded reason.
- Every method has a `// Java:` marker.
