# Test Design: the markdown base
**Source:** crc-MarkdownParser.md

## Test: the fixture round-trips and its structure is recognized
**Purpose:** R226, R298, R228, R229, R230 — a committed sample shaped like the trajectory files, read by count
**Input:** `testdata/trajectory-sample.md`: headings at three levels, a status block with nested checkbox items, a struck bold head, a marker span, a fenced example containing `- [ ]`, and a code span containing `**`
**Expected:** `render == src`; the headings' levels are `1, 2, 3`; the `ListItem` and `Checkbox` counts match the hand count; `Heading` nodes appear only where `Last()` was an `Indent` or a newline-ended `Text`
**Refs:** crc-MarkdownParser.md, seq-markdown.md#1.3
**Code:** sdom/schema/markdown_test.go
**Alarm:** 1
**Fire alarm:** make `lineHead` return true for any node, so `- ` and `## ` are recognized anywhere. Red: `a - b` mid-line yields a `ListItem` and the counts overshoot.
**Inject:** sdom/schema/markdown.go:lineHead
**Pulled:** 2026-09-03 — rang: `items 6 boxes 4, want 5 and 4` — the mid-line `a - b` became an item, only that test.

## Test: a checkbox is recognized only after a list item
**Purpose:** R230
**Input:** `- [x] done`, `- [ ] open`, and `see [x] in prose`
**Expected:** two `Checkbox` nodes; the third `[x]` is text
**Refs:** crc-MarkdownParser.md, seq-markdown.md#1.3.2
**Code:** sdom/schema/markdown_test.go
**Alarm:** 2
**Fire alarm:** in `head`, try the checkbox match at any line head as well as after a `ListItem`. Red: the fixture's line beginning `[x] not an item` becomes a `Checkbox`, and this test's fourth line too.
**Inject:** sdom/schema/markdown.go:MarkdownParser.head
**Pulled:** 2026-09-03 — rang: `boxes 5` in the fixture and `boxes 3 items 2` here — the `[x] not an item` lines both became checkboxes.

## Test: code hides structure
**Purpose:** R232 — structural, not a rule
**Input:** a fence containing `- [ ] inside` and `## not a heading`; a code span containing `**`
**Expected:** no `ListItem`, `Checkbox` or `Heading` inside the fence; no bold opener inside the span; the fence and span interiors are single `Text` nodes
**Refs:** crc-MarkdownParser.md, seq-markdown.md#1.4
**Code:** sdom/schema/markdown_test.go
**Alarm:** 3
**Fire alarm:** give the fence `AllowedInner: nil` (code mode) instead of the empty slice. Red: `**` inside the fence opens a group, and the fence interior is no longer one text node. The line-head markers stay hidden even then, since the wrapper is still not offered positions inside — which is why this test asserts the interior's node count, not only the markers.
**Inject:** sdom/schema/markdown.go:LangMarkdown
**Pulled:** 2026-09-12 — rang: this test alone — two bolds inside code, the interior no longer one text node. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: `TestCodeHidesStructure` alone — the code group in code mode recognized `**` inside a fence. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `bolds:2` inside code and `a code interior is not a single text node` twice, only `TestCodeHidesStructure`; the fence is now the one code group, and the injection is its `AllowedInner`. Previously 2026-09-03 — rang: `bolds:1` inside the fence and `a code interior is not a single text node`, and the fixture lost a heading to the fence's swallowed close — three tests.

## Test: no line-head marker shares a first byte with an opener
**Purpose:** R231 — the rule that makes delegate-then-check sound
**Input:** every `Open` string in `LangMarkdown`, and its `OpenRegex`
**Expected:** none begins with `#`, `-` or `[`, and the pattern matches at none of them
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 4
**Fire alarm:** add a link group `{Open: ["["], Close: ["]"]}` to the table. Red: this test, and the checkbox test — `[x]` opens a group before the wrapper sees it.
**Inject:** sdom/schema/markdown.go:LangMarkdown
**Pulled:** 2026-09-12 — rang: this test (`opener "[" shares a first byte with a line-head marker`), the checkbox test, the fixture and NodeType tests, and every carve and part-line test downstream. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: six carve tests and the markdown ones — a `[` group claims every checkbox. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: four tests — this one (`opener "[" shares a first byte`), both checkbox counts at zero, and NodeType. Previously 2026-09-03 — rang in four tests: this one (`opener "[" shares a first byte`), both checkbox counts at zero, and NodeType seeing two markers where three were.

## Test: NodeType agrees with Parse
**Purpose:** R396
**Input:** the fixture, asking `NodeType` at every position a marker was emitted and at a text position; and a document with an indented code region, asked where the region starts
**Expected:** `heading`, `list`, `checkbox` where those were emitted; `code` where a region starts; `ok == false` at plain text; bracket kinds pass through
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 5
**Fire alarm:** make `NodeType` delegate only. Red: `ok == false` at a heading position.
**Inject:** sdom/schema/markdown.go:MarkdownParser.NodeType
**Pulled:** 2026-09-03 — rang: `NodeType at 0 = "", want "heading"` and the two other markers, only that test.

