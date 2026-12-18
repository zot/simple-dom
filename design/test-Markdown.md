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
@alarm-hash: 87bab1560285b641
**Pulled:** 2026-12-04 — Red, as briefed. Making `lineHead` return true failed `TestTheFixtureRoundTripsAndIsRecognized` with `items 6 boxes 4, want 5 and 4`: a mid-line `- ` became a list item. Restored; `cmp` clean. *Earlier —* 2026-09-03 — rang: `items 6 boxes 4, want 5 and 4` — the mid-line `a - b` became an item, only that test.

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
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestCodeHidesStructure
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The backtick group given `AllowedInner: nil`: TestCodeHidesStructure failed, `structure recognized inside code: {headings:0 items:0 boxes:0 bolds:2 levels:[]}` and `a code interior is not a single text node` twice. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, as briefed. Giving the backtick group `AllowedInner: nil` failed `TestCodeHidesStructure` (`bolds:2` inside code, and `a code interior is not a single text node` twice) and `TestATildeFenceHidesItsBody`'s case of a tilde fence inside a backtick fence, whose fence was no longer opener, one text, closer. Restored; `cmp` clean. *Earlier —* 2026-09-12 — rang: this test alone — two bolds inside code, the interior no longer one text node. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: `TestCodeHidesStructure` alone — the code group in code mode recognized `**` inside a fence. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `bolds:2` inside code and `a code interior is not a single text node` twice, only `TestCodeHidesStructure`; the fence is now the one code group, and the injection is its `AllowedInner`. Previously 2026-09-03 — rang: `bolds:1` inside the fence and `a code interior is not a single text node`, and the fixture lost a heading to the fence's swallowed close — three tests.

