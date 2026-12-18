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
@alarm-hash: 856f68bbd8d1a87f
@alarm-red: TestEscapeConsumesItselfAndTheNextByte
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The advance over the escaped byte removed from `parseRestricted`: TestEscapeConsumesItselfAndTheNextByte failed, got `O"\"" T"a\\" C"\"" T"b" O"\""`, want `O"\"" T"a\\\"b" C"\""`, and `disabling the escape changed nothing, so the escape does nothing`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. Not consuming the escaped byte failed TestEscapeConsumesItselfAndTheNextByte, TestLangGo (`2 unclosed, 0 unpaired`), the JavaScript regex and quote tests, and the declaration pass test. *Earlier —* 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: `TestEscapeConsumesItselfAndTheNextByte` ("disabling the escape changed nothing"), and beyond it `TestLangGo`, `TestAJavaScriptRegexLiteralIsARawGroup` and, in the schema package, `TestADeclarationPassIsAdditive`, whose column-0 census lost declarations in `lang_test.go` and `parser_test.go`. *Earlier —* 2026-09-12 — rang: `TestEscapeConsumesItselfAndTheNextByte` — one string became two — with `TestLangGo` and the declaration census downstream. Previously 2026-09-05 — pulled again after the simplifier restructured the site; rang. Earlier the same day: re-pulled by hand after Item 8 rewrote the site; rang: `TestEscapeConsumesItselfAndTheNextByte`, `TestLangGo` and the declaration pass — the restricted loop was reordered so the hatches precede the run rule. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `TestEscapeConsumesItselfAndTheNextByte`, `TestLangGo` and, across the package line, `TestADeclarationPassIsAdditive`. Previously 2026-09-03 — re-pulled after the self-advances became `Advance` and rang in three places: this test (`disabling the escape changed nothing`), `TestLangGo`, and the declaration count in `sdom/schema` (`found 3 declarations, column-0 keywords say 7`) — an unescaped quote splits a string and the pass reads the halves as code. Previously 2026-09-01 — re-pulled after the vocabulary pass and rang again. The anchor resolved correctly under the new name `parseRestricted`, which is what this pull was taken for. **Wider than the two earlier pulls:** this test, `TestLangGo`, and `TestADeclarationPassIsAdditive` in `sdom/schema` — 4 failures across 2 packages, the third of them not existing when this alarm was first written. The round-trip stayed green throughout, exactly as the prose says. Previously 2026-08-31 — re-pulled after the parser rename and rang again, on this test and `TestLangGo`, as before. The rename moved no property; only symbols changed name. Originally 2026-08-30 — rang, on this test and `TestLangGo`. Both of this test's messages fired, including *disabling the escape changed nothing, so the escape does nothing* — the second assertion earning its place. The recognition count and both corpus round-trips stayed green.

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
**Fire alarm:** in `candidate`'s restricted branch, match a hatch's pattern as a literal prefix rather than through `matchGroupOpen` — taking the name for the opener. Red: a hatch named by its pattern never opens, so the two-run and the one-run are both text.
**Inject:** sdom/bracket_parser.go:BracketParser.candidate
@alarm-hash: 823c266084107fe3
**Pulled:** 2026-12-14 — rang, now at `candidate` after #55 replaced matchInner. Taking a hatch's pattern as a literal opener: TestAllowedInnerNamesAGroup, TestTheEscapeHatchesPair, emphasis nesting, JSX and the JavaScript regex class all fail -- a hatch named by its pattern never opens.
*Pulled at `sdom/bracket_parser.go:BracketParser.matchInner` — 2026-09-05 — re-pulled by hand after Item 8 rewrote the site; rang: six carve and part-line tests — with the name prefix-matched, the `~~` group's hatch for emphasis never opens and every struck head misreads. Previously 2026-09-05 — rang: `TestAllowedInnerNamesAGroup` and, across the package line, `TestTheEscapeHatchesPair` (`"`": 0 paired groups, want 2`) — the pattern name never prefix-matches, so the hatch never opens. — and the site has since moved, so this is history rather than a record.*

## Test: a contradictory table panics at construction
**Purpose:** R296 — the three construction errors are seen by the table test, never a consumer
**Input:** a group with `Open` and `OpenRegex`; a group with `CloseIsOpen` and a `Close`; a group whose pattern does not compile
**Expected:** `NewBracketParser` panics for each, and the message names the group
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Alarm:** 18
**Fire alarm:** drop the exclusivity check. Red: the first case constructs.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestAContradictoryTablePanicsAtConstruction
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The Open/OpenRegex exclusivity check dropped from `check`: TestAContradictoryTablePanicsAtConstruction failed, `Open and OpenRegex: constructed without panicking`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. `Open and OpenRegex: constructed without panicking`; Check agrees. *Earlier —* 2026-12-04 — Red. Dropping the Open/OpenRegex exclusivity check from `check` failed `TestAContradictoryTablePanicsAtConstruction`: `Open and OpenRegex: constructed without panicking`. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: the "Open and OpenRegex" case constructed without panicking, in this test and in `TestCheckReturnsWhatConstructionPanicsWith`. *Earlier —* 2026-09-30 — re-pulled after R362 added the `BeforeOpen` compile to `check`; rang: this test (`Open and OpenRegex: constructed without panicking`) and `TestCheckReturnsWhatConstructionPanicsWith` (`Open and OpenRegex: Check <nil>, panic <nil>`). Previously 2026-09-25 — re-pulled after R359 added checks to `check`; rang: this test and `TestCheckReturnsWhatConstructionPanicsWith` (`Open and OpenRegex: Check <nil>, panic <nil>`). Previously 2026-09-25 — re-pulled after `check` changed 2026-09-12; rang: `Open and OpenRegex: constructed without panicking`, only that case. Previously 2026-09-05 — pulled again after the simplifier restructured the site; rang. Earlier the same day: rang: `Open and OpenRegex: constructed without panicking`, only that case of that test.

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
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestCheckReturnsWhatConstructionPanicsWith
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The named-group comparison dropped from the CloseRegex block of `check`: TestCheckReturnsWhatConstructionPanicsWith failed on the three naming cases (`CloseRegex names, Open literal`, `CloseRegex names differ`, `CloseRegex names one fewer`), each `Check <nil>, panic <nil>, want the same error from both`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. The three naming cases: `Check <nil>, panic <nil>, want the same error from both`. *Earlier —* 2026-12-04 — Red. Dropping the named-group comparison from `check` failed `TestCheckReturnsWhatConstructionPanicsWith` on all three naming cases: `Check <nil>, panic <nil>`. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: the three naming cases each reported `Check <nil>, panic <nil>`, only this test. *Earlier —* 2026-09-30 — re-pulled after R362 changed `check`; rang: the three naming cases, each `Check <nil>, panic <nil>`, only this test. Previously 2026-09-25 — rang: the three naming cases, each `Check <nil>, panic <nil>`.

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
**Inject:** sdom/bracket_parser.go:BracketParser.try
@alarm-hash: f6f62d6ecf5bee45
**Pulled:** 2026-12-14 — rang, the rewind now in `try` after #55 moved it there. TestAnOpenerNeverClosedIsDemotedToText and some two dozen others: keeping the opener node, `( << ) >` renders with a doubled `<`.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red, re-pulled after R455 restructured `open`. Rewinding to one past the count failed `TestAnOpenerNeverClosedIsDemotedToText`: stream `T"a " O"<" T"<b " ...`, `unclosed 1, want none`, the record at offset 0; with it the other demotion tests, the enclosing-closer test, the JavaScript regex test and the corpus round-trip under js. Injected in place, restored from a file copy, `cmp` clean. *Earlier —* 2026-12-04 — Red. Rewinding to one past the count in `open` failed `TestAnOpenerNeverClosedIsDemotedToText`: stream `T"a " O"<" T"<b " ...`, `unclosed 1, want none`, and the record at offset 0. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; rang: this test (`unclosed 1, want none`), the four other demotion tests, and R356's demoting-group case. Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (`unclosed 1, want none`), the four other demotion tests, the markdown fixture test and the five reader tests. Previously 2026-09-07 — rang: this test and every other demotion test in the package, the fixture test, and the five reader tests — the opener survived the rewind everywhere. *Earlier —* 2026-12-04 — Red. Rewinding to one past the count in `open` failed `TestAnOpenerNeverClosedIsDemotedToText`: stream `T"a " O"<" T"<b " ...`, `unclosed 1, want none`, and the record at offset 0. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; rang: this test (`unclosed 1, want none`), the four other demotion tests, and R356's demoting-group case. Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (`unclosed 1, want none`), the four other demotion tests, the markdown fixture test and the five reader tests. Previously 2026-09-07 — rang: this test and every other demotion test in the package, the fixture test, and the five reader tests — the opener survived the rewind everywhere. — and the site has since moved, so this is history rather than a record.*
**Alarm:** 6

