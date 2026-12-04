# Test Design: BracketParser
**Source:** crc-BracketParser.md, crc-BracketGroup.md

## Test: an opener, its contents and its closer are siblings
**Purpose:** R77 — the emitted stream is flat, whatever the nesting was
**Input:** `a {b {c} d} e` under a code-bracket language
**Expected:** a single flat run of nodes; no node has children; the two `{` are
`Opener`, the two `}` are `Closer`, and the depth appears nowhere in the array
**Refs:** crc-BracketParser.md, seq-parse.md#1.5
**Code:** sdom/parser_test.go

## Test: word markers respect boundaries
**Purpose:** R71 — the rule that separates a word bracket from a substring
**Input:** `download do file fi begin_ end` under a word-bracket language of two groups, `do`/`fi` and `begin`/`end`
**Expected:** `do`, `fi` and `end` are markers; the `do` inside `download`, the
`fi` inside `file` and the `begin` inside `begin_` are text
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 1
**Fire alarm:** Drop both word-boundary tests from `matchAt`, returning as soon as the bytes compare equal. Red: `do` fires inside `download`, `fi` inside `file`, `end` inside `begin_`. The round-trip and the tiling stay green — the bytes are all still there, just cut in the wrong places — so only an assertion about *which* nodes exist can see it.
**Inject:** sdom/bracket.go:boundaryOK
**Pulled:** 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: this test, the recognition count (`shell: recognized 2 of "Sdo", expected 1`), and the new pattern-boundary test. The check moved from `matchAt` into `boundaryOK`, which the `Inject:` now names. Previously 2026-08-30 — rang. This test failed, and the recognition count with
it (`shell: 4 separators, expected 3` — `do` firing inside `download`). Both
corpus round-trips stayed green.

## Test: separators are recognized only inside their own group
**Purpose:** R72
**Input:** `else` at top level, and `if x then y else z fi`
**Expected:** the bare `else` is text; the one inside the `if` group is a
`Separator`
**Refs:** crc-BracketParser.md, seq-parse.md#1.3.3
**Code:** sdom/parser_test.go

## Test: a stray closer lands as a bracket
**Purpose:** R73 — the any-close fallback keeps an unbalanced file parsable
**Input:** `a } b` with nothing open
**Expected:** the `}` is a `Closer`, the parse continues, and `b` is text
**Refs:** crc-BracketParser.md, seq-parse.md#3.1
**Code:** sdom/parser_test.go
**Alarm:** 2
**Fire alarm:** Make `matchAnyClose` always return no match. Red: the unmatched `}` becomes text instead of a `Closer`, **and** `TestWordMarkersRespectBoundaries` fails too — its fixture ends with an `end` that only the fallback recognizes. No byte moves and the array still tiles, which is why a fallback that quietly stops firing needs its own assertion.
**Inject:** sdom/bracket_parser.go:BracketParser.matchAnyClose
@alarm-hash: 1c27bc6d07cfe7a1
**Pulled:** 2026-12-04 — Red, as briefed. Making `matchAnyClose` return no match failed `TestStrayCloserLandsAsABracket` on `"a } b"` and `TestWordMarkersRespectBoundaries`, and also `TestOpenerAndCloserAreTyped`, `TestAnEnclosingCloserEndsTheGroupsBetween` (four cases, each naming the pairing it got), `TestTheAnyCloseFallbackIgnoresCloseIsOpenGroups` and `TestABlankLineBoundsADemotingGroup`. Restored; `cmp` clean. *Earlier —* 2026-09-25 — re-pulled after R358 excluded pattern closers from `matchAnyClose`; rang: this test, `TestWordMarkersRespectBoundaries`, `TestOpenerAndCloserAreTyped`, and four R356 cases whose stray went missing. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: four tests — this one, the word-boundary fixture, `TestOpenerAndCloserAreTyped` (`a stray closer has an opener`) and the new close-is-open fallback test. Previously 2026-09-01 — re-pulled after the file split and rang again, on the same two tests. The anchor resolved under its new home, `sdom/bracket_parser.go:BracketParser.matchAnyClose`, which is what this pull was taken for. Previously 2026-08-31 — re-pulled after the parser rename and rang again, on this test and `TestWordMarkersRespectBoundaries`, as before. The rename moved no property; only symbols changed name. Originally 2026-08-30 — rang. This test failed, and so did `TestWordMarkersRespectBoundaries`, whose fixture ends with an `end` that only the fallback can recognize. **The recognition count did not catch it**, and neither corpus round-trip did.

## Test: the parse never stalls
**Purpose:** R74 — the guarantee that makes unknown input safe
**Input:** bytes no table entry mentions, including a lone `$`, high-bit bytes
and a NUL
**Expected:** the parse terminates and the array tiles the input
**Refs:** crc-BracketParser.md, seq-parse.md#3.2
**Code:** sdom/parser_test.go
**No fire alarm, deliberately.** The obvious injection — remove the unconditional
`lx.pos++` from the text branch — produces an **infinite loop**, which is the
absence of a test result rather than a red one, and reads in a terminal exactly
like a hang. The guarantee is structural instead of asserted: that branch is only
reached once no marker matched at this position, so its first advance always
fires. Recorded here so the missing alarm is a decision rather than an oversight.

## Test: an unclosed group closes at end of input
**Purpose:** R75 — no bytes are dropped by an unbalanced file
**Input:** `func f() {` and `"unterminated` and `// trailing comment` with no
newline
**Expected:** each round-trips byte-exact and the array tiles the source
**Refs:** crc-BracketParser.md, seq-parse.md#3.4
**Code:** sdom/parser_test.go

