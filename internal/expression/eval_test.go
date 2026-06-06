package expression

import (
	"math"
	"testing"
)

func TestEvalBasicArithmetic(t *testing.T) {
	cases := []struct {
		expr  string
		expect float64
	}{
		{"1+2", 3},
		{"3-1", 2},
		{"2*3", 6},
		{"10/2", 5},
		{"2**3", 8},
		{"-5", -5},
		{"+3", 3},
		{"1 + 2 * 3", 7},
		{"(1 + 2) * 3", 9},
		{"10 % 3", 1},
	}

	for _, c := range cases {
		got, err := Eval(c.expr)
		if err != nil {
			t.Errorf("Eval(%q) = error %v, want %v", c.expr, err, c.expect)
			continue
		}
		if got != c.expect {
			t.Errorf("Eval(%q) = %v, want %v", c.expr, got, c.expect)
		}
	}
}

func TestEvalFunctions(t *testing.T) {
	cases := []struct {
		expr  string
		expect float64
	}{
		{"abs(-5)", 5},
		{"sqrt(9)", 3},
		{"sin(0)", 0},
		{"cos(0)", 1},
		{"ceil(1.2)", 2},
		{"floor(1.9)", 1},
		{"round(2.5)", 3},
		{"log(1)", 0},
		{"max(3, 5, 2)", 5},
		{"min(3, 5, 2)", 2},
	}

	for _, c := range cases {
		got, err := Eval(c.expr)
		if err != nil {
			t.Errorf("Eval(%q) = error %v, want %v", c.expr, err, c.expect)
			continue
		}
		if got != c.expect {
			t.Errorf("Eval(%q) = %v, want %v", c.expr, got, c.expect)
		}
	}
}

func TestEvalNestedFunctions(t *testing.T) {
	got, err := Eval("sqrt(abs(-16))")
	if err != nil {
		t.Fatal(err)
	}
	if got != 4 {
		t.Errorf("got %v, want 4", got)
	}

	got, err = Eval("round(sqrt(2) ** 2)")
	if err != nil {
		t.Fatal(err)
	}
	expected := math.Round(math.Pow(math.Sqrt(2), 2))
	if got != expected {
		t.Errorf("got %v, want %v", got, expected)
	}
}

func TestEvalErrors(t *testing.T) {
	cases := []string{
		"",
		"1/0",
		"unknown(1)",
		"abs(1, 2)",
		"1 2",
		"+",
		"sqrt",
	}

	for _, c := range cases {
		_, err := Eval(c)
		if err == nil {
			t.Errorf("Eval(%q) expected error, got nil", c)
		}
	}
}

func TestEvalComplexExpressions(t *testing.T) {
	got, err := Eval("3 + 4 * 2 / (1 - 5) ** 2 ** 3")
	if err != nil {
		t.Fatal(err)
	}

	got, err = Eval("max(1, abs(-5), 3) * 2")
	if err != nil {
		t.Fatal(err)
	}
	if got != 10 {
		t.Errorf("got %v, want 10", got)
	}
}

func TestEvalNegation(t *testing.T) {
	cases := []struct {
		expr  string
		expect float64
	}{
		{"-1", -1},
		{"--5", 5},
		{"-3**2", -9},
		{"(-3)**2", 9},
	}

	for _, c := range cases {
		got, err := Eval(c.expr)
		if err != nil {
			t.Errorf("Eval(%q) = error %v, want %v", c.expr, err, c.expect)
			continue
		}
		if got != c.expect {
			t.Errorf("Eval(%q) = %v, want %v", c.expr, got, c.expect)
		}
	}
}
