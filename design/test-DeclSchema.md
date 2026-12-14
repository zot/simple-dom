# Test Design: declaration schemas
**Source:** crc-DeclSchema.md, crc-GoSchema.md, crc-LuaSchema.md, crc-ShellSchema.md

## Test: a declaration under a comment is found
**Purpose:** R134, R145 — the shape that is the norm, not the edge
**Input:** `// CRC: crc-Doc.md | R1\nfunc Index(k string) int {`, where the comment's
closing newline is a `Closer` and the following text begins `func` with no
separator in front of it
**Expected:** one declaration, named `Index`
**Refs:** crc-DeclSchema.md, seq-declare.md#1.2.2
**Code:** sdom/schema/declaration_test.go
**Alarm:** 1
**Fire alarm:** Test the statement start against the immediately preceding sibling
without skipping comment groups. Red: **nearly every declaration in `sdom/`
disappears** — 183 of them sit directly under a `// CRC:` comment. The count is what
sees it; nothing about bytes or structure changes.
**Inject:** sdom/schema/schema.go:precededBySeparator
**Pulled:** 2026-08-31 — rang, and reproduced the real defect exactly. The injection
was this function's *own documented alternative* — skip fully backward over comments
and whitespace as `skipForward` does, then look at what you land on — rather than a
strawman. Red across the corpus, per file: **16 declarations found where column-0
keywords say 241**. That is the defect this code was written to fix, restored and
re-caught. ~~183 of them~~ — the prose said 183, counting only the anchored ones;
**225** vanish.

## Test: a comment before the keyword does not hide a declaration
**Purpose:** R145 — the backward skip, in its other position
**Input:** `/* c */ func Foo() {`
**Expected:** one declaration, named `Foo`
**Refs:** crc-DeclSchema.md, seq-declare.md#1.2.2
**Code:** sdom/schema/declaration_test.go
**Alarm:** 2
**Fire alarm:** Skip only whitespace backward, not comment groups. Red: the
preceding sibling is `*/`, no separator is found, and a real declaration is
rejected. Silent otherwise — the document parses and renders identically.
**Inject:** sdom/schema/schema.go:precededBySeparator
**Pulled:** 2026-08-31 — rang, alone and precisely: `/* c */ func Foo() {` yielded
nothing where `func[Foo]` was wanted. Nothing else objected, the document parsing and
rendering identically, as predicted.

## Test: comments and whitespace anywhere in a signature
**Purpose:** R147 — the skip runs before every decision, not once
**Input:** `func /* a */ (s *S) /* b */ Index /* c */ (x int) {` and
`func /* a */  /* b */\n/* c */ foo /* d */ (x) /* e */ {`
**Expected:** names `Index` and `foo`; the receiver group is jumped, not read as a
name
**Refs:** crc-DeclSchema.md, seq-declare.md#1.4
**Code:** sdom/schema/declaration_test.go
**Alarm:** 3
**Fire alarm:** Skip once after the keyword and then read the next node. Red: the
first case yields the receiver group's opener where a name was expected, and the
second yields nothing. A single-comment fixture would pass — which is why both
inputs are here.
**Inject:** sdom/schema/golang.go:goNameAfter
**Pulled:** 2026-08-31 — rang on **both** inputs, which is why both are here: skipping
once after the keyword yielded nothing for the method form *and* nothing for the
comments-across-a-line form. A single-comment fixture would have passed.

## Test: a separator inside the name's node is crossed
**Purpose:** R149 — skipped whitespace may contain separators: the half that lives inside
one text node, where the name shares a node with the gap before it
**Input:** Go's `func\nfoo(x int) {`, and Lua's `function\n\nfoo\n (x)\nreturn x\nend`
**Expected:** both yield one declaration named `foo`
**Refs:** crc-DeclSchema.md, seq-declare.md#1.4.3
**Code:** sdom/schema/declaration_test.go
**Alarm:** 4
**Fire alarm:** Stop at a separator inside the name's node, in both languages: Go's
in-node prologue in `goNameAfter` refuses a gap holding a newline, and `luaNameAfter`
refuses a name with a newline before it in its node. Red: both cases fail — Go's on
the prologue, Lua's on the tail — and nothing else in the file. Each language crosses
its newline in its own code, so one site reaches one case: injected alone, the Go site
fails only the Go case and the Lua site only the Lua case (measured 2026-12-14).
**Inject:** sdom/schema/golang.go:goNameAfter, sdom/schema/lua.go:luaNameAfter
@alarm-hash: 4851443ae16aca7f
**Pulled:** 2026-12-14 — rang, by hand after the simplification pass, with both sites injected at once: `TestASeparatorInsideTheNameNodeIsCrossed` failed on both cases, `go across a newline` and `lua across blank lines`, and no other test failed. Each site alone reds only its own case (probed the same day). Restored clean.