## Test: whitespace folds into text
**Purpose:** R76 — a text run is everything between two markers
**Input:** `{ a  b\n  c }`
**Expected:** exactly one `Text` node between the `Opener` and the `Closer`,
holding the whitespace, the newline and the words together
**Refs:** crc-BracketParser.md
**Code:** sdom/parser_test.go

## Test: nothing inside a parse-restricted group is recognized
**Purpose:** R65 — the property that makes strings and comments the same case
**Input:** `"a { b // c"` and `// a "b" { c` and `/* a "b" // c */`
**Expected:** in each, one `Opener`, one literal `Text`, one `Closer`; the
brackets, quotes and comment markers inside are text
**Refs:** crc-BracketGroup.md, seq-parse.md#2.2
**Code:** sdom/parser_test.go
**Alarm:** 3
**Fire alarm:** Make `BracketGroup.Restricted` return false unconditionally. Red: every string and comment parses in code mode, so `{` inside a comment opens a group and `//` inside a string starts one. Bytes are preserved and the array still tiles, so the corpus round-trip stays green — this is the recognition-count failure class exactly.
**Inject:** sdom/bracket.go:BracketGroup.Restricted
**Pulled:** 2026-09-05 — re-pulled after the census attributed this day's struct edit to `Restricted` (the function itself did not change); rang in 15 tests. Previously 2026-09-04 — re-pulled at `ddcf09f` by delegation: rang, the named test's three cases and seven more across the parser, language, indent, escape and round-trip suites; restore clean. Previously 2026-08-30 — rang, and widest of the batch: six tests failed,
including `TestLangGo`, `TestLangJavaScript`, the escape test and the recognition
count. Both corpus round-trips stayed green even so — every string and comment
was parsing its interior as code.

## Test: an escape consumes itself and the byte after it
**Purpose:** R61 — and specifically that an escaped closer does not close
**Input:** `"a\"b"` with `Escape: "\\"`, and the same text with `Escape: ""`
**Expected:** one string group with escaping; two with it disabled — the raw-mode
case must differ, or the escape is doing nothing
**Refs:** crc-BracketGroup.md, seq-parse.md#2.2.2
**Code:** sdom/parser_test.go
**Alarm:** 4
**Fire alarm:** In `BracketParser.parseRestricted`, advance past the escape sequence without consuming the byte after it. Red: the escaped quote closes the string, so one string becomes two plus stray text. The round-trip survives intact, because every byte is still emitted somewhere.
**Inject:** sdom/bracket_parser.go:BracketParser.parseRestricted
@alarm-hash: d1304981196740b9
**Pulled:** 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: `TestEscapeConsumesItselfAndTheNextByte` ("disabling the escape changed nothing"), and beyond it `TestLangGo`, `TestAJavaScriptRegexLiteralIsARawGroup` and, in the schema package, `TestADeclarationPassIsAdditive`, whose column-0 census lost declarations in `lang_test.go` and `parser_test.go`. *Earlier —* 2026-09-12 — rang: `TestEscapeConsumesItselfAndTheNextByte` — one string became two — with `TestLangGo` and the declaration census downstream. Previously 2026-09-05 — pulled again after the simplifier restructured the site; rang. Earlier the same day: re-pulled by hand after Item 8 rewrote the site; rang: `TestEscapeConsumesItselfAndTheNextByte`, `TestLangGo` and the declaration pass — the restricted loop was reordered so the hatches precede the run rule. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `TestEscapeConsumesItselfAndTheNextByte`, `TestLangGo` and, across the package line, `TestADeclarationPassIsAdditive`. Previously 2026-09-03 — re-pulled after the self-advances became `Advance` and rang in three places: this test (`disabling the escape changed nothing`), `TestLangGo`, and the declaration count in `sdom/schema` (`found 3 declarations, column-0 keywords say 7`) — an unescaped quote splits a string and the pass reads the halves as code. Previously 2026-09-01 — re-pulled after the vocabulary pass and rang again. The anchor resolved correctly under the new name `parseRestricted`, which is what this pull was taken for. **Wider than the two earlier pulls:** this test, `TestLangGo`, and `TestADeclarationPassIsAdditive` in `sdom/schema` — 4 failures across 2 packages, the third of them not existing when this alarm was first written. The round-trip stayed green throughout, exactly as the prose says. Previously 2026-08-31 — re-pulled after the parser rename and rang again, on this test and `TestLangGo`, as before. The rename moved no property; only symbols changed name. Originally 2026-08-30 — rang, on this test and `TestLangGo`. Both of this test's messages fired, including *disabling the escape changed nothing, so the escape does nothing* — the second assertion earning its place. The recognition count and both corpus round-trips stayed green.

## Test: AllowedInner reaches back into code mode
**Purpose:** R64, R65 — the escape hatch that makes interpolation work
**Input:** `` `text ${a + b} more` `` under `LangJavaScript`
**Expected:** the backtick group is restricted, `${` opens a code-mode group
inside it, `a + b` parses as code, and `}` closes back into the template
**Refs:** crc-BracketGroup.md, seq-parse.md#2.2.3
**Code:** sdom/parser_test.go

