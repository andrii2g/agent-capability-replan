package main

import "slices"

// Plan uses breadth-first search because every action costs one step.
// A satisfied goal has an empty plan. An unreachable goal returns false.
func Plan(start State) ([]Action, bool) {
	type node struct {
		state State
		path  []Action
	}
	queue := []node{{state: start}}
	seen := map[State]bool{start: true}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current.state.GoalReached() {
			return current.path, true
		}
		for _, action := range actions {
			next, ok := action.Apply(current.state)
			if !ok || seen[next] {
				continue
			}
			seen[next] = true
			// Sibling paths must never share a writable backing array.
			path := append(slices.Clone(current.path), action)
			queue = append(queue, node{next, path})
		}
	}
	return nil, false
}
