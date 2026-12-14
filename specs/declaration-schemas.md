# Declaration schemas

A **schema** says how one language announces a declaration. The machinery it
drives — the two node kinds, `Doc.Replace`, and the link map on `BracketContext` —
is `sdom`'s and is specified in [declarations.md](declarations.md). Nothing here
is.

**The schema does the linking.** `sdom` provides the map; only a schema can fill it
in, because filling it in means knowing what a declaration looks like.

Bundled: **Go, TypeScript, JavaScript, Lua and Shell**, with **Python** following
the indent parser. A consumer needing another language writes its own; these are
here because they are the languages mini-spec reads.

## Recognition is the schema's own business

**There is no shared recognition rule, and there should not be one.** A schema
parses its own language's declarations, using whatever the parse gives it. What
follows is what the bundled schemas do — patterns to copy, not a contract the
machinery imposes.

The three shapes among them, which differ more than they look:

- **A keyword in text.** Go, TypeScript and JavaScript announce a declaration with
  a keyword at the start of a statement, in an ordinary top-level text node, with
  `\n` and `;` as separators.
- **A keyword that is a bracket marker.** Lua's `function` *opens a group closing
  with `end`*, so it is an `Opener` node and no text pattern will ever see it — and
  the name it introduces sits **inside** that group rather than at top level.
- **A shape rather than a word.** Shell's `foo() { … }` has no keyword at all: the
  name is text, followed by an empty paren group, followed by a brace. Recognizing
  it means looking at nodes, not matching a string. Bash's keyword form,
  `function foo { … }`, has no parens: the name follows `function` at a statement start,
  ends its text node, and the brace opens next (Bill, 2026-12-02 — mini-spec's gap `O63`:
  a site naming it read unresolvable). `function foo() { … }` is the first shape already.

Go hides all of this, because none of its declaration keywords are brackets. A
schema written only against Go will not generalize, and is not meant to.

**Commented-out code cannot match, and this costs nothing.** A comment is a
bracket group, so its interior is not a top-level text node.

**Statement separation is partly structural.** A comment closes on `\n`, so that
newline is a `Closer` node rather than a byte in the following text — and a
declaration written under a comment therefore begins a text node with no separator
in front of it. A match at the start of a top-level text node begins a statement
when the **preceding top-level content ends with a separator**, and *preceding
content* means what is left after skipping backward. Within the text, the pattern's
own separator branch decides.

This is not an edge case: in `sdom` itself, nearly every one of the 183
declarations carrying a `// CRC:` comment sits in exactly that position.

### Comments and whitespace are skipped, in both directions

**A comment can appear anywhere a space can**, so a schema walking the node array
must step over **whole comment groups and whitespace-only text**, in any number and
in any interleaving. This applies **backward**, when testing whether a match begins
a statement, and **forward**, when looking for the name.

Both directions have a case that fails without it:

```
/* c */ func Foo() {
[ Opener "/*", Text " c ", Closer "*/", Text " func Foo", … ]
```

The pattern matches `func` happily. The backward test then finds `*/` as the
preceding sibling, sees no separator, and **rejects a real declaration** — unless
the comment group is skipped, at which point the document start is what precedes it.

```
func /* hi */ Index(a) int {
[ Text "func ", Opener "/*", Text " hi ", Closer "*/", Text " Index", … ]
```

The name is three nodes past the keyword, and `func /* a */ /* b */ Index` puts it
arbitrarily further.

**Skipping a comment group backward is one hop**: a `Closer` names its `Opener`,
which is a link the parse already owns.

**Which groups are comments is the language layer's business**, as recognition always
is — and it is now said **once, in the table**. A `BracketGroup` carries an
uninterpreted `Kind`, and a language marks its comment groups with it. A schema reads
the group back from an opener and asks for its `Kind`.

