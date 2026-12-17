package main

import (
	"slices"
	"testing"
)

func TestRunReplansFromObservation(t *testing.T) {
	w := NewWorld(Replan)
	var calls []Action
	trace, err := Run(w.Observe(), func(a Action) Attempt {
		calls = append(calls, a)
		return w.Execute(a)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Action{PrepareLabel, ReserveCaseA, ReserveCaseB, MountLabel}
	if !slices.Equal(calls, want) {
		t.Fatalf("actual calls = %v, want %v", calls, want)
	}
	if len(trace.Rounds) != 2 {
		t.Fatalf("got %d searches, want 2", len(trace.Rounds))
	}
	first, second := trace.Rounds[0], trace.Rounds[1]
	if !slices.Equal(first.Plan, []Action{PrepareLabel, ReserveCaseA, MountLabel}) ||
		len(first.Attempts) != 2 || first.Attempts[1].Failure == "" {
		t.Fatalf("expected a failed reservation and discarded mount: %+v", first)
	}
	if second.Start != first.Attempts[1].Observed || !second.Start.LabelPrepared ||
		second.Start.CaseAAvailable || second.Start.ReservedCase != NoCase {
		t.Fatalf("replan started from wrong state: %+v", second.Start)
	}
	if !slices.Equal(second.Plan, []Action{ReserveCaseB, MountLabel}) || len(second.Attempts) != 2 {
		t.Fatalf("unexpected revised plan: %+v", second)
	}
	final := State{LabelPrepared: true, CaseBAvailable: true, ReservedCase: CaseB, MountedIn: CaseB}
	if trace.Final != final || w.Observe() != final {
		t.Fatalf("agent = %+v, world = %+v, want %+v", trace.Final, w.Observe(), final)
	}
}

func TestRunStopsWithoutActions(t *testing.T) {
	for _, s := range []State{{MountedIn: CaseA}, {LabelPrepared: true}} {
		trace, err := Run(s, func(a Action) Attempt {
			t.Fatalf("unexpected action %s", a)
			return Attempt{}
		})
		if err != nil || trace.Final != s {
			t.Fatalf("Run(%+v) = %+v, %v", s, trace, err)
		}
	}
}

func TestRunStopsOnUnchangedReservationFailure(t *testing.T) {
	start := State{CaseAAvailable: true}
	calls := 0
	_, err := Run(start, func(a Action) Attempt {
		calls++
		if calls > 2 {
			t.Fatal("retried a failed step without a new observation")
		}
		ready, _ := PrepareLabel.Apply(start)
		if a == PrepareLabel {
			return Attempt{Action: a, Observed: ready}
		}
		return Attempt{Action: a, Observed: ready, Failure: "no change"}
	})
	if err == nil || calls != 2 {
		t.Fatalf("expected a stalled execution error after 2 calls, got %v after %d", err, calls)
	}
}
