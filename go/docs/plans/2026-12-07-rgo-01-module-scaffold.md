# RGO-01 Go Module Scaffold Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create the `go/` module, with its package skeleton, a version-printing `reaper` binary, an injectable clock, a Makefile, a path-filtered GitHub Actions job and a README, so every later RGO ticket lands into a fixed layout with CI already running.

**Architecture:** One Go module at `go/`. It has no third-party dependencies. Every package in the layout gets a `doc.go` that says which Java package it mirrors. `cmd/reaper` holds a testable `run` function behind `main`. The `go/Makefile` is the only entry point, so the same command runs locally and in CI. CI is a separate workflow, `.github/workflows/go.yml`, filtered by path.

**Tech Stack:** Go 1.26 (`go` directive), stdlib only, GNU make, GitHub Actions (`actions/checkout@v4`, `actions/setup-go@v5`), `staticcheck` run through `go run` (so it never enters `go.mod`).

**Spec:** `go/docs/tickets/RGO-01-module-scaffold.md`. Shared conventions are in `go/docs/tickets/README.md`, and the design is in `go/docs/specs/2026-12-07-go-rewrite-design.md` (§ Architecture, § Left to the builder).

## Global Constraints

- Module path: `github.com/thelastpickle/cassandra-reaper/go`. `go.mod` directive: `go 1.26`.
- `go.mod` lists no `require` entries. Tools such as staticcheck run as `go run pkg@version` and are never added as module dependencies.
- The version is injected with `-ldflags "-X main.version=..."` and defaults to `dev`.
- Makefile targets: `build`, `test` (`go test -race ./...`), `lint` (`go vet` + `gofmt` check + `staticcheck`), `ui`, `image`.
- The workflow file is `.github/workflows/go.yml`, the job id is `go`, it runs on `ubuntu-latest`, uses `actions/setup-go` with `go-version-file: go/go.mod`, and runs `make lint test build`.
- CI triggers only on `go/**`, `src/server/src/main/resources/db/sqlite/**` and the workflow file itself.
- Allowed dependencies are listed in `go/docs/tickets/README.md` § Porting rules 5. This ticket adds none.

## Review Focus

1. **The fake clock is used from several goroutines in engine tests under `-race`.** `FakeClock` must be mutex-guarded, and a concurrent Advance/Now test must pass with `-race` (Task 3, `TestFakeClock_ConcurrentUse`).
2. **A plain `go build` or `go install` without ldflags.** The binary must print `reaper dev`, not an empty version (Task 1, `TestRun_DefaultVersionIsDev`).
3. **An edit to `go.yml` alone would otherwise never run the workflow.** The workflow file must be in its own `paths` filter, alongside `go/**` and the SQLite migrations (Task 4, verified by the path-filter check step).
4. **There is no `go.sum` while the module has no dependencies.** setup-go's default cache looks for `go.sum` and warns, or fails to restore. Set `cache-dependency-path: go/go.mod` (Task 4).
5. **Running `make` from the repo root, or CI running in the wrong directory.** The workflow must set `defaults.run.working-directory: go`, and the README must say `cd go` (Task 4).

---

## File Structure

```
go/
  go.mod                              module + go directive, no requires
  Makefile                            build/test/lint/ui/image
  README.md                           build, test, run; link to docs/tickets/README.md
  .gitignore                          bin/
  cmd/reaper/main.go                  version var, run(io.Writer) int, main
  cmd/reaper/main_test.go
  internal/{config,core,storage,management,management/mgmtapi,
            management/httpproxy,management/tlsstore,service,api,
            api/view,auth,metrics,webui,testutil}/doc.go
  internal/testutil/clock.go          Clock, RealClock, FakeClock
  internal/testutil/clock_test.go
  contract/doc.go
  e2e/doc.go
.github/workflows/go.yml
```

---

### Task 1: Module, version-printing binary, build/test targets

**Files:**
- Create: `go/go.mod`, `go/cmd/reaper/main.go`, `go/Makefile`, `go/.gitignore`
- Test: `go/cmd/reaper/main_test.go`

**Interfaces:**
- Produces: `var version = "dev"` in package `main`, and `func run(stdout io.Writer) int`. RGO-43 later grows `run` to take args and subcommands. Make targets `build` (writes `go/bin/reaper`) and `test`.

