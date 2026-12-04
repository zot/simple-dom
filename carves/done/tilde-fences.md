# Carve: tilde fences

`LangMarkdown` has no tilde fence. A fence of tildes holds its body as raw as a fence of
backticks does in CommonMark, but here its body is read as markdown: a `- [ ]` line in one is
a `ListItem` and a `Checkbox`, a `## ` line a `Heading`, a link a link. A three-tilde fence
usually hides its body anyway, by accident: the strike group opens on its first two tildes
and closes on the fence below. Nothing else about such a fence is right, and four tildes
undo even that.

**Provenance.** mini-spec's reply to `sdom-indented-code` on 2026-12-04 noticed it, after
upgrading to `v1.2.0`, and did not file it. Bill asked for this carve the same day.

**Measured against the code, 2026-12-04.** A scratch test parsed ten sources with today's
table and with two candidate groups, each placed before the strike group:

| Source | today | column 0 | line head |
|---|---|---|---|
| a `~~~` fence holding a heading and a `- [ ]` line | hidden, as a strike | hidden | hidden |
| the same with `~~~~` | heading, item and checkbox read | hidden | hidden |
| a `~~~` fence with a blank line inside | the strike demotes at the blank line; the rest is read | hidden | hidden |
| a `~~~sh` fence, an info string | hidden, as a strike | hidden | hidden |
| a `~~~` run mid-line inside a body | the heading after it is read | hidden | hidden |
| a `~~~` fence indented in a list item | hidden, as a strike | not a fence; hidden, as a strike | hidden |
| a prose mention, `(` three backticks `or ~~~)` | text | text | text |
| `~~**Item 1**~~` at a line's start | strike | strike | strike |
| a `~~~~` line closing a `~~~` fence | heading after it read | fence unclosed, body hidden | fence unclosed, body hidden |
| `~~~` never closed | demoted | demoted | demoted |

The candidates share `OpenRegex: ~{3,}`, `CloseIsOpen`, `RejectLongerCloses`,
`DemoteUnclosed`, `BlankLineBound`, `LineHeadUnbound`, a raw body and kind `code`, the
backtick group's shape. **Column 0** adds `BeforeOpen: \n` and `BeforeClose: \n`, with no new
field. **Line head** is a new `BracketGroup` field, spiked in a throwaway worktree, that lets
the opener and the closer match only with spaces or tabs alone before them on their line;
`bounded` already reads that condition for `LineHeadUnbound` (R353).

- Over every markdown file in this repository, mini-spec and ark, tracked and ignored (1,499
  files), there is no tilde fence. Every file round-trips under both candidates, and the
  count of headings, items, checkboxes and bold runs is the same as today's under both.
- Those files hold 8 runs of three or more tildes mid-line, every one a prose mention of
  fences such as ark's R1322. A tilde group that could open mid-line would take the rest of
  each line, so **line-start is required**: the backtick group never needed it, since
  backticks also make inline code spans and tildes make none.
- They hold 26 strikes at a line's start, all `~~` before a non-tilde, which `~{3,}` does
  not touch.
- `BeforeOpenSkipsSpace` cannot give indentation: it skips newlines too, so it reads the end
  of the line above.

## Status

- [x] ~~**Item 1 — tilde fences in `LangMarkdown`.**~~ **LANDED (2026-12-04 — `#48`.)**
- [x] ~~**Item 2 — mini-spec is told.**~~ **SENT (mini-spec, 2026-12-04.)**

## Decisions

**DECIDED (Bill, 2026-12-04): a fence opens and closes at a line head, through a new
`BracketGroup` field.** The opener and the closer match only with spaces or tabs alone before
them on their line, so a fence indented in a list item is a fence. Column 0 alone, with
`BeforeOpen` and `BeforeClose`, would need no field but leaves that fence a strike, hidden
only until its body holds a blank line. A region emitted by `MarkdownParser`, as indented
code is, would repeat in the markdown layer what restricted mode already does.

**DECIDED (Bill, 2026-12-04): a longer closer ends the fence as the backtick fence's does.**
CommonMark closes a fence on a closing run at least as long as the opener; here
`RejectLongerCloses` ends the group at a longer run and reports it unclosed, the backtick
fence's rule by decision (R393), so the two fences agree.

<a id="1"></a>

## Item 1

**Item 1** — in `sdom`, the line-head field; in `sdom/schema`, a group for fences of three
or more tildes that sets it, placed before the strike group, kind `code`, its body raw.
[specs/markdown.md](../../specs/markdown.md) gains the fence beside the backtick one, R393's list of groups is retired
for one that includes it, and the strike group's comment stops being the reason a `~~~`
fence works.

Tests: the ten sources above, each with its body hidden and the round trip exact; the prose
mention and the line-start strike unchanged; a tilde fence holding a backtick fence, and a
backtick fence holding a tilde one, each read as one group.

The field's one use is here, and R121's field test requires a shipped table to set it,
which this one does. `bounded` already reads the same condition for `LineHeadUnbound`
(R353), so the two share one test of a line head. The field's name, and whether it governs
the closer separately from the opener, are the spec's to settle; the spike governed both.

<a id="2"></a>

## Item 2

**Item 2** — once Item 1 is tagged, answer mini-spec's note: a tilde fence is a code group,
so its checks need no change. Say plainly that Item 1 adds a `BracketGroup` field:
mini-spec's `GroupDef` converts straight to `BracketGroup` and needs the same field, and its
build through `~/work/go.work` breaks from the moment the field lands here until it has it.