## Test: a demoted group's enclosure is re-read in the enclosing mode
**Purpose:** R346 — the rewind returns to the enclosing loop, so a closer of the enclosing group inside the demoted one is found
**Input:** the same table; the source `{a <b} c`
**Expected:** `{` pairs with `}`, `<` is demoted, and `Unclosed` is empty
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.3
**Code:** sdom/parser_test.go
**Fire alarm:** after the rewind, continue in the demoted group's own mode rather than returning. Red: `}` is not paired.
**Inject:** sdom/bracket_parser.go:BracketParser.open
@alarm-hash: c351cad0e25b5505
**Pulled:** 2026-12-14 — rang elsewhere, as on every pull: a second parseBody after the rewind in `open` failed the JavaScript regex and quote tests, the heading-depth and tilde-fence tests, TSXDecls and the lone-asterisk test, and panicked in TestTheMemoryIsAChoicePointPerCandidate (index -1), which aborted the package before this test. *Earlier —* 2026-12-14 — Red elsewhere, as on every pull; re-pulled after R455 restructured `open`. A second `parseBody` after the rewind left this test unreached — `sdom` panicked in the run assertion — and rang the markdown fixture test (`headings 5 items 4, want 5 and 5`; `demoted 6, want 8`), the depth test (`items 2 headings 0 indents 2`), the tilde-fence test, and the new lone-asterisk test (`items 1, want 40`). Injected in place, restored from a file copy, `cmp` clean. *Earlier —* 2026-12-04 — Red elsewhere, as on every pull: a second `parseBody` after the rewind in `open` left this test green, and rang the markdown fixture test (`headings 5 items 4, want 5 and 5`; `demoted 6, want 8`), the depth test (`items 2 headings 0 indents 2`) and now the tilde-fence test; in `sdom` it panicked in the run assertion, which teaches nothing. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; the second `parseBody` rang the markdown fixture test (`headings 5 items 4`, `demoted 7, want 8`) and the depth test — not this test, as before. Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; the second `parseBody` rang the markdown fixture test (items 4 want 5, demoted 7 want 8), the depth test, and the done and pending reader tests — not this test, whose `}` still pairs, as on the first pull. Previously 2026-09-07 — the injection is a second `parseBody` after the rewind; rang in the fixture test, the depth test, and the done and pending reader tests — not in this one, whose `}` is a code-mode any-close and lands either way. The assertion here is weaker than the property; the fixture test carries it. *Earlier —* 2026-12-04 — Red elsewhere, as on every pull: a second `parseBody` after the rewind in `open` left this test green, and rang the markdown fixture test (`headings 5 items 4, want 5 and 5`; `demoted 6, want 8`), the depth test (`items 2 headings 0 indents 2`) and now the tilde-fence test; in `sdom` it panicked in the run assertion, which teaches nothing. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; the second `parseBody` rang the markdown fixture test (`headings 5 items 4`, `demoted 7, want 8`) and the depth test — not this test, as before. Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; the second `parseBody` rang the markdown fixture test (items 4 want 5, demoted 7 want 8), the depth test, and the done and pending reader tests — not this test, whose `}` still pairs, as on the first pull. Previously 2026-09-07 — the injection is a second `parseBody` after the rewind; rang in the fixture test, the depth test, and the done and pending reader tests — not in this one, whose `}` is a code-mode any-close and lands either way. The assertion here is weaker than the property; the fixture test carries it.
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
**Inject:** sdom/bracket_parser.go:BracketParser.try
@alarm-hash: f6f62d6ecf5bee45
**Pulled:** 2026-12-14 — rang, the truncation now in `try` after #55 moved it there. TestADemotionInsideADemotedGroupIsRecordedOnce: three records, want two at offsets 2 and 5; also the remembered-demotion equivalence, memory and lone-asterisk tests.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red, re-pulled after R455 restructured `open`. Appending to the whole demoted list (with `_ = recorded`) failed `TestADemotionInsideADemotedGroupIsRecordedOnce`: three records, want two at offsets 2 and 5; also the markdown fixture test (`demoted 9, want 8`), the lone-asterisk test (`demoted 820`) and the equivalence test, since the remembered path keeps no inner records. Injected in place, restored from a file copy, `cmp` clean. *Earlier —* 2026-12-04 — Red. Appending to the whole demoted list in `open` (with `_ = recorded`) failed `TestADemotionInsideADemotedGroupIsRecordedOnce`: three records, want two at offsets 2 and 5. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; rang: this test (three records, want two) and the markdown fixture test (demoted 9, want 8). Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (three records, want two) and the markdown fixture test (demoted 9, want 8). Previously 2026-09-07 — rang: this test and the markdown fixture test. *Earlier —* 2026-12-04 — Red. Appending to the whole demoted list in `open` (with `_ = recorded`) failed `TestADemotionInsideADemotedGroupIsRecordedOnce`: three records, want two at offsets 2 and 5. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R356 put the stack push and pop in `open`; rang: this test (three records, want two) and the markdown fixture test (demoted 9, want 8). Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (three records, want two) and the markdown fixture test (demoted 9, want 8). Previously 2026-09-07 — rang: this test and the markdown fixture test. — and the site has since moved, so this is history rather than a record.*
**Alarm:** 9

## Test: the rewind keeps the live run true
**Purpose:** R350 — after a rewind to a `Text`, re-read bytes extend that run; after a rewind to a marker, they start a new one
**Input:** the demoting `<` group; the source `ab <cd` and the source `{}<cd`
**Expected:** the first parses to one `Text` rendering the whole source; the second to `{`, `}` and one `Text` rendering `<cd`
**Refs:** crc-ParserState.md
**Code:** sdom/parser_test.go
**Fire alarm:** leave the live run nil after every rewind. Red: the first source renders as two `Text` nodes.
**Inject:** sdom/parser.go:ParserState.Rewind
@alarm-hash: 2026ad2123a03e97
**Pulled:** 2026-12-04 — Red. Leaving the live run nil after every rewind in `Rewind` failed `TestTheRewindKeepsTheLiveRunTrue`: stream `T"ab " T"<cd"`, want one run. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test (`want one run`) and the four other demotion tests, every stream split at the marker. Previously 2026-09-07 — rang: this test and the four other demotion tests in the package, every stream split at the demoted marker.
**Alarm:** 10

## Test: BlankLineBound without DemoteUnclosed panics at construction
**Purpose:** R348 — either contradictory pair is a construction error naming the group
**Input:** a table whose one group sets `BlankLineBound` alone; one whose group sets `LineHeadUnbound` with `DemoteUnclosed` but not `BlankLineBound`
**Expected:** `NewBracketParser` panics with a message naming the flag, both times
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Fire alarm:** drop the check. Red: no panic.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestBlankLineBoundWithoutDemoteUnclosedPanics
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The `BlankLineBound` needs `DemoteUnclosed` check dropped from `check`, that check alone (the `LineHeadUnbound` check left in place): TestBlankLineBoundWithoutDemoteUnclosedPanics failed, `panic <nil>, want one naming BlankLineBound`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. Both R348 checks dropped: `panic <nil>, want one naming BlankLineBound` and `LineHeadUnbound`; Check agrees nowhere. *Earlier —* 2026-12-04 — Red. Dropping the `BlankLineBound` needs `DemoteUnclosed` check from `check` failed `TestBlankLineBoundWithoutDemoteUnclosedPanics`: `panic <nil>`. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: no panic, in this test and in `TestCheckReturnsWhatConstructionPanicsWith`. *Earlier —* 2026-09-30 — re-pulled after R362 changed `check`; rang: this test (`panic <nil>, want one naming BlankLineBound`) and `TestCheckReturnsWhatConstructionPanicsWith` (`BlankLineBound: Check <nil>, panic <nil>`). Previously 2026-09-25 — re-pulled after R359 added checks to `check`; rang: this test (`panic <nil>, want one naming BlankLineBound`) and `TestCheckReturnsWhatConstructionPanicsWith` (`BlankLineBound: Check <nil>, panic <nil>`). Previously 2026-09-12 — re-pulled by delegate after the checkpoint commit; rang: this test alone, `panic <nil>, want one naming BlankLineBound`. Previously 2026-09-07 — rang: this test alone, with the `BlankLineBound` check dropped.
**Alarm:** 11

