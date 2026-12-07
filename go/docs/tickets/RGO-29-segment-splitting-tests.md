# RGO-29: Port RepairRunnerSegmentSplittingTest

**Estimate:** 1.5d · **Depends on:** RGO-27 · **Spec:** Verification → ported tests

## Scope
Port `src/server/src/test/java/io/cassandrareaper/service/RepairRunnerSegmentSplittingTest.java`
(1424 lines, 36 cases). The DAO-focused cases (`testDao*`, `testConditionalUpdateToDone_*`,
`testAddRepairSegments_IsAppendOnly`, `testBatchSegmentCreation`,
`testBatchCreateReplacementSegments_AllNew`, `testCreateReplacementSegments_SomeAlreadyExist`)
may already be done in RGO-10. Don't duplicate them; link to them.

The remaining split and coverage cases: `testSimpleSegmentSplit`, `testNoSplitRequired`,
`testSingleBoundarySplit`, `testMultipleBoundariesSplit`, `testMissingRangeDetected`,
`testOverlappingRangesDetected`, `testEmptyReplacementSet`, `testWrongStartToken`,
`testWrongEndToken`, `testBoundaryAtStartToken`, `testBoundaryAtEndToken`,
`testCoverageVerification_SuccessPath`, `testZeroLengthSegment_Skipped`,
`testWrapAroundSplitWithOneInternalToken`, `testWrapAroundSplitWithMultipleTokensPreservesRingOrder`,
`testWrapAroundCoverageVerificationSucceeds`, `testWrapAroundCoverageVerificationFailsWithGap`,
`testLongMaxToMinBoundaryOrdering`, `testNormalRangeSplitStillWorks`,
`testWrapAroundCoverageVerificationHandlesAnyOrder`, `testRangesUnchanged_WrapAroundCoalescedSameSet`,
`testRangesUnchanged_DifferentRangeReturnsFalse`, `testVerifyCompleteCoverage_WrappingSubRangeNotDropped`,
`testVerifyCompleteCoverage_WrappingSubRangeWithGapStillFails`,
`testCreateMissingReplacementSegments_ThrowsWhenPostWriteFetchMissing`,
`testCreateMissingReplacementSegments_AllCreatedSuccessfully`.

## Acceptance criteria
- All cases pass, or are linked to the RGO-10 port.
- `testLongMaxToMinBoundaryOrdering` passes. It is the most likely place for a `big.Int` sign bug.
