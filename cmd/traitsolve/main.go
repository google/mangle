// traitsolve: top-down evaluation of deferred predicates, demonstrated on
// trait-selection queries (see docs/traitsolving.md and
// examples/traits_*.mg).
//
// Usage: traitsolve <program.mg> <query-atom>...
//
// Builds a QueryContext from the analyzed program and evaluates each query
// against deferred predicates, reporting the number of distinct solutions
// (0 = no impl, 1 = unique impl, >1 = ambiguity).
package main

import (
	"fmt"
	"os"
	"strings"

	"codeberg.org/TauCeti/mangle-go/analysis"
	"codeberg.org/TauCeti/mangle-go/ast"
	"codeberg.org/TauCeti/mangle-go/engine"
	"codeberg.org/TauCeti/mangle-go/factstore"
	"codeberg.org/TauCeti/mangle-go/functional"
	"codeberg.org/TauCeti/mangle-go/parse"
	"codeberg.org/TauCeti/mangle-go/unionfind"
)

// loadProgram analyzes a source unit and returns a query context whose
// rule set includes bodyless facts as clauses, so deferred evaluation
// sees them.
func loadProgram(source string) (engine.QueryContext, error) {
	var ctx engine.QueryContext
	unit, err := parse.Unit(strings.NewReader(source))
	if err != nil {
		return ctx, fmt.Errorf("parse failed: %w", err)
	}
	info, err := analysis.AnalyzeOneUnit(unit, nil)
	if err != nil {
		return ctx, fmt.Errorf("analysis failed: %w", err)
	}

	predToRules := map[ast.PredicateSym][]ast.Clause{}
	for _, c := range info.Rules {
		sym := c.Head.Predicate
		predToRules[sym] = append(predToRules[sym], c)
	}
	store := factstore.NewSimpleInMemoryStore()
	for _, fact := range info.InitialFacts {
		sym := fact.Predicate
		predToRules[sym] = append(predToRules[sym], ast.Clause{Head: fact})
		if !store.Add(fact) {
			return ctx, fmt.Errorf("could not add fact %v", fact)
		}
	}
	return engine.QueryContext{
		PredToRules: predToRules,
		PredToDecl:  info.Decls,
		Store:       store,
	}, nil
}

// queryOutcome evaluates one deferred query and returns its distinct
// solutions.
func queryOutcome(ctx engine.QueryContext, queryStr string) ([]string, error) {
	query, err := parse.Atom(queryStr)
	if err != nil {
		return nil, fmt.Errorf("bad query %q: %w", queryStr, err)
	}
	// Evaluate ground function applications (e.g. fn:pair) in query args
	// into constants, so unification sees values.
	query, err = functional.EvalAtom(query, nil)
	if err != nil {
		return nil, fmt.Errorf("bad query %q: %w", queryStr, err)
	}
	decl := ctx.PredToDecl[query.Predicate]
	if decl == nil {
		return nil, fmt.Errorf("no decl for %v", query.Predicate)
	}
	if !decl.DeferredPredicate() {
		return nil, fmt.Errorf("%v is not deferred", query.Predicate)
	}
	solutions := map[string]bool{}
	err = ctx.EvalQuery(query, decl.Modes()[0], unionfind.New(), func(fact ast.Atom) error {
		solutions[fact.DisplayString()] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out []string
	for s := range solutions {
		out = append(out, s)
	}
	return out, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: traitsolve <program.mg> <query-atom>...")
		os.Exit(2)
	}
	source, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	ctx, err := loadProgram(string(source))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, q := range os.Args[2:] {
		solutions, err := queryOutcome(ctx, q)
		if err != nil {
			fmt.Printf("? %s\n  error: %v\n", q, err)
			continue
		}
		switch len(solutions) {
		case 0:
			fmt.Printf("? %s\n  NO IMPL\n", q)
		case 1:
			fmt.Printf("? %s\n  UNIQUE: %s\n", q, solutions[0])
		default:
			fmt.Printf("? %s\n  AMBIGUOUS (%d solutions):\n", q, len(solutions))
			for _, s := range solutions {
				fmt.Printf("    %s\n", s)
			}
		}
	}
}