That is not comment configuration in the parser's sense: nothing in the bracket layer
reads `Kind`, and a group's shape is unchanged by carrying one. What moved is only
*where the fact is written down* — from each schema matching an opener's text against
markers it repeats, to one label on the group both this layer and indent scope can
read. **A comment and a string are still the same shape**, which is exactly why no
property of the group could have answered it.

## The patterns the bundled schemas use

**By keyword in text** — Go, TypeScript, JavaScript, Python, and Lua's `local`:

```go
`(?:^|[\n;])[ \t]*(?P<kw>func|var|type|const)\b`
```

**By shape, with no keyword at all** — Lua's global assignment and Shell's:

```go
lua   `(?:^|[\n;])[ \t]*(?P<name>[\w.:]+)[ \t]*=`   // M.f = … and M:m = … count
shell `(?:^|[\n;])[ \t]*(?P<name>\w+)=`             // no whitespace, see below
```

**Shell and Lua do not share a rule, and the difference is not cosmetic.** Shell
assignment forbids whitespace around `=`; `NAME = value` is a *command
invocation*. A lenient `NAME[ \t]*=` matches it and would report a command as a
declaration, so Shell takes the strict form and Lua the lenient one.

**A language may use both forms in one pattern**, as an alternation with a `kw`
branch and a `name` branch. The branch that did not participate yields the **zero
`Loc`**, which is how a schema tells them apart with no extra machinery — absence
is the zero value.

**Two regex constraints, both forced by RE2** rather than chosen. Go supports
neither lookbehind nor lookahead, so the separator is consumed by a non-capturing
group and the trailing boundary is `\b` — which is also the better rule, rejecting
`constant` while admitting a keyword followed by punctuation.

`import` is deliberately absent from every keyword set: an import is not a
declaration a tool anchors.

## From the keyword to the name

The name is found by walking **forward in document order** from whatever announced
the declaration. The walk is a small loop, and **the skip runs before every
decision in it, not once at the start**:

```
skip*                            comments and whitespace-only nodes
if the next node is an Opener:   it is a receiver group — jump to its Closer
skip*                            again
the next text with content:      the name is the identifier inside it
```

`func /* a */ (s *S) /* b */ Index /* c */ (x int) {` exercises every step: skip,
meet `(`, jump it, skip, read `Index`.

**Two different whitespace problems, and only one of them is skipping.** A
whitespace-only text node is stepped over. But the name arrives inside a node that
carries whitespace on **both sides** — `Text " Index "` — so it is *sliced out of
the middle*, splitting that node at both edges. Taking the node whole would put the
spaces inside the `DeclarationName`.

**Skipped whitespace may contain statement separators, and the walk crosses them.**

```
func /* a */  /* b */
/* c */ foo /* d */ (x) /* e */ {

… Closer "*/", Text "   \n", Opener "/*", …
                     ^^^^^^ whitespace-only, and a newline
```

A declaration may span lines, so the forward walk cannot stop at a separator. This
does **not** contradict the backward statement-start test: that asks *did a
statement begin here*, this asks *where is the name of the declaration already
announced*. Two questions, one of which happens to be about the same byte.

**The consequence, stated because nothing enforces it:** the forward walk has no
terminator. On valid input it cannot over-run, because a keyword is always followed
by its name; on truncated or malformed input it would walk to the end of the
document. A schema wanting a bound imposes its own.

**Newline-insensitivity is required, not merely tolerated.** The same layout is
illegal in one bundled language and legal in another:

```
func              function
                  
foo               foo
 (x int)           (x)
{                 return x
                  end
```

*Verified 2026-08-31.* Go rejects the left one — `expected '(', found newline`,
because a semicolon is inserted after the identifier `foo` at end of line — while
Lua runs the right one and returns its value. Even in Go the near variant
`func` ⏎ `foo(x int) {` is legal and vets clean, so a newline between a keyword and
its name is ordinary there too.

A shared rule that stopped the walk at a separator would therefore be **wrong for
both**: it would break Lua outright and break legal Go besides.

