# Test Design: the declaration index
**Source:** crc-DeclIndex.md, crc-BracketLang.md, crc-IndentLang.md, crc-DeclSchema.md, crc-GoSchema.md, crc-LuaSchema.md, crc-TypeScriptSchema.md, crc-HTMLDecls.md

The extent rules came from mini-spec's `tool/internal/project/extent.go`, where their fire
alarms rang (mini-spec's `test-Git.md` 5, 6, 8, 21, 22, 26, 27 and 30). Each defect is carried
here against the code's new home; the lookup alarms there stay with the lookup.

## Test: a Go declaration's lines over the shapes that matter
**Purpose:** R428, R430, R431, R442 — a signature spanning lines, a nested group, grouped `var` members at their own lines, a receiver carrying a type parameter
**Input:** one twenty-line Go source, the one mini-spec's `test-Git.md` 8 used: a `var (` group with `A` and `B`, a multi-line `func Multi`, `func (s *Set[T]) Add`, and `func One`
**Expected:** in source order, `A` 4–4 and `B` 5–5 with no owner, `Multi` 9–16, `Add` 18–18 owned by `Set`, `One` 20–20
**Refs:** crc-DeclIndex.md, seq-index.md#1.2.5, seq-index.md#3.1, seq-index.md#3.5
**Code:** sdom/schema/declindex_test.go
**Alarm:** 1
**Fire alarm:** stop the floor's walk at the first closer instead of the last. Red: `Multi` reads 9–11, its parameter group's close.
**Inject:** sdom/declindex.go:floor
@alarm-hash: cfd61b53cc65fdfa
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with the floor returning at the first closer, `go: Multi is 9-11 … want 9-16`, and `Foo`, `A` and the TypeScript and page tests red with it, the floor being under every language; restore byte-clean both times

## Test: no comment is in a range
**Purpose:** R438 — a doc comment above a declaration and the successor's doc comment below are no one's lines; attaching either turned verified alarms stale in mini-spec
**Input:** Go: `// Foo does.` then `func Foo() {` … `}`, a blank line, `// Bar does.`, `func Bar() {}`
**Expected:** `Foo` starts on its `func` line and ends on its `}`; `Bar` starts on its `func` line
**Refs:** crc-DeclIndex.md, seq-index.md#1.2.5.1
**Code:** sdom/schema/declindex_test.go
**Alarm:** 2
**Fire alarm:** start a declaration one line above its keyword. Red: `Foo` and `Bar` each start on their doc comment.
**Inject:** sdom/declindex.go:IndexDeclarations
@alarm-hash: 47d275dae2e2fda6
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with the start one line up, `go: Multi is 8-16 … want 9-16` and every language's test red, each start now on the line above; restore byte-clean both times

## Test: the last declaration ends at its close
**Purpose:** R431 — the end is where the groups close, not the line before the next declaration, so an append below the last declaration is not in it
**Input:** Go: `func A() {` … `}` as the last declaration, followed by two blank lines
**Expected:** `A` ends on its `}`
**Refs:** crc-DeclIndex.md, seq-index.md#3.1
**Code:** sdom/schema/declindex_test.go
**Alarm:** 3
**Fire alarm:** extend the floor one line past the last close. Red: `A` ends on the blank line after its `}`.
**Inject:** sdom/declindex.go:floor
@alarm-hash: cfd61b53cc65fdfa
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with the floor one line past its close, `go: Multi is 9-17 … want 9-16`, `A` and `B` likewise, and every test that reads a floor red; restore byte-clean both times

## Test: a language extends the floor and never shortens it
**Purpose:** R432, R448 — the index enforces the floor whatever a language answers, and calls a language's own `Ends`, not the base's
**Input:** a test language embedding `*BracketLang` (Go's table) and overriding `Mark` with Go's pass and `Ends` with one whose `End` answers `floor - 1` for `f` and `floor + 2` for `g`; source with `func f() {}` and `func g() {}` on lines 1 and 3
**Expected:** `f` 1–1; `g` 3–5
**Refs:** crc-DeclIndex.md, seq-index.md#1.2.5.3
**Code:** sdom/schema/declindex_test.go
**Alarm:** 4
**Fire alarm:** take the language's answer as the end, dropping the `max`. Red: `f` reads 1–0.
**Inject:** sdom/declindex.go:IndexDeclarations
@alarm-hash: 47d275dae2e2fda6
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with the language's answer taken as the end, `stretchy: f is 1-0 … want 1-1`, only that test; restore byte-clean both times

## Test: a table with no declaration sites indexes nothing, without error
**Purpose:** R445, R446 — the base alone is a `DeclLang`, so a bracket-only table, Markdown's included, answers an empty index rather than an error
**Input:** `IndexDeclarations(&sdom.LangGo, goSource)` with no pass; Markdown's `IndentLang` over a markdown document
**Expected:** both return no declarations and no error
**Refs:** crc-BracketLang.md, crc-IndentLang.md, seq-index.md#1.2.2
**Code:** sdom/schema/declindex_test.go
**Alarm:** 5
**Fire alarm:** have the base's `Mark` report an error for a table with no pass. Red: both calls return the error.
**Inject:** sdom/declindex.go:BracketLang.Mark
@alarm-hash: 8ce2b73992e39115
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with the base's `Mark` returning an error, `bare Go table: got 0 declarations, err sdom: declaration links are stale …; want none and no error`, and markdown likewise, only that test; restore byte-clean both times

## Test: a refusal is an error, not an empty index
**Purpose:** R451 — a consumer must tell *declares nothing* from *could not read*
**Input:** a test language whose `Mark` returns an error; separately, a document marked by Go's pass and then mutated, so `DeclarationNames` is stale
**Expected:** each call returns a non-nil error and no declarations; the stale one matches `ErrDeclarationsStale`
**Refs:** crc-DeclIndex.md, seq-index.md#1.2.2, seq-index.md#1.2.4
**Code:** sdom/schema/declindex_test.go
**Alarm:** 6
**Fire alarm:** answer a `Mark` error with an empty index and no error — what `extent.go` did. Red: the first call returns nil.
**Inject:** sdom/declindex.go:IndexDeclarations
@alarm-hash: 47d275dae2e2fda6
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with a `Mark` error answered by an empty index, `refused pass: got 0 declarations, err <nil>; want none and the pass's error`, only that test; restore byte-clean both times

## Test: a Python declaration ends at its frame
**Purpose:** R434, R445 — an indent body is a frame, not a group, so the floor alone gives a `def` its signature line
**Input:** the Python source of mini-spec's `test-Git.md` 21: `def foo` whose body ends at 10, two blank lines and a `# trailing` comment after it, then `class K` with `def m` (body to 16) and `def n` at the same column
**Expected:** `foo` 4–10, not reaching the comment; `K` 14–19; `m` 15–16, before `n`'s line; `n` 18–19
**Refs:** crc-IndentLang.md, crc-PythonSchema.md, seq-index.md#3.2
**Code:** sdom/schema/declindex_test.go
**Alarm:** 7
**Fire alarm:** stop the frame only at a line strictly left of the declaration — `<` for `<=`. Red: `m` runs through `n`'s body to 19.
**Inject:** sdom/declindex.go:frameEnds.End
@alarm-hash: 75fe5bdb3fc8498d
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with `<` for `<=`, `python: m is 15-19 … want 15-16`, running through `n`'s body as predicted, and `foo` and `K` to the end of the file, only that test; restore byte-clean both times

## Test: a Lua body opened before the name is in the range
**Purpose:** R433 — `local function g` opens its body before the name, so a walk from the name never meets the group
**Input:** the Lua source of mini-spec's `test-Git.md` 22
**Expected:** `g` is 3–5; `M.h`, recorded whole, is 7–9
**Refs:** crc-LuaSchema.md, seq-index.md#3.3
**Code:** sdom/schema/declindex_test.go
**Alarm:** 8
**Fire alarm:** take no group — return the floor at once. Red: `g` reads 3–3.
**Inject:** sdom/schema/lua.go:luaEnds.End
@alarm-hash: 9d627edd1427da92
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with no group taken, `lua: g is 3-3 … want 3-5`, only that test; restore byte-clean both times

## Test: a TypeScript statement runs to its own end
**Purpose:** R435, R436, R437 — the floor alone ended 92 TypeScript declarations early in two trees (mini-spec gap `O76`)
**Input:** the semicolon-free TypeScript file of mini-spec's `test-Git.md` 30, plus a class with one method
**Expected:** `Mode` 1–3, `pick` 5–7, `wrap` 9–10, `Patch` 12–16, `a` 17, `b` 18, `z` 19, `w` 20–21, `f` 23–25, the class through its close and its method through its body, the method with no owner
**Refs:** crc-TypeScriptSchema.md, seq-index.md#3.4
**Code:** sdom/schema/declindex_test.go
**Alarm:** 9
**Fire alarm:** end a statement at the first newline after code, never asking whether the line continues. Red: `Mode`, `pick`, `wrap`, `Patch` and `w` each end on their first line.
**Inject:** sdom/schema/tsends.go:tsEnds.statementTo
@alarm-hash: b5e902bc3d0f3e32
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with a statement ended at the first newline after code, `typescript: Mode is 1-1 … want 1-3`, `pick` and `wrap` likewise, only that test; restore byte-clean both times

## Test: a page is indexed one script block at a time
**Purpose:** R439, R441, R454 — each block parses where it stands, and a `<script` that is not a top-level opener is not a block
**Input:** the page of mini-spec's `test-Git.md` 26: a `<script>` inside a comment declaring `ghost`, a module script declaring `views` and `show`, body text with an apostrophe and a `{`, a second block declaring `again` and `views`, an empty `src` script, a block with an unclosed brace declaring `broken`, and a block after it declaring `after`
**Expected:** `show` 7–9, `again` 13–13, `broken` 18–18, `after` 21–23; `ghost` absent
**Refs:** crc-HTMLDecls.md, seq-index.md#2
**Code:** sdom/schema/declindex_test.go
**Alarm:** 10
**Fire alarm:** read every block from one source — keep every body and blank the rest of the page once. Red: `broken`'s unclosed brace swallows the next block, and `after` is absent.
**Inject:** sdom/schema/html.go:htmlDecls.Sources
@alarm-hash: d7e19f0683768090
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with every block read from one source, `page: after answered 0 times, want 1` in both page tests, the unclosed brace in `broken` swallowing the next block; restore byte-clean both times

## Test: every block's declarations are kept, in page order
**Purpose:** R440 — a name declared in two blocks is two declarations
**Input:** the page of the test above
**Expected:** `views` appears twice, 4–6 first; `again`, `broken` and `after` appear
**Refs:** crc-DeclIndex.md, seq-index.md#1.2
**Code:** sdom/schema/declindex_test.go
**Alarm:** 11
**Fire alarm:** index only the first source. Red: `views` appears once, and `again`, `broken` and `after` not at all.
**Inject:** sdom/declindex.go:IndexDeclarations
@alarm-hash: 47d275dae2e2fda6
**Pulled:** 2026-12-06 — rang, by hand for mini-spec `#171 (micro-spec.md item 17)`, before and after simplification on uncommitted code: with only the first source indexed, `page: again answered 0 times, want 1`, `broken` and `after` likewise, in both page tests; restore byte-clean both times

## Test: TSXDecls reads a component's children as text
**Purpose:** R470 — `TSXDecls` runs the TypeScript pass over `LangTSX`, so a `/*` among a component's JSX children opens nothing and the declarations after it are found
**Input:** a component `Card` over lines 1–5 whose children hold `Don't miss /* the note`, then `export const n = 1` on line 6
**Expected:** `TSXDecls` answers `Card` 1–5 and `n` 6–6; `TypeScriptDecls` does not find `n`, so the source still tells the tables apart
**Refs:** crc-TypeScriptSchema.md
**Code:** sdom/schema/declindex_test.go
**Alarm:** 54
**Fire alarm:** bind `TSXDecls` to `LangTypeScript`. Red: `n` is not answered and `Card` ends at line 1.
**Inject:** sdom/schema/tsends.go:TSXDecls
@alarm-hash: 8b9d3753cc68d99a
**Pulled:** 2026-12-14 — rang: TestTSXDeclsReadsAComponentsChildrenAsText -- "tsx: Card is 1-1", "tsx: n answered 0 times, want 1".
