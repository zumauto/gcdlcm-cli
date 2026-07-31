package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Sentinel errors returned by the helpers below.
var (
	ErrNoValues = errors.New("need at least one integer")
	ErrZero     = errors.New("zero has no least common multiple")
	ErrOverflow = errors.New("least common multiple overflows int64")
	ErrMode     = errors.New("mode must be gcd, lcm, or both")
)

// Result holds the two values computed for one list of integers.
type Result struct {
	GCD int64
	LCM int64
}

// GCD returns the greatest common divisor of a and b. Negative inputs are
// reduced to their absolute value, and GCD(x, 0) is x.
func GCD(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of a and b. Both values must be
// non-zero and the result must fit in an int64.
func LCM(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, ErrZero
	}
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	g := GCD(a, b)
	if a/g > math.MaxInt64/b {
		return 0, ErrOverflow
	}
	return (a / g) * b, nil
}

// GCDAll folds GCD over the list.
func GCDAll(values []int64) (int64, error) {
	if len(values) == 0 {
		return 0, ErrNoValues
	}
	g := values[0]
	for _, v := range values[1:] {
		g = GCD(g, v)
	}
	return g, nil
}

// LCMAll folds LCM over the list and stops at the first zero or overflow.
func LCMAll(values []int64) (int64, error) {
	if len(values) == 0 {
		return 0, ErrNoValues
	}
	l := values[0]
	if l < 0 {
		l = -l
	}
	if l == 0 {
		return 0, ErrZero
	}
	for _, v := range values[1:] {
		next, err := LCM(l, v)
		if err != nil {
			return 0, err
		}
		l = next
	}
	return l, nil
}

// ParseValues converts the positional arguments to int64 values.
func ParseValues(args []string) ([]int64, error) {
	if len(args) == 0 {
		return nil, ErrNoValues
	}
	values := make([]int64, 0, len(args))
	for _, raw := range args {
		v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("bad integer %q", raw)
		}
		values = append(values, v)
	}
	return values, nil
}

// Format renders the computed values for stdout. Labels are dropped in quiet
// mode, and mode selects which lines are printed.
func Format(r Result, mode, sep string, quiet bool) (string, error) {
	if mode != "gcd" && mode != "lcm" && mode != "both" {
		return "", ErrMode
	}
	var b strings.Builder
	if mode == "gcd" || mode == "both" {
		writeLine(&b, "gcd", r.GCD, sep, quiet)
	}
	if mode == "lcm" || mode == "both" {
		writeLine(&b, "lcm", r.LCM, sep, quiet)
	}
	return b.String(), nil
}

func writeLine(b *strings.Builder, label string, value int64, sep string, quiet bool) {
	if quiet {
		fmt.Fprintf(b, "%d\n", value)
		return
	}
	fmt.Fprintf(b, "%s%s%d\n", label, sep, value)
}