## Test: BeforeOpen flanks an opener, wherever it is matched
**Purpose:** R362 — an Emacs Lisp character literal's `?` opens only at the start of a token, as a literal opener and as a pattern, in code mode and among a restricted group's `AllowedInner`
**Input:** a paren group, and a char-literal group — `?`, `AllowedInner` empty, the request's `CloseRegex`, `BeforeOpen` whitespace, brackets, quote, backquote, comma or `#` — once with `Open: {"?"}` and once with `OpenRegex: \?`; a restricted `[`…`]` group naming `?` in its `AllowedInner`. Sources `(eq c ?\))`, `(f-exists? x)`, `?a`, `[a? ?]]`
**Expected:** `(eq c ?\))` is `(`, text, the char group `?`/`\)`, and `)` closing the outer `(`; `(f-exists? x)` has no char group; `?a` opens one at the start of input; `[a? ?]]` has one char group, `?]`, and the vector closes on the last `]`
**Refs:** crc-BracketGroup.md, crc-BracketParser.md, seq-parse.md#1.1, seq-parse.md#2.2.3
**Code:** sdom/parser_test.go
**Fire alarm:** drop the `BeforeOpen` test from `matchGroupOpen`. Red: `(f-exists? x)` opens a char group at `?`, and inside the vector `a?` does too — both places, because both find openers through the one function.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: f19c4b091e33850b
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. Without the plain BeforeOpen test, TestBeforeOpenFlanksAnOpenerWhereverItIsMatched and the shell comment test fail (`echo a#b; x` opens a comment). *Earlier —* 2026-12-04 — Red, as briefed. Dropping the `BeforeOpen` test from `matchGroupOpen` failed `TestBeforeOpenFlanksAnOpenerWhereverItIsMatched`, `(f-exists? x)` and `[a? ?]]` each opening a char group at `?`, for literal `Open` and `OpenRegex` alike; also the Shell comment test (`#` mid-word opened) and the JavaScript regex test (division read as a literal). Restored; `cmp` clean. *Earlier —* 2026-12-04 — re-pulled after #47 added the `Owner` check at the head of the site; rang: `(f-exists? x)` and `[a? ?]]` opened a char group at `?` in both the `Open` and `OpenRegex` forms, only this test. Pulled by hand with a file backup, restored and compared clean. *Earlier —* 2026-09-27 — rang: this test, `(f-exists? x)` and `[a? ?]]` for both `Open` and `OpenRegex` (a char group at `a?`, closing on the space), and the shell test on four in-word sources.
**Alarm:** 12

## Test: a BeforeOpen that does not compile is a construction error
**Purpose:** R296, R362 — `check()` compiles `BeforeOpen` and names the group and the field
**Input:** a group whose `BeforeOpen` is `(`
**Expected:** `Check()` returns an error mentioning `BeforeOpen`, and `NewBracketParser` panics with the same text
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Fire alarm:** do not compile `BeforeOpen` in `check`. Red: `Check()` returns nil and nothing panics; the flanking test goes red too, since no pattern is stored.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestABeforeOpenThatDoesNotCompileIsAConstructionError
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The whole `BeforeOpen` compile block removed from `check`: TestABeforeOpenThatDoesNotCompileIsAConstructionError failed, `Check <nil>, panic <nil>, want the same error naming BeforeOpen`. Only the named test was run, alone; the flanking test was not run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang. In the full suite BeforeOpen left uncompiled panics first -- tokenBeforeOK dereferences the nil pattern for the JavaScript groups #55 added -- aborting the package before this test; run alone, TestABeforeOpenThatDoesNotCompileIsAConstructionError and the flanking test fail. *Earlier —* 2026-12-04 — Red. Not compiling `BeforeOpen` in `check` failed `TestABeforeOpenThatDoesNotCompileIsAConstructionError`: `Check <nil>, panic <nil>`. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: `Check <nil>, panic <nil>` here; the flanking test went red on all four cases, and so did `TestShellCommentOpensOnlyAtTheStartOfAWord` and the JavaScript regex-literal test, which lean on `BeforeOpen`. *Earlier —* 2026-09-27 — rang: this test (`Check <nil>, panic <nil>`), the flanking test and the shell test.
**Alarm:** 13

## Test: BeforeOpenSkipsSpace reads past whitespace
**Purpose:** R458 — `BeforeOpen` tests the last token before the opener, across newlines, and the start of input satisfies it
**Input:** a table of a paren group and a raw `/`…`/` group with `BeforeOpen` `[=(]`, `BeforeOpenSkipsSpace`, `DemoteUnclosed` and `LineBound`. Sources `x = /a/`, `x =` ⏎ `  /a/`, `f( /a/ )`, `/a/`, `a / b / c`, `(a) / b / c`
**Expected:** the first four open a slash group around `a`; the last two have none
**Refs:** crc-BracketGroup.md, crc-BracketParser.md
**Code:** sdom/parser_test.go
**Alarm:** 22
**Fire alarm:** ignore `BeforeOpenSkipsSpace` in `matchGroupOpen`, so `BeforeOpen` reads the rune just before the opener. Red: `x = /a/`, the two-line form and `f( /a/ )` open no group, the space being what it reads; `/a/` still opens, at the start of input.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: f19c4b091e33850b
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. Ignoring BeforeOpenSkipsSpace failed both skips-space tests, the JavaScript regex, keyword and JSX tests, TSXDecls, and the ark TypeScript counts. *Earlier —* 2026-12-04 — Red, as briefed. Ignoring `BeforeOpenSkipsSpace` in `matchGroupOpen` failed `TestBeforeOpenSkipsSpaceReadsPastWhitespace` on `x = /a/`, the two-line form and `f( /a/ )`, each `slash group false, want true` with its stream; it also failed `TestAJavaScriptRegexLiteralIsARawGroup`, whose literals after `=` and `(` stopped opening. Restored; `cmp` clean. *Earlier —* 2026-12-01 — rang: `x = /a/`, the two-line form and `f( /a/ )` opened no group, while `/a/` still did at the start of input; also the regex-literal language test on four sources and both TypeScript tests reading `appearance.ts`.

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
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestLineBoundAndSkipsSpaceNeedTheirPartners
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. Both R374 checks dropped from `check`: TestLineBoundAndSkipsSpaceNeedTheirPartners failed, `LineBound: Check <nil>, panic <nil>, want the same error naming it` and the same for BeforeOpenSkipsSpace. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. `LineBound: Check <nil>, panic <nil>` and the same for BeforeOpenSkipsSpace. *Earlier —* 2026-12-04 — Red. Dropping the `LineBound` check from `check` failed `TestLineBoundAndSkipsSpaceNeedTheirPartners`: `LineBound: Check <nil>, panic <nil>`. Only the `LineBound` half was injected this time. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-12-01 — rang: `LineBound: Check <nil>, panic <nil>` and the same for `BeforeOpenSkipsSpace`.

