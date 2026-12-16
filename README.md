# simple-dom

[![Go Reference](./docs/sdom-vs-ast.jpg)](https://pkg.go.dev/github.com/zot/simple-dom/sdom)

[![sdom](https://pkg.go.dev/badge/github.com/zot/simple-dom/sdom.svg)](https://pkg.go.dev/github.com/zot/simple-dom/sdom)
[![sdom/schema](https://pkg.go.dev/badge/github.com/zot/simple-dom/sdom/schema.svg)](https://pkg.go.dev/github.com/zot/simple-dom/sdom/schema)

A lossless, minimal DOM for source files, written in Go.

Most parsers model everything and then struggle to put the file back the way they
found it. `simple-dom` does the opposite: **it models only what a tool operates on,
keeps every other byte where it was, and re-emits the source with nothing but the
intended change in it.** When you rename a function, what changes is the name.
Comments, blank lines, odd spacing and the brace in a string literal all stay as
they were.

![The same Go function as a go/ast parse tree and as a simple-dom flat node array](docs/parse-tree-vs-sdom.svg)

A parse tree models the meaning of the code and drops its layout. A simple DOM is
**intentionally incomplete**: it models no expressions, operators or literals, only the
framing a tool needs to find its way, which is paired brackets, block keywords such as
`if`/`then`/`elseif`/`else`/`end`, strings, comments and heredocs. Everything else is
plain text. Every byte belongs to exactly one node, so rendering puts the source back
together byte for byte. The tests hold it to that over real files, not fixtures: the
package's own Go source and every markdown file in the repository are parsed and rendered
back, and must come out identical. Measured once over 593 shell scripts (2.3 MB), every
one did.

```sh
go get github.com/zot/simple-dom
```

## When to use it

`simple-dom` is for tools that read or edit files people also edit by hand, such as
codemods, linters, documentation generators and tools that keep their own records in
markdown, where the file's layout belongs to its author.

- **Choose `simple-dom`** to find declarations, blocks, comments or structured lines
  (a checkbox, a numbered requirement) and edit them in place, in one language or several,
  without disturbing anything around them.
- **Choose a full parse tree** (`go/ast`, tree-sitter) for type checking, resolving
  names and references across files, control-flow analysis, or rewriting expressions.

## A taste

Parse some Go, find the declaration the Go schema recognizes, rename it, and render:

```go
package main

import (
	"fmt"
	"log"

	"github.com/zot/simple-dom/sdom"
	"github.com/zot/simple-dom/sdom/schema"
)

func main() {
	const src = `// Index finds k.
func Index(k string) int {
	return len(k) // not { a bracket }
}
`

	bp := sdom.NewBracketParser(&sdom.LangGo)
	doc := sdom.Parse(src, 0, bp)
	ctx := bp.Context()

	if err := schema.Go(doc, ctx); err != nil { // mark declarations
		log.Fatal(err)
	}

	// Resolve targets outside the mutation window...
	var name *sdom.DeclarationName
	for _, n := range doc.Nodes() {
		if kw, ok := n.(*sdom.DeclarationType); ok {
			names, _ := ctx.DeclarationNames(kw)
			name = names[0]
		}
	}

	// ...then edit inside it.
	if err := doc.Mutate(func() error {
		name.SetText("Lookup")
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	out, err := doc.Render()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
```

```go
// Index finds k.
func Lookup(k string) int {
	return len(k) // not { a bracket }
}
```

Only the name changed. The `{` in the comment is the reason to model framing at all: a
tool that counts braces thinks `Index` never ends, and a tool that rebuilds the file from
a parse tree loses the comment's spacing or the comment itself. Here the comment is a
restricted group, so nothing inside it opens or closes anything, and the function ends at
its own `}`.

## The ideas

**The array is flat.** A `Doc` is the source bytes plus a flat, document-order
array of nodes that *tiles* the source: contiguous, half-open, starting at 0 and
ending at the end. So "every other byte stays where it was" is a property you can
check, not just a goal. Nesting is never node children. A bracket group is not a
node. Its opener, contents and closer are siblings, and the pairing links belong
to whichever layer needs them.

**Provenance is not faithfulness.** Every node's `Loc` answers two questions
separately: where it was read from, and whether it still renders those bytes. An
edited node keeps its provenance for diagnostics and reports that it has been
altered.

**One source, one pass.** Parsers work together over a single walk. Each one
recognizes what it knows at the head of the input, and whatever nobody recognizes
builds up as text. A language composes parsers by nesting them. The walk never
arbitrates between them.

**Derived state is stamped, not registered.** The document has a structural
generation that goes up whenever node membership changes. Any index built over
the document stamps itself with that generation and rebuilds when the stamp is
stale. The document knows nothing about what sits above it.

**Mutation happens in a window.** `Doc.Mutate` brackets a set of edits. Inside it,
edits are direct and nothing is queued, but navigation (`Prev`, `Next`, position
and line lookups, and reading the generation) is refused, because no correct answer
exists until the edits finish. Resolve your targets first, carry node references
in, and the indices rebuild once on the way out. `Replace`, `Insert`, `Remove`,
`Split` and `Merge` are the structural verbs.

## What's in the box

### `sdom`: the core

| | |
|---|---|
| `Node`, `Text`, `Compound` | the node protocol: `Kids`, `Location`, `Render`, `Equals` (never compares location) |
| `Loc` | provenance and faithfulness; the zero value means *no provenance*, never offset 0 |
| `Doc` | the source, the flat array, navigation, the generation, the mutation window |
| `Parser`, `ParserState` | the one-pass walk and the interface a parser implements |
| `BracketParser`, `BracketLang` | a table-driven bracket parser with restricted (string/comment) modes and heredoc forms; ships `LangGo`, `LangJavaScript`/`LangTypeScript`, `LangLua`, `LangShell`, `LangPascal` |
| `BracketContext` | pairing links built after the parse: `Opener`, `Closer`, `Enclosing`, `Separators`, `InnerText`, plus the unclosed and unpaired brackets |
| `IndentParser`, `IndentLang` | indentation as scope, significant only at bracket depth 0 (Python's own rule); ships `LangPython` |
| `DeclarationType`, `DeclarationName` | typed nodes for a declaration's keyword and the names it introduces |
| `StencilBuilder` | compounds that parse themselves by regex, where each named group becomes a bound field |
| `Bool`, `List`, `RequirementList` | ready-made stencil values: a checkbox, a comma-separated field, a numbered list that accepts ranges |

### `sdom/schema`: bundled language schemas

Declaration passes for **Go, TypeScript, JavaScript, Lua, Shell and Python**, each
run over a parsed document and its `BracketContext`; TypeScript's also finds the
methods of a top-level class, and `ClassOf` names a method's class. Also a narrow **markdown** base
(`LangMarkdown`, `MarkdownParser`) covering headings, list items, checkboxes,
fences, code spans, emphasis and strikethrough. It has only the structure a tool
binds to, and it is meant to be embedded by more specific file schemas.

## Adding a language

Most languages are a table, not code. A `BracketLang` lists its groups in precedence
order, and the parser reads it as data:

```go
var LangIni = sdom.BracketLang{
	Comment: sdom.CommentStyle{Prefix: "; ", Suffix: "\n", Kind: "comment"},
	Brackets: []sdom.BracketGroup{
		{Open: []string{";"}, Close: "\n", AllowedInner: []string{}, Kind: "comment"},
		{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}, Kind: "string"},
		{Open: []string{"["}, Close: "]"},
	},
}
```

An empty `AllowedInner` makes a group restricted, so the `[` in `; not [a section]` and
the `]` in `"x]"` pair with nothing. Tables are plain Go values, so a tool can build one
from its own configuration and call `LangIni.Check()` to get the construction check as an
error instead of a panic. A group can also match by pattern (`OpenRegex` and `CloseRegex`,
whose named groups must agree), take separators such as `elseif` and `else`, or open only
after certain text (`BeforeOpen`); a table can carry heredoc forms; and an `IndentLang`
embeds a table and adds indentation.

When a table cannot say it, write a parser. A `Parser` is three methods, `Parse`,
`NodeType` and `Done`, and parsers compose by holding one another: `MarkdownParser` in
`sdom/schema` holds an `IndentParser`, which holds a `BracketParser`; it delegates first
and emits a line-head marker only where the delegate emitted nothing. The declaration
passes are custom code too, run over a finished parse and its `BracketContext`.

## Known limits

Modelling only the framing means a language can occasionally fool its table. Two cases are
known, both in `LangShell`, and both are stated rather than guarded, because no byte is
ever lost, only structure:

- An arithmetic shift such as `$((1<<2))` reads as a heredoc announcement named `2`. With
  no later line that is `2` alone it is given back as text; with one, the lines between
  are read as a raw body.
- A `case` arm's closing `)` has no opener in the table, so `Unpaired()` reports it. In a
  script with many arms, the unpaired closers can move a later line into a function it is
  not in.

## Status

Pre-1.0 and in active use. The document core, the bracket and indent parsers, stencils,
lists and the Go, Lua, Shell, Python and markdown schemas are complete and tested. The
API may still move.

## How it's built

The project is developed with [mini-spec](https://github.com/zot/mini-spec). Human
specs in [`specs/`](specs/index.md) lead to a design in [`design/`](design/design.md)
(CRC cards, sequence diagrams, test designs), and the design leads to code. Source
comments carry traceability links such as `// CRC: crc-Doc.md | R1, R2` back to the
design and requirements. Start with [`specs/index.md`](specs/index.md) if you want
the reasoning behind a decision.

It works in the other direction too: **mini-spec is built on simple-dom.** Starting
with [mini-spec 3.0.0](https://github.com/zot/mini-spec/releases/tag/v3.0.0), its
CLI reads and edits its own artifacts through sdom: traceability comments in every
supported language, requirements, design gaps, carves, and the queue files. It
changes a checkbox or a marker in place and leaves every other byte of your file
alone. Its readers live in
[`tool/internal/minispecsdom`](https://github.com/zot/mini-spec/tree/v3.0.0/tool/internal/minispecsdom).
They're a good worked example of building a schema on stencils, lists and the
markdown base.

## License

[MIT](LICENSE)
