# Declaration index — where each declaration is

**Draft for review, 2026-12-06.** Opened by mini-spec's `#171 (micro-spec.md item 17)`; the decisions
behind it are in mini-spec's `.scratch/EXTENT.md`.

A schema says *that* a keyword declares names ([declarations.md](declarations.md)). Nothing in
`sdom` says *where a declaration ends*, so every consumer that needs a declaration's lines writes
its own rule, and two such rules drifted apart in practice (mini-spec's census and respec's
chunker, until both adopted the one below). The index answers it once: for one source, every
declaration's name and its line range.

It answers **names and extents only**. Looking a name up, qualifying it as `Type.Method`,
refusing a name two declarations answer to, and which file extension means which language are each
consumer's own questions, asked on top of the index. There is no exported flag; a consumer that
needs one adds it when it moves onto the index.

## What a declaration's lines are

Lines are 1-based and inclusive.

- **Start.** The keyword's line. A member of a grouped declaration (`const ( a = 1; b = 2 )`)
  starts at its own name's line.
- **End: the group floor.** From the name, the line on which every bracket group opened within
  the extent has closed. `func f() {` is one start though its parentheses close mid-line; the
  walk stops at the first node past the extent, which keeps the successor's doc comment out.
- **End: each language may extend the floor**, never shorten it:
  - **Lua** — a body that opens between the keyword and the name (`local function g`): the group
    enclosing the name, when it was opened at or after the keyword. A group opened before the
    keyword is the declaration's surroundings, not its body.
  - **Python** — the indent frame: through the last line with code on it before the first line
    starting at or left of the declaration's own indentation. A tab advances to the next multiple
    of eight, as Python's does.
  - **TypeScript and JavaScript** — a `const`, `let`, `var` or `type` runs on past its last group
    to its own end: its `;`, or the newline ending a complete statement (code has followed the
    name, the last code character does not continue the statement, and the next code line does
    not begin with one that does). A binding in a `const a = …, b = …` list ends at its `,`. No
    statement reaches the next top-level declaration. A function, class, interface, namespace,
    enum of any kind, and method end at their body's close, which the floor already finds.
- **No comment is in a range.** A doc comment above, and trailing comment or blank lines below,
  belong to no declaration. This was measured, not reasoned: attaching the doc comment turned
  verified fire alarms stale in mini-spec, each one a traceability line rewritten inside a doc
  block. A comment is not the code.

## A page is indexed by its scripts

An HTML page is indexed as its inline `<script>` blocks, each parsed and indexed separately as
TypeScript, with line numbers that are the page's. Blocks are taken in page order, so a name
declared in two blocks is two declarations, and an unclosed brace stays inside its own block. A
`<script` inside a comment or a stylesheet is not a block.

## Owner

A declaration may carry the name of the type it belongs to, where its language says so. In Go
that is the type named by a function's receiver group: `(d *Doc)` and `(Doc)` both give `Doc`,
and a type parameter list is dropped. Only a `func` has a receiver group. Every other bundled
language reports no owner, for now.

## Languages are types, table-first

A language's declaration reading is a value of a named interface, not a struct of functions.
`sdom` languages aim to be table-driven, so a **base** gives every method a default: parse with
the language's bracket table, mark nothing, end at the floor, report no owner, and read the source
as one whole. The base is `BracketLang` itself, so a table *is* a `DeclLang`; `IndentLang`, which
embeds it, overrides two methods — it parses by indentation and ends a declaration at its frame,
using its own `Tab` and `Transparent` — so Python's frame rule is every indent language's. A language that only defines its bracket groups and has no declaration sites is the
base and nothing more, and its index is empty. A language with declarations embeds the base and
overrides what it needs.

**Go embedding is not virtual.** A base method that calls another method calls the base's
version, never an override. So the index calls every method through the interface, and no default
method calls another method expecting the language's own.

```go
package sdom

// DeclLang is one language's declaration reading.
type DeclLang interface {
	Sources(src string) []string               // what to index; the base gives src alone
	Parse(src string) (*Doc, *BracketContext)  // the base parses with its table
	Mark(d *Doc, ctx *BracketContext) error    // the schema pass; the base marks nothing
	Ends(d *Doc, ctx *BracketContext, src string) DeclEnds
}

// DeclEnds ends the declarations of one parsed source; built once per source, so a language
// needing per-source state (TypeScript's top-level keywords) keeps it here.
type DeclEnds interface {
	Owner(kw, name int) string                  // "" for none
	End(kw, name int, grouped bool, floor int) int // never less than floor
}

// Decl is one declaration: its name as declared, its keyword, its owner, and its lines.
type Decl struct {
	Name, Keyword, Owner string
	Start, End           int
}

// IndexDeclarations is every declaration in src, in source order. A source the parse or the
// language's pass refuses is an error, not an empty index.
func IndexDeclarations(l DeclLang, src string) ([]Decl, error)
```

`DeclLang`, `DeclEnds`, the base, `Decl`, `IndexDeclarations` and the shared end rules live in
`sdom`. **The bundled languages live in `sdom/schema`**, beside the pass each one's `Mark` is:
`sdom` cannot import `schema`, so a value that calls `schema.Go` has to be declared there.

## Bundled languages

Go, TypeScript, TSX, JavaScript, Lua, Python, Shell, and HTML (inline scripts, as TypeScript). HTML
needs a bracket table for pages, which `sdom` does not have today: mini-spec's
`minispecsdom.LangHTML` moves into `sdom`, and mini-spec's traceability reader uses it from there.

## Decided at design (2026-12-06)

- **Names.** `DeclLang`, `DeclEnds`, `Decl`, `IndexDeclarations` and `LangHTML` in `sdom`; the
  bundled values `GoDecls`, `TypeScriptDecls`, `TSXDecls`, `JavaScriptDecls`, `LuaDecls`,
  `PythonDecls`, `ShellDecls` and `HTMLDecls` in `schema`, beside the passes named `Go`, `TypeScript` and so on.
- **No `Name()` method.** A language's name is wanted only for a consumer's message, and the
  consumer that maps extensions to languages can keep it there; a `BracketLang` has no name field.
- **The base is `BracketLang`**, and `IndentLang` overrides by embedding, as above.
- **Markdown fits, trivially**: it is a narrow `IndentLang` and marks nothing, so its index is empty.
- **Extension to language** stays each consumer's; offering one in `schema` is cheap if respec and
  mini-spec want to share it.