## Test: a separator between nodes is crossed
**Purpose:** R149 — the other half: a separator in a whitespace-only node between two
nodes, which the forward walk steps over as space
**Input:** `func /* a */\n\n/* b */ foo() {` — the comments put the newline in a node
of its own, so nothing inside one node can be what crosses it
**Expected:** one declaration named `foo`
**Refs:** crc-DeclSchema.md, seq-declare.md#1.4.3
**Code:** sdom/schema/declaration_test.go
**Alarm:** 18
**Fire alarm:** Make `isSpace` refuse whitespace that holds a newline. Red: this test,
and `TestCommentsAnywhereInASignature`'s second input, which also steps over
newline-bearing whitespace between comments; the in-node test stays green
(measured 2026-12-14).
**Inject:** sdom/schema/schema.go:isSpace
@alarm-hash: f17097c30aa13c0a
**Pulled:** 2026-12-14 — rang, by hand after the simplification pass, on the full suite: exactly `TestASeparatorBetweenNodesIsCrossed` and `TestCommentsAnywhereInASignature`, as predicted. Restored clean.

## Test: Lua announces two ways, and one is not text
**Purpose:** R131, R135 — a keyword that is a bracket marker, and the alternation
**Input:** `local function f(a) return a end`, `function M.f(a) end`, `x = 1`
**Expected:** three declarations — `f`, `M.f`, `x`; for the `function` forms the
name is found **inside** the group the keyword opened
**Refs:** crc-LuaSchema.md, seq-declare.md#1.3
**Code:** sdom/schema/declaration_test.go
**Alarm:** 5
**Fire alarm:** Match only over text nodes, dropping the node-kind test. Red: every
`function` declaration vanishes, because `function` is an `Opener` and no text
pattern can see it. `x = 1` still passes, so a Go-shaped fixture would report
success.
**Inject:** sdom/schema/lua.go:luaHits
@alarm-hash: 7b516fb91cb796e8
**Pulled:** 2026-10-30 — rang, by hand after re-siting onto `luaHits`, where mini-spec `#125` moved the node-kind branch from `luaNext`: with openers no longer tested, `function as an opener` got `""`, want `function[M.f] `; restore byte-clean
*Pulled at `sdom/schema/lua.go:luaNext` — 2026-08-31 — rang. Dropping the node-kind branch made every `function` declaration vanish, failing both the Lua span-lines case and the opener case, while `x = 1` kept passing — so a Go-shaped fixture would indeed have reported success. — and the site has since moved, so this is history rather than a record.*
## Test: shell assignment is strict and a shell function is structural
**Purpose:** R136 — the two schemas that look alike and are not
**Input:** `NAME=value`, `NAME = value`, `foo() {\n  echo hi\n}`
**Expected:** `NAME=value` is a declaration; `NAME = value` is **not**, being a
command invocation; `foo` is a declaration recognized from nodes rather than a
pattern
**Refs:** crc-ShellSchema.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 6
**Fire alarm:** Give shell Lua's lenient `NAME[ \t]*=`. Red: `NAME = value` is
reported as a declaration. Nothing else objects, and the two patterns differ by two
characters — which is the whole reason this case is written down.
**Inject:** sdom/schema/shell.go:shellAssignRe
**Pulled:** 2026-08-31 — rang, alone: `NAME = value` was reported as `[NAME]` where
nothing was wanted. Two characters of regex separate a declaration from a command
invocation, and only this assertion sees it.

