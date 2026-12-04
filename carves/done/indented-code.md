# Carve: indented code

`LangMarkdown` knows one kind of code, the backtick run: a fence or a code span. An
indented code block is not code to it. Its leading spaces become an `Indent` node, list
depth 1, and the lines are read as prose. Nothing here goes wrong in the round trip, so no
structural check notices. The consumers do: mini-spec's link, pointer and delimiter checks
ask whether a byte is inside a group of kind `code`, and for an indented block the answer
is no. A link shown as an example in an indented block is checked as a real link and
reported as one a cloner cannot follow. A status line shown in an indented block is worse:
the example at [`carves/done/trajectory.md`](trajectory.md) line 170,
`- [x] ~~**Item 1 — …`, parses today as a real `ListItem` and `Checkbox`, so a tool that
reads or flips checkboxes sees a carve part where there is only an example (measured
2026-12-03). mini-spec's `tool/specs/part-line.md` opens with the same kind of example.
mini-spec writes indented blocks itself (its
`ark-carve-anchors` request shows `minispec update anchor-parts` as one), so
`LangMarkdown`'s comment that it is "the subset mini-spec's own documents use" is no longer
true.

**Provenance.** On 2026-12-03, `minispec validate trajectory` flagged the `Source:`
example in [`carves/done/sdomification.md`](sdomification.md), which sat in an
indented block. We fenced it to get past the check. A request to mini-spec was drafted and
not sent, once reading its code showed the gap is ours: `scanLinks` in mini-spec's
`internal/minispecsdom/mdbase.go` skips a `[` only when `inCode` says so, and `inCode`
reads sdom's code groups.

**Measured against the code, 2026-12-03.** A scratch wrapper around `MarkdownParser`
recognized the region before delegating and emitted three nodes in one `Parse` call: an
`Opener` holding the first line's indent (`"    "` or `"\t"`), one raw `Text` for the rest,
and a `Closer` holding the final `"\n"`. One entry added to the table let the
`BracketContext` resolve them:

```go
{OpenRegex: ` {4}|\t`, CloseRegex: `\n`, BeforeOpen: `[^\s\S]`, AllowedInner: []string{}, Kind: "code"}
```

- `rebuild` pairs every `Opener` and `Closer` in the array whoever emitted it, resolving the
  group from the opener's bytes through the table (`sdom/context.go`), so the region
  paired and its body was code to `Enclosing`. Backticks, emphasis and links inside it were
  not parsed, and a blank line inside the block stayed in the region.
- Four spaces in the middle of a line opened nothing. A list item's indented continuation
  stayed a list line with its `Indent` node. The indent parser never saw the region, and
  the lines after it parsed as before. Every case round-tripped exactly, with nothing
  unclosed or unpaired.
- Both ends are at least a byte wide. A zero-width opener or closer cannot be *matched*:
  `matchRegexp` (`sdom/bracket_parser.go`) never returns an empty match, and `""` is also
  its "no match" answer. A parser can still *emit* a zero-width node, as the indent parser
  does with `Indent ""`.
- **The leak.** The `BeforeOpen` that matches no rune was meant to keep the bracket parser
  from opening the entry itself, but `beforeOK` passes anything at byte 0. A file starting
  with four spaces was read as code by the bracket parser, not by the region rule, so a
  two-line block there would close at its first newline.
- A last line indented with no newline after it was not read as code: the region pattern
  needs the trailing `\n`.
- **Why it has to be recognized during the parse.** With today's `LangMarkdown`, a
  fence line (three backticks, then `sh`) inside an indented block opens a fence. Alone in a file it was demoted
  and did no harm. With a real fence further down, it paired with that fence's opener: the
  prose between, a `## Next heading` included, became code, and the real fence came out
  inside out, with its body read as prose. The damage reaches past the block, so a schema
  pass after the parse could not repair it without parsing again. The region has to be
  taken before the bracket parser reaches its bytes.

## Status

- [x] ~~**Item 1 — indented code regions in the markdown base.**~~ **LANDED (2026-12-04 — `#47`.)**
- [x] ~~**Item 2 — mini-spec is told.**~~ **SENT (mini-spec, 2026-12-04.)**

## Decisions

**DECIDED (Bill, 2026-12-03): four spaces or a tab after a blank line, outside lists, is
indented code.** CommonMark's full rule (a list item's content column, lazy continuation)
is not needed for the documents mini-spec reads.

**DECIDED (Bill, 2026-12-03): the region is recognized by the markdown layer and emitted
whole, not matched by a bracket group.** There is no balancing to do, and only the markdown
layer sees both the blank line before and whether a list is open.

**DECIDED (Bill, 2026-12-03): a region at the end of the file with no final newline
closes with a zero-width closer.** A last indented line is code like any other, not a
sharp corner.

**DECIDED (Bill, 2026-12-03): a group's owner is the layer that emits it, and every layer
below the owner ignores it.** `BracketGroup` gains `Owner string`. Empty means the
bracket parser, which matches the group as today. `"indent"` means the indent parser owns
it, and the bracket parser ignores it. Any other value names an extension parser, such as
`MarkdownParser`, and the bracket and indent parsers both ignore it. The group stays in
the one table, so the DSL is still a single list, and `BracketContext` resolves every
group whatever its owner. No `Properties` map for now. `Kind` stays as it is, since
mini-spec reads it in several places.

