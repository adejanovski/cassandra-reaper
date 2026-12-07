// Command reaper is the Go rewrite of Cassandra Reaper. It mirrors
// io.cassandrareaper.ReaperApplication: for now it only prints its version;
// RGO-43 wires the servers, storage and repair engine behind it.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// run writes the version to stdout and returns the process exit code.
func run(stdout io.Writer) int {
	fmt.Fprintf(stdout, "reaper %s\n", version)
	return 0
}

func main() {
	os.Exit(run(os.Stdout))
}
