package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestReplanReport(t *testing.T) {
	w := NewWorld(Replan)
	trace, err := Run(w.Observe(), w.Execute)
	if err != nil {
		t.Fatal(err)
	}
	want := Stats{Succeeded: 3, Failed: 1, Preparations: 1, Replans: 1}
	if stats := trace.Stats(); stats != want {
		t.Fatalf("stats = %+v, want %+v", stats, want)
	}
	report := trace.Report()
	for _, text := range []string{
		"world   Case A became unavailable",
		"failed  Reserve Case A (case unavailable)",
		"skipped Mount label",
		"Label prepared: true",
		"[PLAN 2]\n  1. Reserve Case B\n  2. Mount label",
		"done    Mount label in Case B",
		"Label preparations: 1",
	} {
		if !strings.Contains(report, text) {
			t.Errorf("missing %q in report:\n%s", text, report)
		}
	}
}

func TestCLIArguments(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"-h"}, 0},
		{[]string{"-scenario", "unknown"}, 2},
		{[]string{"extra"}, 2},
		{[]string{"-unknown"}, 2},
	} {
		var out, diagnostics bytes.Buffer
		code := runCLI(tc.args, &out, &diagnostics)
		if code != tc.code || out.Len() != 0 || diagnostics.Len() == 0 {
			t.Errorf("args %v: status %d, output %q, diagnostics %q", tc.args, code, out.String(), diagnostics.String())
		}
	}
}
