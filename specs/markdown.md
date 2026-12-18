# The markdown base

The markdown mini-spec's own documents are written in, as an `sdom` schema — **the
subset those documents use, and only the structure a reader binds.** It is a base:
the trajectory file schemas embed it and add their own stencils, and nothing parses a
file with the base alone. It lives in `sdom/schema` beside Go and Lua because markdown
is a language and nothing here knows what a queue is.

**Narrow, on purpose.** Headings, list items, the checkbox, the backtick and tilde
fences, the code span, the indented code block, `**` and `~~`. As the parsers over it accumulate, commonality among them earns
generalization; nothing is generalized ahead of it. The seam for more is a
`BracketLang` entry.

## The table

```go
var LangMarkdown = sdom.IndentLang{ /* depth is a list item's indentation */ }
```

Its bracket groups, in match order:

| group | open / close | mode | kind |
|---|---|---|---|
| code | a run of backticks, closed by a run of the same length; a longer run inside is rejected; unclosed at a blank line, a list item or a heading — or, at a line head, at end of input — it was text | restricted: nothing inside is recognized | `code` |
| tilde fence | a run of three or more tildes at a line head, closed by a run of the same length at a line head; a longer run inside is rejected; unclosed at end of input, it was text | restricted: nothing inside is recognized | `code` |
| emphasis | a run of asterisks, opening before and closing after non-whitespace; unclosed at a blank line, a list item, a heading or end of input, it was text | restricted; admits emphasis and code | |
| strike | `~~` … `~~`; unclosed at a blank line, a list item, a heading or end of input, it was text | restricted; admits emphasis and code | |
| indented code | the indentation of a region's first line, closed by its last newline, or zero-width at end of input; owned by `MarkdownParser`, which emits it whole, so the bracket parser never matches it | raw | `code` |

**The fence and the code span are one group**, a pattern opener of one or more backticks
with `CloseIsOpen` — CommonMark's rule that a run of N is closed only by a run of exactly N,
for any N — and `RejectLongerCloses`: a shorter run inside is content, a longer one is a
rejected closer the reader names, by decision (Bill, 2026-09-05) and against CommonMark,
whose block-first parse would open a fence there. Before this a two-run read as a
one-span that opened and closed at once, the lone backtick inside it opened a real span,
and every later backtick in the file flipped open for close: 41 of 58 done entries vanished
from one file with nothing listed as unread, because nothing entry-like survived to be
unread. A four-backtick fence around a fenced sample needs nothing the span does not.

**A tilde fence is a group of its own, and stands only at a line head.** Tildes make no
span, so a run of them mid-line is prose about fences, never a fence: the group sets
`LineHead`, and both its opener and its closer match only with spaces or tabs alone before
them on their line. A fence indented in a list item is a fence, and a `~~~` mid-line inside
a body is content. Otherwise it is the code group's shape: a run closed by a run of the same
length, and a longer run inside rejected, which ends the fence where CommonMark would close
it, so the two fences agree (Bill, 2026-12-04). It is matched before the strike group,
which opened on a fence's first two tildes: a `~~~` fence hid its body by that accident and
lost it at the first blank line inside, and a `~~~~` fence hid nothing (measured
2026-12-04).

