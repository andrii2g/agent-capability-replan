# Agent capability replanning

A museum assistant prepares an exhibit label and tries to reserve Case A. Another employee has just taken it. The assistant uses the failed reservation to update its view of the museum, reserves Case B, and mounts the **same label**.

![The first plan prepares a label and fails to reserve Case A. A second search keeps the prepared label, reserves Case B, and mounts it. One preparation in total.](examples/replan.svg)

This small demo of goal-oriented action planning runs offline with Go 1.22 or later. It uses four local mock actions and the Go standard library. No model, credentials, or network access are needed.

## Run the demo

```sh
go run .
```

Read the execution trace in the terminal and open `output/plan.svg` in a browser. Each run replaces the diagram at the selected path. Use `-out` to keep the results side by side.

```sh
go run . -scenario normal     -out output/normal.svg
go run . -scenario replan     -out output/replan.svg
go run . -scenario impossible -out output/impossible.svg
```

| Scenario | Change after preparation | Searches | Result |
| --- | --- | ---: | --- |
| [normal](examples/normal.svg) | Both cases stay free | 1 | Mounted in A |
| [replan](examples/replan.svg) (default) | A is taken | 2 | Mounted in B |
| [impossible](examples/impossible.svg) | Both are taken | 2 | No valid plan |

All three scenarios prepare the label once. The impossible scenario completes the simulation successfully and reports an unmet goal. The executable exits with code `0` for a completed simulation, `1` for an execution or output error, and `2` for invalid arguments.

## How the agent chooses actions

The [goal](state.go) is to have the label mounted in any case. The [planner](planner.go) uses breadth-first search over copies of the observed state. Each action costs one step, so the first solution it finds is a shortest plan. The [action catalog](actions.go) lists A before B to break ties.

| Action | Requires | Effect |
| --- | --- | --- |
| `PrepareLabel` | Label still needs preparation | Marks the label ready |
| `ReserveCaseA` | Label ready, A available, no reservation | Reserves A |
| `ReserveCaseB` | Label ready, B available, no reservation | Reserves B |
| `MountLabel` | Label ready and the reserved case available to the assistant | Mounts the label in that case |

Only the [simulated world](scenario.go) knows which scenario is running. It applies the same rules as the planner and can change between observations. Searching never triggers a world event.

## Why preparation runs once

The `world` line in the trace shows the viewer when the environment changes. The agent learns about the change one step later.

1. **Preparation succeeds.** The returned snapshot shows a ready label and two free cases. Someone then takes A.
2. **Reservation fails.** The attempted reservation returns a fresh snapshot. A is taken, B is free, the label is ready, and no case is reserved. The [executor](executor.go) discards the pending mount.
3. **Search starts from that snapshot.** The planner rules out `PrepareLabel` because the label is ready. A is unavailable, leaving `ReserveCaseB` followed by `MountLabel` as the shortest plan.

Try `impossible` to see why the observation matters. The same failure now reports that B is also taken. The same search exhausts its options without attempting another reservation.

The [terminal report](trace.go) and [SVG](svg.go) use one execution trace. It records each plan and the attempts actually made. Skipped actions stay visible in the diagram and contribute nothing to the execution counts.

## Verify

```sh
go test ./...
go vet ./...
```

The tests check the actual call sequence, the state passed into the second search, the rendered steps, and all three outcomes. They also compare freshly rendered diagrams with the committed examples. After changing the actions or [SVG template](plan.svg.tmpl), run `go generate ./...` to refresh the examples and review the diff.