### Python: a keyword at a statement start, at any indent depth

Python announces a declaration with `def` or `class`, so it is the keyword-in-text
shape Go already uses — with one difference that matters and one that does not.

```go
`(?:^|[\n;])[ \t]*(?P<kw>def|class)\b`
```

**What does not change: the name follows the keyword in the same text.** No receiver
group intervenes, so the walk is Go's without the opener-skip step. Decorators sit on
their own lines above and are ordinary text, so they neither hide the keyword nor get
swallowed by it.

**What changes: a Python declaration is not at depth 0.** A method sits inside its
class body, which in an indent-parsed document is inside an indent frame — and that
is exactly why the scan is *still* over top-level nodes. **Indent frames are not
bracket groups**, so a `def` nested three levels deep still has no bracket enclosing
it. The predicate Go's schema uses transfers unchanged, and this is the first
evidence for it: what "top level" means is *bracket* depth 0, at any indent depth.

**A statement start is also a line start here.** Python separates statements with a
newline or `;`, so the pattern is Go's separator set. The structural half of the rule
still applies — a match at the head of a text node begins a statement when the
preceding top-level content ends with a separator — and it is reached often, because
a comment's closing newline is a `Closer` rather than a byte of text.

### TypeScript and JavaScript: modifiers before the keyword, and methods inside a class

```go
func TypeScript(d *sdom.Doc, ctx *sdom.BracketContext) error
func JavaScript(d *sdom.Doc, ctx *sdom.BracketContext) error
func ClassOf(d *sdom.Doc, ctx *sdom.BracketContext, name *sdom.DeclarationName) *sdom.DeclarationName
```

**One pass serves both languages, and TSX**, as the tables differ only in JSX: `LangTypeScript`
is `LangJavaScript` without it, and `LangTSX` is `LangJavaScript`. JavaScript's
declarations are TypeScript's without the types, and the words TypeScript adds are no
declaration in JavaScript: `type = 3` and `interface` followed by nothing are not. So
`JavaScript` runs the TypeScript pass, and a consumer choosing by file extension need not know
it.

**The pass depends on the table reading regex literals**
([bracket-parser.md](bracket-parser.md)). Without that, `/^rgba?\(/` left a paren open to the
end of the file and every declaration after it was at bracket depth 1.

**At top level** — bracket depth 0 — a declaration is a keyword at a statement start:

- **The keywords:** `function`, `class`, `interface`, `type`, `enum`, `namespace`, `const`,
  `let` and `var`, with `const enum` taken as one keyword.
- **Modifiers may come first**, on the same line: `export`, `default`, `async`, `declare` and
  `abstract`, in any number. They stay text, and the `DeclarationType` is the keyword alone,
  which is on the modifiers' line.
- **The name follows the keyword**, across whitespace, newlines and comments, as R132's walk
  goes: `let` ⏎ `x` declares `x`. A generator's `*` between `function` and its name is stepped
  over. `type`, `interface` and `namespace` are the exception, because TypeScript itself reads
  them as declarations only when the name follows on the same line. A name is a JavaScript
  identifier, so `$` is a name character.
- **A statement starts** after `\n` or `;`, as Go's does, and also after a `}` closer: a block
  ends a statement, so `function a() {} function b() {}` declares both.
- **No name, no declaration.** `export default function () {}` and `export default class {}`
  are anonymous, and `class extends Base {}` is not a class named `extends`.

Each is a declaration as written, which has two consequences worth stating:

- **An overloaded function declares its name once per signature**, and so does a merged
  `interface` and `class`. The schema reports what is declared; a consumer that wants one
  answer decides which, or refuses — mini-spec counts.