## Test: the escape hatches pair
**Purpose:** R298 — found by injecting past the alarm list, not by design
**Input:** a part line: strike around bold, then a marker span holding two code spans
**Expected:** one paired `~~`, two paired `**`, two paired `` ` ``
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 6
**Fire alarm:** remove the code group's pattern from bold's `AllowedInner`. Red: the code spans inside the marker span are text, so `` ` `` pairs zero times. The fixture test stayed green under this injection on 2026-09-03 because it counts line-head markers, not what pairs inside a span.
**Inject:** sdom/schema/markdown.go:LangMarkdown
**Pulled:** 2026-09-12 — rang: this test alone, the backtick paired zero times. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: `TestTheEscapeHatchesPair` alone, with the code group gone from emphasis's hatches. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `"`": 0 paired groups, want 2`, only this test. Previously 2026-09-03 — rang: `` "`": 0 paired groups, want 2 ``, only this test; pulled by hand on the uncommitted test with a targeted reverse edit.

## Test: backtick runs
**Purpose:** R298 — the one code group reads CommonMark's runs, and entry-like lines after them survive
**Input:** `testdata/backtick-runs.md`: a two-run span holding one backtick followed by a list item; a four-run fence enclosing a three-run fence followed by a list item; a two-run inside a three-run span; a span closing on the file's last byte
**Expected:** `render == src`; the `ListItem` count matches the hand count; every code opener pairs with a closer of the same length
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 8
**Fire alarm:** restore the two literal groups, three backticks and one, in place of the pattern group. Red: the list-item count falls, since the two-run flips parity and the items after it land inside spans.
**Inject:** sdom/schema/markdown.go:LangMarkdown
**Pulled:** 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (items 5 want 4, code openers 6 want 4), the hatch, emphasis and never-closed tests, and the carve and pending reader tests. Previously 2026-09-07 — re-pulled after the demotion flags rewrote the site; rang: this one, the hatch test, the emphasis test, both demotion tests, and the carve, done and pending reader tests, with the two literal groups restored. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: four tests across both packages with the two literal groups restored — this one, the hatch test, the emphasis test and the carve's closes-nothing test. Previously 2026-09-05 — rang: `items 3, want 4` and `code openers 10, want 4` — every backtick became its own opener — only `TestBacktickRuns`.

## Test: emphasis nests and a longer run is rejected
**Purpose:** R312 — the two decisions of 2026-09-05 at the table
**Input:** a heading `## 5. **A **b** c**. s`; a line holding a two-run span with a three-run inside
**Expected:** the first opener's `InnerText` is the whole title `A **b** c`; the three-run is the one unpaired closer
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 9
**Fire alarm:** clear emphasis's `BeforeClose`. Red: the inner `**` before `b` closes the outer bold and the title reads `A `.
**Inject:** sdom/schema/markdown.go:LangMarkdown
**Pulled:** 2026-09-12 — rang: this test (outer bold reads `A `) and the pending title-with-emphasis test. Previously 2026-09-05 — rang: this test and the pending title test — without `BeforeClose` the inner `**` closed the outer bold.

## Test: a rejected run inside emphasis leaves the emphasis paired
**Purpose:** R355 — the index ends a span where R309 did, so the emphasis around it closes
**Input:** a line with an asterisk, a two-backtick span meeting a three-backtick run, and a closing asterisk
**Expected:** the emphasis opener has a closer; the three-backtick run is the one unpaired closer
**Refs:** crc-BracketContext.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 10
**Fire alarm:** the same injection as the context's rejected-run test: drop the rejected-run branch from `rebuild`. Red: the emphasis is unclosed, with two unpaired closers.
**Inject:** sdom/context.go:BracketContext.rebuild
**Pulled:** 2026-09-25 — rang: `the emphasis is unclosed; unpaired 2, unclosed 2` and `2 unpaired closers, want the three-run alone`.

## Test: an opener never closed is text
**Purpose:** R352 — the three groups demote, so the entries after a lone backtick, a three-run in prose, an asterisk in a glob and an unclosed bold survive; and every demotion is listed
**Input:** `testdata/unclosed-runs.md`: a five-run quoted in prose before list items; a bare `specs/*.md` before a blank line — its own paragraph, since an asterisk two lines on would close it, as CommonMark would; a `"**/*.md"` opening two emphasis runs that neither close, before a heading; a bold opener before a blank line and a heading; a code span holding an asterisk, which closes; a fence holding a blank line; a two-run span holding a three-run, with a trailing two-run; a lone backtick before a blank line and a heading, then a lone backtick on the last line — the first must not pair with the second across the blank
**Expected:** `render == src`; the `Heading` and `ListItem` counts match the hand count; `Unclosed` holds only the span the three-run ended; `Unpaired` holds the three-run alone; `Demoted` holds the eight hand-counted markers in document order and each maps to its line; the fence pairs; the span around the asterisk pairs
**Refs:** crc-MarkdownParser.md, crc-BracketContext.md
**Code:** sdom/schema/markdown_test.go
**Fire alarm:** clear the code group's three demotion flags together, since the bound needs the flag. Red: the heading count falls and `Unclosed` lists the five-run.
**Inject:** sdom/schema/markdown.go:LangMarkdown
**Pulled:** 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (headings 1 items 1, want 5 and 5; demoted 0, want 8), the depth test, and the carve, done and pending reader tests. Previously 2026-09-07 — rang: this test, the depth test, and the carve, done and pending reader tests.
**Alarm:** 7

