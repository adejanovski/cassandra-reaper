# RGO-15: HTTP management proxy, topology and schema operations

**Estimate:** 2d · **Depends on:** RGO-04, RGO-13 · **Spec:** Architecture → Management API client

## Scope
1. `internal/management/proxy.go`: the Go `ICassandraManagementProxy` interface, limited to the
   methods kept code calls (engine, ClusterFacade, API). Start from
   `management/ICassandraManagementProxy.java` and drop snapshot, diag-event, tpstats, dropped
   messages, and latency methods. List what you dropped and why in the file header.
2. `internal/management/httpproxy/proxy.go`: port these methods of
   `management/http/HttpCassandraManagementProxy.java`, with their error mapping (`ApiException`
   → `ReaperError`, and which ones swallow errors and return empty):
   - `getHost`, `getUntranslatedHost`
   - `getTokens` (from `getEndpointStates`, parsing the `TOKENS` field; copy the parsing)
   - `getRangeToEndpointMap(keyspace)` (`getRangeToEndpointMapV2`, keys and values as `List<String>`)
   - `getLocalEndpoint`, `getEndpointToHostId`, `getPartitioner`, `getClusterName`
   - `getKeyspaces`, `getTablesForKeyspace` (`listTablesV1` → `Table` with compaction strategy),
     `listTablesByKeyspace`
   - `getCassandraVersion`, `getLiveNodes`
   - `getNodesStatus`: builds `NodesStatus` from endpoint states. Port
     `resources/view/NodesStatus.java`'s HTTP constructor too, and the
     `NodesStatusHttpTest` expectations.
   - `getDatacenter(host)`, `getTokenToEndpointMap`
   - `getPendingCompactions`: reads `PendingTasks` / `CompactionExecutor` from the metrics proxy
     (RGO-17). Call through an interface so the two tickets don't block each other.
   - `isRepairRunning`: Java returns `true` unconditionally. Keep that.
3. Every call takes a `context.Context` with the timeout the connection factory sets.

## Tests
Port `src/server/src/test/java/io/cassandrareaper/management/http/HttpCassandraManagementProxyTest.java`
cases for these methods, against an `httptest.Server` returning recorded Management API payloads.
Record the payloads once from a real Management API (`docker run k8ssandra/cass-management-api`,
pinned) and commit them under `testdata/`.

## Acceptance criteria
- Ported test cases pass.
- The behavior of each method is pinned by a test using recorded payloads.