## Test: an owned group is never matched
**Purpose:** R391 — the bracket parser leaves a group whose `Owner` is not empty to the parser that emits it
**Input:** a synthetic table: `(` … `)` as code, and an owned group opening `@` and closing `;`, with `Owner: "x"`; sources `a @ b ; c`, `@b;` (the owned opener at byte 0) and `( @ )`; `NodeType` asked at each `@` and `;`
**Expected:** `render == src`; no `Opener` or `Closer` holds `@` or `;` — not at byte 0, not inside the parens, not as a stray; the parens pair; `NodeType` reports nothing at `@` and `;`
**Refs:** crc-BracketParser.md, crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 25
**Fire alarm:** remove the `Owner` check from `matchGroupOpen`. Red: `@` opens a group in all three sources, and `NodeType` reports it.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: f19c4b091e33850b
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. `a @ b ; c`: the owned `@` and `;` were matched, and NodeType reports at them; the indented-code test too. *Earlier —* 2026-12-04 — Red, as briefed. Removing the `Owner` check from `matchGroupOpen` failed `TestAnOwnedGroupIsNeverMatched` in all three sources (the owned `@` and `;` matched, and `NodeType` reported at `@`), and `TestAnIndentedCodeRegionIsOneGroup`'s mixed case. Restored; `cmp` clean. *Earlier —* 2026-12-04 — rang: without the `Owner` check in `matchGroupOpen`, `@` opened a group in all three sources (`;` closed it, and in `( @ )` it went unpaired), and `NodeType` answered at `@`, only this test. Pulled by hand on the uncommitted site with a file backup, restored and compared clean.

## Test: LineHead keeps an opener at a line head
**Purpose:** R401 — with `LineHead`, an opener matches only with spaces or tabs alone before it on its line
**Input:** a synthetic table: `(` … `)` in code mode, and a restricted group opening on a run of three or more `%`, `CloseIsOpen`, `RejectLongerCloses`, with `LineHead`; sources `%%%\nx\n%%%\n` (the opener at byte 0), `a\n  %%%\n( x\n  %%%\n` (an opener indented by spaces), `a\n\t%%%\n( x\n\t%%%\n` (one indented by a tab), and `a %%% (b)\n` (a run mid-line); `NodeType` asked at every `%%%`
**Expected:** `render == src`; the first three sources each hold one `%%%` group that pairs, with the paren inside it text; in the third, no `%` opens anything, the parens pair, and `NodeType` reports nothing at the mid-line run
**Refs:** crc-BracketParser.md, crc-BracketGroup.md, seq-parse.md
**Code:** sdom/parser_test.go
**Alarm:** 26
**Fire alarm:** drop the `LineHead` check from `matchGroupOpen`. Red: the mid-line `%%%` opens a group that runs to end of input, and `NodeType` reports it.
**Inject:** sdom/bracket_parser.go:BracketParser.matchGroupOpen
@alarm-hash: f19c4b091e33850b
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. Without the LineHead check in matchGroupOpen, `a %%% (b)` opens mid-line and NodeType reports it. *Earlier —* 2026-12-04 — Red, as briefed. Dropping the `LineHead` check from `matchGroupOpen` failed `TestLineHeadKeepsAnOpenerAtALineHead` on `"a %%% (b)\n"`: the mid-line `%%%` opened a group running to end of input (the stream mismatch), and the NodeType check fired with `NodeType reports "" at the mid-line run` — the empty quotes are the opener's Kind, since the test group sets none, so the line means it reported an opener there. Restored; `cmp` clean.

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