- [ ] **Step 1: Create `go/go.mod`**

```
module github.com/thelastpickle/cassandra-reaper/go

go 1.26
```

- [ ] **Step 2: Write the failing tests in `go/cmd/reaper/main_test.go`**

```go
func TestRun_DefaultVersionIsDev(t *testing.T) {
	var buf bytes.Buffer
	if code := run(&buf); code != 0 { t.Fatalf("exit code = %d, want 0", code) }
	if got, want := buf.String(), "reaper dev\n"; got != want { t.Fatalf("output = %q, want %q", got, want) }
}

func TestRun_PrintsInjectedVersion(t *testing.T) {
	old := version
	version = "1.2.3"
	t.Cleanup(func() { version = old })
	var buf bytes.Buffer
	run(&buf)
	if got, want := buf.String(), "reaper 1.2.3\n"; got != want { t.Fatalf("output = %q, want %q", got, want) }
}
```

- [ ] **Step 3: Run the tests and check that they fail**

Run: `cd go && go test ./cmd/reaper/`
Expected: FAIL to compile with `undefined: run` and `undefined: version`.

- [ ] **Step 4: Implement `go/cmd/reaper/main.go`**

Add a package doc comment (one paragraph: the `reaper` binary, which mirrors `io.cassandrareaper.ReaperApplication`), then `var version = "dev"`. Add `run(stdout io.Writer) int`, which writes `reaper <version>\n` and returns 0, and `main()`, which calls `os.Exit(run(os.Stdout))`. `run` ignores command-line args for now.

- [ ] **Step 5: Create `go/Makefile` with `build` and `test`**

- `VERSION ?= dev`
- `build`: `go build -ldflags "-X main.version=$(VERSION)" -o bin/reaper ./cmd/reaper`
- `test`: `go test -race ./...`
- Declare every target `.PHONY`.

Create `go/.gitignore` with the single line `bin/`.

- [ ] **Step 6: Run the tests, then check the ldflags injection end to end**

Run: `cd go && make test && make build VERSION=1.2.3 && ./bin/reaper; echo "exit=$?"; go run ./cmd/reaper`
Expected: tests PASS. The output then shows `reaper 1.2.3`, `exit=0` and `reaper dev`.

- [ ] **Step 7: Commit**

```bash
git add go/go.mod go/Makefile go/.gitignore go/cmd/reaper
git commit -m "go: add module, version-printing reaper binary and build/test targets (RGO-01)"
```

---

### Task 2: Package skeleton with `doc.go` per package

**Files:**
- Create: `doc.go` in each of the 14 `internal/...` packages listed in File Structure, plus `go/contract/doc.go` and `go/e2e/doc.go`

**Interfaces:**
- Produces: the import paths `github.com/thelastpickle/cassandra-reaper/go/internal/<pkg>`, which every later ticket uses. The package name is the last path element (`mgmtapi`, `httpproxy`, `tlsstore`, `view`, and so on).

Each `doc.go` holds only `// Package <name> ...` (one paragraph saying what goes there and which Java package it mirrors) and `package <name>`. Use this mapping (Java root `io.cassandrareaper`):

| Go package | Mirrors |
|---|---|
| `internal/config` | `ReaperApplicationConfiguration`, `validators` (REAPER_* env parsing, defaults, startup guards) |
| `internal/core` | `core` |
| `internal/storage` | `storage` and its subpackages, `sqlite` in particular. Migrations are an embedded copy of `src/server/src/main/resources/db/sqlite` |
| `internal/management` | `management` (`ICassandraManagementProxy`, `ClusterFacade`, `RepairStatusHandler`) |
| `internal/management/mgmtapi` | the generated Management API client (`com.datastax.mgmtapi.client`), trimmed |
| `internal/management/httpproxy` | `management.http` (`HttpCassandraManagementProxy`, `HttpMetricsProxy`, connection factory) |
| `internal/management/tlsstore` | the keystore/truststore handling in `management.http.HttpManagementConnectionFactory` |
| `internal/service` | `service` (a translation: one Go file per Java class) |
| `internal/api` | `resources` (one file per Java resource) |
| `internal/api/view` | `resources.view` |
| `internal/auth` | `auth` |
| `internal/metrics` | `metrics` (Prometheus, with Dropwizard-compatible names) |
| `internal/webui` | no Java package. Embeds the `src/ui` build that Dropwizard served as assets |
| `internal/testutil` | no Java package. Test helpers from `src/server/src/test/java/io/cassandrareaper` (fake management proxy, fixtures, clock) |
| `contract` | none. A black-box suite run against both the Java and the Go server |
| `e2e` | `src/server/src/test/java/io/cassandrareaper/acceptance` (end-to-end, against real Cassandra) |

