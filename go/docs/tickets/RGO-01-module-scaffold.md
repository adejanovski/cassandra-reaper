# RGO-01: Go module scaffold, package layout, CI job

**Estimate:** 1d · **Depends on:** none · **Spec:** Architecture, "Left to the builder"

## Why
Every other ticket lands code into a shared layout and CI. Fixing them first avoids churn.

## Scope
1. Create `go/go.mod` (Go 1.26 or newer; Go 1.22+ is required for `net/http` method patterns).
   Module path: `github.com/thelastpickle/cassandra-reaper/go`. Change it if the org decides otherwise.
2. Create the directory skeleton listed in `README.md` § Package layout, with a `doc.go` in each
   package that says, in one paragraph, what goes there and which Java package it mirrors.
3. `cmd/reaper/main.go` prints the version and exits 0. The version comes from
   `-ldflags "-X main.version=..."`, default `dev`.
4. `go/Makefile` with targets `build`, `test` (`go test -race ./...`), `lint` (`go vet` plus
   `staticcheck` if the team agrees), `ui` (filled in by RGO-42), `image` (filled in by RGO-44).
5. GitHub Actions job `go` in a new workflow `.github/workflows/go.yml`. It triggers on changes
   under `go/**` or `src/server/src/main/resources/db/sqlite/**`, and runs `make lint test build`
   on ubuntu-latest using `actions/setup-go` with `go-version-file: go/go.mod`.
6. `internal/testutil/clock.go`: a `Clock` interface (`Now() time.Time`) with real and fake
   implementations. The engine tickets inject it.
7. `go/README.md`: how to build, test, and run locally; points to `docs/tickets/README.md`.

## Java reference
None. Look at existing workflows in `.github/workflows/` to match naming and runner conventions.

## Acceptance criteria
- `cd go && make build test lint` succeeds locally and in CI.
- The CI job runs only when `go/**` or the shared SQL migrations change.
- `go.mod` lists no dependencies yet, except test helpers if the team chose one.

## Out of scope
Docker image (RGO-44) and UI build (RGO-42).