## Test: a heredoc body follows its line, oldest first
**Purpose:** R407, R408, R409 — an announcement queues, a newline at any depth opens the oldest body, and its closing line agrees with it
**Input:** `LangShell`, whose two forms are [test-Languages.md](test-Languages.md)'s; sources `cat <<EOF | while read l; do\nbody don't\nEOF\n\techo "$l"\ndone\n`, `cat <<a | cat <<b\none\na\ntwo\nb\n`, `cat <<a | (cat <<b)\none\na\ntwo\nb\n`, `f() {\n\tcat <<-'END'\n\tit's raw\n\tEND\n}\n` and the empty body `cat <<EOF\nEOF\n`
**Expected:** `render == src`; each announcement is an `Announcement`; each body is an `Opener` holding the newline, one `Text` of the body (none when empty) and a `Closer` holding the closing line, `\tEND` with its tab; in the first, the body sits inside the `while`, `do` is its separator and `done` pairs with it; in the second and third, `a`'s body comes first and `b`'s second
**Refs:** crc-BracketParser.md, seq-parse.md#4.4, seq-parse.md#4.5
**Code:** sdom/parser_test.go
**Alarm:** 29
**Fire alarm:** have `openBody` take the newest waiting announcement instead of the oldest. Red: in the two-body sources `b`'s body opens first, takes `one\na\ntwo\n` and closes on `b`, and `a`'s announcement waits for a body that never comes.
**Inject:** sdom/heredoc.go:BracketParser.openBody
@alarm-hash: 834c860bc94b521d
**Pulled:** 2026-12-04 — Red, after the simplification pass. Taking the newest waiting announcement in `openBody` failed `TestAHeredocBodyFollowsItsLineOldestFirst` on `"cat <<a | cat <<b\none\na\ntwo\nb\n"`: got `T"cat " A"<<a" T" | cat <<b" O"\n" T"one\na\ntwo\n" C"b" T"\n"` — `b`'s body took all of it, `a`'s waited for none — with 1 unclosed, 1 unpaired, 1 demoted; the `(cat <<b)` source failed the same way. Restored; `diff` clean.

## Test: nothing queues or opens inside a restricted group
**Purpose:** R408 — a newline inside a string on the announcement line opens nothing, and an announcement inside a string or a comment is text
**Input:** `LangShell`; sources `cat <<EOF "a\nb"\nbody\nEOF\n`, `echo "<<EOF"\nx='q'\n` and `# <<EOF\nx='q'\n`
**Expected:** in the first, the string holds `a\nb` and the body opens at the newline after it; in the other two there is no `Announcement`, and the `'q'` string pairs
**Refs:** crc-BracketParser.md, seq-parse.md#4
**Code:** sdom/parser_test.go
**Alarm:** 30
**Fire alarm:** have `parseRestricted` try the heredoc step as `parseCode` does. Red: the newline inside the string opens the body, and the strings and comment hold announcements.
**Inject:** sdom/bracket_parser.go:BracketParser.parseRestricted
@alarm-hash: 856f68bbd8d1a87f
@alarm-red: TestNothingQueuesOrOpensInsideARestrictedGroup
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. A heredoc step (`if bp.heredoc(st) { continue }`) added to `parseRestricted` before its hatches: TestNothingQueuesOrOpensInsideARestrictedGroup failed on two of its three sources. `cat <<EOF "a\nb"...`: got `O"\"" T"a" O"\n" T"b\"\nbody\n" C"EOF"`, the newline inside the string opening the body; `echo "<<EOF"...`: got `T"echo " O"\"" T"<<EOF\"\nx='q'\n"`, the string never closing. The comment source reported nothing. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. A heredoc step in parseRestricted: TestNothingQueuesOrOpensInsideARestrictedGroup fails on `cat <<EOF "a` and `echo "<<EOF"`. *Earlier —* 2026-12-04 — Red, after the simplification pass. Having `parseRestricted` try the heredoc step failed `TestNothingQueuesOrOpensInsideARestrictedGroup`: the newline inside the string opened the body (`O"\"" T"a" O"\n" T"b\"\nbody\n" C"EOF"`), and `"<<EOF"` inside a string announced, so the string never closed. Restored; `diff` clean.

## Test: a closing line agrees and ends its line
**Purpose:** R409 — a body's closer is a whole line agreeing with its announcement
**Input:** `LangShell`; sources `cat <<EOF\nEOFX\nEOF\n`, `cat <<EOF\nX EOF\nEOF\n`, `cat <<A\nB\nA\n`, `cat <<EOF\n\tEOF\nEOF\n` (a tab before the delimiter under `<<`) and `cat <<EOF\nEOF x\nEOF\n`
**Expected:** each body's text holds every line before the last, and its closer is the last line alone
**Refs:** crc-BracketParser.md, seq-parse.md#4.4.1
**Code:** sdom/parser_test.go
**Alarm:** 31
**Fire alarm:** drop the end-of-line condition from the closing-line match in `bodyCloser`. Red: `EOF x` closes its body on `EOF`, and ` x` is read as code. (`EOFX` cannot ring: `\w+` takes the whole word, which disagrees.)
**Inject:** sdom/heredoc.go:BracketParser.bodyCloser
@alarm-hash: 9d0ee640aa7e1b53
**Pulled:** 2026-12-04 — Red, after the simplification pass. Dropping `m[1] != len(line)` from `bodyCloser` failed `TestAClosingLineAgreesAndEndsItsLine` on `"cat <<EOF\nEOF x\nEOF\n"`: got `O"\n" C"EOF" T" x\nEOF\n"` — the body closed on the prefix of its line. Restored; `diff` clean.

## Test: a comment on the announcement line opens the body empty
**Purpose:** R410 — a closer ending in a newline, emitted while bodies wait, is followed by the body with an empty opener
**Input:** `LangShell`; source `cat <<EOF # note\nbody don't\nEOF\nm() { :; }\n`
**Expected:** the comment's `Closer` is `\n`; next an `Opener` with empty text, the body `body don't\n`, and the `Closer` `EOF`; `m`'s parens and braces pair; the array tiles the source and every node is faithful
**Refs:** crc-BracketParser.md, seq-parse.md#4.3.2
**Code:** sdom/parser_test.go
**Alarm:** 32
**Fire alarm:** have `bodyAfterCloser` return without opening. Red: the body is read as code, its apostrophe opens a string that swallows `EOF` and `m`'s brackets.
**Inject:** sdom/heredoc.go:BracketParser.bodyAfterCloser
@alarm-hash: fa6a32a460518ff2
**Pulled:** 2026-12-04 — Red, after the simplification pass. Returning at once from `bodyAfterCloser` failed `TestACommentOnTheAnnouncementLineOpensTheBodyEmpty`: the body was read as code, its apostrophe opened a string that swallowed `EOF` and `m`'s brackets (`T"body don" O"'" T"t\nEOF\nm() { :; }\n"`), 1 unclosed. Restored; `diff` clean.

## Test: a body never closed gives its announcement back
**Purpose:** R411, R420 — the body rewinds, the announcement becomes text where it stands, and nothing after it is re-read
**Input:** `LangShell`; sources `x=$((1<<2))\ny='q'\n` and `if [ $((1<<2)) ]; then\n  f() { :; }\nfi\nk() { :; }\n`
**Expected:** no `Announcement` survives; `1<<2` is one `Text` between the inner parens; in the second, `then` is a `Separator`, `fi` pairs with `if`, and both functions' brackets pair; `Demoted` names `<<2`, its run `1<<2`, at offset 1
**Refs:** crc-BracketParser.md, crc-ParserState.md, seq-parse.md#4.6
**Code:** sdom/parser_test.go
**Alarm:** 33
**Fire alarm:** drop the `giveBack` call from `openBody`'s failure path, which is what retexts the announcement. Red: the `Announcement` `<<2` survives, and nothing is demoted.
**Inject:** sdom/heredoc.go:BracketParser.openBody
@alarm-hash: 834c860bc94b521d
**Pulled:** 2026-12-04 — Red, after the simplification pass. Dropping the `giveBack` call from `openBody`'s failure path failed `TestABodyNeverClosedGivesItsAnnouncementBack` on `"x=$((1<<2))\ny='q'\n"`: got `T"1" A"<<2"` — the announcement survived — and `demoted []`. Restored; `diff` clean.

## Test: failed bodies cost linear time
**Purpose:** R412 — a failed scan is remembered, so a later body that could only fail the same way does not scan
**Input:** `LangShell`; `x=$((y<<2))\n` repeated 2,000 and 4,000 times, each parsed three times, the fastest kept
**Expected:** the 4,000-line parse takes under three times the 2,000-line one (linear is about two, the quadratic scan about four)
**Refs:** crc-BracketParser.md, seq-parse.md#4.6.1
**Code:** sdom/parser_test.go
**Alarm:** 34
**Fire alarm:** skip the memory lookup in `openBody`, so every failed body scans. Red: the ratio is about four.
**Inject:** sdom/heredoc.go:BracketParser.openBody
@alarm-hash: 834c860bc94b521d
**Pulled:** 2026-12-04 — Red, after the simplification pass. Skipping the memory lookup in `openBody` failed `TestFailedBodiesCostLinearTime`: 4,000 lines took 3.6 times 2,000 (1.64 s against 460 ms), the whole test 6.7 s. Restored; `diff` clean.

## Test: a demotion re-reads its announcements afresh
**Purpose:** R407, R346 — `open` restores the queue's head and tail with its rewind
**Input:** a synthetic table: the shell forms, and a line-bound, demoting group `/` … `/`; source `/ cat <<a\nbody\na\nz\n`
**Expected:** the `/` demotes at the newline; one `Announcement` `<<a`, one body `body\n` closed by `a`, and `z\n` is text; `Unclosed` and `Unpaired` are empty
**Refs:** crc-BracketParser.md, seq-parse.md#4.7
**Code:** sdom/parser_test.go
**Alarm:** 35
**Fire alarm:** have `try` leave the queue as it is when its group demotes. Red: the announcement dropped by the rewind stays queued and takes the body, so the re-read one finds no closing line and is given back — `<<a` is text, and the body's opener and closer pair with nothing in the index.
**Inject:** sdom/bracket_parser.go:BracketParser.try
@alarm-hash: f6f62d6ecf5bee45
**Pulled:** 2026-12-14 — rang, the queue reset now in `try` after #55 moved it there. `/ cat <<a`: 1 unclosed, 1 unpaired, and the re-read announcement has no body.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red, re-pulled after R455 restructured `open`. Leaving the queue alone when `open`'s group demotes failed `TestADemotionReReadsItsAnnouncementsAfresh` on `"/ cat <<a\nbody\na\nz\n"`: `1 unclosed, 1 unpaired, want none` and `the re-read announcement has no body`. Injected in place, restored from a file copy, `cmp` clean. *Earlier —* 2026-12-04 — Red, after the simplification pass. Leaving the queue alone when `open`'s group demotes failed `TestADemotionReReadsItsAnnouncementsAfresh` on `"/ cat <<a\nbody\na\nz\n"`: got `T"/ cat <<a" O"\n" T"body\n" C"a" T"\nz\n"` — the stale entry took the body and the re-read announcement was given back — with 1 unclosed, 1 unpaired, and no body for the announcement. Restored; `diff` clean. *Earlier —* 2026-12-04 — Red, after the simplification pass. Leaving the queue alone when `open`'s group demotes failed `TestADemotionReReadsItsAnnouncementsAfresh` on `"/ cat <<a\nbody\na\nz\n"`: got `T"/ cat <<a" O"\n" T"body\n" C"a" T"\nz\n"` — the stale entry took the body and the re-read announcement was given back — with 1 unclosed, 1 unpaired, and no body for the announcement. Restored; `diff` clean. — and the site has since moved, so this is history rather than a record.*

## Test: a give-back inside a demoting group keeps its rewind true
**Purpose:** R346, R349, R411 — a body given back from inside a demoting group opened after its announcement leaves that group's rewind, its queue and the demotion records right
**Input:** a copy of `LangShell` with a demoting code group `[` … `]` added; source `cat <<Z [\nbody\nmore\n`
**Expected:** one `Text` over the whole source; `Demoted` holds `<<Z` at offset 4, then `[` at offset 8, both anchored to that run
**Refs:** crc-BracketParser.md, seq-parse.md#4.6
**Code:** sdom/parser_test.go
**Alarm:** 37
**Fire alarm:** drop the frame-count shift from `giveBack`. Red: the `[` rewinds to its opener's old count, so the stream is not one run.
**Inject:** sdom/heredoc.go:BracketParser.giveBack
@alarm-hash: 11c58a7a7a4a703c
**Pulled:** 2026-12-04 — Red, after the simplification pass. Dropping the frame-count shift from `giveBack` failed `TestAGiveBackInsideADemotingGroupKeepsItsRewindTrue`: got `T"cat <<Z " O"[" T"\nbody\nmore\n"` instead of one run, and the `[` record at offset -1. Restored; `diff` clean.

## Test: an announcement on a last line stays one
**Purpose:** R413 — an announcement with no newline after it opens no body
**Input:** `LangShell`; source `cat <<EOF`
**Expected:** `Text` `cat `, then the `Announcement` `<<EOF`; `Body` of it is nil; nothing is demoted
**Refs:** crc-BracketParser.md, seq-parse.md#4.8
**Code:** sdom/parser_test.go

## Test: NodeType reports announcements and bodies
**Purpose:** R414 — an announcement is a marker with no kind; a body's opener carries its form's `Kind`
**Input:** `LangShell`, whose forms both carry `Kind: "heredoc"`; source `cat <<EOF\nx\nEOF\n`, `NodeType` asked at `<<` and at the first newline after the announcement is emitted
**Expected:** `("", true)` at `<<`; `("heredoc", true)` at the newline
**Refs:** crc-BracketParser.md
**Code:** sdom/parser_test.go

## Test: heredoc forms are checked at construction
**Purpose:** R415 — a form with an empty or uncompilable pattern, or with disagreeing named groups, is a construction error naming the form
**Input:** tables with one form each: an empty `OpenRegex`; an empty `CloseRegex`; `OpenRegex: "<<("`; `OpenRegex: "<<(?P<d>\\w+)"` with `CloseRegex: "(?P<e>\\w+)"`
**Expected:** `Check` returns an error naming the form for each, and `NewBracketParser` panics with it; `LangShell` checks clean
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Alarm:** 36
**Fire alarm:** drop the named-group agreement check for heredoc forms. Red: the disagreeing table checks clean.
**Inject:** sdom/bracket.go:checkHeredoc
@alarm-hash: e68c2a9d28d859c9
**Pulled:** 2026-12-04 — Red, after the simplification pass. Dropping the named-group agreement from `checkHeredoc` failed `TestHeredocFormsAreCheckedAtConstruction`: the `(?P<d>…)` / `(?P<e>…)` form checked clean, `Check() = <nil>`. Restored; `diff` clean.

## Test: a remembered demotion parses as reading the body does
**Purpose:** R455 — the remembered demotion is exactly the demotion reading the body gives, and a code-mode group is never remembered
**Input:** each source parsed twice, with the memory and without it: a table mirroring `LangMarkdown`'s four demoting groups, plus a `_` emphasis group naming the same hatches, over twelve lone-star list items, nested and mixed runs of `*`, `_`, `**`, code spans and strike, and items that do close; `LangJavaScript` over lines with a lone `/`; 3,000 random strings of up to 24 bytes over the markers, spaces, `x`, `-`, `(` and newlines; and a synthetic code-mode table over `{([ " } " ' " ' ] ) "`, where the `(` body fails while `{` is open below it and closes once `{` has demoted
**Expected:** for every source the two parses give the same node stream, the same node types and locations, the same `Demoted` records — marker, offset, and which run — and the same `Unclosed` and `Unpaired` counts; both round-trip and tile the source
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/parser_test.go
**Alarm:** 38
**Fire alarm:** let `try` remember a code-mode group too, by dropping `g.Restricted()` from `remembered`. Red: the synthetic source diverges — with the memory the `(` is demoted, without it the `(` and `[` pair.
**Inject:** sdom/bracket_parser.go:remembered
@alarm-hash: 3294e1f714689e49
**Pulled:** 2026-12-14 — rang, the condition now in `remembered` after #55 moved it there. The synthetic source diverges in TestARememberedDemotionParsesAsReadingTheBodyDoes.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red. Dropping `g.Restricted()` from `open`'s condition failed `TestARememberedDemotionParsesAsReadingTheBodyDoes` on the synthetic code-mode source alone: with the memory `(` and `{` are both demoted and three closers are unpaired; without it `(` and `[` pair and one closer is unpaired. Every markdown, JavaScript and random case still agreed. Injected in place, restored from a file copy, `cmp` clean. — and the site has since moved, so this is history rather than a record.*

## Test: the memory does not outlive its parse
**Purpose:** R455 — the memory belongs to one parse, so a parser used again does not demote by a fact about another source
**Input:** one `BracketParser` over the emphasis table, parsing `x *a\n` and then `x *a*\n`
**Expected:** the second parse pairs the emphasis: `T"x " O"*" T"a" C"*" T"\n"`
**Refs:** crc-BracketParser.md
**Code:** sdom/parser_test.go
**Alarm:** 39
**Fire alarm:** stop `Done` dropping the memory. Red: the second parse demotes the `*` at offset 2 as the first parse's memory says, and the stream is one run.
**Inject:** sdom/bracket_parser.go:BracketParser.Done
@alarm-hash: a85376f8c9aaaec4
**Pulled:** 2026-12-14 — Red. Removing `bp.unclosed = nil` from `Done` failed `TestTheMemoryDoesNotOutliveItsParse`: second parse `T"x *a*\n"`, one run, the emphasis demoted by the first parse's memory. Injected in place, restored from a file copy, `cmp` clean.

## Test: an opener met while a heredoc body waits is not remembered
**Purpose:** R455 — with a body waiting, a code-mode group inside a restricted one can open it at a newline, so the restricted body's outcome depends on the queue and must not be remembered
**Input:** `LangShell` with a restricted, demoting `*` group whose `AllowedInner` names itself and `(`; the source `*x<<a**xa\na\n(a\n`, found by a random search, parsed with the memory and without it
**Expected:** the two parses agree on the stream, the node types and places, the `Demoted` records and the `Unclosed` and `Unpaired` counts
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/parser_test.go
**Alarm:** 40
**Fire alarm:** drop `head == tail` from `try`'s condition. Red: with the memory the announcement `<<a` survives and its body opens; without it the announcement is given back and the first line is one run.
**Inject:** sdom/bracket_parser.go:BracketParser.try
@alarm-hash: f6f62d6ecf5bee45
**Pulled:** 2026-12-14 — rang, the condition now in `try` after #55 moved it there. TestAnOpenerMetWhileABodyWaitsIsNotRemembered fails on `*x<<a**xa`.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red, found past the list: the probe that dropped `head == tail` from `open`'s condition first diverged on this source in a 200,000-string random search, and this test was written from it. Dropping the term failed `TestAnOpenerMetWhileABodyWaitsIsNotRemembered`: with the memory `T"*x" A"<<a" T"**xa" O"\n" C"a" ...`, the body opened; without it `T"*x<<a**xa\n" ...`, the announcement given back. Nothing else rang. Injected in place, restored from a file copy, `cmp` clean. — and the site has since moved, so this is history rather than a record.*

## Test: BeforeOpenSkipsSpace reads the last token
**Purpose:** R458 — with `BeforeOpenSkipsSpace`, `BeforeOpen` matches the whole last token before the opener, past whitespace and newlines, so a word is read as a word
**Input:** a raw, demoting, line-bound `/` group with `BeforeOpen` `[=(]|return`; sources `return /a/`, `return` ⏎ ⏎ `  /a/`, `x.return /a/`, `xreturn /a/`, `returnx /a/`, `return$ /a/`, `n /a/`
**Expected:** the first three open a slash group around `a`; the last four have none
**Refs:** crc-BracketGroup.md, crc-BracketParser.md
**Code:** sdom/parser_test.go
**Alarm:** 41
**Fire alarm:** stop `check` wrapping a token-reading `BeforeOpen` in `^(?:…)`, so it matches any suffix of the token. Red: `xreturn /a/` opens a slash group.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestBeforeOpenSkipsSpaceReadsTheLastToken
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The `^(?:...)` wrap of a token-reading `BeforeOpen` removed from `check`: TestBeforeOpenSkipsSpaceReadsTheLastToken failed, `"xreturn /a/": slash group true, want false`, stream `T"xreturn " O"/" T"a" C"/"`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: TestAJavaScriptRegexOpensAfterAKeyword ("xreturn / 2 / 3" opened a regex) and TestBeforeOpenSkipsSpaceReadsTheLastToken ("xreturn /a/": slash group true, want false).

## Test: a name is shared and GroupFor answers the first
**Purpose:** R461 — a name several groups carry admits them all, in table order, wherever a list names it, and `GroupFor` answers the first that carries it
**Input:** `tagLang`, two `TAG` groups on `<` — one needing `>` and closing on `</>`, one closing on `/>` — whose children name `TAG`; `GroupFor("TAG")`, `GroupFor("VAL")`; sources `<a><b/>z</>` and `<a><b>c</>z</>`
**Expected:** `GroupFor("TAG")` is the first group, `GroupFor("VAL")` the value group; the child self-closes in the first source and pairs in the second, nothing unclosed or unpaired
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Alarm:** 42
**Fire alarm:** make `named` ignore `Name`. Red: `GroupFor("TAG")` is nil and the child elements are text.
**Inject:** sdom/bracket.go:BracketGroup.named
@alarm-hash: b2f77db00558861a
**Pulled:** 2026-12-14 — rang, as a construction panic rather than the GroupFor assertion: with Name ignored, LangJavaScript (SeparatedInner names CHILD-ELEMENT) and tagLang (AllowedInner names TAG) name groups no group carries, so check panics in TestIndexAgreesWithTheIndependentDerivation, TestDeclIndexTypeScriptStatements and TestANameIsSharedAndGroupForAnswersTheFirst before any assertion runs.

## Test: AllowedContent refuses a run
**Purpose:** R462 — a run the content pattern refuses fails the group there, and after a required separator the pattern no longer applies
**Input:** `firstLang` over `<<xx>>` and `<<y`; `tagLang` over `<a b="1">x/y!</>`
**Expected:** `<<xx>>` pairs; `<<y` is text with the `<<` demoted at 0; the element pairs with `x/y!` as children
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/parser_test.go
**Alarm:** 43
**Fire alarm:** let `content` advance one byte when the pattern refuses, as with no pattern. Red: `<<y` closes nothing but reads as an unclosed group, and the self-closing fallback stops working.
**Inject:** sdom/bracket_parser.go:content
@alarm-hash: fadf76658b981a55
**Pulled:** 2026-12-14 — rang: TestANameIsSharedAndGroupForAnswersTheFirst ("<a><b/>z</>") and TestTheContextPairsOverSharedOpeners ("<a>(<b/>)</>": 1 unpaired, want 0); TestAllowedContentRefusesARun itself stayed green.

## Test: a required separator comes once before the closer
**Purpose:** R463 — before the separator the group's closer is not its closer, after it the separator is not a separator, and a group that never meets it fails
**Input:** `sepLang`, a `[` group needing `|` before `]`, code mode on both sides, a `(` and a `{` that demotes; sources `[a|b|c]`, `[a]b|c]`, `[a] (b)`, `[a|(b)]`, `[a{b]c}|d]`, `[a(b]c)|d]`
**Expected:** `[a|b|c]` has one separator and `b|c` as text; `[a]b|c]` passes the first `]` as a stray and closes on the last; `[a] (b)` demotes the `[`; `[a|(b)]` pairs the paren after the separator; in `[a{b]c}|d]` and `[a(b]c)|d]` a `]` inside the head's inner group is a stray, the inner group closes on its own closer, and the context agrees (nothing unclosed, one unpaired); and the context pairs `[a]b|c]`'s group with its last `]`, not the head's
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/parser_test.go
**Alarm:** 44
**Fire alarm:** make `closerLive` true before the separator. Red: in `[a{b]c}|d]` the `]` ends the `{` early and it demotes. Only a demoting inner group shows it: the head's own closer never consults `closerLive`, and a non-demoting inner group ended early emits the same nodes.
**Inject:** sdom/bracket_parser.go:frame.closerLive
@alarm-hash: b631a00ddf20c2df
**Pulled:** 2026-12-14 — rang: TestARequiredSeparatorComesOnceBeforeTheCloser at "[a{b]c}|d]" -- the `]` ended the `{` early and it demoted. The earlier `[a]b|c]` case could not ring: the head's own closer never consults closerLive, and a non-demoting inner group ended early emits the same nodes.

## Test: SeparatedInner governs the children
**Purpose:** R464 — after the separator the body is read in `SeparatedInner`'s mode: its hatches open, nothing else does, and an enclosing closer does not end a restricted body
**Input:** `tagLang`, whose children name `TAG` and `(`; sources `<a>[x](y)</> [z]` and `(<a>x)y</>)`
**Expected:** inside the element `[x]` is text and `(y)` pairs, outside `[z]` pairs; in the second the `)` inside the children is text and the outer parens pair
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/parser_test.go
**Alarm:** 45
**Fire alarm:** read the children with the head's hatches instead of `SeparatedInner`'s. Red: `(y)` is text and the child elements of the shared-name test stop opening.
**Inject:** sdom/bracket_parser.go:BracketParser.parseBody
@alarm-hash: 7f17c32550796cf5
@alarm-red: TestSeparatedInnerGovernsTheChildren
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. In `parseBody` the children phase built with the head's hatches (`bp.pats.inner[i], g.Restricted()`) instead of `SeparatedInner`'s: TestSeparatedInnerGovernsTheChildren failed on `<a>[x](y)</> [z]`, got `S">" T"[x](y)" C"</>"`, want `T"[x]" O"(" T"y" C")"`. Only the named test was run; the shared-name test was not. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: TestSeparatedInnerGovernsTheChildren (`<a>[x](y)</> [z]`) and TestANameIsSharedAndGroupForAnswersTheFirst.

## Test: the head and separator fields are checked at construction
**Purpose:** R465 — `AllowedContent` or `RequiredSeparator` without `DemoteUnclosed`, and `SeparatedInner` without a separator or naming a group no group carries, are construction errors naming the field
**Input:** four one-group tables, one per error; `tagLang`
**Expected:** `Check` returns an error naming the field and `NewBracketParser` panics with it; `tagLang` checks clean
**Refs:** crc-BracketLang.md
**Code:** sdom/parser_test.go
**Alarm:** 46
**Fire alarm:** drop the check that `SeparatedInner` needs `RequiredSeparator`. Red: that table checks clean.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestTheHeadAndSeparatorFieldsAreCheckedAtConstruction
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. The `SeparatedInner` needs `RequiredSeparator` check dropped from `check`: TestTheHeadAndSeparatorFieldsAreCheckedAtConstruction failed, `SeparatedInner: Check <nil>, panic <nil>, want the same error naming SeparatedInner`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: TestTheHeadAndSeparatorFieldsAreCheckedAtConstruction -- "SeparatedInner: Check <nil>, panic <nil>, want the same error naming SeparatedInner".

## Test: a failed group gives its opener to the next
**Purpose:** R466 — a failed candidate gives its opener to the next that matches there; when all fail the opener is text and the first candidate's demotion is recorded; a group that does not demote ends the search
**Input:** `tagLang` over `<a b/>` and `<a <`; `firstLang` over `<<y>` and `<<y`; a table of a non-demoting `<…>` before a `<…]`, over `<a]`
**Expected:** `<a b/>` self-closes after the paired form fails on `/`; `<<y>` opens the `<` group after `<<` fails; `<<y` records `<<`; `<a <` records both `<`; `<a]` leaves `<` unclosed and `]` unpaired, the second group never tried
**Refs:** crc-BracketParser.md, seq-parse.md#2.2.3
**Code:** sdom/parser_test.go
**Alarm:** 47
**Fire alarm:** make `open` demote after the first failed candidate without trying the next. Red: `<a b/>` and `<<y>` become text with a demotion.
**Inject:** sdom/bracket_parser.go:BracketParser.open
@alarm-hash: c351cad0e25b5505
**Pulled:** 2026-12-14 — rang: TestAFailedGroupGivesItsOpenerToTheNext ("<a b/>" became text), TestJavaScriptReadsJSX ("x(<A/>)y") and TestANameIsSharedAndGroupForAnswersTheFirst.

## Test: the memory is a choice point per candidate
**Purpose:** R467 — with the memory a parse is the parse reading every body gives, and nested failing candidates are read once each rather than once per enclosing failure
**Input:** 3,000 random strings each over `tagLang`, `sepLang` and `firstLang`, parsed with the memory and without it; `x ` followed by twenty unclosed `<a>` under `tagLang`
**Expected:** every pair of parses agrees on stream, node places, demotions and counts; the twenty elements parse in under 500 ms (measured 2026-12-14: 0.24 ms with the memory, 2 s without)
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.4
**Code:** sdom/parser_test.go
**Alarm:** 48
**Fire alarm:** make `remembered` false for a group with a required separator. Red: the twenty elements take about 2 s.
**Inject:** sdom/bracket_parser.go:remembered
@alarm-hash: 3294e1f714689e49
**Pulled:** 2026-12-14 — rang: TestTheMemoryIsAChoicePointPerCandidate -- twenty nested unclosed elements took about 890ms, over the bound.

## Test: a separated frame is searched in its children's mode
**Purpose:** R356, R464 — after its separator a group is read in `SeparatedInner`'s mode, and the closer search from a group inside it reads it in that mode too, so a code-mode child sees the closers below it
**Input:** `headLang`, a `[` needing `|`, raw before it and code after, and non-demoting `(` and `{`; the source `(x[a|b{c)d}e])`
**Expected:** the `{` is cut at the `(`'s closer, the `[` with it, and the `[` demotes: `O"(" T"x[a|b" O"{" T"c" C")" T"d" C"}" T"e]" C")"`, the demotion at offset 1, one unclosed and two unpaired
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.2
**Code:** sdom/parser_test.go
**Alarm:** 56
**Fire alarm:** have `frame.restricted` ignore the separator and answer from `AllowedInner` alone. Red: the search stops at the separated `[`, so the `{`, the `[` and the `(` each close on their own closers. Found past the list: no alarm named the site.
**Inject:** sdom/bracket_parser.go:frame.restricted
@alarm-hash: dce41d377dd269e5
**Pulled:** 2026-12-14 — rang: TestASeparatedFrameIsSearchedInItsChildrensMode on `(x[a|b{c)d}e])` -- the stream departed from the pinned one; no other test objected, which is how the site was found: the whole suite was green under this injection before the test existed.

## Test: a line beginning with the bound pattern bounds a demoting group
**Purpose:** R480, R482 — a `BoundBefore` group ends unclosed at a newline whose next line begins with a match, in code mode and restricted; a match further along a line bounds nothing; a fence takes no such bound
**Input:** the `<` group, blank-line bound, with `BoundBefore` a dash and a space after any spaces or tabs, in code mode and with an empty `AllowedInner`: over `a <b`, a newline, `- c> d`, and the same with the dash indented; the same sources with no `BoundBefore`; sources whose next line holds the dash further along, holds a dash with no space, or whose own line holds it; with `LineHeadUnbound` too, over an opener at a line head and one mid-line
**Expected:** with the field `<` is demoted at offset 2 and the text runs on whole, `>` landing as a stray closer in code mode; without it the group pairs across the line; a line that only holds the match further along pairs; the line-head opener pairs and the mid-line one is demoted
**Refs:** crc-BracketGroup.md, crc-BracketParser.md, seq-parse.md#3.4.1
**Code:** sdom/parser_test.go
**Tests:** TestALineBeginningWithTheBoundPatternBoundsADemotingGroup
**Alarm:** 57
**Fire alarm:** make `lineBeginsAt` report false. Red: every bounded source reads nothing demoted, where the test wants the `<` at offset 2, and its stream holds an opener.
**Inject:** sdom/bracket_parser.go:lineBeginsAt
@alarm-hash: d4d0c3743b448dd9
@alarm-red: TestALineBeginningWithTheBoundPatternBoundsADemotingGroup
**Pulled:** 2026-12-18 — red. `lineBeginsAt` made to return false: TestALineBeginningWithTheBoundPatternBoundsADemotingGroup failed on every bounded source, restricted and not (`restricted false, "a <b\n- c> d": stream T"a " O"<" T"b\n- c" C">" T" d"` and `demoted [], want `<` at offset 2`), and on `exempt but mid-line: 0 demoted, want the span`. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: the bound pattern is anchored at the line's first byte
**Purpose:** R480 — a match further along the next line is no bound
**Input:** the sources of the test above whose next line holds `- ` after other text
**Expected:** the group pairs; nothing is demoted
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Tests:** TestALineBeginningWithTheBoundPatternBoundsADemotingGroup
**Alarm:** 58
**Fire alarm:** compile `BoundBefore` bare instead of through `anchored`, so it matches anywhere in the rest of the document. Red: `"a <b\nc - d> e": 1 demoted, 1 unpaired, want a pair`.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestALineBeginningWithTheBoundPatternBoundsADemotingGroup
**Pulled:** 2026-12-18 — red. `BoundBefore` compiled bare with `regexp.Compile` instead of through `anchored`: TestALineBeginningWithTheBoundPatternBoundsADemotingGroup failed on the mid-line source alone, `restricted false, "a <b\nc - d> e": 1 demoted, 1 unpaired, want a pair` and `restricted true, ...: 1 demoted, 0 unpaired, want a pair`. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: a line bounds every open group that names it
**Purpose:** R480 — a group bounded inside a group the same line bounds: both demote, each recorded once, and the enclosing loop reads the line
**Input:** two demoting groups, `<` and `[`, both blank-line bound with `BoundBefore` a dash and a space, and a plain `{` group, over `a <b [c`, a newline, `- {d}] e> f`
**Expected:** one text run to the brace, the brace group paired, both closers stray; `Demoted` holds `<` then `[`
**Refs:** crc-BracketParser.md, seq-parse.md#3.4.1
**Code:** sdom/parser_test.go
**Tests:** TestALineBoundsEveryOpenGroupThatNamesIt
**Alarm:** 59
**Fire alarm:** pass a nil pattern in the phase of a body read in code mode only, by building the phase in `parseBody` with nil when the group is not restricted. Red: the stream holds `O"<"` and `O"["` and nothing is demoted.
**Inject:** sdom/bracket_parser.go:BracketParser.parseBody
@alarm-hash: 7f17c32550796cf5
@alarm-red: TestALineBoundsEveryOpenGroupThatNamesIt
**Pulled:** 2026-12-18 — red. In `parseBody` the hoisted local `before` set to nil when the group is not restricted (one place since the simplifier hoisted it): TestALineBoundsEveryOpenGroupThatNamesIt failed, `stream T"a " O"<" T"b " O"[" T"c\n- " O"{" T"d" C"}" C"]" T" e" C">" T" f"` and `demoted [], want < then [`. Only the named test was run. Restored from a file copy; `cmp` clean.

## Test: BoundBefore without BlankLineBound, or not compiling, panics at construction
**Purpose:** R481 — each is a construction error naming the group, and `Check` returns what construction panics with
**Input:** a demoting group with `BoundBefore` and no `BlankLineBound`; a blank-line-bound one whose `BoundBefore` is an unclosed parenthesis; a well-formed one
**Expected:** `NewBracketParser` panics naming `BoundBefore needs BlankLineBound`, then naming the field with the compile error; the well-formed group constructs; `Check` agrees with the panic for both
**Refs:** crc-BracketGroup.md
**Code:** sdom/parser_test.go
**Tests:** TestBoundBeforeWithoutBlankLineBoundOrNotCompilingPanics, TestCheckReturnsWhatConstructionPanicsWith
**Alarm:** 60
**Fire alarm:** drop the `BlankLineBound` check from the `BoundBefore` block. Red: `panic <nil>, want one naming BoundBefore needs BlankLineBound`.
**Inject:** sdom/bracket.go:BracketLang.check
@alarm-hash: 53efcd3a217346a2
@alarm-red: TestCheckReturnsWhatConstructionPanicsWith, TestBoundBeforeWithoutBlankLineBoundOrNotCompilingPanics
**Pulled:** 2026-12-18 — red. The `BlankLineBound` check dropped from the `BoundBefore` block of `check`: TestBoundBeforeWithoutBlankLineBoundOrNotCompilingPanics failed, `panic <nil>, want one naming BoundBefore needs BlankLineBound`, and TestCheckReturnsWhatConstructionPanicsWith, `BoundBefore needs: Check <nil>, panic <nil>, want the same error from both`. Only the two named tests were run. Restored from a file copy; `cmp` clean.