## Test: a Go func's name reaches its paren without a newline
**Purpose:** R151 — the one place Go's schema is stricter than the general walk,
and the rule that is easy to over-tighten into abutment
**Input:** legal — `func foo(x int) {`, `func foo (x int) {`,
`func bar /* c */ (x int) {`; illegal — `func\n\nfoo\n (x int)\n{` and
`func qux /*\n*/ (x int) {`
**Expected:** the three legal forms are declarations; the two illegal ones are not,
matching what the Go compiler accepts in each case
**Refs:** crc-GoSchema.md, seq-declare.md#1.4.4
**Code:** sdom/schema/declaration_test.go
**Alarm:** 7
**Fire alarm:** Require the name to **abut** the paren instead of merely reaching
it without a newline. Red: `func foo (x int) {` and the comment form are rejected,
though Go accepts both — and this is not hypothetical, it is what the first
implementation did. Injecting the opposite — dropping the check entirely — turns
the two illegal forms green instead, so both directions are worth trying.
**Inject:** sdom/schema/golang.go:goSameLine
@alarm-hash: 7aef870dcab35f55
**Pulled:** 2026-10-30 — rang in both directions again, by hand after mini-spec `#124` gave `goSameLine` the generic case: tightened to abutment, `a space between`, `a comment between` and `generic, spaced` are refused, with `TestCommentsAnywhereInASignature` and `TestANameIsSlicedOutOfTheMiddle` red beside them; with the check dropped, `a newline between`, `a comment carrying a newline` and `generic, a newline after the list` are accepted; restore byte-clean *Earlier —* 2026-08-31 — rang in **both** directions, as this alarm asks. *Tightening to abutment* rejected `func foo (x int) {` and `func bar /* c */ (x int) {`, both legal Go — and took `TestCommentsAnywhereInASignature` and `TestANameIsSlicedOutOfTheMiddle` down with them. That is not a hypothetical regression: it is what the first implementation did, and this is the injection that caught it. *Dropping the check* accepted `func` ⏎⏎ `baz` ⏎ ` (x int)` and `func qux /*` ⏎ `*/ (x int) {`, both of which Go rejects. Two directions, two different failures, one correct rule between them.
## Test: a grouped declaration yields every name
**Purpose:** R387, R140 — one group, many names, and the capture that loses one
**Input:** `const (\n\tA = 1\n\tB, C = 2, 3\n)`
**Expected:** four declarations of `const`'s names: `A`, `B`, `C` — three names, one
keyword, linked one-to-many
**Refs:** crc-GoSchema.md, seq-declare.md#2.4
**Code:** sdom/schema/declaration_test.go
**Alarm:** 8
**Fire alarm:** Capture the name list with a repeated group and read its submatch.
Red: `C` is missing — a repeated capture reports only its last iteration, so
`B, C, D` yields `B` and `D`. A one-name-per-line fixture would pass.
**Inject:** sdom/schema/golang.go:goCarveGroup
@alarm-hash: 522812be9a2324cc
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`, re-pulled because `#150` changed `goCarveGroup`: keeping only each list's last identifier, `const group` and `typed names` lost `B` and `D`; restore byte-clean *Earlier —* 2026-09-02 — re-pulled after Item 6.1 typed the carve and rang: `const[A C]` where `const[A B C]` was wanted, `var[E]` where `var[D E]` was — the same two casualties as the first pull. The injection this time skipped every identifier but the last on a multi-name line, standing in for the repeated capture the code no longer uses; a first attempt that kept first and last could not reach a two-name fixture and stayed green. The delegate applied it in a sibling worktree by mistake; the diff and the red output were verified there and the restore made by hand. Previously 2026-08-31 — rang: `const[A C]` where `const[A B C]` was wanted, and `var[E]` where `var[D E]` was. ~~`B, C, D` yields `B` and `D`~~ — the prose predicted the wrong casualty; on this fixture the repeated group keeps its **last** iteration and `B` is what disappears. The mechanism is confirmed exactly; only which name it eats depends on the input, which is itself the argument for a multi-name fixture.

