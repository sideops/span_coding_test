package main

import (
	"flag"
	"fmt"
	"os"

	"span_coding_test/internal/standings"
)

func main() {
	season := flag.Int("season", 1974, "Season to include from CSV (e.g. 1974 for 1974/75)")
	division := flag.Int("division", 1, "Division number to include")
	weeks := flag.Int("weeks", 10, "Number of matchweeks to include (first N matches per team)")
	flag.Parse()

	if *weeks <= 0 {
		fatalf("weeks must be > 0")
	}

	if flag.NArg() > 1 {
		fatalf("usage: standings [flags] [csv-file]")
	}

	input := os.Stdin
	if flag.NArg() == 1 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fatalf("open input file: %v", err)
		}
		defer f.Close()
		input = f
	}

	matches, err := standings.ParseMatches(input)
	if err != nil {
		fatalf("parse csv: %v", err)
	}

	filtered := standings.FilterMatches(matches, *season, *division)
	selected := standings.SelectFirstNMatchesPerTeam(filtered, *weeks)
	table := standings.BuildTable(selected)

	if err := standings.WriteTableCSV(os.Stdout, table); err != nil {
		fatalf("write output: %v", err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
