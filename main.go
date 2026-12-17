package main

//go:generate go run . -scenario normal -out examples/normal.svg
//go:generate go run . -scenario replan -out examples/replan.svg
//go:generate go run . -scenario impossible -out examples/impossible.svg

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("agent-capability-replan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	name := flags.String("scenario", string(Replan), "museum scenario (normal, replan, impossible)")
	out := flags.String("out", "output/plan.svg", "destination for the SVG diagram")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\n", flags.Arg(0))
		return 2
	}
	scenario := Scenario(*name)
	switch scenario {
	case Normal, Replan, Impossible:
	default:
		fmt.Fprintf(stderr, "unknown scenario %q (choose normal, replan or impossible)\n", scenario)
		return 2
	}
	if !strings.EqualFold(filepath.Ext(*out), ".svg") {
		fmt.Fprintln(stderr, "-out must be an .svg file")
		return 2
	}

	world := NewWorld(scenario)
	trace, err := Run(world.Observe(), world.Execute)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprint(stdout, trace.Report())
	if err := saveSVG(*out, trace); err != nil {
		fmt.Fprintln(stderr, "write diagram:", err)
		return 1
	}
	fmt.Fprintln(stdout, "\nDiagram saved to", *out)
	return 0
}
