package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("agent-capability-replan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	name := flags.String("scenario", string(Replan), "museum scenario (replan)")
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
	if scenario != Replan {
		fmt.Fprintf(stderr, "unknown scenario %q\n", scenario)
		return 2
	}

	world := NewWorld(scenario)
	trace, err := Run(world.Observe(), world.Execute)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprint(stdout, trace.Report())
	return 0
}