## Test: AllowedParent suppresses a marker outside its context
**Purpose:** R66 — the dual, and the reason it is not optional
**Input:** `${` at top level, and the same inside a backtick group
**Expected:** at top level it is a `$` followed by a `{` opener; inside the
template it is the interpolation opener
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 5
**Fire alarm:** Make `parentAllowed` return true unconditionally. Red: `${` opens an interpolation at top level, where it is really a `$` followed by a `{`. This is the failure the field exists to prevent, and it is invisible to everything except a test that parses `${` *outside* a template.
**Inject:** sdom/bracket.go:BracketGroup.parentAllowed
**Pulled:** 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `TestAllowedParentSuppressesOutsideItsContext` and `TestLangJavaScript` (`${ must not be an interpolation opener at top level`). The site now resolves the parent by `named`, pattern included. Previously 2026-08-30 — rang, on this test and `TestLangJavaScript`. `${x}` at
top level became an interpolation. Nothing else in 56 tests objected.

## Test: a recognition count, per language
**Purpose:** the failure nothing else can see — a sub-schema that quietly stops
recognizing something falls back to opaque text, which loses no bytes and breaks
no round-trip
**Input:** a fixture per shipped language, with the number of openers, closers
and separators of each kind stated in the test
**Expected:** the counts match exactly. A drop is a regression even though every
byte survives
**Refs:** crc-BracketParser.md, crc-BracketLang.md
**Code:** sdom/parser_test.go

## Test: byte round-trip over the corpus, per language
**Purpose:** R57 — parsing models more than `Text` did, and still loses nothing
**Input:** every corpus file, parsed with each shipped language
**Expected:** the document renders byte-identical to the source, and the array
tiles it
**Refs:** crc-BracketParser.md
**Code:** sdom/parser_test.go