- **A binding declares every name in its list.** `let a = 1, b = 2` declares `a` and `b`,
  each where it is written (Bill, 2026-12-01: a site naming `b` read unresolvable — mini-spec's
  gap `O67`). After the first name the statement is read on, every group — strings, templates,
  regex literals and comments among them — skipped whole, and a comma outside them introduces
  the next binding when the name after it is followed by `=`, `:`, `,`, `;`, `!` or the end of
  its line. That test keeps a type's arguments out: in `Map<string, number>` and
  `f<A, B>(x)`, `number` and `B` are followed by `>`, and the read goes on past them. The list
  ends at `;`, or at a line's end unless the next line opens with `,`, so a value broken across
  lines before its comma ends the list there. A destructuring pattern — `const [r, g, b] = …`,
  `const { x } = …` — declares nothing here, first in the list or later in it.
  `export const f = (…) => …` is a binding, and declares `f`.

**Inside a top-level class**, the pass also finds the methods. A class's body is the `{` group
after its name and heritage clause, and its methods are at bracket depth 1, directly in that
body:

- **A member starts** at the body's opener, after `\n` or `;`, or after the `}` closing the
  previous member's body.
- **Modifiers come first**, as at top level: `public`, `private`, `protected`, `static`,
  `readonly`, `abstract`, `override`, `async`, `declare`, `accessor`, `get`, `set` and a
  generator's `*`. A modifier counts as one only when another name follows it, so `get()` is a
  method named `get`.
- **A method is a member whose name is followed by its parameter list.** The name is an
  identifier or a `#` private name — the `#` is part of it — then optionally `?` or `!` and
  type parameters `<…>`, then, past whitespace and comments, the `(` that opens the
  parameters. `constructor` is a method named `constructor`; an abstract method or an overload
  signature, with no body, is a method too.
- **No keyword announces a method**, so its `DeclarationType` is zero-length and sits at the
  name, Shell's shape.
- **`ClassOf` names the class.** Given a method's `DeclarationName` it returns the class's,
  and nil for any other name. That is how a consumer spells a method `Widget.draw`, the way
  mini-spec's `Inject:` sites spell a Go method `Doc.Split`; the schema carves source, and the
  spelling is the consumer's.

**Not sought, and on purpose:**

- properties, including an arrow function held in one (`handle = () => …`): a property is a
  value, and its initializer may be any expression;
- index signatures, computed names (`[Symbol.iterator]()`), and names written as strings or
  numbers;
- static blocks, `static { … }`;
- methods of a class that is not at top level — inside a function, or a class expression;
- object-literal methods, `Foo.prototype.bar = function …`, and interface members.

**One looseness, stated because nothing enforces it.** A member start is a line start, and the
pass does not parse a property's initializer, so `x = a +` ⏎ `b(c)` inside a class body reads
`b` as a method. Telling it apart needs an expression parse; no instance has been met.

## How strict a walk is, is the schema's choice

`sdom` models text and does not validate it — and it does not require a schema to
be lax either. **Each schema does its own walk**, so each is as strict as its own
language warrants.

**Go's is strict exactly where semicolon insertion makes it so:** a `func`'s name
must reach its **opening parenthesis without crossing a newline**. That is what the
compiler enforces, and it lets the Go schema reject `func` ⏎⏎ `foo` ⏎ `(x)`, which
Go rejects too.

**Not abutment**, which is the stricter rule it is easy to mistake this for.
*Verified against the compiler:* `func foo (x int) {` is legal, `func bar /* c */
(x int) {` is legal, `func baz` ⏎ `(x int)` is not — and neither is
`func qux /*` ⏎ `*/ (x int)`, because Go treats a comment containing a newline as a
newline. So the test runs over the **source span** between the name and the paren,
where comment bytes are included by construction and the last case needs no rule of
its own. It applies to `func` alone.

