# LuaSchema
**Requirements:** R135, R136, R370, R371, R388, R433

The case that breaks anything written against Go. Lua announces a declaration two
ways at once, and one of them is not text at all.

## Knows
- `local` — an ordinary keyword, in a text node
- `function` — a **bracket opener**, closing with `end`, so no text pattern sees it
- a keyword-less global assignment, `NAME =`, with whitespace permitted
- its comment markers: `--`, and `--[[` at every level (`--[==[`)

## Does
- scans top level only, as the parse found it: a function's body is never scanned, and a name an
  earlier hit took is not taken again by the opener after it (`claimed`, R371)
- finds every hit in one scan (`luaHits`), then carves them right to left in one window (R370)
- matches one alternation with a `kw` branch and a `name` branch, over top-level
  text
- also treats a `function` opener met at a statement start as an announcement, its
  `DeclarationType` zero-length and inserted before the opener, which stays paired with its
  `end` so the function's group spans its body (R388)
- walks forward to the name, which for `function` lies **inside the group the
  keyword opened**

- `LuaDecls`: `Mark` is this pass; its ends take a body that opens between the keyword and
  the name — `local function g` — through the group enclosing the name, when that group was
  opened at or after the keyword. A group opened before the keyword is the surroundings
  (R433)
## Constraints
- **One alternation, not two passes.** The branch that did not participate yields
  the **zero `Loc`**, which is how the schema tells which fired with no extra
  machinery — absence is the zero value, and this is the case `Group` was built
  for
- **Lua's `NAME =` permits whitespace and Shell's does not**, so the two schemas
  do not share a pattern however alike they look
- **Dotted and colon names count.** `M.f = 2` and `M:m` are how a Lua module
  defines its members, so the name character class is not `\w+`
- **Newline-insensitive, and this is required rather than tolerated.** The layout
  Go rejects for semicolon insertion — a keyword, blank lines, then the name — is
  legal Lua and runs. A shared rule stopping the walk at a separator would be
  wrong for both languages at once

## Collaborators
- DeclSchema: the role this instantiates
- BracketLang: `LangLua`

## Sequences
- seq-declare.md
- seq-index.md
