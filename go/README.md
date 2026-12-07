# Reaper in Go

A Go rewrite of Cassandra Reaper, which builds a single static `reaper` binary. Read
[the design spec](docs/specs/2026-12-07-go-rewrite-design.md) for what it does and what it leaves out.

## Prerequisites

- The Go version named in [`go.mod`](go.mod), or newer.
- GNU make.

## Build, test, lint, run

Run all commands from this directory:

```sh
cd go
make build                 # writes ./bin/reaper, version "dev"
make build VERSION=x.y.z   # stamps the version through -ldflags "-X main.version=..."
./bin/reaper               # prints "reaper <version>"
make test                  # go test -race ./...
make lint                  # go vet, gofmt check, staticcheck (pinned in the Makefile)
go run ./cmd/reaper        # run without building
```

`make ui` and `make image` are placeholders. RGO-42 and RGO-44 fill them in.

## CI

[`.github/workflows/go.yml`](../.github/workflows/go.yml) runs `make lint test build` on changes
under `go/**`, under `src/server/src/main/resources/db/sqlite/**` (the SQLite migrations shared with
the Java server), or to the workflow file itself.

## Contributing

The work is split into tickets. Read [docs/tickets/README.md](docs/tickets/README.md) first. It sets
out the package layout, the porting rules, the allowed dependencies and the definition of done, and
it indexes every ticket.

`go-rewrite` is the integration branch. Branch each ticket off it as `rgo-NN-<short-name>` and open
the PR against `go-rewrite`, not `master`. The details are in the tickets README under "Branching
and integration".
