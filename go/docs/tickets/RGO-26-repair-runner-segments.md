# RGO-26: RepairRunner, segment selection and node readiness

**Estimate:** 2d · **Depends on:** RGO-25 · **Spec:** Anti-goals (when segments run, intensity, pending compactions, busy hosts)

## Scope
Part 2 of `service/RepairRunner.java`. Translate:
- `okToRepairSegment(...)` (static)
- `startNextSegment()` (lines 613–720): free-segment selection through `getNextFreeSegments`,
  segment ordering, coalescing, and how many segments start per tick
- `getNodeMetrics(node, ...)`: pending compactions per node, and the LOCAL vs remote DC rule
  (`nodeIsDirectlyAccessible`)
- `nodesReadyForNewRepair(...)`: busy-host checks, the `maxPendingCompactions` threshold,
  already-running repairs
- `getNodesInvolvedInSegment(dcByNode)`
- `repairSegment(...)` (lines 835–930): coordinator choice, the `filterPotentialCoordinatorsByDatacenters`
  call, creating and submitting the SegmentRunner, and the intensity delay
- `filterPotentialCoordinatorsByDatacenters`, `getNodeDatacenterPair`

Keep the calls to `detectAndHandleTopologyChange` at the same points, stubbed until RGO-27.

## Tests
Port:
- `RepairRunnerTest`: `testResumeRepair`, `testTooManyPendingCompactions`, `getNoSegmentCoalescingTest`,
  `getSegmentCoalescingTest`, `testSubrangeIncrementalRepair`, `isItOkToRepairTest`,
  `getNodeMetricsInLocalDcAvailabilityForRemoteDcNodeTest`, `getNodeMetricsInLocalDcAvailabilityForLocalDcNodeTest`
- `RepairRunnerHangingTest.testHangingRepair`
- `RepairRunnerIncrementalReplicasTest.testNonSubrangeIncrementalUsesBaseRangeReplicas`

## Acceptance criteria
- All 16 `RepairRunnerTest` cases, across RGO-25 and this ticket, plus the hanging and
  incremental-replicas tests, pass under `-race`.