<a id="1"></a>

## Item 1

**Item 1** — in `sdom/schema`: `MarkdownParser` recognizes an indented code region at a
line head, before delegating to the indent parser, and emits it as opener, raw text and
closer in one call. A group in `LangMarkdown`'s table with `Owner: "markdown"` and
`Kind: "code"` resolves those nodes, so `BracketContext.Enclosing` answers for the region
as it does for a fence and no consumer changes. `NewMarkdownParser` finds its groups in the
table by that owner. The region is taken only after the indent parser's root, since that
node seeds the indent parser's level stack. A region starts at a line head that follows a blank line, or at the start of the
document, when the last non-blank line before it is not inside a list. It runs over every
following line indented by four spaces or a tab, taking blank lines only when another
indented line follows them. The spec ([`specs/markdown.md`](../../specs/markdown.md)) gains
the rule, and `LangMarkdown`'s comment stops claiming to be the subset mini-spec uses.

The owner field is enforced in one place. The bracket parser is the only parser that
matches against `Brackets`, and it skips any group whose `Owner` is not empty. The indent
parser never matches the table: its one contact with groups, `transparentAt`, asks the
bracket parser's `NodeType`, which already skips them, so "ignored by the indent parser"
holds with no code there. Nothing reads the value beyond whether it is empty, except the
owner looking for its own groups. `"indent"` has no group yet. The indent parser emits only
`Indent` nodes, from whitespace, so the first group that uses the value is its first test.
With the field, the spike's never-matching `BeforeOpen` and its byte-0 leak go away: the
bracket parser cannot open the region anywhere.

Measured on 2026-12-03, in the spike:

- The group cannot be *removed* from the table instead. The bracket parser and
  `BracketContext` share one `lang`, and with the entry gone the region's opener and
  closer stayed unpaired and its body was not code.
- The region must come after the indent parser's root. Taking byte 0 before the root
  panicked in `IndentParser.change`. After the root, a two-line block at byte 0 was read
  whole.

A heredoc's deferred body is not an owned group: the bracket parser still opens it, from
the queue rather than by matching, so the table-home question in
[`carves/done/heredoc.md`](heredoc.md#1) stays its own.

Tests: the cases the spike ran, each round-tripped with the region paired and its body
code; a list continuation left alone; four spaces or a tab mid-line opening nothing; a
block at byte 0 of two lines read whole; an owned group never opened by the bracket parser,
byte 0 included; a top-level list item's four-space continuation left a list line; a
heading, a list item and a checkbox straight after a block; a block at the end of the file
with no final newline, closed by `Closer ""`; and a link in a block skipped by a test copy
of mini-spec's `inCode`.

**A line head right after a region.** `MarkdownParser.lineHead` accepts an `Indent`, or a
`Text` ending in a newline. The region ends in a `Closer "\n"`, so `lineHead` also accepts
a `Closer` that ends in a newline, which no other markdown group emits. Measured on
2026-12-03 with that change in a scratch copy: a heading, a list item with a checkbox, and
a list item after a block at byte 0, each straight after the block, were read as `Heading`,
`ListItem` and `Checkbox`. Without the change, all three were text. `go vet` and the
package's tests passed with it, though no existing test reaches the new case, so the three
cases become its tests.

**"Outside lists" is read from the text:** the last non-blank line before the region is
neither a `- ` item nor indented. The indent parser's level cannot answer it. In
`LangMarkdown` depth is a list item's indentation, and a top-level `- item` sits at column
0, so the level is 0 inside a top-level list as well as outside one. Measured on
2026-12-03 with a scratch `Level()` accessor, comparing the two rules at every place a
region could start:

- Over every markdown file in this repository and in mini-spec, tracked and ignored (419
  files), there were 68 such places and the rules never disagreed. The 24 both read as
  outside were all real code: comment and command examples, output, and the `Source:`
  example. The 44 both read as inside were continuation paragraphs of mini-spec's
  `DONE.md` entries, 22 in the file and 22 in its backup.
- The corpus has no indented line straight after a blank line under a top-level item, so
  it could not tell the rules apart there. A built file could: for `- top item`, a blank
  line, then four spaces, the text rule read the line as inside and the level rule as
  outside, which would make a list continuation code. A nested item's continuation was
  inside by both.

The text rule knows only `- ` items, as `LangMarkdown` does.

**A region at the end of the file with no final newline closes with a zero-width
`Closer ""`.** A parser can emit a zero-width node; only matching refuses one. The region
pattern ends each line in `(?:\n|$)`, and the group's `CloseRegex` is `\n?`, so `closes`
pairs both the newline and the empty closer. An empty-matching pattern is safe here because
the group is owned: the bracket parser, the one place an empty match could loop, never
matches it. Measured on 2026-12-03: a one-line block, a block of two runs with a blank line
between, and a document of a single indented line, each with no final newline, paired with
`Closer ""` and round-tripped; a block followed by more text still closed with `"\n"`.

<a id="2"></a>

## Item 2

**Item 2** — once Item 1 is tagged, tell mini-spec that indented blocks are code in the
markdown base. Its checks need no change. The reproduction, a carve plus a `specs/` file
with one indented and one fenced copy of a link, failed on minispec 4.1.1 and should pass
against the new tag. The request drafted on 2026-12-03 in `.scratch/` blamed mini-spec's
reader and is not to be sent.
