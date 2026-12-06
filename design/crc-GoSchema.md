# GoSchema
**Requirements:** R137, R140, R151, R367, R368, R369, R387, R442

The worked example, and the shape TypeScript and JavaScript follow. Every Go
declaration keyword is ordinary text, which is what makes it the easy case — and
what makes a schema written only against it fail to generalize.

## Knows
- its keyword set: `func`, `var`, `type`, `const`
- its statement separators: `\n` and `;`
- its comment markers: `//` and `/*`

## Does
- matches `(?:^|[\n;])[ \t]*(?P<kw>func|var|type|const)\b` over top-level text
- treats an opener met after the keyword as a **receiver group**, jumping it
- for a grouped declaration, runs a second pass over every text node directly inside the
  parens, collected before the window (`goGroupBody`): a member's value may hold a group of its
  own, splitting that text. A list counts at a line's start — in the first node, or one after a
  separator — never where text resumes mid-line after a nested group (R387)
- finds every declaration in one scan over the unsplit document (`goHits`), then carves
  them all in one mutation window, right to left; a hit naming a node a later carve split
  is resolved to that node's left remainder at the same offsets (`carveSplit`, R367, R368)
- a generic `func`: the type-parameter group between the name and the paren is jumped,
  the newline rule holding from the name to its `[` and from the `]` to the `(` (R369)

- `GoDecls`: `Mark` is this pass; its ends report a `func`'s owner — the type its receiver
  group names, `(d *Doc)` and `(Doc)` both `Doc`, a type parameter list dropped. Only a
  `func` is asked: a grouped `const` or `var` would re-render its whole group per member and
  name its last word as a receiver (R442)
## Constraints
- **The pattern consumes its separator and ends on `\b`.** Go's regexp supports
  neither lookbehind nor lookahead, so `(?<=…)` and `(?=\s)` do not compile — and
  `\b` is the better rule anyway, rejecting `constant` while admitting a keyword
  followed by punctuation
- **A `func`'s name reaches its opening parenthesis without crossing a newline.**
  That is what semicolon insertion makes true, and it lets this schema reject what
  Go rejects. **Not abutment** — `func foo (x int) {` and `func bar /* c */ (x int)
  {` are both legal, while `func baz` ⏎ `(x int)` is not, and neither is a comment
  carrying a newline between them, since Go treats one as a newline. The test is
  therefore over the **source span**, where comment bytes are included by
  construction. It binds `func` alone
- **A name list is captured whole and split.** A repeated capture reports only its
  last iteration, so `B, C, D` would yield `B` and `D` and lose `C`. One group for
  the list, identifiers out of it — which covers `A = 1`, `B, C = 2, 3` and
  `D, E int` alike

## Collaborators
- DeclSchema: the role this instantiates
- BracketLang: `LangGo`

## Sequences
- seq-declare.md
- seq-index.md
