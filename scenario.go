package main

type Scenario string

const Replan Scenario = "replan"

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

	// The case is taken after preparation returns its observation, before
	// the next attempt. The reservation will discover the change.
	if action == PrepareLabel && w.scenario == Replan {
		w.state.CaseAAvailable = false
		result.Event = "Case A became unavailable"
	}
	return result
}