## Test: a heading inside a demoted span reads at its depth
**Purpose:** R346 — the indent parser and the wrapper need no rewind, since neither was offered a position inside the group
**Input:** a nested item holding a lone backtick, then an outer item and a heading, four lines
**Expected:** three `ListItem`s, one `Heading`, three `Indent`s — the document's opening one, the step in, the step out — and one demotion
**Refs:** crc-MarkdownParser.md, crc-IndentParser.md
**Code:** sdom/schema/markdown_test.go

## Test: an indented code region is one group
**Purpose:** R393, R397, R398, R399 — four spaces or a tab after a blank line, outside a list, is a region emitted whole, and nothing inside it is recognized
**Input:** a paragraph, a blank line, a region of two indented runs with a blank line between, holding a backtick span, a bold run, a link and a `- [ ]` line; a paragraph with four spaces and a tab mid-line; a top-level item, a blank line, a four-space continuation; a nested item, a blank line, a six-space continuation; a tab-indented region; separately, a two-line region at byte 0, and a region at end of input with no final newline, and a paragraph line with a four-space line straight under it
**Expected:** `render == src` for each; each region is an `Opener` holding its first line's indentation, one `Text` and a `Closer` holding `"\n"`, or `""` at end of input; the context pairs each and `Enclosing` of the text is the region's opener, of group kind `code`; nothing inside the regions is an opener, a `ListItem` or a `Checkbox`; the mid-line spaces, both continuations and the indented line under a paragraph line open nothing, and the continuations keep their `Indent`
**Refs:** crc-MarkdownParser.md, seq-markdown.md, crc-BracketContext.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 11
**Fire alarm:** drop the list check from the region rule, so the last non-blank line before need only be followed by a blank one. Red: the top-level continuation is read as a region.
**Inject:** sdom/schema/markdown.go:regionStarts
@alarm-hash: 3ad84a1d511e7266
**Pulled:** 2026-12-04 — rang: dropping the list check, the top-level continuation became a region; `TestAnIndentedCodeRegionIsOneGroup` failed on the region list and on "continuation" losing its `Indent`, and the NodeType region case reported `code` at the continuation. Pulled by hand on the uncommitted site with a file backup, restored and compared clean.

## Test: a heading or list item straight after a region is still a line head
**Purpose:** R395 — the region's closer ends a line, so a marker on the next line is recognized
**Input:** a region followed directly by `## Heading`; one followed by `- [ ] item`; a region at byte 0 followed by `- item`
**Expected:** a `Heading`, a `ListItem` with its `Checkbox`, and a `ListItem`, each straight after the region's `Closer`
**Refs:** crc-MarkdownParser.md, seq-markdown.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 12
**Fire alarm:** drop the `Closer` case from `lineHead`. Red: all three lines are text, with no marker after the closer.
**Inject:** sdom/schema/markdown.go:lineHead
@alarm-hash: 87bab1560285b641
**Pulled:** 2026-12-04 — rang: with the `Closer` case gone from `lineHead`, all three sources had no marker after the region's closer, only this test. Pulled by hand on the uncommitted site with a file backup, restored and compared clean.

## Test: a fence line inside a region opens nothing
**Purpose:** R394, R400 — the region is taken before the delegate, so a fence line inside it cannot pair with a real fence further down
**Input:** a paragraph, a blank line, a region whose first line is three backticks and `sh`, a paragraph with a link, a heading, then a real fenced block and a closing paragraph
**Expected:** the region pairs; the heading is a `Heading`; the real fence's opener and closer pair with each other; the closing paragraph is not code
**Refs:** crc-MarkdownParser.md, seq-markdown.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 13
**Fire alarm:** take the region after delegating instead of before. Red: the indent parser takes the indentation, the fence line opens a fence that pairs with the real one, and the heading is lost.
**Inject:** sdom/schema/markdown.go:MarkdownParser.Parse
@alarm-hash: 1dbd5cd61b130c92
**Pulled:** 2026-12-04 — rang: taking the region after delegating, no region formed, the heading was lost, and the real fence did not pair with itself, only this test. Pulled by hand on the uncommitted site with a file backup, restored and compared clean.
