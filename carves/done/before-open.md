# Carve: an opener that requires what precedes it

> **CLOSED (2026-09-27).** One part, landed the day the carve opened as queue item #45, with
> `LangShell`'s comment folded in on Bill's call; the decisions live in `specs/bracket-parser.md`
> (the flanking bullet, the parsing rules, the `LangShell` bullet) and R362–R363.

mini-spec is building an Emacs Lisp table in its own `minispecsdom`, and its one need from sdom
is `BeforeOpen`: the dual of `BeforeClose`, a pattern matched against the rune before an
opener. In Elisp `?(` and `?\)` are the characters `(` and `)`, so a table without char
literals sees an unbalanced bracket. A char-literal group is expressible today with
`CloseRegex` — `Open: {"?"}`, `AllowedInner: {}` — except that `?` must open only at the start
of a token, and nothing can say so: `boundaryOK` guards only markers that begin with a word
character, and `?` is not one. mini-spec measured 16,571 `?` right after a symbol character
(`f-exists?`, `_update?)`) over 10,730 installed `.el` files; an unflanked group misfires on
every one, and `_update?)` swallows the `)`.

**Provenance.** mini-spec's, 2026-09-27:
`~/work/mini-spec/requests/sdom-before-open.md`. Our acknowledgement is in `requests/`.
@ark-request-ref: /home/deck/work/mini-spec/requests/sdom-before-open.md
@ark-response-ref: requests/RESP-sdom-before-open.md

**Measured against the code, 2026-09-27.** `matchOpen` (code mode) and `matchInner` (a
restricted group's `AllowedInner`) both find an opener through `matchGroupOpen`, which already
applies `AfterOpen`; one check there covers literal `Open` and `OpenRegex` in both places.
`BracketContext` resolves an opener's group from its text (`groupOf`), so pairing and
`rebuild()` need nothing. `otherRun` and the close-is-open closer call `matchPattern` directly:
a run met inside its group is content or a closer, never an opener, and is not tested against
`BeforeOpen`.

## Status

- [x] ~~**Item 1 — `BeforeOpen`, the dual of `BeforeClose`.**~~ **LANDED (2026-09-27 — `#45`.)**

<a id="1"></a>

## Item 1

Add `BeforeOpen string` to `BracketGroup`: a pattern matched against the one rune before an
opener, satisfied at the start of input, compiled by `check()` like `BeforeClose` and named in
its error. It applies to literal `Open` and to `OpenRegex`, wherever an opener is matched.

Tests, from the request: `(eq c ?\))` pairs its outer parens with the char literal as one group
between them; `(f-exists? x)` has no char group; `?a` at start of input opens one; a restricted
group listing the char group in `AllowedInner` applies the same test. And `Check()` names the
group for a `BeforeOpen` that does not compile.

**DECIDED (Bill, 2026-09-27): `LangShell`'s `#` takes `BeforeOpen`, in this item.** R121's
field test went red on the new field, live in no shipped table, and the probe for a table
that needs it found one of ours misreading: `LangShell` opened a comment at every `#`, so
`echo a#b; x` and `echo $# ; x` lost the rest of the line, and `echo ${#x} ; x` left `{`
unclosed with its `}` inside the comment. In shell `#` begins a comment only at the start of
a word — bash prints `a#b`, the argument count, and the length of `$x`. The group takes
`BeforeOpen: [\s;&|()<>]`, whitespace or an operator character; a quote is mid-word, so
`"a"#b` is not a comment either. R121 stays as written, and the field is live where a table
needs it.
