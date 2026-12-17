package main

type Scenario string

const (
	Normal     Scenario = "normal"
	Replan     Scenario = "replan"
	Impossible Scenario = "impossible"
)

// World holds the actual exhibit state, which can change between observations.
type World struct {
	state    State
	scenario Scenario
}

func NewWorld(scenario Scenario) *World {
	return &World{
		state:    State{CaseAAvailable: true, CaseBAvailable: true},
		scenario: scenario,
	}
}

func (w *World) Observe() State {
	return w.state
}

// An Attempt records what the agent learned and, separately, any subsequent
// world event for the viewer. Only Observed is input to the next search.
type Attempt struct {
	Action   Action
	Observed State
	Failure  string
	Event    string
}

func (w *World) Execute(action Action) Attempt {
	next, ok := action.Apply(w.state)
	result := Attempt{Action: action, Observed: next}
	if !ok {
		result.Failure = "preconditions not met"
		if action == ReserveCaseA && !w.state.CaseAAvailable ||
			action == ReserveCaseB && !w.state.CaseBAvailable {
			result.Failure = "case unavailable"
		}
		return result
	}
	w.state = next

	// Inject any change after taking the preparation snapshot. The next
	// reservation will discover it. Only the world knows the scenario.
	if action == PrepareLabel {
		switch w.scenario {
		case Replan:
			w.state.CaseAAvailable = false
			result.Event = "Case A became unavailable"
		case Impossible:
			w.state.CaseAAvailable = false
			w.state.CaseBAvailable = false
			result.Event = "Both cases became unavailable"
		}
	}
	return result
}
