package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `gcdlcm - gcd and lcm for a list of integers

usage:
  gcdlcm [flags] N [N...]

flags:
  -only string   print gcd, lcm, or both (default "both")
  -sep string    separator between label and value (default " ")
  -q             bare values without labels

examples:
  gcdlcm 12 18 24
  gcdlcm -only lcm 4 6 10
  gcdlcm -q 9 6
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gcdlcm", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }

	only := fs.String("only", "both", "print gcd, lcm, or both")
	sep := fs.String("sep", " ", "separator between label and value")
	quiet := fs.Bool("q", false, "bare values without labels")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *only != "gcd" && *only != "lcm" && *only != "both" {
		fmt.Fprintf(stderr, "gcdlcm: unknown mode %q\n", *only)
		return 2
	}

	values, err := ParseValues(fs.Args())
	if err != nil {
		fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
		return 2
	}

	var result Result
	if *only != "lcm" {
		g, err := GCDAll(values)
		if err != nil {
			fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
			return 1
		}
		result.GCD = g
	}
	if *only != "gcd" {
		l, err := LCMAll(values)
		if err != nil {
			fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
			return 1
		}
		result.LCM = l
	}

	out, err := Format(result, *only, *sep, *quiet)
	if err != nil {
		fmt.Fprintf(stderr, "gcdlcm: %v\n", err)
		return 2
	}
	fmt.Fprint(stdout, out)
	return 0
}