## Test: a run closes only with a run of its own length
**Purpose:** R291, R292, R309 — CommonMark's rule from one pattern group: opener a run of backticks, `CloseIsOpen`; the closer is the pattern's match equal to the opener
**Input:** a two-run holding one backtick then text; a four-run enclosing a three-run; a three-run inside a two-run span; a run as the last bytes of the source
**Expected:** each span opens and closes on runs of equal length, the interior is one text node whatever shorter or longer runs it holds, and the last-byte closer pairs. The three-run inside the two-span is the leading-edge case: the parse must consume it whole rather than read its last two bytes as the closer
**Refs:** crc-BracketGroup.md, crc-BracketParser.md, seq-parse.md#1.4
**Code:** sdom/parser_test.go
**Alarm:** 14
**Fire alarm:** compare the closer by prefix — `matchAt(src, pos, opened)` alone, without the pattern equality. Red: the three-run inside the two-span closes it early — the parity inversion that lost 41 of 58 entries. (Until 2026-09-05 the injection was clearing a `Lookahead` field, since retired.)
**Inject:** sdom/bracket_parser.go:BracketParser.matchCloser
@alarm-hash: 22971bd46a1fcf61
**Pulled:** 2026-12-04 — Red, as briefed. Comparing the closer by prefix failed `TestARunClosesOnlyWithARunOfItsOwnLength` on its two-run span holding a three-run, with the rejected-run tests in both packages and the tilde fence's test. The first run made `TestARejectedRunEndsItsGroupInTheIndex` panic on a nil closer pointer passed as a `Node`, which aborted the package before this test ran; that test now checks the pointer first and reports `the paren's closer is <nil>`, and on the rerun this test rang. Restored; `cmp` clean. *Earlier —* 2026-09-25 — re-pulled after R358 added a pattern branch to `matchCloser`; rang: the markdown rejected-run tests (`0 unpaired closers, want the three-run`), the fixture test, and R355's rejected-run test. Previously 2026-09-05 — pulled again after the simplifier restructured the site; rang. Earlier the same day: re-pulled by hand after Item 8 rewrote the site; rang: the prefix comparison rang in four tests across both packages — this one, the reject test, the emphasis test and the carve's closes-nothing test. Previously 2026-09-05 — rang: `TestARunClosesOnlyWithARunOfItsOwnLength` on the three-run-inside-a-two-span case, only that test. **Past the list, same day:** disabling `skipOtherRun` whole rang here and in `TestBacktickRuns` (`items 3, want 4`; an opener with no closer); dropping `lookOK`'s end-of-input clause rang in three tests, the last-byte closer among them. Both are now named by this alarm's neighbours rather than by luck.

## Test: the closer is the opener's own bytes, not its length class
**Purpose:** R291 — `CloseIsOpen` compares text
**Input:** a symmetric literal group written with `CloseIsOpen` and no `Close`, with two openers in one group, over input using both
**Expected:** each instance closes on the marker that opened it and not on the other opener
**Refs:** crc-BracketGroup.md, seq-parse.md#1.4
**Code:** sdom/parser_test.go
**Alarm:** 15
**Fire alarm:** make `closeGroup` accept any of the group's openers as the closer. Red: the second opener closes the first.
**Inject:** sdom/bracket_parser.go:BracketParser.closeGroup
**Pulled:** 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: `TestTheCloserIsTheOpenersOwnBytes` alone. Previously 2026-09-05 — rang: `TestTheCloserIsTheOpenersOwnBytes`, only that test; the injection sits in `matchCloser`, which `closeGroup` calls.

## Test: a pattern opener honours word boundaries and its edges
**Purpose:** R292, R309 — the boundary rule applies to the bytes a pattern matched; flanking is a table entry
**Input:** a word-run pattern such as `x+` over `xx xxa axx`; an emphasis group — a run of asterisks, `CloseIsOpen`, `AfterOpen` and `BeforeClose` non-whitespace, naming itself — over `**a **b** c** 2 * 3` and `**a *b* c**`
**Expected:** `xx` alone matches; `xxa` and `axx` are text; the emphasis nests — inner `**b**` and `*b*` each pair inside the outer — and `2 * 3` is text
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 16
**Fire alarm:** skip the boundary check for pattern matches. Red: `xx` fires inside `xxa`.
**Inject:** sdom/bracket_parser.go:matchRegexp
**Pulled:** 2026-09-25 — re-pulled at `matchRegexp`, where R358 moved the check so openers and closers share it; rang: `want O"xx" T" a " C"xx" T" xxa axx"`. Previously 2026-09-05 — rang: `TestAPatternOpenerHonoursWordBoundariesAndLookahead` — `xx` fired inside `xxa`, only that test.

## Test: AllowedInner names a group, and matching uses the group's opener
**Purpose:** R294, R295 — a hatch named by one opener admits the group's whole opener set, pattern included
**Input:** a restricted group whose `AllowedInner` names the run group by its pattern; inside it a two-run and a one-run
**Expected:** both open the run group with their own bytes and close on the same
**Refs:** crc-BracketParser.md, seq-parse.md#2.2.3
**Code:** sdom/parser_test.go
**Alarm:** 17
**Fire alarm:** match the naming string as a prefix, as `matchInner` did. Red: the two-run opens as a one-run and the interior parses wrong.
**Inject:** sdom/bracket_parser.go:BracketParser.matchInner
**Pulled:** 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: six carve and part-line tests — with the name prefix-matched, the `~~` group's hatch for emphasis never opens and every struck head misreads. Previously 2026-09-05 — rang: `TestAllowedInnerNamesAGroup` and, across the package line, `TestTheEscapeHatchesPair` (`"`": 0 paired groups, want 2`) — the pattern name never prefix-matches, so the hatch never opens.

## Test: a contradictory table panics at construction
**Purpose:** R296 — the three construction errors are seen by the table test, never a consumer
**Input:** a group with `Open` and `OpenRegex`; a group with `CloseIsOpen` and a `Close`; a group whose pattern does not compile
**Expected:** `NewBracketParser` panics for each, and the message names the group
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Alarm:** 18
**Fire alarm:** drop the exclusivity check. Red: the first case constructs.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: ee3329a2095fb740
**Pulled:** 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: the "Open and OpenRegex" case constructed without panicking, in this test and in `TestCheckReturnsWhatConstructionPanicsWith`. *Earlier —* 2026-09-30 — re-pulled after R362 added the `BeforeOpen` compile to `check`; rang: this test (`Open and OpenRegex: constructed without panicking`) and `TestCheckReturnsWhatConstructionPanicsWith` (`Open and OpenRegex: Check <nil>, panic <nil>`). Previously 2026-09-25 — re-pulled after R359 added checks to `check`; rang: this test and `TestCheckReturnsWhatConstructionPanicsWith` (`Open and OpenRegex: Check <nil>, panic <nil>`). Previously 2026-09-25 — re-pulled after `check` changed 2026-09-12; rang: `Open and OpenRegex: constructed without panicking`, only that case. Previously 2026-09-05 — pulled again after the simplifier restructured the site; rang. Earlier the same day: rang: `Open and OpenRegex: constructed without panicking`, only that case of that test.

## Test: Check returns what construction panics with
**Purpose:** R354 — a table that is caller input is checked without a panic, and the check is the constructor's own
**Input:** one group for each construction error (R296's three, R348's two, R359's six: `CloseRegex` beside `Close`, beside `CloseIsOpen`, not compiling, naming other groups, naming groups under a literal opener, naming one fewer); two sound pattern closers; every shipped table; `LangPython` and an `IndentLang` with a bad group, through the embedding
**Expected:** for each bad group `Check` returns an error whose text is exactly the constructor's panic; every shipped table, Python included, checks clean; the bad `IndentLang` does not
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Alarm:** 19
**Fire alarm:** make `Check` discard the error and return nil. Red: all five bad groups report `Check <nil>` beside a panic, and the bad `IndentLang` checks clean.
**Inject:** sdom/bracket.go:BracketLang.Check
**Pulled:** 2026-09-25 — rang: all five bad groups `Check <nil>` beside the constructor's panic, and `an IndentLang with a bad group checks clean`.

## Test: Check returns what construction panics with — the named groups agree
**Purpose:** R359 — a `CloseRegex` naming other groups than its opener's is refused, since it could never close
**Input:** the construction cases above, the three naming cases
**Expected:** each is refused
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Alarm:** 20
**Fire alarm:** drop the comparison of named-group sets from `check`. Red: the three naming cases construct without error, each reported as `Check <nil>` with no panic.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: ee3329a2095fb740
**Pulled:** 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: the three naming cases each reported `Check <nil>, panic <nil>`, only this test. *Earlier —* 2026-09-30 — re-pulled after R362 changed `check`; rang: the three naming cases, each `Check <nil>, panic <nil>`, only this test. Previously 2026-09-25 — rang: the three naming cases, each `Check <nil>, panic <nil>`.

## Test: the any-close fallback ignores close-is-open groups
**Purpose:** R297
**Input:** a code-mode `CloseIsOpen` group beside a brace group, over a stray `}` and a lone symmetric marker
**Expected:** the stray `}` lands as a `Closer`; the lone marker opens its group and closes at end of input
**Refs:** crc-BracketParser.md, seq-parse.md#3.1
**Code:** sdom/parser_test.go

## Test: RejectLongerCloses ends the group on a longer run
**Purpose:** R309, R310 — a longer run inside is rejected, not content, and the context reports both halves
**Input:** the run group with `RejectLongerCloses`, over a four-run holding a one-run and a two-run, and over a two-run span holding a three-run
**Expected:** the shorter runs are content; the three-run is a `Closer` paired with nothing and ends the span, the following two-run opens afresh; `Unpaired` lists the three-run alone and `Unclosed` lists the ended span's opener and the trailing one
**Refs:** crc-BracketGroup.md, crc-BracketContext.md, seq-parse.md#1.4.1
**Code:** sdom/parser_test.go
**Alarm:** 21
**Fire alarm:** ignore the flag — treat the longer run as content. Red: the three-run is inside one text node and nothing is unpaired.
**Inject:** sdom/bracket_parser.go:BracketParser.otherRun
@alarm-hash: c0d2189d66afc6b8
**Pulled:** 2026-12-04 — Red, as briefed. Ignoring `RejectLongerCloses` in `otherRun` failed `TestRejectLongerClosesEndsTheGroupOnALongerRun` (`0 unpaired closers, want the three-run alone`), `TestARejectedRunEndsItsGroupInTheIndex`, the line-head longer-run test, and the markdown emphasis, never-closed and tilde tests. Pulled after the index test stopped panicking; before, the panic aborted the package. Restored; `cmp` clean. *Earlier —* 2026-09-05 — rang: this test, the emphasis test and the carve's closes-nothing test — the three-run became content and nothing was unpaired.

## Test: an opener never closed is demoted to text
**Purpose:** R346, R349 — a `DemoteUnclosed` group reaching end of input rewinds, the markers it enclosed are read, and the demotion is recorded
**Input:** a table with one demoting code-mode group `<` … `>` and one plain group `{` … `}`; the source `a <b {c} d` and the source `a {b <c> d`
**Expected:** in the first, the `<` is text, `{c}` pairs, `Unclosed` is empty and `Demoted` holds one record whose marker is `<`, whose run renders `a <b ` and whose offset is 2; in the second, `<c>` pairs and `{` is in `Unclosed`, since it does not demote; both round-trip byte-exact
**Refs:** crc-BracketParser.md, crc-BracketContext.md, seq-parse.md#3.4
**Code:** sdom/parser_test.go
**Fire alarm:** keep the opener node at the rewind — truncate to one past the count. Red: `Unclosed` lists `<` and the run does not contain it.
**Inject:** sdom/bracket_parser.go:BracketParser.open
**Pulled:** 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; rang: this test (`unclosed 1, want none`), the four other demotion tests, and R356's demoting-group case. Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (`unclosed 1, want none`), the four other demotion tests, the markdown fixture test and the five reader tests. Previously 2026-09-07 — rang: this test and every other demotion test in the package, the fixture test, and the five reader tests — the opener survived the rewind everywhere.
**Alarm:** 6

## Test: a demoted group's enclosure is re-read in the enclosing mode
**Purpose:** R346 — the rewind returns to the enclosing loop, so a closer of the enclosing group inside the demoted one is found
**Input:** the same table; the source `{a <b} c`
**Expected:** `{` pairs with `}`, `<` is demoted, and `Unclosed` is empty
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.3
**Code:** sdom/parser_test.go
**Fire alarm:** after the rewind, continue in the demoted group's own mode rather than returning. Red: `}` is not paired.
**Inject:** sdom/bracket_parser.go:BracketParser.open
**Pulled:** 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; the second `parseBody` rang the markdown fixture test (`headings 5 items 4`, `demoted 7, want 8`) and the depth test — not this test, as before. Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; the second `parseBody` rang the markdown fixture test (items 4 want 5, demoted 7 want 8), the depth test, and the done and pending reader tests — not this test, whose `}` still pairs, as on the first pull. Previously 2026-09-07 — the injection is a second `parseBody` after the rewind; rang in the fixture test, the depth test, and the done and pending reader tests — not in this one, whose `}` is a code-mode any-close and lands either way. The assertion here is weaker than the property; the fixture test carries it.
**Alarm:** 7

## Test: a blank line bounds a demoting group
**Purpose:** R347, R353 — a `BlankLineBound` group ends unclosed at a blank line and is demoted there; without the flag the group runs on; with `LineHeadUnbound` an opener at a line head runs on and one mid-line does not
**Input:** the `<` group with and without `BlankLineBound`, over `a <b`, a blank line, `c> d`; the bounded group over the same with a bare newline instead of the blank line; with `LineHeadUnbound` too, over the blank-line source and over the same with the opener indented at a line head
**Expected:** with the bound, `<` is demoted, and `>` lands through the any-close fallback unpaired; a bare newline is no bound and the group pairs across it; without the flag, `<` … `>` pair across the blank line; with the exemption the mid-line opener is demoted and the indented line-head one pairs
**Refs:** crc-BracketGroup.md, seq-parse.md#3.4.1
**Code:** sdom/parser_test.go
**Fire alarm:** test for a bare newline rather than a blank line. Red: the bare-newline case is demoted and its `>` is unpaired.
**Inject:** sdom/bracket_parser.go:blankLineAt
**Pulled:** 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (`bare newline: 1 demoted, 1 unpaired, want a pair`) and the gaps fixture test. Previously 2026-09-07 — rang: this test and the gaps fixture test. Before the bare-newline case was added the same injection left this test green and only the gaps fixture rang (found by the simplifier's re-pull, same day).
**Alarm:** 8

## Test: a demotion inside a demoted group is recorded once
**Purpose:** R349 — the inner record made inside a group later demoted itself is dropped with the inner nodes, and the outer re-parse records it again
**Input:** the demoting `<` group with `AllowedInner` naming itself; the source `a <b <c d`
**Expected:** `Demoted` holds exactly two records, in document order, with offsets 2 and 5 in the one run
**Refs:** crc-BracketContext.md, seq-parse.md#3.4.2
**Code:** sdom/parser_test.go
**Fire alarm:** do not truncate the demoted list at the rewind — append to the whole list, with `_ = recorded` so it builds. Red: three records.
**Inject:** sdom/bracket_parser.go:BracketParser.open
**Pulled:** 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; rang: this test (three records, want two) and the markdown fixture test (demoted 9, want 8). Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (three records, want two) and the markdown fixture test (demoted 9, want 8). Previously 2026-09-07 — rang: this test and the markdown fixture test.
**Alarm:** 9

## Test: the rewind keeps the live run true
**Purpose:** R350 — after a rewind to a `Text`, re-read bytes extend that run; after a rewind to a marker, they start a new one
**Input:** the demoting `<` group; the source `ab <cd` and the source `{}<cd`
**Expected:** the first parses to one `Text` rendering the whole source; the second to `{`, `}` and one `Text` rendering `<cd`
**Refs:** crc-ParserState.md
**Code:** sdom/parser_test.go
**Fire alarm:** leave the live run nil after every rewind. Red: the first source renders as two `Text` nodes.
**Inject:** sdom/parser.go:ParserState.Rewind
**Pulled:** 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (`want one run`) and the four other demotion tests, every stream split at the marker. Previously 2026-09-07 — rang: this test and the four other demotion tests in the package, every stream split at the demoted marker.
**Alarm:** 10

## Test: BlankLineBound without DemoteUnclosed panics at construction
**Purpose:** R348 — either contradictory pair is a construction error naming the group
**Input:** a table whose one group sets `BlankLineBound` alone; one whose group sets `LineHeadUnbound` with `DemoteUnclosed` but not `BlankLineBound`
**Expected:** `NewBracketParser` panics with a message naming the flag, both times
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Fire alarm:** drop the check. Red: no panic.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: ee3329a2095fb740
**Pulled:** 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: no panic, in this test and in `TestCheckReturnsWhatConstructionPanicsWith`. *Earlier —* 2026-09-30 — re-pulled after R362 changed `check`; rang: this test (`panic <nil>, want one naming BlankLineBound`) and `TestCheckReturnsWhatConstructionPanicsWith` (`BlankLineBound: Check <nil>, panic <nil>`). Previously 2026-09-25 — re-pulled after R359 added checks to `check`; rang: this test (`panic <nil>, want one naming BlankLineBound`) and `TestCheckReturnsWhatConstructionPanicsWith` (`BlankLineBound: Check <nil>, panic <nil>`). Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test alone, `panic <nil>, want one naming BlankLineBound`. Previously 2026-09-07 — rang: this test alone, with the `BlankLineBound` check dropped.
**Alarm:** 11

## Test: BeforeOpen flanks an opener, wherever it is matched
**Purpose:** R362 — an Emacs Lisp character literal's `?` opens only at the start of a token, as a literal opener and as a pattern, in code mode and among a restricted group's `AllowedInner`
**Input:** a paren group, and a char-literal group — `?`, `AllowedInner` empty, the request's `CloseRegex`, `BeforeOpen` whitespace, brackets, quote, backquote, comma or `#` — once with `Open: {"?"}` and once with `OpenRegex: \?`; a restricted `[`…`]` group naming `?` in its `AllowedInner`. Sources `(eq c ?\))`, `(f-exists? x)`, `?a`, `[a? ?]]`
**Expected:** `(eq c ?\))` is `(`, text, the char group `?`/`\)`, and `)` closing the outer `(`; `(f-exists? x)` has no char group; `?a` opens one at the start of input; `[a? ?]]` has one char group, `?]`, and the vector closes on the last `]`
**Refs:** crc-BracketGroup.md, crc-BracketParser.md, seq-parse.md#1.1, seq-parse.md#2.2.3
**Code:** sdom/parser_test.go
**Fire alarm:** drop the `BeforeOpen` test from `matchGroupOpen`. Red: `(f-exists? x)` opens a char group at `?`, and inside the vector `a?` does too — both places, because both find openers through the one function.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: 544bbfb648c3cede
**Pulled:** 2026-12-04 — Red, as briefed. Dropping the `BeforeOpen` test from `matchGroupOpen` failed `TestBeforeOpenFlanksAnOpenerWhereverItIsMatched`, `(f-exists? x)` and `[a? ?]]` each opening a char group at `?`, for literal `Open` and `OpenRegex` alike; also the Shell comment test (`#` mid-word opened) and the JavaScript regex test (division read as a literal). Restored; `cmp` clean. *Earlier —* 2026-12-04 — re-pulled after #47 added the `Owner` check at the head of the site; rang: `(f-exists? x)` and `[a? ?]]` opened a char group at `?` in both the `Open` and `OpenRegex` forms, only this test. Pulled by hand with a file backup, restored and compared clean. *Earlier —* 2026-09-27 — rang: this test, `(f-exists? x)` and `[a? ?]]` for both `Open` and `OpenRegex` (a char group at `a?`, closing on the space), and the shell test on four in-word sources.
**Alarm:** 12

