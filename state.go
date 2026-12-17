package main

type Case string

const (
	NoCase Case = ""
	CaseA  Case = "A"
	CaseB  Case = "B"
)

// State is a value snapshot. A reserved case stays available to its holder.
type State struct {
	LabelPrepared  bool
	CaseAAvailable bool
	CaseBAvailable bool
	ReservedCase   Case
	MountedIn      Case
}

func (s State) GoalReached() bool {
	return s.MountedIn != NoCase
}

func (s State) available(c Case) bool {
	return c == CaseA && s.CaseAAvailable || c == CaseB && s.CaseBAvailable
}
