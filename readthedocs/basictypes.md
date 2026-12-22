# Basic Types

This section describes basic Mangle data types, through syntax, type
expressions, examples.

We do this by defining words in a technical, precise sense. For readability, we
also introduce names from everyday language. So "name datum" is shortened to
"name", and similarly for other data types.

## Names

A *name datum* (name) refers to an entity or object in the domain of discourse.

**Syntax.** A name consists of one or several name *parts*.

A name part always starts with a slash `/` followed by non-empty
sequence of characters:
 * letters `A`..`Z` | `a`..`z`
 * digits `0`..`9`
 * punctuation characters `.` | `-` | `_` | `~` | `%`

A name part must **end in a letter or a digit**. The punctuation
characters `.` | `-` | `_` | `~` | `%` may only occur *between* letters
and digits. This ensures that a name is always followed by a delimiter,
in particular by the `.` that terminates a clause: in `p(X) :- X = /friday.`
the name is `/friday`, and the final `.` ends the clause. (Before v0.8.0,
`/friday.` would have been parsed as a single name, and the clause would
have lacked its terminating dot.)

Through the use of
[percent-encoding](https://en.wikipedia.org/wiki/Percent-encoding) it is
possible to encode many other characters.

Names play a role similar to uniform resource locators
([URL](https://en.wikipedia.org/wiki/URL)s) for the world wide web.

**Examples.**

```
/a
/test12
/antigone

/crates.io/fnv
/home.cern/news/news/computing/30-years-free-and-open-web
```

**Type**. A name has type `/name`.

**Unique name assumption.** Two distinct names are assumed to always refer to
distinct objects. Names are never considered equal to objects of other types.

This means, the only built-in notion of equality is syntactic. This assumption
has deep consequences for the meaning of Mangle programs.

## Numbers

An *integer number datum* (number) is a number between -(2^63-1)-1 and 2^63-1.
In other words, a 64-bit signed integer in two's complement representation.

**Type**. A number has type `/number`.

**Examples**.

```
0
1
128
-10000
```

## Floating-point Numbers

A *floating-point number datum* (float) is a 64-bit floating point number.

**Type**. A float has type `/float64`.

**Examples**.

```
3.141592
-10.5
```

**Comparisons**. The following comparison predicates are available for
floats:

*   `:float:lt`, `:float:le`, `:float:gt`, `:float:ge`: Comparison predicates
    for `float64` values (less-than, less-than-or-equal, greater-than,
    greater-than-or-equal respectively).

    These follow IEEE 754 total-ordering semantics for non-NaN values; any
    comparison involving `NaN` is false. Unlike `fn:float:*` arithmetic,
    `:float:*` do **not** coerce `/number` (int64) operands — both arguments
    must be `/float64`. Use the integer comparisons `<`, `<=`, `>`, `>=` for
    `/number`, and `=`, `!=` for type-polymorphic (in)equality.

## Strings

A *string datum* (string) is a sequence of Unicode characters in the UTF-8
encoding.

**Type**. A string has type `/string`.

Two strings are equal if they have the same sequence of bytes. Note that this is
more fine-grained than the Unicode standard concept of canonical equivalence and
compatibility.

Strings can be written in single or double quotes.

```
"foo"
'foo'
"something 'quoted'"
'something "quoted"'
```

The textual representation of a string in a program is a string literal. String
literals can contain *escape sequences*:

*   `\'`: single quote character
*   `\"`: double quote character
*   `\n` and `\`/newline/: newline character
*   `\t`: tab character
*   `\\ `: backslash character
*   `\x`*hh*: unicode character with given code specified by 2 hexadecimal
    digits *hh*
*   `\u{`*hhhhh?h?*`}`: unicode character with 4-6 hexadecimal digits *hhhhh?h?*

**Examples**. `"something \"quoted\" with escapes." 'A single quote \'
surrounded by single quotes' "A single quote \' surrounded by double quotes" "A
double quote \" surrounded by double quotes" "A newline \n" "A tab \t" "Java
class files start with \xca\xfe\xba\xbe" "The \u{01f624} emoji was originally
called 'Face with Look of Triumph'"`

**Multi-line strings** are supported using backticks

```
`
I write, erase, rewrite

Erase again, and then

A poppy blooms.
`
```

**Comparisons**. The following comparison predicates are available for
strings:

*   `:string:starts_with`, `:string:ends_with`, `:string:contains`: Test
    whether one string starts with, ends with, or contains another (fixed)
    string. A non-string argument makes the test false rather than an error.

*   `:string:matches`: Tests whether a string matches an [RE2](https://github.com/google/re2/wiki/Syntax)
    regular expression. The pattern is *not* implicitly anchored; use `^` and
    `$` for that, e.g. `:string:matches(Name, "^[a-z-]+$")`. Patterns are
    compiled once and cached.

    A pattern that does not compile is an error, not a false — an invalid
    pattern says the program is wrong, not the datum. A non-string subject is
    a silent false, like the fixed-shape predicates above; a non-string
    pattern is an error.

## Byte strings

A *byte string datum* (byte string) stands for a sequence of arbitrary bytes.

**Type**. A byte string has type `/bytes`.

Byte strings can be written as a string literal with a `b` prefix. Characters in
a byte string literal are going to be UTF-8 encoded.

Two byte strings are equal when their byte sequences are equal. A byte string is
never equal to a string, even both data items would have the same
byte-sequences.

**Examples**. `b"A \x80 byte carries special meaning in UTF8 encoded strings"
b"\x80\x81\x82\n" b"😤",`

The next-to-last example represented as the byte sequence \x80\x81\x82\0a. It is
not possible to write such a sequence in valid UTF-8 encoding.

The last example is represented as the byte sequence \xf0\x9f\x98\xa4 which is
the UTF-8 encoding of \u{01f624}.

## Time

A *time datum* (time) represents a specific instant in time. Internally, it is
represented as nanoseconds since the Unix epoch (1970-01-01 00:00:00 UTC).

**Type**. A time has type `/time`.

**Syntax and Examples**. Time values are typically produced by functions or
converted from other types. When formatted as a string, they follow the ISO 8601
format (RFC 3339).

```
1970-01-01T00:00:00Z
2024-01-15T10:30:00.123456789+01:00
```

**Built-in Functions and Predicates**.

*   `fn:time:now()`: Returns the current time.
*   `fn:time:parse_rfc3339(String)`: Parses a string into a time using
    RFC3339 format.
*   `fn:time:parse_civil(String, TimeZone)`: Parses a string into a time using
    RFC3339-like format without timezone specifier (e.g. `2006-01-02T15:04:05`),
    interpreting it in the given timezone. Example:
    `fn:time:parse_civil("2024-01-15T10:30:00", "America/Los_Angeles")`.
*   `fn:time:format(Time, UnitName)`: Formats a time into a string using the
    layout for the given unit. Supported units: `/year`, `/month`, `/day`,
    `/hour`, `/minute`, `/second`, `/millisecond`, `/microsecond`,
    `/nanosecond`.
*   `fn:time:format_civil(Time, TimeZone, UnitName)`: Formats a time in the
    specified timezone (e.g. "America/Los_Angeles").
*   `fn:time:trunc(Time, UnitName)`: Truncates a time to the given fixed-duration
    unit, in UTC. Supported units: `/day`, `/hour`, `/minute`, `/second`,
    `/millisecond`, `/microsecond`, `/nanosecond`. (`/day` is treated as a fixed
    24h period aligned to UTC midnight.)
*   `fn:time:trunc_civil(Time, TimeZone, UnitName)`: Truncates a time to the
    start of a calendar unit in the specified timezone (e.g.
    "America/Los_Angeles"). Supported units: `/year`, `/month`, `/week`, `/day`.
    Boundaries are computed against the wall clock in that timezone and are
    correct across DST transitions. `/week` yields the start of the ISO week
    (Monday, 00:00 local time).
*   `fn:time:add_civil(Time, TimeZone, N, UnitName)`: Adds N calendar units to
    a time in the specified timezone (e.g. "America/Los_Angeles"). Supported
    units: `/year`, `/month`, `/week`, `/day`. N may be negative. The civil
    time of day is preserved across DST transitions, so adding a day may
    advance the instant by 23 or 25 absolute hours. The resulting time is
    normalized (e.g. January 31st plus one month is March 2nd or March 3rd,
    depending on leap years).
*   `fn:time:weekday_civil(Time, TimeZone)`: Returns the ISO day of the week as
    a number, evaluated against the wall clock in the specified timezone (e.g.
    "America/Los_Angeles"): Monday is `1` through Sunday is `7`.
*   `fn:time:add(Time, Duration)`: Adds a duration to a time.
*   `fn:time:sub(Time1, Time2)`: Subtracts two times to get a duration.
*   `fn:time:year(Time)`, `fn:time:month(Time)`, `fn:time:day(Time)`,
    `fn:time:hour(Time)`, `fn:time:minute(Time)`, `fn:time:second(Time)`:
    Extract components from a time.
*   `fn:time:from_unix_nanos(Number)`, `fn:time:to_unix_nanos(Time)`: Convert
    between time and Unix nanoseconds.
*   `fn:time:min(Time)`, `fn:time:max(Time)`: Reducers that select the earliest
    or latest time instant in a group.
*   `:time:lt`, `:time:le`, `:time:gt`, `:time:ge`: Comparison predicates for
    time.

## Duration

A *duration datum* (duration) represents an elapsed period of time. It can be
positive or negative.

**Type**. A duration has type `/duration`.

**Syntax and Examples**. Durations are represented as a sequence of decimal
numbers and unit suffixes (e.g., `1h30m`, `300ms`).

```
1h30m0s
1s
-1s
1.5ms
150ns
```

**Built-in Functions and Predicates**.

*   `fn:duration:from_nanos(Number)`, `fn:duration:from_seconds(Number)`,
    `fn:duration:from_minutes(Number)`, `fn:duration:from_hours(Number)`: Create
    a duration from a quantity of units.
*   `fn:duration:nanos(Duration)`, `fn:duration:seconds(Duration)`,
    `fn:duration:minutes(Duration)`, `fn:duration:hours(Duration)`: Returns the
    duration in specified units.
*   `fn:duration:add(D1, D2)`: Adds two durations.
*   `fn:duration:mult(Duration, Number)`: Multiplies a duration by a factor.
*   `fn:duration:min(Duration)`, `fn:duration:max(Duration)`: Reducers that select the shortest or longest
    duration in a group.
*   `fn:duration:sum(Duration)`: Reducer that adds all durations together.
*   `:duration:lt`, `:duration:le`, `:duration:gt`, `:duration:ge`: Comparison
    predicates for durations.
