# Trait Solving with Mangle

![docu badge spec reference](docu_spec_reference.svg)

Trait solving is the problem at the heart of type classes (Haskell),
traits (Rust, Ferlium), and similar systems: given a trait application
such as `Eq (Vec<int>)`, decide whether it holds, and if so, *which*
implementation serves it. This document shows how to encode trait
solving as a Mangle program and how to evaluate trait queries
goal-directed with the `traitsolve` command.

The encoding follows the same approach that Rust's `chalk` project
takes: impls become logical rules, trait applications become queries,
and the trait solver becomes a logic-programming evaluator. The
resulting programs are not in the Datalog fragment: they use function
symbols, modes, and deferred evaluation, all of which Mangle supports.

* [A first example](#a-first-example)
* [The encoding rules](#the-encoding-rules)
* [Associated types](#associated-types)
* [Selection and coherence](#selection-and-coherence)
* [Invoking the trait solver](#invoking-the-trait-solver)
* [What the logic program does not cover](#what-the-logic-program-does-not-cover)

## A first example

Here is a fragment of `examples/traits_holds.mg`, which encodes a
trait system with `Mark`, `Eq`, and `Hash`:

```
Decl holds(T, Ty) descr [ mode('+', '+'), deferred() ].

is_int(/int).
is_bool(/bool).
is_vec(/vec).

# impl Mark for int
holds(T, Ty) :- T = /mark, is_int(Ty).

# impl<T: Mark> Mark for Vec<T>
holds(T, Ty) :- T = /mark, :match_pair(Ty, C, E), is_vec(C), holds(/mark, E).

# blanket impl<T: Eq> Hash for T
holds(T, Ty) :- T = /hash, holds(/eq, Ty).

# impl<T: Eq> Eq for Vec<T>
holds(T, Ty) :- T = /eq, :match_pair(Ty, C, E), is_vec(C), holds(/eq, E).
```

Each clause is one impl. The prerequisites of an impl (the `T: Mark`
part of `impl<T: Mark> Mark for Vec<T>`) become premises of the clause.
A blanket impl is a clause whose head does not constrain the type at
all. Recursion is fine: querying `Eq (Vec (Vec int))` descends into
`Eq (Vec int)`, then `Eq int`, where a fact-clause answers.

Types are encoded as ground terms: scalar types are name constants
(`/int`), and a parameterized type like `Vec<T>` is a pair
`fn:pair(/vec, T)` built from the type constructor's name and the
argument. Larger arities nest pairs (`fn:pair(/result,
fn:pair(T, E))` for `Result<T, E>`), or a dedicated list of arguments
can be used with `fn:struct`.

## The encoding rules

Four rules make the encoding well-behaved. The first two are about
termination, the last two are workarounds for the current toolchain.

1. **Keep rule heads flat.** The head of an impl-clause mentions only
   variables (`holds(T, Ty)`), never a compound term like
   `holds(/mark, fn:pair(/vec, T))`. Structure is matched in the body
   instead (next rule). A compound head would make bottom-up
   evaluation derive facts for `T = Vec<T>` inside `Vec<T>` and so on
   forever; there is no such thing as a "term of unknown depth" in a
   bottom-up fixpoint. With flat heads, no rule can *construct* a
   deeper term than its premises matched.

2. **Decompose types in the body with `:match_pair`.** The built-in
   predicate `:match_pair(Scrutinee, Left, Right)` has mode
   `('+', '-', '-')`: given a ground scrutinee that is a pair, it binds
   `Left` and `Right`. Combined with a type-head fact (`is_vec(C)`) it
   expresses "this type is a `Vec` with element type `E`". Every
   recursive premise then works on a strictly smaller term, so
   goal-directed evaluation terminates. A query can still use
   `fn:pair(...)` in its arguments; `traitsolve` evaluates those to
   pair values before unification.

3. **Mark the query predicate `deferred()` with all-input modes.**
   Deferred predicates are evaluated by backward chaining (SLD
   resolution, see `engine/topdown.go`), driven by the query. This is
   the evaluation strategy a trait solver needs: you ask about a
   concrete application, and only the impls whose heads can match are
   visited. Deferred predicates must have all argument positions
   marked as input, which matches the discipline of the trait systems
   being encoded: selection runs *after* types are known.

4. **Do not end a clause in a name constant.** A clause ending in
   `C = /vec.` fails to parse: the CONSTANT lexer rule includes `.`
   among its characters, so `/vec.` is one token and the clause's dot
   disappears. End the clause in an atom instead (`is_vec(C)`, a
   recursive call, or a `:match_*` premise). This is a lexer wart, not
   a semantic restriction.

Base type matching goes through facts (`is_int(Ty)`) rather than
equality, mostly because of rule 4; it also reads more like an impl
head.

## Associated types

A trait with an associated type (`trait Element { type Out; }`) adds
an output to the application: `Element` of `Vec<T>` determines `Out =
T`. Encode this as a predicate with an output column and a functional
dependency:

```
Decl output(T, Ty, O) descr [ mode('+', '+', '-'), deferred(), fundep([T, Ty], [O]) ].

# impl<T> Element for Vec<T> { type Out = T }
output(T, Ty, O) :- T = /element, :match_pair(Ty, C, E), is_vec(C), O = E.
```

The `fundep` records what the trait system guarantees: inputs
determine outputs. Querying with a variable in the output position
computes the associated type; querying with both positions ground
checks a written annotation. Trait *effects*, mutability, and other
non-type results are output columns in the same style.

Multi-parameter traits work the same way: `Tr<A, B>` becomes a
predicate over both types, and the fundeps state which inputs
determine which outputs.

## Selection and coherence

Answering "does it hold" is not always enough: the compiler needs to
know *which* impl was selected, because the impl's code is what runs.
Make the impl identity an output column:

```
Decl select(T, Ty, I) descr [ mode('+', '+', '-'), deferred(), fundep([T, Ty], [I]) ].

# impl Mark for int
select(T, Ty, I) :- T = /mark, I = /impl_mark_int, is_int(Ty).

# impl<T: Mark> Mark for Vec<T>
select(T, Ty, I) :- T = /mark, I = /impl_mark_vec, :match_pair(Ty, C, E), is_vec(C).

# INCOHERENT duplicate: impl Mark for Vec<int>
select(T, Ty, I) :- T = /mark, I = /impl_mark_vec_int, :match_pair(Ty, C, E), is_vec(C), is_int(E).
```

Coherence (the property that at most one impl can serve an
application) then falls out of cardinality: a query with more than one
solution is an incoherence, and a compiler would reject it — for the
program above, at the definition of the third impl. The two-solution
case is demonstrated live in `examples/traits_selection.mg`.

## Invoking the trait solver

The `cmd/traitsolve` program analyzes a source unit, builds a
`QueryContext`, and evaluates deferred queries, classifying each
result:

```
$ cd mangle-go
$ go build ./cmd/traitsolve
$ ./traitsolve examples/traits_holds.mg 'holds(/eq, fn:pair(/vec, /bool))'
? holds(/eq, fn:pair(/vec, /bool))
  UNIQUE: holds(/eq,fn:pair(/vec, /bool))
$ ./traitsolve examples/traits_selection.mg 'select(/mark, fn:pair(/vec, /int), X)'
? select(/mark, fn:pair(/vec, /int), X)
  AMBIGUOUS (2 solutions):
    select(/mark,fn:pair(/vec, /int),/impl_mark_vec)
    select(/mark,fn:pair(/vec, /int),/impl_mark_vec_int)
```

The classification is the usual trichotomy of trait solvers:

| result    | meaning                              |
|-----------|--------------------------------------|
| `NO IMPL` | no implementation applies            |
| `UNIQUE`  | exactly one implementation applies   |
| `AMBIGUOUS` | more than one; incoherence         |

The two example programs are checked by tests
(`cmd/traitsolve/traitsolve_test.go`), so they cannot silently rot.

To embed the solver rather than shell out, use the same API the
command uses: `analysis.AnalyzeOneUnit` for the program, then
`engine.QueryContext` with `EvalQuery` per application. The query
context's maps are built once per program; queries are cheap and can
be interleaved with the rest of a compiler. Ground function
applications in query arguments must be evaluated first
(`functional.EvalAtom`), so that unification sees values rather than
unevaluated terms.

## What the logic program does not cover

A real trait solver is entangled with type inference, and those parts
belong in the host language, not in the rules:

* **Suspended goals.** Inference asks about applications whose types
  are only partially known. The logic program requires ground inputs
  (deferred predicates are all-input). The host must keep a list of
  pending applications and re-ask them as unification reveals more.
* **Caching.** `EvalQuery` has no tabling: the same application asked
  twice is resolved twice. A compiler memoizes answers by canonical
  application; the recursion limit of a real solver then becomes
  "cycle detection plus depth bound", which the host must supply.
* **Coinductive cycles.** For output-less traits, impls may require
  one another in a cycle. A coinductive semantics (a cycle counts as
  success if no output must be produced) needs an evaluation strategy
  that top-down resolution does not provide on its own.
* **Order independence.** The fixpoint of the rules is order
  independent, but goal-directed evaluation with side effects (such
  as caching or external callbacks) may not be; keep the host state
  associative (keyed by canonical query).

For lookups that are not rule-shaped — visibility of impls per module,
effect checking on the selected impl, custom derivers — the
`ExternalPredicateCallback` interface of the engine is the hook:
declare the predicate `external()`, implement `ExecuteQuery`, and the
deferred evaluation will call into the host with inputs, output
filters, and subgoal pushdown.