**A generic function's type parameters sit between the name and the paren**, and the same
rule reaches across them (mini-spec's gap `O46`, 2026-10-30: `func popFront[T any](q *[]T) T`
was not a declaration at all). *Verified against the compiler, 2026-10-30:* `func b [T any]
(x T) {` is legal, and so is a type-parameter list broken across lines inside its brackets —
but `func c[T any]` ⏎ `(x T)` and `func d` ⏎ `[T any](x T)` are not, a semicolon being
inserted after the `]` or the name. So the name must reach its `[` without crossing a newline,
and the list's `]` must reach the `(` the same way; what lies inside the brackets is not
examined.

**Lua's schema imposes no such rule**, because Lua has none: the same layout runs.

So the general walk described above is the *loosest* a schema may be, not what one
must do. What `sdom` guarantees is only that it will never refuse text on a
schema's behalf: a DOM that rejected malformed input would be useless for the
editing this library exists to support, and every other layer already keeps
provenance for text no compiler would accept. **Nothing in `sdom` is a syntax
checker**; whether a given schema is, is that schema's business.

The same walk covers the cases that look unrelated:

- **A plain Go declaration** — the name is in the next text with content, which is
  the same node as the keyword only when no comment intervenes.
- **A Go method** — the receiver group is the `Opener` the walk jumps.
- **A Lua function** — the name is a forward node *inside* the group the keyword
  opened, which the walk reaches without caring that a group was entered.
- **A keyword-less declaration** — the match already *is* the name, and no walk
  runs.

## Grouped declarations

`const`, `var` and `type` may take a group, and one group declares several names:

```go
const (
    A = 1
    B, C = 2, 3
)
```

Names come from a second pass over the **text directly inside the parens**: an
identifier list at the start of a line within the group. Each name becomes its own
`DeclarationName`; the text between them stays as ordinary siblings. **A member's value
may hold groups of its own** — a call's parens, a string's quotes, a struct's braces —
and each splits that text, so the pass reads every text node directly inside the group,
not the first alone (Bill, 2026-12-02 — mini-spec's gap `O64`: `var ( A = f(1); B = 2 )`
named `A` alone, and `const ( S1 = "x"; S2 = "y" )` named `S1`). A list counts only at a
line's start: text resuming after a nested group mid-line names nothing, and text after a
line comment's closing newline does begin a line.

**A name list is captured whole and split afterwards, never matched with a repeated
group.** A repeated capture reports only its last iteration — `B, C, D` yields `B`
and `D`, losing `C` — so the list is one group and the identifiers come out of it.
The same shape covers `A = 1`, `B, C = 2, 3` and `D, E int`.

## One mutation window per pass

**Go's pass finds every declaration in one scan, then carves them all in one window.** A
window ends in a rebuild of the whole document's derived indices, so a window per
declaration is quadratic in what the pass finds, and so is a rescan from the top for each
next hit. Measured 2026-10-30 by mini-spec, the first consumer to measure it: ark's `db.go`,
6,034 lines, took 1,496 ms against a 38 ms parse, and doubling a file quadrupled the time.

**The obstacle is the one the earlier shape named:** a carve splits a node a later carve still
points at, and navigation refuses inside a window, so a hit cannot be looked up again
mid-window. Two facts dissolve it. `Split` replaces a node with a **left** and a **right** of its
own, and the left begins where the original began, so offsets measured from the original's
start still hold in the left. And every hit's nodes lie at or after its keyword, while the bytes
before a keyword belong to earlier hits. So the hits are carved **right to left**: each carve
leaves the bytes of every earlier hit in the left remainder of whatever it split, and a hit
naming a node that was split is resolved to that node's left remainder, at the same offsets.

The scan is the one the per-hit pass ran, over the unsplit document, and the declarations it
finds are the ones the per-hit pass found, node for node.

**Every bundled pass has this shape**, not Go's alone. Measured 2026-10-30 on real files, the
per-hit passes cost many times their parse, and the cost grew with the document as well as with
what was found — `/usr/bin/libtool` declares all 148 of its names in its first half, yet doubling
the file doubled the pass, since every window rebuilt the whole of it:

