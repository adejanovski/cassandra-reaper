# RGO-13: Generated Management API client

**Estimate:** 1.5d · **Depends on:** RGO-01 · **Spec:** Architecture → Management API client; "Management API compatibility follows the current Java proxy"

## Scope
1. Pin the Management API version Java uses today: `management.api.version` in
   `src/server/pom.xml` (currently **0.1.104**, artifact
   `io.k8ssandra:datastax-mgmtapi-client-openapi`). Fetch
   `management-api-server/doc/openapi.json` from `k8ssandra/management-api-for-apache-cassandra`
   at the matching tag, and commit it as `go/internal/management/mgmtapi/openapi.json` with a
   `SOURCE.md` giving the URL, tag, and sha256.
2. Trim the spec to the operations the Java proxy calls. The list comes from
   `HttpCassandraManagementProxy.java` and `HttpManagementConnectionFactory.java`; grep
   `apiClient.` there. Today:
   `getEndpointStates`, `getRangeToEndpointMapV2`, `listKeyspaces`, `listTablesV1`, `listTables`,
   `getReleaseVersion`, `putRepairV2`, `deleteRepairsV2`, `getJobStatus`. Leave out the
   snapshot and compaction operations (`clearSnapshots`, `getSnapshotDetails`, `takeSnapshot`,
   `compact`, `getCompactions`): only dropped features use them. Re-check this against
   ClusterFacade (RGO-19) before trimming.
   Keep the trimming reproducible with a small Go program or `jq` script in
   `mgmtapi/gen/trim.*` that keeps the listed operationIds and the schemas they reference.
3. Generate the Go client with OpenAPI Generator (`go` generator, pinned version, run via docker
   in `mgmtapi/gen/generate.sh`), as the spec decided. If the generated code pulls in extra
   dependencies (it usually needs none beyond stdlib), note them. Commit the generated code.
   CI does not regenerate. A `make mgmtapi-check` target regenerates and diffs.
4. Make the generated client accept a caller-supplied `*http.Client`. The TLS config comes from
   RGO-14 and the timeouts from the connection factory.

### Version fallbacks
The spec requires Go to support the same oldest Management API version as Java. For every call
above, record in `SOURCE.md` whether Java falls back to an older endpoint when the newer one
fails (look at each `catch (ApiException …)` in `HttpCassandraManagementProxy`). If there are
fallbacks, keep the older operation in the trimmed spec too.

## Acceptance criteria
- The generated client compiles. The kept operation list matches what Java calls, with a test or
  a script that greps Java for `apiClient\.\w+\(` and compares.
- Regeneration is one command and deterministic.