- [ ] **Step 1: Create the 16 `doc.go` files from the table**

- [ ] **Step 2: Check that every package builds and has a doc**

Run: `cd go && go build ./... && go list -f '{{.ImportPath}}: {{.Doc}}' ./... | awk -F': ' '$2==""{print "MISSING DOC: "$1; bad=1} END{exit bad}'; echo "exit=$?"`
Expected: no `MISSING DOC` lines, `exit=0`, and `go list ./... | wc -l` reports 17 (the 16 packages plus `cmd/reaper`).

- [ ] **Step 3: Commit**

```bash
git add go/internal go/contract go/e2e
git commit -m "go: add package skeleton with Java mapping docs (RGO-01)"
```

---

### Task 3: Injectable clock in `internal/testutil`

**Files:**
- Create: `go/internal/testutil/clock.go`
- Test: `go/internal/testutil/clock_test.go`

**Interfaces:**
- Consumes: the `testutil` package from Task 2.
- Produces (used by RGO-11, RGO-20 and the engine tickets 21–34):
  - `type Clock interface { Now() time.Time }`
  - `type RealClock struct{}` with `func (RealClock) Now() time.Time` (returns `time.Now()`)
  - `type FakeClock struct` (unexported fields, `sync.Mutex`-guarded)
  - `func NewFakeClock(start time.Time) *FakeClock`
  - `func (c *FakeClock) Now() time.Time`
  - `func (c *FakeClock) Advance(d time.Duration)`
  - `func (c *FakeClock) Set(t time.Time)` (the equivalent of Joda's `DateTimeUtils.setCurrentMillisFixed`, which the Java engine tests use)

- [ ] **Step 1: Write the failing tests**

```go
var (
	_ Clock = RealClock{}
	_ Clock = (*FakeClock)(nil)
)

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestRealClock_Now(t *testing.T) {
	before := time.Now(); got := RealClock{}.Now(); after := time.Now()
	if got.Before(before) || got.After(after) { t.Fatalf("Now() = %v, not in [%v, %v]", got, before, after) }
}

func TestFakeClock_NowReturnsStart(t *testing.T) {
	c := NewFakeClock(t0)
	if !c.Now().Equal(t0) || !c.Now().Equal(t0) { t.Fatal("Now() must return start until moved") }
}

func TestFakeClock_Advance(t *testing.T) {
	c := NewFakeClock(t0); c.Advance(90 * time.Second)
	if want := t0.Add(90 * time.Second); !c.Now().Equal(want) { t.Fatalf("Now() = %v, want %v", c.Now(), want) }
}

func TestFakeClock_Set(t *testing.T) {
	c := NewFakeClock(t0); later := t0.Add(48 * time.Hour); c.Set(later)
	if !c.Now().Equal(later) { t.Fatalf("Now() = %v, want %v", c.Now(), later) }
}

func TestFakeClock_ConcurrentUse(t *testing.T) {
	c := NewFakeClock(t0)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(2)
		go func() { defer wg.Done(); for range 1000 { c.Advance(time.Millisecond) } }()
		go func() { defer wg.Done(); for range 1000 { _ = c.Now() } }()
	}
	wg.Wait()
	if want := t0.Add(8000 * time.Millisecond); !c.Now().Equal(want) { t.Fatalf("Now() = %v, want %v", c.Now(), want) }
}
```

- [ ] **Step 2: Run the tests and check that they fail**

Run: `cd go && go test -race ./internal/testutil/`
Expected: FAIL to compile with `undefined: Clock`, `RealClock`, `NewFakeClock`.

- [ ] **Step 3: Implement `clock.go` with the signatures in Interfaces**

Give each exported identifier a doc comment.

- [ ] **Step 4: Run the tests and check that they pass under the race detector**

Run: `cd go && go test -race -count=3 ./internal/testutil/`
Expected: PASS, with no `DATA RACE` output.

- [ ] **Step 5: Commit**

```bash
git add go/internal/testutil/clock.go go/internal/testutil/clock_test.go
git commit -m "go: add Clock interface with real and fake implementations (RGO-01)"
```

---

### Task 4: Lint target, CI workflow, README

**Files:**
- Modify: `go/Makefile`
- Create: `.github/workflows/go.yml`, `go/README.md`

**Interfaces:**
- Consumes: the `build` and `test` targets from Task 1.
- Produces: the `lint`, `ui` and `image` targets. RGO-42 replaces the `ui` body and RGO-44 replaces the `image` body.

- [ ] **Step 1: Add `lint`, `ui` and `image` to `go/Makefile`**

- `STATICCHECK_VERSION ?=` pinned to the newest `honnef.co/go/tools` release that supports Go 1.26 (check with `go list -m -versions honnef.co/go/tools`). Pin an exact tag, never `latest`.
- `lint`: `go vet ./...`, then `test -z "$$(gofmt -l .)" || (gofmt -l .; exit 1)`, then `go run honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION) ./...`
- `ui`: `@echo "ui: not implemented yet (RGO-42)"; exit 1`
- `image`: `@echo "image: not implemented yet (RGO-44)"; exit 1`

- [ ] **Step 2: Check that lint catches a gofmt violation**

Run: `cd go && printf 'package core\nvar  x=1\n' > internal/core/zz_fmt.go && make lint; echo "exit=$?"; rm internal/core/zz_fmt.go`
Expected: `internal/core/zz_fmt.go` is listed and the exit code is non-zero.

- [ ] **Step 3: Run the full local gate and check that `go.mod` is unchanged**

Run: `cd go && make lint test build && git diff --exit-code go.mod && test ! -e go.sum && echo OK`
Expected: all three targets succeed and the command prints `OK`. Running staticcheck through `go run` must not add a `require` or a `go.sum`.

- [ ] **Step 4: Create `.github/workflows/go.yml`**

Start with the Apache 2.0 header comment used in `.github/workflows/ci.yaml`. Then:
- `name: Go`
- `on.push.branches: [master]` and `on.pull_request`. Both get `paths: ['go/**', 'src/server/src/main/resources/db/sqlite/**', '.github/workflows/go.yml']`.
- Job id `go`, `name: Build Reaper (Go)`, `runs-on: ubuntu-latest`, `defaults.run.working-directory: go`.
- Steps: `actions/checkout@v4`; `actions/setup-go@v5` with `go-version-file: go/go.mod` and `cache-dependency-path: go/go.mod`; `run: make lint test build`.

The workflow file is in its own path filter on purpose (Review Focus 3). Put that in the PR description as the one deviation from the ticket's "only when" wording.

- [ ] **Step 5: Check the workflow syntax**

Run: `go run github.com/rhysd/actionlint/cmd/actionlint@latest .github/workflows/go.yml; echo "exit=$?"` (from the repo root)
Expected: no findings, `exit=0`.

- [ ] **Step 6: Write `go/README.md`**

Cover these sections: what this is (the Go rewrite of Reaper, with a link to `docs/specs/2026-12-07-go-rewrite-design.md`), prerequisites (the Go version from `go.mod`, plus make), and Build/Test/Lint/Run. Under Build/Test/Lint/Run, list `cd go`, `make build` → `./bin/reaper`, `make build VERSION=x.y.z`, `make test`, `make lint`, and `go run ./cmd/reaper`. Under CI, say that `.github/workflows/go.yml` runs `make lint test build` and list its trigger paths. Under Contributing, link to `docs/tickets/README.md` for the conventions and the ticket index.

- [ ] **Step 7: Commit**

```bash
git add go/Makefile go/README.md .github/workflows/go.yml
git commit -m "go: add lint target, Go CI workflow and README (RGO-01)"
```

- [ ] **Step 8: Check the CI job (only with the user's go-ahead to push)**

Push the branch and open or update the PR. Then run `gh run list --workflow go.yml --limit 1`.
Expected: one `Go` run whose `go` job succeeds. A PR that touches only files outside the three trigger paths shows no `Go` run.