| pass | file | parse | pass, a window per hit |
|---|---|---|---|
| Python | `_pydecimal.py`, 6,339 lines | 66 ms | 1,330 ms |
| Python | `typing.py`, 3,819 lines | 31 ms | 901 ms |
| Lua | ark's `app.lua`, 2,634 lines | 18 ms | 1,469 ms |
| Shell | `libtool`, 13,264 lines | 66 ms | 1,013 ms |

So Python, Lua and Shell find every hit first and carve them right to left in one window too, and
the resolution through left remainders is one helper they share. **Hits are carved in offset
order, not in the order a scan meets them:** Shell's scan takes a function's name, which ends its
text node, before the assignments earlier in the same node. A Lua `function` statement's keyword is a
**zero-length `DeclarationType` inserted before its opener**, which stays an opener paired with
its `end`, so the function's group spans its body and nothing is split. Retyping the opener
whole, as the pass once did, orphaned its `end`: a consumer bounding a declaration by the group
around its name read `function M.f(a) … end` — and `function f`, its plain twin — as the
signature line alone (Bill, 2026-12-02 — mini-spec's gap `O63`). `local function f` kept its
opener all along, its keyword being the `local` text.

**Lua's old pass also reported a function's body, and that was an artifact, not a feature**
(Bill, 2026-10-30: top level only). Retyping a `function` opener as a `DeclarationType` — which
the pass no longer does — dissolved
its group at the window's rebuild, so the rescan that followed read the body as top level, and any
statement beginning a line there — `self.x = 1`, `local v = 2` — became a declaration. A body on
the same line as `()` escaped it, since nothing there begins a statement. Over the 168 Lua files
under `~/work` the one-window pass drops 4,961 such names, every one inside a group in the parse,
and adds none; what it finds at top level is unchanged. R141 already says declarations are sought
over top-level nodes; the per-window pass simply did not keep to it.

## Scope

**Top-level text nodes**, where *top level* means **bracket** depth 0. Scanning
another depth is mechanically the same code against a different node set, with no
`if` or `for` following it in, those being keywords in no table. What is not the
same is **which** depths, and that is a fact about the language rather than a
parameter a shared driver could take:

- **Go** — all of them at depth 0.
- **Python** — bracket depth 0 as well, at *any* indent depth. Indent frames are not
  bracket groups, so a method three levels into a class body still has no bracket
  enclosing it, and Go's predicate transfers untouched.
- **Java** — types at depth 0, members inside them, nested types deeper again.
- **TypeScript** — both at once: functions, classes, types, interfaces, enums and
  bindings at the top, methods inside a top-level class's body.
- **JavaScript** — no depth rule at all. Methods nest in class bodies and again in
  object literals, a module pattern wraps a whole file one level deeper, and
  `Foo.prototype.bar = function …` puts the **name before the keyword**, which is
  Lua's and Shell's keyword-less problem in a third form. The bundled pass seeks only
  the shapes JavaScript shares with TypeScript, and none of these.

**This is the reason recognition is a per-schema pass rather than a shared driver
with a depth setting.** What differs between languages is the shape of the question,
not a value inside it — and a driver fitted to the two that agree would be a driver
fitted to nothing.

**Indent is not part of a declaration.** Bracket groups already pinpoint them, so
indentation is irrelevant to recognition in any bracket-parsed document. A tool
emitting a matching indent reads it from the preceding text; it is not a field and
gets no node. In an *indent-parsed* document indentation is the scope mechanism
itself, which is a separate concern.

**Which declarations *ought* to carry a comment is a policy, and it is not here.**
A schema makes them addressable; a reader decides which ones matter.

## The duplication is deliberate

Each schema carries its own scan-match-slice-link pass, and the repetition between
them is expected. Generalizing it into a reusable `sdom` tool waits until Go, an
indent language and Python have all been written, because three worked schemas is
when it is knowable what should generalize — and a tool guessed from one would be
built into `sdom`'s export surface, where withdrawing it costs every consumer.
