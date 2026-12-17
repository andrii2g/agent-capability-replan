package main

import "testing"

func TestActionEffects(t *testing.T) {
	start := State{CaseAAvailable: true, CaseBAvailable: true}
	ready := start
	ready.LabelPrepared = true
	if got, ok := PrepareLabel.Apply(start); !ok || got != ready {
		t.Fatalf("prepare = %+v, %v, want %+v, true", got, ok, ready)
	}
	for _, tc := range []struct {
		action Action
		target Case
	}{{ReserveCaseA, CaseA}, {ReserveCaseB, CaseB}} {
		reserved := ready
		reserved.ReservedCase = tc.target
		if got, ok := tc.action.Apply(ready); !ok || got != reserved || got.GoalReached() {
			t.Fatalf("%s = %+v, %v, want %+v before goal", tc.action, got, ok, reserved)
		}
		mounted := reserved
		mounted.MountedIn = tc.target
		if got, ok := MountLabel.Apply(reserved); !ok || got != mounted || !got.GoalReached() {
			t.Fatalf("mount in %s = %+v, %v, want %+v at goal", tc.target, got, ok, mounted)
		}
	}
}

func TestRejectedActionsPreserveState(t *testing.T) {
	for _, tc := range []struct {
		action Action
		state  State
	}{
		{PrepareLabel, State{LabelPrepared: true}},
		{ReserveCaseA, State{CaseAAvailable: true}},
		{ReserveCaseB, State{CaseBAvailable: true}},
		{ReserveCaseA, State{LabelPrepared: true, CaseBAvailable: true}},
		{ReserveCaseB, State{LabelPrepared: true, CaseAAvailable: true}},
		{ReserveCaseA, State{LabelPrepared: true, CaseAAvailable: true, ReservedCase: CaseB}},
		{MountLabel, State{LabelPrepared: true, CaseAAvailable: true}},
		{MountLabel, State{ReservedCase: CaseA, CaseAAvailable: true}},
		{MountLabel, State{LabelPrepared: true, ReservedCase: CaseB}},
		{MountLabel, State{LabelPrepared: true, ReservedCase: CaseA, CaseAAvailable: true, MountedIn: CaseA}},
		{Action("unknown"), State{}},
	} {
		if got, ok := tc.action.Apply(tc.state); ok || got != tc.state {
			t.Errorf("%s on %+v = %+v, %v, want unchanged, false", tc.action, tc.state, got, ok)
		}
	}
}