## Test: a BeforeOpen that does not compile is a construction error
**Purpose:** R296, R362 — `check()` compiles `BeforeOpen` and names the group and the field
**Input:** a group whose `BeforeOpen` is `(`
**Expected:** `Check()` returns an error mentioning `BeforeOpen`, and `NewBracketParser` panics with the same text
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Fire alarm:** do not compile `BeforeOpen` in `check`. Red: `Check()` returns nil and nothing panics; the flanking test goes red too, since no pattern is stored.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: ee3329a2095fb740
**Pulled:** 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: `Check <nil>, panic <nil>` here; the flanking test went red on all four cases, and so did `TestShellCommentOpensOnlyAtTheStartOfAWord` and the JavaScript regex-literal test, which lean on `BeforeOpen`. *Earlier —* 2026-09-27 — rang: this test (`Check <nil>, panic <nil>`), the flanking test and the shell test.
**Alarm:** 13

## Test: BeforeOpenSkipsSpace reads past whitespace
**Purpose:** R372 — `BeforeOpen` tests the last non-whitespace rune, across newlines, and the start of input satisfies it
**Input:** a table of a paren group and a raw `/`…`/` group with `BeforeOpen` `[=(]`, `BeforeOpenSkipsSpace`, `DemoteUnclosed` and `LineBound`. Sources `x = /a/`, `x =` ⏎ `  /a/`, `f( /a/ )`, `/a/`, `a / b / c`, `(a) / b / c`
**Expected:** the first four open a slash group around `a`; the last two have none
**Refs:** crc-BracketGroup.md, crc-BracketParser.md
**Code:** sdom/parser_test.go
**Alarm:** 22
**Fire alarm:** ignore `BeforeOpenSkipsSpace` in `matchGroupOpen`, so `BeforeOpen` reads the rune just before the opener. Red: `x = /a/`, the two-line form and `f( /a/ )` open no group, the space being what it reads; `/a/` still opens, at the start of input.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: 544bbfb648c3cede
**Pulled:** 2026-12-04 — Red, as briefed. Ignoring `BeforeOpenSkipsSpace` in `matchGroupOpen` failed `TestBeforeOpenSkipsSpaceReadsPastWhitespace` on `x = /a/`, the two-line form and `f( /a/ )`, each `slash group false, want true` with its stream; it also failed `TestAJavaScriptRegexLiteralIsARawGroup`, whose literals after `=` and `(` stopped opening. Restored; `cmp` clean. *Earlier —* 2026-12-01 — rang: `x = /a/`, the two-line form and `f( /a/ )` opened no group, while `/a/` still did at the start of input; also the regex-literal language test on four sources and both TypeScript tests reading `appearance.ts`.

