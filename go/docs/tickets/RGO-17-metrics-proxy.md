# RGO-17: HTTP metrics proxy

**Estimate:** 1d · **Depends on:** RGO-15 · **Spec:** Architecture → Management API client (`HttpMetricsProxy`)

## Scope
`internal/management/httpproxy/metrics.go`, porting the kept parts of
`management/http/HttpMetricsProxy.java`:
- HTTP GET `http(s)://<host>:<REAPER_MGMT_API_METRICS_PORT>/metrics`, using TLS when
  `REAPER_MGMT_API_METRICS_TLS=true` (Java takes the client from `proxy.getMetricsClientBuilder()`;
  use the same TLS config as the Management API). Copy the URL path from Java.
- `parsePrometheusMetrics` / `parseMetric`: copy the regexes per metric prefix, the
  name/type/scope extraction, and the label handling.
- Keep `collectTpPendingTasks`, which pending compactions use (RGO-15), and
  `collectPercentRepairedMetrics(keyspace)`, which Heart uses (RGO-34).
- Drop `collectTpStats`, `collectDroppedMessages`, `collectLatencyMetrics`, and
  `collectGenericMetrics` unless a kept caller needs them. Check `ClusterFacade`.

Parse the Prometheus text format with a small hand-written line parser that matches Java's regex
behavior. Do not use `prometheus/common/expfmt`: it may parse more leniently or more strictly than Java.

## Tests
Port `management/http/HttpMetricsProxyTest.java` and the relevant parts of
`management/MetricsProxyTest.java`. Use a real `/metrics` capture from the pinned Management API
image as a fixture.

## Acceptance criteria
- Ported tests pass.
- Pending compactions and percent repaired parse correctly from the real fixture.
