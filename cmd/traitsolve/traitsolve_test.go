package main

import (
	"os"
	"path/filepath"
	"testing"
)

// numSolutions loads an example program and returns the number of distinct
// solutions of a deferred query.
func numSolutions(t *testing.T, example, query string) int {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("..", "..", "examples", example))
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := loadProgram(string(source))
	if err != nil {
		t.Fatalf("%s: %v", example, err)
	}
	solutions, err := queryOutcome(ctx, query)
	if err != nil {
		t.Fatalf("%s: query %s: %v", example, query, err)
	}
	return len(solutions)
}

func TestTraitsHolds(t *testing.T) {
	tests := []struct {
		query string
		want  int // number of solutions: 0 = no impl, 1 = unique
	}{
		{"holds(/eq, /int)", 1},
		{"holds(/eq, fn:pair(/vec, /bool))", 1},
		{"holds(/eq, fn:pair(/vec, fn:pair(/vec, /int)))", 1},
		{"holds(/hash, fn:pair(/vec, /int))", 1},  // blanket impl
		{"holds(/mark, /bool)", 0},                // no impl
		{"holds(/mark, fn:pair(/vec, /bool))", 0}, // requires Mark, only Eq holds
	}
	for _, test := range tests {
		if got := numSolutions(t, "traits_holds.mg", test.query); got != test.want {
			t.Errorf("%s: got %d solutions, want %d", test.query, got, test.want)
		}
	}
}

func TestTraitsSelection(t *testing.T) {
	tests := []struct {
		query string
		want  int // 0 = no impl, 1 = unique, 2 = incoherent
	}{
		{"output(/element, fn:pair(/vec, /bool), X)", 1},
		{"select(/mark, /int, X)", 1},
		{"select(/mark, fn:pair(/vec, /bool), X)", 1},
		{"select(/mark, fn:pair(/vec, /int), X)", 2}, // overlapping impls
		{"select(/hash, /int, X)", 0},                // no Hash impls here
	}
	for _, test := range tests {
		if got := numSolutions(t, "traits_selection.mg", test.query); got != test.want {
			t.Errorf("%s: got %d solutions, want %d", test.query, got, test.want)
		}
	}
}
