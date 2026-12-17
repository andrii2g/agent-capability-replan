package main

import (
	"slices"
	"testing"
)

func TestPlan(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start State
		want  []Action
		found bool
	}{
		{"tie chooses A", State{CaseAAvailable: true, CaseBAvailable: true},
			[]Action{PrepareLabel, ReserveCaseA, MountLabel}, true},
		{"only B", State{CaseBAvailable: true},
			[]Action{PrepareLabel, ReserveCaseB, MountLabel}, true},
		{"reuse label", State{LabelPrepared: true, CaseBAvailable: true},
			[]Action{ReserveCaseB, MountLabel}, true},
		{"reuse reservation", State{LabelPrepared: true, CaseBAvailable: true, ReservedCase: CaseB},
			[]Action{MountLabel}, true},
		{"already mounted", State{MountedIn: CaseA}, nil, true},
		{"no cases", State{}, nil, false},
		{"prepared but no cases", State{LabelPrepared: true}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, found := Plan(tc.start)
			if found != tc.found || !slices.Equal(got, tc.want) {
				t.Fatalf("Plan = %v, %v, want %v, %v", got, found, tc.want, tc.found)
			}
			s := tc.start
			for _, a := range got {
				next, ok := a.Apply(s)
				if !ok {
					t.Fatalf("plan contains invalid action %s at %+v", a, s)
				}
				s = next
			}
			if s.GoalReached() != found {
				t.Fatalf("unexpected end state %+v", s)
			}
		})
	}
}