## Test: LineBound ends a group at a newline and demotes it
**Purpose:** R373 — an unclosed line-bound group gives its line back
**Input:** a paren group and a `<`…`>` group with `DemoteUnclosed`, once with `LineBound` and once without. Sources `a < b` ⏎ `(c) > d` and `a <b> c`
**Expected:** with the flag, the first has no angle group, a demotion recorded at `<`, and `(c)` paired; without it, `<` closes on the `>` of the second line around `(c)`. `a <b> c` pairs either way
**Refs:** crc-BracketGroup.md, crc-BracketParser.md
**Code:** sdom/parser_test.go
**Alarm:** 23
**Fire alarm:** let `bounded` ignore `LineBound`. Red: with the flag, `<` closes on the next line's `>`, exactly as without it.
**Inject:** sdom/bracket_parser.go:bounded
@alarm-hash: 40638e2fc197921c
**Pulled:** 2026-12-04 — Red, as briefed. Letting `bounded` ignore `LineBound` failed `TestALineBoundEndsAGroupAtANewline`: `<` closed on the next line's `>`, `0 demoted`. Only that test. Restored; `cmp` clean. *Earlier —* 2026-12-01 — rang: with the flag, `<` closed on the next line's `>` around `(c)`, 0 demoted, as without it; nothing else objected.

