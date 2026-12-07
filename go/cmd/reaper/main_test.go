package main

import (
	"bytes"
	"testing"
)

func TestRun_DefaultVersionIsDev(t *testing.T) {
	var buf bytes.Buffer
	if code := run(&buf); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got, want := buf.String(), "reaper dev\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRun_PrintsInjectedVersion(t *testing.T) {
	old := version
	version = "1.2.3"
	t.Cleanup(func() { version = old })
	var buf bytes.Buffer
	run(&buf)
	if got, want := buf.String(), "reaper 1.2.3\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