## Test: no line-head marker shares a first byte with an opener
**Purpose:** R405 — the rule that makes delegate-then-check sound
**Input:** every `Open` string in `LangMarkdown`, and its `OpenRegex`
**Expected:** none begins with `#`, `-` or `[`, and the pattern matches at none of them
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 4
**Fire alarm:** add a link group `{Open: ["["], Close: ["]"]}` to the table. Red: this test, and the checkbox test — `[x]` opens a group before the wrapper sees it.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestNoLineHeadMarkerSharesAFirstByteWithAnOpener
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. A `{Open: ["["], Close: "]"}` group added after strike: TestNoLineHeadMarkerSharesAFirstByteWithAnOpener failed, `opener "[" shares a first byte with a line-head marker`. Only the named test was run; the checkbox test was not. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, as briefed. Adding a `[` group failed this test (`opener "[" shares a first byte with a line-head marker`), the checkbox test (`boxes 0 items 2`), the fixture (`boxes 0`), NodeType (two markers where three were) and `TestALineHeadStraightAfterARegion` (the checkbox after a region's closer lost). Restored; `cmp` clean. *Earlier —* 2026-09-12 — rang: this test (`opener "[" shares a first byte with a line-head marker`), the checkbox test, the fixture and NodeType tests, and every carve and part-line test downstream. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: six carve tests and the markdown ones — a `[` group claims every checkbox. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: four tests — this one (`opener "[" shares a first byte`), both checkbox counts at zero, and NodeType. Previously 2026-09-03 — rang in four tests: this one (`opener "[" shares a first byte`), both checkbox counts at zero, and NodeType seeing two markers where three were.

## Test: NodeType agrees with Parse
**Purpose:** R396
**Input:** the fixture, asking `NodeType` at every position a marker was emitted and at a text position; and a document with an indented code region, asked where the region starts
**Expected:** `heading`, `list`, `checkbox` where those were emitted; `code` where a region starts; `ok == false` at plain text; bracket kinds pass through
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 5
**Fire alarm:** make `NodeType` delegate only. Red: `ok == false` at a heading position.
**Inject:** sdom/schema/markdown.go:MarkdownParser.NodeType
@alarm-hash: 825bcfc33da8fb6e
**Pulled:** 2026-12-04 — Red, as briefed. Making `NodeType` delegate only failed `TestNodeTypeAgreesWithParse` at a heading, a list item and a checkbox: `NodeType at 0 = "", want "heading"`, and likewise at 5 and 7. Restored; `cmp` clean. *Earlier —* 2026-09-03 — rang: `NodeType at 0 = "", want "heading"` and the two other markers, only that test.

## Test: the escape hatches pair
**Purpose:** R298 — found by injecting past the alarm list, not by design
**Input:** a part line: strike around bold, then a marker span holding two code spans
**Expected:** one paired `~~`, two paired `**`, two paired `` ` ``
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 6
**Fire alarm:** remove the code group's pattern from bold's `AllowedInner`. Red: the code spans inside the marker span are text, so `` ` `` pairs zero times. The fixture test stayed green under this injection on 2026-09-03 because it counts line-head markers, not what pairs inside a span.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestTheEscapeHatchesPair
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. `codeRun` removed from the emphasis group's `AllowedInner`: TestTheEscapeHatchesPair failed, the single backtick reading `0 paired groups, want 2`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, as briefed. Removing the code group's pattern from bold's `AllowedInner` failed `TestTheEscapeHatchesPair` (the backtick paired zero times) and `TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired`. Restored; `cmp` clean. *Earlier —* 2026-09-12 — rang: this test alone, the backtick paired zero times. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: `TestTheEscapeHatchesPair` alone, with the code group gone from emphasis's hatches. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `"`": 0 paired groups, want 2`, only this test. Previously 2026-09-03 — rang: `` "`": 0 paired groups, want 2 ``, only this test; pulled by hand on the uncommitted test with a targeted reverse edit.

## Test: backtick runs
**Purpose:** R298 — the backtick group reads CommonMark's runs, and entry-like lines after them survive
**Input:** `testdata/backtick-runs.md`: a two-run span holding one backtick followed by a list item; a four-run fence enclosing a three-run fence followed by a list item; a two-run inside a three-run span; a span closing on the file's last byte
**Expected:** `render == src`; the `ListItem` count matches the hand count; every code opener pairs with a closer of the same length
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 8
**Fire alarm:** restore the two literal groups, three backticks and one, in place of the pattern group. Red: the list-item count rises and the code openers double, since every backtick run becomes an opener of its own literal group; the hatch, emphasis and never-closed tests ring too.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestBacktickRuns
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The pattern group replaced by two literal groups, three backticks and one, each keeping the demotion flags, `BoundBefore`, the empty `AllowedInner` and the code kind: TestBacktickRuns failed, `items 5, want 4` and `code openers 6, want 4`. Only the named test was run; the hatch, emphasis and never-closed tests were not. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Restoring the two literal groups failed this test (`items 5, want 4`; `code openers 6, want 4`), the hatch, emphasis, rejected-run and never-closed tests. The item count rises, as it has since 2026-09-12; the brief said it fell, and now says it rises. *Earlier —* 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (items 5 want 4, code openers 6 want 4), the hatch, emphasis and never-closed tests, and the carve and pending reader tests. Previously 2026-09-07 — re-pulled after the demotion flags rewrote the site; rang: this one, the hatch test, the emphasis test, both demotion tests, and the carve, done and pending reader tests, with the two literal groups restored. Previously 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: four tests across both packages with the two literal groups restored — this one, the hatch test, the emphasis test and the carve's closes-nothing test. Previously 2026-09-05 — rang: `items 3, want 4` and `code openers 10, want 4` — every backtick became its own opener — only `TestBacktickRuns`.

## Test: emphasis nests and a longer run is rejected
**Purpose:** R312 — the two decisions of 2026-09-05 at the table
**Input:** a heading `## 5. **A **b** c**. s`; a line holding a two-run span with a three-run inside
**Expected:** the first opener's `InnerText` is the whole title `A **b** c`; the three-run is the one unpaired closer
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 9
**Fire alarm:** clear emphasis's `BeforeClose`. Red: the inner `**` before `b` closes the outer bold and the title reads `A `.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestEmphasisNestsAndALongerRunIsRejected
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. Emphasis's `BeforeClose` removed: TestEmphasisNestsAndALongerRunIsRejected failed, `outer bold reads "A ", want the whole title`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, as briefed. Clearing emphasis's `BeforeClose` failed `TestEmphasisNestsAndALongerRunIsRejected` (`outer bold reads "A "`) and the field test, `BeforeClose is exercised by no shipped table`, emphasis being its only user. Restored; `cmp` clean. *Earlier —* 2026-09-12 — rang: this test (outer bold reads `A `) and the pending title-with-emphasis test. Previously 2026-09-05 — rang: this test and the pending title test — without `BeforeClose` the inner `**` closed the outer bold.

## Test: a rejected run inside emphasis leaves the emphasis paired
**Purpose:** R355 — the index ends a span where R309 did, so the emphasis around it closes
**Input:** a line with an asterisk, a two-backtick span meeting a three-backtick run, and a closing asterisk
**Expected:** the emphasis opener has a closer; the three-backtick run is the one unpaired closer
**Refs:** crc-BracketContext.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 10
**Fire alarm:** the same injection as the context's rejected-run test: drop the rejected-run branch from `rebuild`. Red: the emphasis is unclosed, with two unpaired closers.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestIndexAgreesWithTheIndependentDerivation, TestARejectedRunEndsItsGroupInTheIndex, TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: deleting the rejected-run branch in `rebuild` failed `TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired`, `TestARejectedRunEndsItsGroupInTheIndex`, `TestIndexAgreesWithTheIndependentDerivation`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Dropping the rejected-run branch from `rebuild` failed `TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired`: `the emphasis is unclosed; unpaired 2, unclosed 2` and `2 unpaired closers`. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — rang: `the emphasis is unclosed; unpaired 2, unclosed 2` and `2 unpaired closers, want the three-run alone`.

## Test: an opener never closed is text
**Purpose:** R403 — the groups demote, so the entries after a lone backtick, a three-run in prose, an asterisk in a glob and an unclosed bold survive; and every demotion is listed
**Input:** `testdata/unclosed-runs.md`: a five-run quoted in prose before list items; a bare `specs/*.md` before a blank line — its own paragraph, since an asterisk two lines on would close it, as CommonMark would; a `"**/*.md"` opening two emphasis runs that neither close, before a heading; a bold opener before a blank line and a heading; a code span holding an asterisk, which closes; a fence holding a blank line; a two-run span holding a three-run, with a trailing two-run; a lone backtick before a blank line and a heading, then a lone backtick on the last line — the first must not pair with the second across the blank
**Expected:** `render == src`; the `Heading` and `ListItem` counts match the hand count; `Unclosed` holds only the span the three-run ended; `Unpaired` holds the three-run alone; `Demoted` holds the eight hand-counted markers in document order and each maps to its line; the fence pairs; the span around the asterisk pairs
**Refs:** crc-MarkdownParser.md, crc-BracketContext.md
**Code:** sdom/schema/markdown_test.go
**Fire alarm:** clear the code group's four bound fields together, `DemoteUnclosed`, `BlankLineBound`, `LineHeadUnbound` and `BoundBefore`, since each bound needs the one before it and a table with `BoundBefore` and no `BlankLineBound` panics at construction before any assertion runs. Red: the heading count falls and nothing is demoted, since unclosed code spans swallow the rest of the fixture.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestAnOpenerNeverClosedIsText
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The code group's `DemoteUnclosed`, `BlankLineBound`, `LineHeadUnbound` and `BoundBefore` cleared together: TestAnOpenerNeverClosedIsText failed on its assertions with no panic, `headings 1 items 1, want 5 and 5`, `unpaired 0, want the three-run alone` and `demoted 0, want 8: []`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Clearing the backtick group's three demotion flags failed `TestAnOpenerNeverClosedIsText` (`headings 1 items 1, want 5 and 5`; `unpaired 0`; `demoted 0, want 8`), the depth test, and `TestATildeFenceHidesItsBody`'s prose-mention case. The brief's `Unclosed` line has not fired since 2026-09-12; its Red now says what does. *Earlier —* 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (headings 1 items 1, want 5 and 5; demoted 0, want 8), the depth test, and the carve, done and pending reader tests. Previously 2026-09-07 — rang: this test, the depth test, and the carve, done and pending reader tests.
**Alarm:** 7

## Test: lone asterisks in a list are decided once
**Purpose:** R455 — inside a list nothing bounds an emphasis group, so each lone `*` nests in the one before and fails; each is decided once, not once per group around it
**Input:** `# C`, a blank line, and 40 items `- x: *T handle`, parsed with `MarkdownParser` on a goroutine
**Expected:** the parse finishes within 250 ms (3 ms measured; reading every body again takes 2.8 s at 20 items and doubles per item); the source round-trips, with 40 `ListItem`s and 40 demoted `*`, and nothing unclosed
**Refs:** crc-MarkdownParser.md, crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/schema/markdown_test.go
**Alarm:** 15
**Fire alarm:** remove the memory lookup from `try`, so every opener reads its body. Red: the parse has not finished at 250 ms and the test fails on the deadline.
**Inject:** sdom/bracket_parser.go:BracketParser.try
@alarm-hash: f6f62d6ecf5bee45
**Pulled:** 2026-12-14 — rang, the lookup now in `try` after #55 moved it there. TestLoneAsterisksInAListAreDecidedOnce: 40 lone asterisks not parsed within 250 ms; also TestTheMemoryIsAChoicePointPerCandidate at 1.9s.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red. Turning the lookup in `open` into `if true`, so every opener reads its body, failed `TestLoneAsterisksInAListAreDecidedOnce` on its deadline: `40 lone asterisks in a list not parsed within 250 ms` (0.25 s). Injected in place, restored from a file copy, `cmp` clean. — and the site has since moved, so this is history rather than a record.*

## Test: a heading inside a demoted span reads at its depth
**Purpose:** R346 — the indent parser and the wrapper need no rewind, since neither was offered a position inside the group
**Input:** a nested item holding a lone backtick, then an outer item and a heading, four lines
**Expected:** three `ListItem`s, one `Heading`, three `Indent`s — the document's opening one, the step in, the step out — and one demotion
**Refs:** crc-MarkdownParser.md, crc-IndentParser.md
**Code:** sdom/schema/markdown_test.go

## Test: an indented code region is one group
**Purpose:** R402, R397, R398, R399 — four spaces or a tab after a blank line, outside a list, is a region emitted whole, and nothing inside it is recognized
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

## Test: a tilde fence hides its body
**Purpose:** R402, R403, R404 — a run of three or more tildes at a line head is a code group, raw, matched before strike
**Input:** fences of `~~~` and `~~~~` holding a heading and a `- [ ]` line; a `~~~` fence with a blank line inside; a `~~~sh` info string; a `~~~` run mid-line inside a body; a fence indented in a list item; a `~~~~` line inside a `~~~` fence; a `~~~` never closed; a tilde fence holding a backtick fence, and a backtick fence holding a tilde one; separately, a prose mention of `~~~` mid-line, and a strike at a line's start
**Expected:** `render == src` for each; every fence's body holds no heading, list item, checkbox or bold, and its opener is a tilde run of group kind `code`; the longer run inside is rejected and the fence reported unclosed; the unclosed fence is demoted and its heading read; the nested fences are one group each, the inner fence its text; the mention opens nothing and the strike is still a strike; the list item before the indented fence is still a list item
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Alarm:** 14
**Fire alarm:** place the tilde group after the strike group. Red: the strike opens on a fence's first two tildes, so the `~~~~` fence exposes its heading, item and checkbox, and the blank-line fence exposes everything after the blank line.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestATildeFenceHidesItsBody
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The tilde group moved after the strike group: TestATildeFenceHidesItsBody failed on three cases. `four: structure read inside the fence: {headings:1 items:1 boxes:1 bolds:0 levels:[2]}` and `four: no ~ fence`; `mid-line run in body` read a heading and no fence; `backtick fence inside: no ~ fence`. The `three` and `blank inside` cases, which reported on 2026-12-04, reported nothing this time. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, as briefed, and wider. Moving the tilde group after the strike group failed only `TestATildeFenceHidesItsBody`, in every case naming its source: `four` and `blank inside` read `{headings:1 items:1 boxes:1}`; `mid-line run in body` read the heading after the run; `three` read no heading but a bold, since strike admits emphasis — a fence that is a strike hides structure only by accident; and every case reported `no ~ fence`, the longer closer included. Restored; `cmp` clean.

## Test: a list item or a heading bounds an inline group
**Purpose:** R483, R485 — a marker left open above a list item or a heading is demoted there, so the item or heading is read, for strike, bold, italic and both code-span runs
**Input:** for each of `~~`, `**`, `*`, one backtick and two: a heading and three `R1`–`R3` entries, the first two each leaving the marker open; an item leaving it open with the would-be closer in the next item; an item leaving it open above an item indented by spaces and one by a tab; a paragraph leaving it open above a heading and closing it on the line after; an item leaving it open above an indented heading and closing it on the continuation line after. The heading cases need that closer: with none the opener is demoted at end of input and the heading read whether or not anything bounds. Then a bold and a strike both open above an item, and the two-entry source read for the paired group straight after each `ListItem`
**Expected:** `render == src`; every item and heading counted; the marker demoted on the hand-counted lines, the would-be closer too when it is a strike or a backtick run, which opens afresh; the nested pair demoted outer then inner; the labels straight after the two items are `R1:` and `R2:`
**Refs:** crc-MarkdownParser.md, crc-BracketGroup.md
**Code:** sdom/schema/markdown_test.go
**Tests:** TestAListItemOrAHeadingBoundsAnInlineGroup
**Alarm:** 16
**Fire alarm:** remove `BoundBefore` from the strike group alone. Red: `~~, the next item: items 2 headings 1, want 3 and 1`, and the `~~` cases only; then, restored, from the emphasis group alone, and from the code group alone, each ringing on its own markers.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestAListItemOrAHeadingBoundsAnInlineGroup
**Pulled:** 2026-12-18 — red, three injections, re-pulled after the test's heading cases changed; each restored before the next, TestAListItemOrAHeadingBoundsAnInlineGroup run alone each time. `BoundBefore` removed from the strike group alone: `~~, the next item: items 2 headings 1, want 3 and 1`, `closed in the next item`, `a heading: items 0 headings 0, want 0 and 1` and `an indented heading: items 1 headings 0, want 1 and 1`, each demoted on no line, and `labels straight after a list item ["R1:"], want R1: and R2:`; no other marker reported. From the emphasis group alone: `closed in the next item`, `a heading` and `an indented heading` for the two-asterisk and one-asterisk markers; `the next item` reported for neither, and no other marker reported. From the code group alone: all four of those cases for the one-backtick and two-backtick markers; no other marker reported. Restored from a file copy each time; `cmp` clean. *Earlier —* 2026-12-18 — red, three injections, each restored before the next, TestAListItemOrAHeadingBoundsAnInlineGroup run alone each time. `BoundBefore` removed from the strike group alone: `~~, the next item: items 2 headings 1, want 3 and 1`, `~~, closed in the next item: items 2 headings 0, want 3 and 0`, their demotion lines empty, and `labels straight after a list item ["R1:"], want R1: and R2:`; no other marker reported. From the emphasis group alone: the `closed in the next item` case for the two-asterisk and one-asterisk markers (`items 2 headings 0, want 3 and 0`, demoted on no line, want line 1); the `the next item` case did not report for either, and no other marker reported. From the code group alone: `the next item` and `closed in the next item` for the one-backtick and two-backtick markers, items 2 where 3 were wanted and demoted on no line; no other marker reported. Restored from a file copy each time; `cmp` clean.

## Test: a heading bounds as a list item does
**Purpose:** R483 — the bound names both markers
**Input:** the heading cases of the test above, each with the marker again after the heading, so that without the bound the group pairs across the heading and takes it
**Expected:** the heading is read and the marker above it demoted
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Tests:** TestAListItemOrAHeadingBoundsAnInlineGroup
**Alarm:** 17
**Fire alarm:** drop the heading marker from `blockHead`, leaving the list marker. Red: `a heading: items 0 headings 0, want 0 and 1` and `an indented heading: items 1 headings 0, want 1 and 1` for every marker, nothing demoted where line 1 was wanted, and the list cases stay green.
**Inject:** sdom/schema/markdown.go:blockHead
@alarm-hash: 129b079a197d3fff
@alarm-red: TestAListItemOrAHeadingBoundsAnInlineGroup
**Pulled:** 2026-12-18 — red. `headingMark` dropped from `blockHead`, the list marker left: TestAListItemOrAHeadingBoundsAnInlineGroup failed on the two heading cases for all five markers, `a heading: items 0 headings 0, want 0 and 1` and `an indented heading: items 1 headings 0, want 1 and 1`, each demoted on no line where line 1 was wanted (lines 1 and 3 for strike and the two backtick runs); no list case reported. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: a wrapped span is not bounded
**Purpose:** R484 — a continuation line begins with neither marker, so a span wrapped across it stays one group, whatever the line holds further on
**Input:** for each of the five markers: an item whose span wraps onto an indented continuation line; one whose lines hold ` - ` and ` # ` mid-line; a paragraph whose span crosses lines beginning `-c`, `#d` and seven hashes
**Expected:** one paired group of the marker, nothing demoted, the items counted
**Refs:** crc-MarkdownParser.md
**Code:** sdom/schema/markdown_test.go
**Tests:** TestAWrappedSpanIsNotBounded
**Alarm:** 18
**Fire alarm:** make `blockHead` match any line: replace its marker alternation with an empty group. Red: `0 paired, 1 demoted` for every wrapped source.
**Inject:** sdom/schema/markdown.go:blockHead
@alarm-hash: 129b079a197d3fff
@alarm-red: TestAWrappedSpanIsNotBounded
**Pulled:** 2026-12-18 — red. `blockHead` made `[ \t]*(?:)`, an empty group in place of the marker alternation: TestAWrappedSpanIsNotBounded failed on all fifteen wrapped sources, three per marker, each `0 paired`, with 2 demoted for strike and the two backtick runs and 1 demoted for the asterisk runs, `want one group, nothing demoted`. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: a fence holds list items and headings
**Purpose:** R482, R483 — a fence is exempt from the bound, in backticks and tildes, at a line head and indented under an item
**Input:** an item, a fence holding an item with an open bold, a heading, a blank line and another item, then an item after it; the fence in backticks and in tildes, at column 0 and indented two spaces
**Expected:** two items, no heading, nothing demoted, nothing unclosed
**Refs:** crc-MarkdownParser.md, crc-BracketParser.md
**Code:** sdom/schema/markdown_test.go
**Tests:** TestAFenceHoldsListItemsAndHeadings
**Alarm:** 19
**Fire alarm:** test the `BoundBefore` pattern for an unbounded instance too: in `atBound`, return `lineBeginsAt` before the switch. Red: the backtick fence cases count more than two items, a heading and a demoted run; the tilde cases stay green, that group setting no pattern.
**Inject:** sdom/bracket_parser.go:atBound
@alarm-hash: d8d72e16c1e349dc
@alarm-red: TestAFenceHoldsListItemsAndHeadings
**Pulled:** 2026-12-18 — red. In `atBound`, `lineBeginsAt` returned true before the switch: TestAFenceHoldsListItemsAndHeadings failed on the two backtick fence sources, at column 0 and indented, each `items 4 headings 1, want 2 and 0` and `3 demoted, 0 unclosed, want the fence paired`; the two tilde sources reported nothing. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: no line head hides in an inline group, over the corpus
**Purpose:** R2, R483 — over the project's own markdown and the bound fixture the parse renders back byte for byte, and every list-item and heading marker at a line head outside a code group is a node
**Input:** every markdown file at the root and in `specs/`, `design/`, `carves/`, `carves/done/`, `docs/` and `sdom/schema/testdata/`; the line heads found in the text by pattern, independently of the parse; the code groups read from the context
**Expected:** `render == src` for each; no line head unread; at least 1000 line heads checked
**Refs:** crc-MarkdownParser.md, test-roundtrip.md
**Code:** sdom/schema/markdown_test.go
**Tests:** TestNoLineHeadHidesInAnInlineGroupOverTheCorpus
**Alarm:** 20
**Fire alarm:** remove `BoundBefore` from all three groups. Red: `testdata/line-head-bounds.md` is reported, once for each line head an open marker above it swallows, as a line head read as neither node; the project's own documents report none, which is the census result and why the fixture is in the corpus.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestNoLineHeadHidesInAnInlineGroupOverTheCorpus
**Pulled:** 2026-12-18 — red. `BoundBefore` removed from the code, emphasis and strike groups: TestNoLineHeadHidesInAnInlineGroupOverTheCorpus failed on `testdata/line-head-bounds.md` alone, lines 7, 12, 16, 28, 32 and 35, each `a line head read as neither a list item nor a heading`; no other file was reported. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: the bound fixture reads every line head
**Purpose:** R483, R484, R485 — the fixture by hand count
**Input:** `testdata/line-head-bounds.md`: entries leaving a strike, a bold, an italic and both code-span runs open above the next item; an item above an indented item; two groups open at once; a paragraph left open above a heading; four wrapped spans; a fence holding an item and a heading
**Expected:** 11 headings and 20 items; `Demoted` holds the fourteen hand-counted markers in document order, each on its line; nothing is left unclosed
**Refs:** crc-MarkdownParser.md, crc-BracketContext.md
**Code:** sdom/schema/markdown_test.go
**Tests:** TestTheBoundFixtureReadsEveryLineHead
**Alarm:** 21
**Fire alarm:** drop the demotion record for an opener ended at its bound: in `open`, skip the append to `demoted`. Red: `demoted 0, want 14`, beside every demotion test in both packages.
**Inject:** sdom/bracket_parser.go:BracketParser.open
@alarm-hash: c351cad0e25b5505
@alarm-red: TestTheBoundFixtureReadsEveryLineHead
**Pulled:** 2026-12-18 — red. In `open`, the append to `demoted` replaced by a blank assignment: TestTheBoundFixtureReadsEveryLineHead failed, `demoted 0, want 14: []`. Only the named test was run; the other demotion tests were not. Restored from a file copy; `cmp` clean.