## Test: a Go pass is one window, carved right to left
**Purpose:** R367, R368 — the pass's cost, and the resolution that makes one window possible
**Input:** eight declarations whose carves split nodes other hits name: `var a int; var b int` in
one text node, `type /* c */ A int; type B int` (a name node that also holds the next keyword), a
grouped `const`, a method, and `func f() {}; func g() {}`; the document's generation read before
and after the pass
**Expected:** every keyword with its names, in order, the bytes unchanged; the generation moves
once
**Refs:** crc-GoSchema.md, seq-declare.md#2.6
**Code:** sdom/schema/declaration_test.go
**Alarm:** 9
**Fire alarm:** resolve no split node — carve each hit at the node the scan found, so a hit whose
node a later carve split names a node no longer in the document. Red: the pass fails with `sdom:
Split: node is not in this document`. And open a window per hit instead of one for the pass. Red:
`eight declarations moved the generation 8 times, want 1`.
**Inject:** sdom/schema/golang.go:Go
@alarm-hash: e6f69452ed6b6add
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`, re-pulled because `#150` changed `Go`: carving the keyword through a fresh record, `pass: sdom: Split: node is not in this document`; restore byte-clean *Earlier —* 2026-10-30 — rang twice, by hand after mini-spec `#125` moved `Go` onto the shared `splits` and `carveFrom`: carving the keyword through a fresh record, so nothing resolves, `pass: sdom: Split: node is not in this document`; with a window per hit, `eight declarations moved the generation 8 times, want 1`; restore byte-clean *Earlier —* 2026-10-30 — rang twice, by hand after simplification at mini-spec `#123`: with `resolve` returning the node unchanged, the pass fails with `sdom: Split: node is not in this document`; with a window opened per hit, `eight declarations moved the generation 8 times, want 1`; restore byte-clean
## Test: a generic func is a declaration
**Purpose:** R369 — mini-spec's gap `O46`: a generic function was not a declaration at all
**Input:** `func popFront[T any](q *[]T) T`, `func f[K comparable, V any](m map[K]V)`, `func b [T
any] (x T)`, a type-parameter list broken across lines inside its brackets, `func c[T any]` ⏎ `(x
T)`, `func d` ⏎ `[T any](x T)`, and a method on a generic receiver
**Expected:** the first four and the method are declarations; the two with a newline outside the
brackets are not — each as the Go compiler judged it on 2026-10-30
**Refs:** crc-GoSchema.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 10
**Fire alarm:** stop jumping the type-parameter group, so a `[` after the name is refused as it was.
Red: `generic` got `""`, want `func[popFront] `.
**Inject:** sdom/schema/golang.go:goSameLine
@alarm-hash: 7aef870dcab35f55
**Pulled:** 2026-10-30 — rang, by hand after simplification at mini-spec `#124`: with the type-parameter group no longer jumped, `generic`, `generic, two parameters` and `generic, spaced` lose their declarations; restore byte-clean

## Test: every pass is one window, and Lua's is top level only
**Purpose:** R370, R371 — Python, Lua and Shell carved as Go is, and the Lua body the per-window pass misread
**Input:** Python `def a`, `def b`, `class C` with a method; Lua `local a = 1; local b = 2` in one node, a
method whose body sits on its own lines (`self.x = 1`, `local v = 2`), and `c = 3`; Shell `A=1`, `B=2`,
`foo() { :; }` and `C=3`, the first three names in one text node; the generation read around each pass
**Expected:** each pass moves the generation once and changes no byte; Python `a b C m`; Lua `a b A:m c` and
nothing from the body; Shell `A B foo C`
**Refs:** crc-DeclSchema.md, crc-ShellSchema.md, crc-LuaSchema.md, seq-declare.md#2.7
**Code:** sdom/schema/declaration_test.go
**Alarm:** 11
**Fire alarm:** drop the sort from `shellHits`, so the hits are carved in scan order and `foo`, met before the
assignments in its node, is carved at offsets that now point into a split's right. Red: the shell case fails.
**Inject:** sdom/schema/shell.go:shellHits
@alarm-hash: ca555a628801d7de
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`, re-pulled because `#150` changed `shellHits`: with the sort dropped, `sdom: Split at 8 is outside a node of 4 bytes` in the shell case, and the keyword-form test beside it; restore byte-clean *Earlier —* 2026-10-30 — rang, by hand after simplification at mini-spec `#125`: with the sort dropped from `shellHits`, the shell case fails with `sdom: Split at 8 is outside a node of 4 bytes` — `foo` carved at offsets that point into a split's right; restore byte-clean

## Test: a Lua name is taken once
**Purpose:** R371 — `local function f` is one declaration, though two announcements reach `f`
**Input:** `local function f(a) return a end`
**Expected:** `local[f]` alone
**Refs:** crc-LuaSchema.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 12
**Fire alarm:** drop the `claimed` check in `luaHits`, so the `function` opener after `local` takes `f` as
well. Red: `local function` got `local[] function[f]`.
**Inject:** sdom/schema/lua.go:luaHits
@alarm-hash: 7b516fb91cb796e8
**Pulled:** 2026-10-30 — rang, by hand after simplification at mini-spec `#125`: with the `claimed` check dropped, `local function` fails — the opener takes `f` again; restore byte-clean

