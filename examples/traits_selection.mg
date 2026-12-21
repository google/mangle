# Trait solving for a functional language, part 2: selection, associated
# types, and coherence.
#
# Selection names the impl that serves a trait application. Coherence
# requires exactly one impl, so a query with more than one solution is an
# incoherence. Associated types are output columns under a functional
# dependency: the inputs determine the output.
# See docs/traitsolving.md for the full explanation.

# --- selection: which impl serves (Trait, Ty)? ---
Decl select(T, Ty, I) descr [ mode('+', '+', '-'), deferred(), fundep([T, Ty], [I]) ].

# --- output: the associated type of a trait application ---
Decl output(T, Ty, O) descr [ mode('+', '+', '-'), deferred(), fundep([T, Ty], [O]) ].

is_int(/int).
is_bool(/bool).
is_vec(/vec).

# trait Element { type Out }
# impl<T> Element for Vec<T> { type Out = T }
output(T, Ty, O) :- T = /element, :match_pair(Ty, C, E), is_vec(C), O = E.

# impl Mark for int
select(T, Ty, I) :- T = /mark, I = /impl_mark_int, is_int(Ty).

# impl<T: Mark> Mark for Vec<T>
select(T, Ty, I) :- T = /mark, I = /impl_mark_vec, :match_pair(Ty, C, E), is_vec(C).

# INCOHERENT duplicate: impl Mark for Vec<int> overlaps the impl above for
# every Vec<int> instantiation. A real compiler rejects this at definition
# time; here it surfaces as an ambiguous query result.
select(T, Ty, I) :- T = /mark, I = /impl_mark_vec_int, :match_pair(Ty, C, E), is_vec(C), is_int(E).

# Try, with the traitsolve command:
#
#   traitsolve examples/traits_selection.mg \
#     'output(/element, fn:pair(/vec, /bool), X)'           # UNIQUE: X = /bool
#     'select(/mark, /int, X)'                              # UNIQUE: /impl_mark_int
#     'select(/mark, fn:pair(/vec, /bool), X)'              # UNIQUE: /impl_mark_vec
#     'select(/mark, fn:pair(/vec, /int), X)'               # AMBIGUOUS (2 impls)
