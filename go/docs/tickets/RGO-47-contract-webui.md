# RGO-47: Contract cases for every web UI call

**Estimate:** 2d · **Depends on:** RGO-42, RGO-45 · **Spec:** Verification priority 2; Goal 5

## Scope
1. Inventory every REST call in `src/ui/app` (`observable.js` and the `jsx` files: grep for
   `$.ajax`, `fetch`, and URL building) in `go/contract/webui_calls.md`, with method, path, params,
   and the response fields the UI reads. Mark the calls that belong to hidden features as N/A.
2. One contract case per kept call. Use the UI's exact param style: form vs query, and the
   `rememberMe` checkbox value encoding.
3. Cover the flows the UI drives, in sequence: login → add cluster (`POST /cluster/auth` form) →
   cluster view with `nodes_status` → create schedule → start schedule → run view with segments →
   pause, resume, change intensity → abort segment → abort run → delete run → delete schedule →
   delete cluster.
4. Optional, if time allows: a headless smoke test (Playwright in a container) that loads
   `/webui`, logs in, and reaches the cluster list on Go Reaper.

## Acceptance criteria
- Every non-N/A call in `webui_calls.md` has a passing contract case.
- The flow sequence passes.