## Test: a grouped declaration names its members past a nested group
**Purpose:** R387 — a member's value may hold a call's parens, a string's quotes or a struct's braces, and the members after it went unnamed (mini-spec's gap `O64`)
**Input:** `var ( A = f(1); B = 2 )`, `const ( S1 = "\n;"; S2 = "x" )`, `type ( T1 struct{ x int }; T2 int )`, `type ( F func(int) int; G string )` and `var ( // c ⏎ A = 1 )`, each member on its own line
**Expected:** `var[A B]`, `const[S1 S2]`, `type[T1 T2]`, `type[F G]` and `var[A]`
**Refs:** crc-GoSchema.md, seq-declare.md#2.4
**Code:** sdom/schema/declaration_test.go
**Alarm:** 13
**Fire alarm:** collect only the first text node inside the parens, as the pass once did. Red: `B`, `S2`, `T2` and `G` unnamed.
**Inject:** sdom/schema/golang.go:goGroupBody
@alarm-hash: 537101f57a769dbf
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`: collecting only the first text node, `a call`, `a string` and `a struct` lost `B`, `S2` and `T2`; restore byte-clean

## Test: text resuming mid-line after a nested group names nothing
**Purpose:** R387 — reading every text node in a group reads text that begins mid-line, where the list pattern backtracks into a name: ` int` after `func(int)` matches as the list `in`
**Input:** `type ( F func(int) int; G string )`, one member per line
**Expected:** `type[F G]`
**Refs:** crc-GoSchema.md, seq-declare.md#2.4
**Code:** sdom/schema/declaration_test.go
**Alarm:** 14
**Fire alarm:** drop the `lineHead` test in `goCarveGroup`, so a match at any node's start counts. Red: `type[F in G]`.
**Inject:** sdom/schema/golang.go:goCarveGroup
@alarm-hash: 522812be9a2324cc
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`: with the `lineHead` test dropped, `mid-line after a group` red, ` int` read as the name `in`; restore byte-clean

## Test: a Lua function keeps its group
**Purpose:** R388 — re-typing the `function` opener as the keyword orphaned its `end`, and a consumer bounding the declaration by the group around its name read the signature line alone (mini-spec's gap `O63`)
**Input:** `function M.f(a) … end` and `function plain(d) … end`, each over three or four lines
**Expected:** the bytes unchanged, and each name enclosed by a group whose closer is the final `end`
**Refs:** crc-LuaSchema.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 15
**Fire alarm:** re-type the opener as the keyword again — `d.Replace` with a `DeclarationType` reading `function`. Red: the name has no enclosing group.
**Inject:** sdom/schema/lua.go:Lua
@alarm-hash: 90dc466ed3ae03fd
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`: re-typing the opener again, the name had no enclosing group, and the three rendering cases read `function[…]`; restore byte-clean

## Test: Shell's function keyword form is a declaration
**Purpose:** R389 — `function bar { … }` was no declaration, so a site naming it read unresolvable (mini-spec's gap `O63`)
**Input:** `function bar {` with the brace on its line and on the next, after `x=1;`, `function qux() {`, and `echo function bar {`
**Expected:** `[bar]`, `[bar]`, `[x] [bar]`, `[qux]` once, and nothing for the last
**Refs:** crc-ShellSchema.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 16
**Fire alarm:** drop the keyword form from `shellHits`. Red: the three `function bar` cases declare nothing.
**Inject:** sdom/schema/shell.go:shellHits
@alarm-hash: ca555a628801d7de
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`: with the keyword form dropped, the three `function bar` cases declared nothing; restore byte-clean

## Test: the function keyword declares only at a statement start
**Purpose:** R389 — `function` as an argument is a word, not a declaration
**Input:** `echo function bar {` ⏎ `}`, and `echo "x" function bar {` ⏎ `}` — the second is the one this test exists for: in the first the keyword is mid-text and the pattern's own anchor refuses it, while after the string's closing quote `function` begins a text node, where only this test refuses it
**Expected:** nothing declared in either
**Refs:** crc-ShellSchema.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 17
**Fire alarm:** drop the statement-start test on the keyword form. Red: `echo "x" function bar {` declares `bar`.
**Inject:** sdom/schema/shell.go:shellHits
@alarm-hash: ca555a628801d7de
**Pulled:** 2026-12-02 — rang, by hand after simplification at mini-spec `#150`: with the statement-start test dropped, `echo "x" function bar {` declared `bar` — after the fixture gained that case, the first pull having stayed green on `echo function bar {`, which the pattern's own anchor refuses; restore byte-clean
