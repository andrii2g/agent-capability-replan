package main

type Action string

const (
	PrepareLabel Action = "Prepare label"
	ReserveCaseA Action = "Reserve Case A"
	ReserveCaseB Action = "Reserve Case B"
	MountLabel   Action = "Mount label"
)

// Catalog order breaks ties between equally short plans.
var actions = [...]Action{PrepareLabel, ReserveCaseA, ReserveCaseB, MountLabel}

// Apply models one transition without touching the world. If a precondition
// fails, the original state is returned unchanged.
func (a Action) Apply(s State) (State, bool) {
	if s.GoalReached() {
		return s, false
	}
	switch a {
	case PrepareLabel:
		if s.LabelPrepared {
			return s, false
		}
		s.LabelPrepared = true
	case ReserveCaseA, ReserveCaseB:
		target := CaseA
		if a == ReserveCaseB {
			target = CaseB
		}
		if !s.LabelPrepared || s.ReservedCase != NoCase || !s.available(target) {
			return s, false
		}
		s.ReservedCase = target
	case MountLabel:
		if !s.LabelPrepared || !s.available(s.ReservedCase) {
			return s, false
		}
		s.MountedIn = s.ReservedCase
	default:
		return s, false
	}
	return s, true
}
