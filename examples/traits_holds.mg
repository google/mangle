# Trait solving for a functional language, part 1: does a trait hold?
#
# This encodes the "selection kernel" of a trait system in the style of
# Haskell/Rust/Ferlium: given fully known types, which trait applications
# hold? See docs/traitsolving.md for the full explanation.
#
# Types are ground terms:
#   scalars  /int, /bool
#   Vec<T>   fn:pair(/vec, T)
#
# The query predicate holds(Trait, Ty) is deferred: it is evaluated
# goal-directed (top-down) from its inputs. Recursive impls then descend
# into strictly smaller types, which is why this terminates.

Decl holds(T, Ty) descr [ mode('+', '+'), deferred() ].

# --- type-head facts (used to keep clause heads flat) ---
is_int(/int).
is_bool(/bool).
is_vec(/vec).

# --- impls, one clause each ---

# impl Mark for int
holds(T, Ty) :- T = /mark, is_int(Ty).

# impl<T: Mark> Mark for Vec<T>
holds(T, Ty) :- T = /mark, :match_pair(Ty, C, E), is_vec(C), holds(/mark, E).

# blanket impl<T: Eq> Hash for T
holds(T, Ty) :- T = /hash, holds(/eq, Ty).

# impl Eq for int
holds(T, Ty) :- T = /eq, is_int(Ty).

# impl Eq for bool
holds(T, Ty) :- T = /eq, is_bool(Ty).

# impl<T: Eq> Eq for Vec<T>
holds(T, Ty) :- T = /eq, :match_pair(Ty, C, E), is_vec(C), holds(/eq, E).

# Try, with the traitsolve command:
#
#   traitsolve examples/traits_holds.mg \
#     'holds(/eq, fn:pair(/vec, /bool))'          # UNIQUE (recursive impl)
#     'holds(/hash, fn:pair(/vec, /int))'         # UNIQUE (blanket impl)
#     'holds(/mark, /bool)'                       # NO IMPL
#     'holds(/eq, fn:pair(/vec, fn:pair(/vec, /int)))'  # UNIQUE (nesting)
