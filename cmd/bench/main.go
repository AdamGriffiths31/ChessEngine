// Package main is the bench multi-tool binary. See usage for its subcommands.
package main

import (
	"fmt"
	"os"
)

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: bench <subcommand> [flags]

Subcommands:
  sts        Strategic Test Suite (STS) benchmark
  profile    CPU/memory profiling utility
  sprt       SPRT regression test between two UCI binaries
  mates      Matetrack mate-finding suite

Run "bench <subcommand> -h" for flags on a specific subcommand.`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "sts":
		err = runSTS(os.Args[2:])
	case "profile":
		err = runProfile(os.Args[2:])
	case "mates":
		err = runMates(os.Args[2:])
	case "sprt":
		err = runSPRT(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
