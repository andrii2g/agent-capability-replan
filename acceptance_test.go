package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundledScenarios(t *testing.T) {
	for _, tc := range []struct {
		scenario Scenario
		mounted  Case
		stats    Stats
		outcome  string
	}{
		{Normal, CaseA, Stats{Succeeded: 3, Preparations: 1}, "Mounted in Case A"},
		{Replan, CaseB, Stats{Succeeded: 3, Failed: 1, Preparations: 1, Replans: 1}, "Mounted in Case B"},
		{Impossible, NoCase, Stats{Succeeded: 1, Failed: 1, Preparations: 1, Replans: 1}, "No valid plan"},
	} {
		t.Run(string(tc.scenario), func(t *testing.T) {
			w := NewWorld(tc.scenario)
			trace, err := Run(w.Observe(), w.Execute)
			if err != nil {
				t.Fatal(err)
			}
			if trace.Final != w.Observe() || trace.Final.MountedIn != tc.mounted ||
				trace.Final.ReservedCase != tc.mounted || !trace.Final.LabelPrepared {
				t.Fatalf("unexpected final state: %+v", trace.Final)
			}
			if got := trace.Stats(); got != tc.stats {
				t.Fatalf("stats = %+v, want %+v", got, tc.stats)
			}
			if tc.scenario == Impossible {
				last := trace.Rounds[1]
				if last.Start != (State{LabelPrepared: true}) || len(last.Plan) != 0 || len(last.Attempts) != 0 {
					t.Fatalf("expected exhausted search after both cases were taken: %+v", last)
				}
			}

			path := filepath.Join(t.TempDir(), "plan.svg")
			var out, diagnostics bytes.Buffer
			code := runCLI([]string{"-scenario", string(tc.scenario), "-out", path}, &out, &diagnostics)
			if code != 0 || diagnostics.Len() != 0 || !strings.Contains(out.String(), "Label preparations: 1") {
				t.Fatalf("status %d, output %q, diagnostics %q", code, out.String(), diagnostics.String())
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var svg struct {
				XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
			}
			if err := xml.Unmarshal(data, &svg); err != nil || !bytes.Contains(data, []byte(tc.outcome)) {
				t.Fatalf("expected SVG showing %q, parse error: %v", tc.outcome, err)
			}
			example := filepath.Join("examples", string(tc.scenario)+".svg")
			saved, err := os.ReadFile(example)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, saved) {
				t.Errorf("%s is stale. Regenerate with go generate ./...", example)
			}
		})
	}
}
