package main

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestGCD(t *testing.T) {
	cases := []struct {
		a, b, want int64
	}{
		{12, 18, 6},
		{18, 12, 6},
		{7, 13, 1},
		{0, 5, 5},
		{-12, 18, 6},
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := GCD(c.a, c.b); got != c.want {
			t.Errorf("GCD(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLCM(t *testing.T) {
	cases := []struct {
		a, b, want int64
	}{
		{4, 6, 12},
		{-4, 6, 12},
		{7, 7, 7},
		{1, 13, 13},
	}
	for _, c := range cases {
		got, err := LCM(c.a, c.b)
		if err != nil {
			t.Fatalf("LCM(%d, %d) returned error: %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("LCM(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLCMZero(t *testing.T) {
	if _, err := LCM(0, 5); !errors.Is(err, ErrZero) {
		t.Fatalf("LCM(0, 5) error = %v, want ErrZero", err)
	}
}

func TestLCMOverflow(t *testing.T) {
	if _, err := LCM(math.MaxInt64, 2); !errors.Is(err, ErrOverflow) {
		t.Fatalf("overflow error = %v, want ErrOverflow", err)
	}
}

func TestGCDAll(t *testing.T) {
	got, err := GCDAll([]int64{12, 18, 24})
	if err != nil {
		t.Fatalf("GCDAll returned error: %v", err)
	}
	if got != 6 {
		t.Errorf("GCDAll = %d, want 6", got)
	}
}

func TestLCMAll(t *testing.T) {
	got, err := LCMAll([]int64{12, 18, 24})
	if err != nil {
		t.Fatalf("LCMAll returned error: %v", err)
	}
	if got != 72 {
		t.Errorf("LCMAll = %d, want 72", got)
	}
}

func TestLCMAllRejectsZero(t *testing.T) {
	if _, err := LCMAll([]int64{3, 0}); !errors.Is(err, ErrZero) {
		t.Fatalf("LCMAll error = %v, want ErrZero", err)
	}
}

func TestParseValues(t *testing.T) {
	got, err := ParseValues([]string{"12", " 18", "-24"})
	if err != nil {
		t.Fatalf("ParseValues returned error: %v", err)
	}
	want := []int64{12, 18, -24}
	if len(got) != len(want) {
		t.Fatalf("ParseValues length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("value %d = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestParseValuesRejectsText(t *testing.T) {
	if _, err := ParseValues([]string{"12", "x"}); err == nil {
		t.Fatal("expected an error for a non-numeric argument")
	}
}

func TestParseValuesEmpty(t *testing.T) {
	if _, err := ParseValues(nil); !errors.Is(err, ErrNoValues) {
		t.Fatalf("ParseValues(nil) error = %v, want ErrNoValues", err)
	}
}

func TestRunBoth(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"12", "18", "24"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr %q)", code, errBuf.String())
	}
	if out.String() != "gcd 6\nlcm 72\n" {
		t.Errorf("output = %q", out.String())
	}
}

func TestRunLcmOnly(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-only", "lcm", "4", "6", "10"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if out.String() != "lcm 60\n" {
		t.Errorf("output = %q", out.String())
	}
}

func TestRunBadInteger(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"12", "nope"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "bad integer") {
		t.Errorf("stderr = %q", errBuf.String())
	}
}

func TestRunZeroList(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"0", "5"}, &out, &errBuf); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunUnknownMode(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"-only", "nope", "6"}, &out, &errBuf); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}