## Test: LineBound and BeforeOpenSkipsSpace without their partners are construction errors
**Purpose:** R374 — each is refused by `Check` and panics `NewBracketParser`, naming the flag
**Input:** a group setting `LineBound` alone; a group setting `BeforeOpenSkipsSpace` with no `BeforeOpen`
**Expected:** `Check` returns an error naming the flag, and `NewBracketParser` panics with the same text, both times
**Refs:** crc-BracketLang.md, crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 24
**Fire alarm:** drop the two checks from `check`. Red: `Check <nil>` and no panic, for both.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: ee3329a2095fb740
**Pulled:** 2026-12-01 — rang: `LineBound: Check <nil>, panic <nil>` and the same for `BeforeOpenSkipsSpace`.

## Test: an owned group is never matched
**Purpose:** R391 — the bracket parser leaves a group whose `Owner` is not empty to the parser that emits it
**Input:** a synthetic table: `(` … `)` as code, and an owned group opening `@` and closing `;`, with `Owner: "x"`; sources `a @ b ; c`, `@b;` (the owned opener at byte 0) and `( @ )`; `NodeType` asked at each `@` and `;`
**Expected:** `render == src`; no `Opener` or `Closer` holds `@` or `;` — not at byte 0, not inside the parens, not as a stray; the parens pair; `NodeType` reports nothing at `@` and `;`
**Refs:** crc-BracketParser.md, crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 25
**Fire alarm:** remove the `Owner` check from `matchGroupOpen`. Red: `@` opens a group in all three sources, and `NodeType` reports it.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: 544bbfb648c3cede
**Pulled:** 2026-12-04 — Red, as briefed. Removing the `Owner` check from `matchGroupOpen` failed `TestAnOwnedGroupIsNeverMatched` in all three sources (the owned `@` and `;` matched, and `NodeType` reported at `@`), and `TestAnIndentedCodeRegionIsOneGroup`'s mixed case. Restored; `cmp` clean. *Earlier —* 2026-12-04 — rang: without the `Owner` check in `matchGroupOpen`, `@` opened a group in all three sources (`;` closed it, and in `( @ )` it went unpaired), and `NodeType` answered at `@`, only this test. Pulled by hand on the uncommitted site with a file backup, restored and compared clean.

