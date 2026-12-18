# MarkdownParser
**Requirements:** R226, R230, R232, R234, R235, R394-400, R402-405, R483-485

The markdown base's parser: one pass, wrapping an `IndentParser`, taking indented code
regions before the delegate sees them and emitting line-head markers where the delegate
emitted nothing. With `LangMarkdown` and the three marker
kinds it is the whole base — narrow, and embedded by the file schemas rather than used
alone.

## Knows
- its `IndentParser` delegate, built over `LangMarkdown`
- the three line-head shapes: `#{1,6} `, `- `, and `[ ]` / `[x]` after a `ListItem`
- `blockHead`: the first two after any spaces or tabs, the pattern its inline groups end before
- the indented code region's shape: lines indented by four spaces or a tab, with blank
  lines inside only when another indented line follows

## Does
- `Parse`: once the indent parser's root exists, takes an **indented code region** where
  one starts — the line before is blank or this is the first line, and the last non-blank
  line before is neither a `- ` item nor indented — emitting an `Opener` for the first
  line's indentation, one `Text`, and a `Closer` for the last newline, zero-width at end of
  input; otherwise delegates, and if nothing was emitted and nothing moved, reads whether
  the position is a **line head** from `Last()` — an `Indent`, a `Text` ending in a newline
  followed only by spaces or tabs, or a `Closer` ending in a newline — and emits a
  `Heading` or `ListItem`; immediately after a `ListItem`, a `Checkbox`
- `NodeType`: answers `code` where a region starts, answers for the three kinds,
  otherwise delegates
- `Done`: delegates
- `Heading.Level`: derived from the bytes

## Constraints
- **A region before the delegate, a marker after it.** The region is taken first because
  the indent parser would read its indentation as list depth, and only after the root,
  which seeds the indent parser's levels. Its group is in `LangMarkdown` with
  `Owner: "markdown"`, so the bracket parser never opens it and the context still pairs it
- **It has to be the parse that takes a region**: a fence line inside one opens a fence
  that pairs with a real fence further down, damage a later pass could not undo
- **A line-head marker is checked after delegating.** Sound only because no line-head marker shares a
  first byte with a bracket opener — `#`, `-`, `[` open nothing, and neither fence's
  pattern matches at any of them. Links are kept out of the table for exactly this reason; a
  test over the table guards it
- **No post-pass, no `Replace`.** A heading or list item is a line-head marker like
  `Indent`, holding only its bytes. Extents are a consumer's derivation
- **Line-headness is read from the array**, never kept as state — the live text run
  is what makes that possible
- **Emphasis and strike are restricted with escape hatches, never code-mode groups**, so
  that only their hatches are recognized inside them; each names the code group by its
  pattern and so admits every run
- **Code hides everything inside it structurally**: the bracket parser takes the loop,
  so this parser is never offered a position there
- **A list item or a heading ends an inline group**: the code, emphasis and strike groups
  set `BoundBefore` to `blockHead`, the two markers after any spaces or tabs, built from
  the constants `headingRe` and `listRe` are built from, so the heads that bound are the
  heads this parser reads. A span never holds one; the marker left open is demoted and
  listed. A fence does hold them, exempt as it is from the blank-line bound, and the tilde
  group, only ever a fence, does not set the field. A continuation line begins with neither
  marker and bounds nothing. Numbered items, other bullets and block quotes are not read
  as line heads and do not bound
- **A tilde fence is a group of its own, at a line head**: tildes make no span, so a run of
  them mid-line is prose about fences; `LineHead` keeps its opener and closer at a line
  head, and it is matched before the strike group, whose `~~` otherwise opened on a fence's
  first two tildes. A longer run inside ends it, as it does a backtick fence
- **The fence and the code span are one group**: a pattern opener of one or more
  backticks, `CloseIsOpen`, `RejectLongerCloses` — CommonMark's run-of-N rule in one entry,
  with a longer run inside rejected rather than content, by decision.
- **Emphasis is a run of asterisks that nests by flanking**: `AfterOpen` and `BeforeClose`
  non-whitespace, naming itself in its hatches, so a bold title with bold inside reads whole. Two groups, for three backticks and one, read a two-run as
  an empty span and flipped every later backtick from open to close, losing most of a
  file with nothing unread

## Collaborators
- IndentParser: the delegate, and through it BracketParser
- ParserState: `Last`, `Emit`, `At`
- Heading, ListItem, Checkbox: the kinds it emits

## Sequences
- seq-markdown.md
