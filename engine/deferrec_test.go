package engine

import (
	"testing"

	"codeberg.org/TauCeti/mangle-go/ast"
	"codeberg.org/TauCeti/mangle-go/factstore"
	"codeberg.org/TauCeti/mangle-go/functional"
	"codeberg.org/TauCeti/mangle-go/unionfind"
)

// See EvalPremise's deferred branch in topdown.go.
func TestDeferredRecursion(t *testing.T) {
	store := factstore.NewSimpleInMemoryStore()
	clauses := []ast.Clause{
		clause(`q(Ty) :- is_int(Ty).`),
		clause(`q(Ty) :- :match_pair(Ty, C, E), C = /vec, q(E).`),
	}
	facts := []ast.Atom{atom("is_int(/int)")}

	qDecl, err := ast.NewDecl(atom("q(Ty)"), []ast.Atom{
		atom("mode('+')"),
		atom("deferred()"),
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	allClauses := append(append([]ast.Clause{}, clauses...), []ast.Clause{{Head: facts[0]}}...)
	if err := analyzeAndEvalProgramWithDecls(t, allClauses, []ast.Decl{qDecl}, store); err != nil {
		t.Fatalf("analysis/eval failed: %v", err)
	}

	ctx := QueryContext{
		PredToRules: map[ast.PredicateSym][]ast.Clause{
			ast.PredicateSym{"q", 1}:      clauses,
			ast.PredicateSym{"is_int", 1}: {{Head: facts[0]}},
		},
		PredToDecl: map[ast.PredicateSym]*ast.Decl{
			ast.PredicateSym{"q", 1}: &qDecl,
		},
		Store: store,
	}

	for _, queryStr := range []string{
		"q(fn:pair(/vec, /int))",
		"q(fn:pair(/vec, fn:pair(/vec, /int)))",
	} {
		query, err := functional.EvalAtom(atom(queryStr), nil)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		err = ctx.EvalQuery(query, []ast.ArgMode{ast.ArgModeInput}, unionfind.New(), func(fact ast.Atom) error {
			found = true
			return nil
		})
		if err != nil {
			t.Fatalf("query %s failed: %v", queryStr, err)
		}
		if !found {
			t.Errorf("query %s: no solution, want one", queryStr)
		}
	}
}
