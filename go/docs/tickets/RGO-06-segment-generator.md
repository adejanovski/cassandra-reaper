# RGO-06: SegmentGenerator

**Estimate:** 1.5d · **Depends on:** RGO-05 · **Spec:** Anti-goals ("which segments are generated")

## Scope
`internal/service/segment_generator.go`, a translation of `service/SegmentGenerator.java`
(276 lines):
- Partitioner handling: the ring bounds for Murmur3 (`-2^63 .. 2^63-1`) and Random (`0 .. 2^127`),
  plus the error for unsupported partitioners, exactly as in Java.
- `generateSegments(totalSegmentCount, ringTokens, incrementalRepair, replicasToRange, cassandraVersion)`
  and the coalescing logic (`coalesceTokenRanges` or equivalent) with its version gate. Keep the
  same rounding (BigInteger division, remainder distribution), ordering, and sanity checks
  (`checkSegmentsCoverRing` or equivalent).
- Keep the log messages that report segment counts. They help reviewers compare runs.

## Tests
Port `src/server/src/test/java/io/cassandrareaper/service/SegmentGeneratorTest.java` case by case,
with identical token lists and identical expected boundaries.

Add a differential test: a checked-in JSON fixture, produced once by a small Java main or JUnit
test, with inputs and outputs for about 20 random rings (various node counts, vnodes, both
partitioners, segment counts, coalescing on/off). The Go output must match exactly. Commit the
Java generator code next to the fixture (`internal/service/testdata/segmentgen/README.md`
explains how to regenerate it).

## Acceptance criteria
- `SegmentGeneratorTest` cases and the differential fixture pass.
