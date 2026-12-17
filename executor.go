package main

import "fmt"

// Attempts is the executed prefix of Plan. The rest was discarded.
type Round struct {
	Start    State
	Plan     []Action
	Attempts []Attempt
}

type Trace struct {
	Rounds []Round
	Final  State
}

// Run only sees snapshots returned by the world. Exhausting the search is
// a normal scenario outcome. Repeating a search with no progress is an error.
func Run(initial State, execute func(Action) Attempt) (Trace, error) {
	trace := Trace{Final: initial}
	attempted := make(map[State]bool)
	for !trace.Final.GoalReached() {
		if attempted[trace.Final] {
			return trace, fmt.Errorf("cannot make progress from a repeated observation: %+v", trace.Final)
		}
		plan, found := Plan(trace.Final)
		round := Round{Start: trace.Final, Plan: plan}
		for _, action := range plan {
			// The same observation would lead to the same deterministic choice.
			attempted[trace.Final] = true
			attempt := execute(action)
			round.Attempts = append(round.Attempts, attempt)
			trace.Final = attempt.Observed
			if attempt.Failure != "" || trace.Final.GoalReached() {
				break
			}
		}
		trace.Rounds = append(trace.Rounds, round)
		if !found {
			break
		}
	}
	return trace, nil
}