## Test: LineHead keeps an opener at a line head
**Purpose:** R401 — with `LineHead`, an opener matches only with spaces or tabs alone before it on its line
**Input:** a synthetic table: `(` … `)` in code mode, and a restricted group opening on a run of three or more `%`, `CloseIsOpen`, `RejectLongerCloses`, with `LineHead`; sources `%%%\nx\n%%%\n` (the opener at byte 0), `a\n  %%%\n( x\n  %%%\n` (an opener indented by spaces), `a\n\t%%%\n( x\n\t%%%\n` (one indented by a tab), and `a %%% (b)\n` (a run mid-line); `NodeType` asked at every `%%%`
**Expected:** `render == src`; the first three sources each hold one `%%%` group that pairs, with the paren inside it text; in the third, no `%` opens anything, the parens pair, and `NodeType` reports nothing at the mid-line run
**Refs:** crc-BracketParser.md, crc-BracketGroup.md, seq-parse.md
**Code:** sdom/parser_test.go
**Alarm:** 26
**Fire alarm:** drop the `LineHead` check from `matchGroupOpen`. Red: the mid-line `%%%` opens a group that runs to end of input, and `NodeType` reports it.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: 544bbfb648c3cede
**Pulled:** 2026-12-04 — Red, as briefed. Dropping the `LineHead` check from `matchGroupOpen` failed `TestLineHeadKeepsAnOpenerAtALineHead` on `"a %%% (b)\n"`: the mid-line `%%%` opened a group running to end of input (the stream mismatch), and the NodeType check fired with `NodeType reports "" at the mid-line run` — the empty quotes are the opener's Kind, since the test group sets none, so the line means it reported an opener there. Restored; `cmp` clean.

## Test: LineHead keeps a closer at a line head
**Purpose:** R401 — with `LineHead`, a closer matches only with spaces or tabs alone before it on its line
**Input:** the table of the opener test; sources `%%%\na %%% b\n%%%\n` (a run mid-line inside the body) and `%%%\nx\n    %%%\n` (an indented closer)
**Expected:** in each, one group, its opener the first `%%%` and its closer the last, so the mid-line run is content and the indented closer closes
**Refs:** crc-BracketParser.md, seq-parse.md
**Code:** sdom/parser_test.go
**Alarm:** 27
**Fire alarm:** drop the `LineHead` check from `matchCloser`. Red: the mid-line run closes the group, and the last `%%%` opens another.
**Inject:** sdom/bracket_parser.go:BracketParser.matchCloser
@alarm-hash: 22971bd46a1fcf61
**Pulled:** 2026-12-04 — Red, as briefed. Dropping the `LineHead` check from `matchCloser` failed `TestLineHeadKeepsACloserAtALineHead` on `"%%%\na %%% b\n%%%\n"`: got `O"%%%" T"\na " C"%%%" T" b\n" O"%%%" T"\n"` — the mid-line run closed the group and the last `%%%` opened another. Restored; `cmp` clean.

## Test: under LineHead a longer run mid-line is content
**Purpose:** R401 — a rejected closer is a closer, so a `LineHead` group's longer run ends it only at a line head
**Input:** the table of the opener test; sources `%%%\na %%%% b\n%%%\n` (a longer run mid-line inside the body) and `%%%\n%%%%\nx\n` (a longer run at a line head)
**Expected:** in the first, one group closed by the last `%%%`, the longer run inside its text; in the second, the longer run is an unbalanced `Closer` that ends the group, unpaired, as `RejectLongerCloses` says
**Refs:** crc-BracketParser.md, seq-parse.md
**Code:** sdom/parser_test.go
**Alarm:** 28
**Fire alarm:** drop the line-head condition from the rejected closer in `otherRun`. Red: the mid-line `%%%%` ends the group, and the last `%%%` opens another.
**Inject:** sdom/bracket_parser.go:BracketParser.otherRun
@alarm-hash: c0d2189d66afc6b8
**Pulled:** 2026-12-04 — Red, as briefed. Dropping the line-head condition from the rejected closer in `otherRun` failed `TestUnderLineHeadALongerRunMidLineIsContent` on `"%%%\na %%%% b\n%%%\n"`: got `O"%%%" T"\na " C"%%%%" T" b\n" O"%%%" T"\n"` — the mid-line `%%%%` ended the group and the last `%%%` opened another. Restored; `cmp` clean.