**An opener never closed was text, in all four groups.** A lone backtick, a three-run
quoted in prose, an asterisk in a glob: each opened a group that swallowed every heading
and list item to the end of the file, and the reader listed the opener and read nothing
after it (measured 2026-09-07: ark's requirements read 1419 of about 2800). All four groups
set `DemoteUnclosed`, so the parse rewinds and re-reads what the failed group enclosed, and
the context lists the demotion. All four set `BlankLineBound`, CommonMark's inline rule,
and the two fence groups set `LineHeadUnbound`: a run at a line head is a fence, holds
blank lines, and is demoted at end of input only — or ended by a longer run inside it,
which is a rejected closer. A tilde run is only ever at a line head; a backtick run
elsewhere on its line is a span and ends at a blank line,
which is what stops one odd backtick from pairing every later one across the headings
between them (measured 2026-09-07: three test designs read short that way with demotion
alone).

**A list item or a heading ends an inline group, as a blank line does.** The code, emphasis
and strike groups set `BoundBefore` to the two line-head markers below, after any spaces or
tabs: the same patterns the wrapper reads a `ListItem` and a `Heading` by, so the heads
that bound and the heads that are read cannot drift apart. Inline content never crosses a
block boundary in CommonMark, and without the bound a `~~` left open in one list item
paired with a `~~` in the next, whose `- ` then sat in the group's text and was no
`ListItem` at all: a reader of entries saw the first and the third (found 2026-12-18 by
mutation; the project's own documents held no instance, counted over 626 files). So outside
a code group, every list item and heading at a line head is a node. The marker the bound
leaves open is demoted and listed like any other never closed. A fence is exempt, by
`LineHeadUnbound`, and holds list items and headings as it holds blank lines; the tilde
group is only ever a fence and does not set the field. A continuation line begins with
neither marker and bounds nothing: bold wrapped across the lines of one item stays bold.
Numbered items, `*` and `+` bullets and block quotes are not line heads this schema reads,
and do not bound; a `>` line in particular continues its paragraph, and bold legitimately
wraps across it (measured the same day: bounding at those too broke ten such spans).

**Emphasis is a run of asterisks that nests by flanking.** `AfterOpen` and `BeforeClose`
are both non-whitespace, so a run opens only before text and closes only after it, and the
group names itself in its hatches: a bold title with bold inside it reads whole, and `*` inside
`**` is emphasis within. Emphasis and strike are restricted with escape hatches — the
template-literal shape — rather than code-mode groups, so that only their hatches are
recognized inside them; each names the code group once, by its pattern, and admits every run.
The hatches are what a part line and an entry heading use, and no more.

All three code groups carry the kind `code`, so a consumer that wants to skip code skips
one label. **Links are not groups.** `[doc](path)` is text; the stencil that wants the path
reads it out of the run. Keeping `[` out of the table is also what keeps the checkbox
recognizable — see the ordering rule below.

## The parser

```go
type MarkdownParser struct { /* holds an *sdom.IndentParser */ }

func NewMarkdownParser() *MarkdownParser
func (p *MarkdownParser) Indent() *sdom.IndentParser   // the delegate, for its contexts
// and the three Parser methods: Parse, NodeType, Done
```

One pass, no post-pass. `MarkdownParser` implements the `Parser` interface and holds an
`IndentParser` the way that one holds a `BracketParser`. Its `Parse` takes an **indented code
region** where one starts (below), and otherwise **delegates**; when the delegate emitted
nothing and moved nothing, and the position is a **line head**, it recognizes a line-head
marker and emits it:

| marker | bytes it holds | recognized when |
|---|---|---|
| `Heading` | `# ` … `###### ` | at a line head |
| `ListItem` | `- ` | at a line head |
| `Checkbox` | `[ ]` or `[x]` | immediately after a `ListItem` |

**A line head is read from the array, not kept as state:** `Last()` is an `Indent`, a
`Text` ending in a newline followed only by spaces or tabs — an indented line at an
*unchanged* level keeps its leading whitespace in the run, since an `Indent` is emitted
only on a change — or a `Closer` ending in a newline, which is how an indented code region
ends, so a heading or list item straight after one is still recognized. That is what the
live text run was landed for.

**A line-head marker shares no first byte with any bracket opener.** `#`, `-` and `[`
open no group, and neither fence's pattern matches at any of them. This is the rule that lets the wrapper check *after* delegating: were
`[` an opener, the bracket parser would claim a checkbox before the wrapper saw it. It
is stated here and guarded by a test over the table.

**Inside a fence or a code span the wrapper is never offered a position.** The bracket
parser takes the loop for a restricted group, so `- [ ]` inside a fence is text with no
rule needed — the same structure that makes indentation significant only at depth 0.

Each marker holds only the bytes it matched. A heading's **level** is derived from
those bytes, and a checkbox's **`Checked`** likewise, with `SetChecked` writing the
interior through — the checkbox owns its own semantics, since it holds the brackets
and a bare `Bool` would not read it. Its **extent** — the rest of the line, the item's body, the region under a
heading — is a consumer's derivation from the array, as the indent frames are; the base
records nothing.

`NodeType` answers `code` where an indented code region starts, answers for the three
line-head kinds, and otherwise delegates, so lookahead and transparency keep working
through it. `Done` delegates.

### The indented code region

**Four spaces or a tab, after a blank line, outside a list, is code** (Bill, 2026-12-03).
CommonMark's fuller rule, with a list item's content column and lazy continuation, is not
needed by the documents this base reads. A region starts at a line indented by four spaces
or a tab when:

- the line before it is blank, or it is the first line of the document; and
- the last non-blank line before it is neither a `- ` item nor indented. The text answers
  this, not the indent parser's level: a top-level item sits at column 0, so the level is 0
  inside a top-level list as well as outside one.

It runs over every following line indented by four spaces or a tab, and takes a blank line
only when another indented line follows it. **It is emitted whole, in one call:** an
`Opener` holding the first line's indentation, one `Text` holding the rest, and a `Closer`
holding the last newline. When the document ends without a final newline, the closer is
zero-width. Nothing inside is recognized, since no parser is offered a position there.

**It is taken before delegating, because the indent parser would take its indentation
first,** reading four spaces as list depth. It is taken after the indent parser's root,
which seeds that parser's levels, so a region at the start of the document is taken at the
second offer of byte 0. And it has to be taken during the parse: a fence line inside an
indented block opens a fence, which pairs with a real fence further down, so the damage
reaches past the block and a later pass could not repair it without parsing again.

The region's group is in `LangMarkdown`'s table with `Owner: "markdown"`, so the bracket
parser never matches it (four spaces mid-line open nothing) while the context pairs its
opener with its closer and answers `Enclosing` for the text between, as it does for a fence.
