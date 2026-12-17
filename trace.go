package main

import (
	"fmt"
	"strings"
)

type Stats struct {
	Succeeded    int
	Failed       int
	Preparations int
	Replans      int
}

func (t Trace) Stats() Stats {
	stats := Stats{Replans: max(0, len(t.Rounds)-1)}
	for _, round := range t.Rounds {
		for _, attempt := range round.Attempts {
			if attempt.Action == PrepareLabel {
				stats.Preparations++
			}
			if attempt.Failure == "" {
				stats.Succeeded++
			} else {
				stats.Failed++
			}
		}
	}
	return stats
}

// Step presents a planned action alongside its actual outcome, if attempted.
type Step struct {
	Label   string
	Status  string
	Failure string
	Event   string
}

func (r Round) Steps() []Step {
	steps := make([]Step, len(r.Plan))
	for i, action := range r.Plan {
		step := Step{Label: string(action), Status: "skipped"}
		if i < len(r.Attempts) {
			attempt := r.Attempts[i]
			step.Event = attempt.Event
			if attempt.Failure != "" {
				step.Status = "failed"
				step.Failure = attempt.Failure
			} else {
				step.Status = "done"
				if action == MountLabel {
					step.Label += " in Case " + string(attempt.Observed.MountedIn)
				}
			}
		}
		steps[i] = step
	}
	return steps
}

func (t Trace) Report() string {
	var b strings.Builder
	b.WriteString("Museum assistant\nGoal: Mount an exhibit label\n")
	for i, round := range t.Rounds {
		if i > 0 {
			fmt.Fprintf(&b, "\n[REPLAN]\n  Label prepared: %t\n  Case A available: %t\n  Case B available: %t\n",
				round.Start.LabelPrepared, round.Start.CaseAAvailable, round.Start.CaseBAvailable)
		}
		fmt.Fprintf(&b, "\n[PLAN %d]\n", i+1)
		if len(round.Plan) == 0 {
			b.WriteString("  No valid plan\n")
			continue
		}
		for j, action := range round.Plan {
			fmt.Fprintf(&b, "  %d. %s\n", j+1, action)
		}
		b.WriteString("\n[EXECUTE]\n")
		for _, step := range round.Steps() {
			fmt.Fprintf(&b, "  %-7s %s", step.Status, step.Label)
			if step.Failure != "" {
				fmt.Fprintf(&b, " (%s)", step.Failure)
			}
			b.WriteByte('\n')
			if step.Event != "" {
				fmt.Fprintf(&b, "  world   %s\n", step.Event)
			}
		}
	}
	stats := t.Stats()
	fmt.Fprintf(&b, "\n[RESULT]\n  Goal achieved: %t\n", t.Final.GoalReached())
	if t.Final.GoalReached() {
		fmt.Fprintf(&b, "  Mounted in: Case %s\n", t.Final.MountedIn)
	}
	fmt.Fprintf(&b, "  Planning runs: %d\n  Replans: %d\n  Successful actions: %d\n  Failed attempts: %d\n  Label preparations: %d\n",
		len(t.Rounds), stats.Replans, stats.Succeeded, stats.Failed, stats.Preparations)
	return b.String()
}
