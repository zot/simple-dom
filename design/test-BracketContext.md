# Test Design: BracketContext
**Source:** crc-BracketContext.md

## Test: pairing is recorded both ways
**Purpose:** R82, R83
**Input:** `a {b [c] d} e`
**Expected:** each `Opener` names its own `Closer` and each `Closer` its own
`Opener`, for both pairs, with no crossing
**Refs:** crc-BracketContext.md, seq-pair.md#1.2
**Code:** sdom/context_test.go

## Test: every node knows its enclosing opener
**Purpose:** R84 — including text, separators and nested openers
**Input:** a nested document with text at each depth
**Expected:** each node reports the innermost opener containing it; nodes at top
level report none
**Refs:** crc-BracketContext.md, seq-pair.md#1.3
**Code:** sdom/context_test.go
**Alarm:** 1
**Fire alarm:** In `BracketContext.rebuild`, push the opener onto the stack *before* calling `enclose` on it rather than after — the same defect as the original, moved to where the stack now lives (retargeted 2026-09-12, Bill). Red: an opener records **itself** as its own enclosing opener instead of the one containing it. The bytes, the tiling and the pairing are untouched. ~~so this is silent everywhere else~~ — **corrected 2026-09-01: it is now the loudest alarm in the suite**, because the rest of this sentence came true: it *would quietly corrupt any layer walking enclosure to find scope*, and Item 4 built one.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestEveryNodeKnowsItsEnclosingOpener, TestIndexAgreesWithTheIndependentDerivation, TestTheIndexAgreesWithARescanPerNode, TestGroupOfResolvesAMarkerWithWhatEnclosesIt, TestASeparatorInsideTheNameNodeIsCrossed, TestLuaAnnouncesTwoWays, TestEveryPassIsOneWindow, TestEveryPassIsOneWindow/lua, TestALuaFunctionKeepsItsGroup
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: enclosing each opener in itself, by pushing it before `enclose` reads the top of the stack, failed `TestEveryNodeKnowsItsEnclosingOpener`, `TestIndexAgreesWithTheIndependentDerivation`, `TestTheIndexAgreesWithARescanPerNode` with five more, the new `TestGroupOfResolvesAMarkerWithWhatEnclosesIt` among them. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Pushing the opener in `rebuild` before enclosing it failed `TestEveryNodeKnowsItsEnclosingOpener`: `node 1 ("{"): enclosed by node 1 ("{"), want none`, and node 3 likewise. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R355 added a branch to `rebuild`; rang: this test (`node 1 ("{"): enclosed by node 1 ("{"), want none`), both cross-checks, and the Lua declaration tests (`want "function[foo] "`). Previously 2026-09-12 — retargeted to `rebuild` and pulled by delegate; rang: this test (`node 1 ("{"): enclosed by node 1`), the independent-derivation and rescan cross-checks, and two Lua declaration tests reading top level as `Enclosing == nil`. Previously 2026-09-05 — **not re-pulled, and the prescription no longer applies:** `open` keeps no stack — the enclosing link is derived by `rebuild` from the finished array — so there is nothing to push before emitting. The site changed only in signature this day (the opener's text now rides to `parseBody`). The alarm needs a new injection against `rebuild`'s enclosing derivation, or retiring; Bill decides. Previously 2026-09-01 — re-pulled after the vocabulary pass and rang **far louder than at any previous pull** — not because the property moved, but because the coverage grew into the hazard this alarm had already named. **13 failures across both packages:** this test, the corpus cross-check, and **eleven declaration tests** in `sdom/schema`, ending with `TestADeclarationPassIsAdditive` reporting **0 declarations over 24 files** against an independent count of 251. The mechanism is exactly the one the prose predicted: the declaration pass reads *top level* as `Enclosing(n) == nil`, so an index where every opener encloses itself leaves **nothing** top-level and the whole layer sees an empty document. On 2026-08-30 that consumer did not exist. Previously 2026-08-31 — re-pulled after the parser rename and rang again, on the same two tests — this one and the cross-check. The rename moved no property; only symbols changed name. Originally 2026-08-30 — rang, and wider than designed. This test failed and so did the cross-check, **in the opposite column** from the alarm above: pairs equal at 316, enclosings 974 vs 962. The blast radius is larger than predicted, because ~~`take` flushes pending text *before* emitting~~ (2026-09-03: the text run is already in the array when the opener is emitted): pushing first means the text **preceding** an opener is attributed to it as well. The failure output also showed this test's message was lossy — it printed nil-ness rather than which node, so a real failure could read `got true, want true`. Message rewritten afterwards to name the node; the assertion is unchanged, so this record stands.

## Test: an independent derivation agrees, over the corpus
**Purpose:** R418 — the check that makes the index a fact rather than an assertion
**Input:** every corpus file under each shipped language, and under a code table whose
backtick-run group rejects longer closes (no shipped code table does; the corpus yields six
rejected runs in three files under it); every link the context
reports through its **public accessors**, against the same links derived by a stack
walk written in the test rather than in the library — which resolves an opener to every
group that can have read its bytes, up to the first that does not demote (R471)
**Expected:** the two agree for every node of every file. **This is the test that
would catch a wrong index**; nothing else in the suite derives the links twice
**Note:** the second derivation lives outside the library on purpose. An index
checked by code sharing its author, its file and its helpers is checked by
something liable to share its misconceptions. What the library owes is that the
answer is reproducible from the array; proving it is a consumer's job, and a test
is a consumer.

## Test: a rejected run ends its group in the index
**Purpose:** R355 — the derivation ends a group wherever the parse did
**Input:** a parenthesis holding a two-backtick span that meets a three-backtick run, then text and the closing parenthesis, over a code table whose run group rejects longer closes
**Expected:** the parenthesis's closer is the closing parenthesis; the text after the rejected run is enclosed by the parenthesis; the span alone is unclosed and the three-backtick run alone is unpaired
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 9
**Fire alarm:** drop the rejected-run branch from `rebuild`, so the ended span stays on the stack. Red: this test (the parenthesis's closer is nil; the parenthesis is unclosed and its closer unpaired), the markdown emphasis case, and the corpus agreement check under the rejecting table, since the independent walk still ends the span.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestIndexAgreesWithTheIndependentDerivation, TestARejectedRunEndsItsGroupInTheIndex, TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: deleting the rejected-run branch in `rebuild` failed `TestARejectedRunEndsItsGroupInTheIndex`, `TestIndexAgreesWithTheIndependentDerivation`, `TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Dropping the rejected-run branch from `rebuild` failed `TestARejectedRunEndsItsGroupInTheIndex`: the paren closer nil, the text after the run enclosed by the span, unclosed the paren and the two-backtick span, unpaired the three-backtick run and the paren's closer. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — rang: this test, `TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired` (`the emphasis is unclosed; unpaired 2, unclosed 2`), and the agreement check (`../design/test-Markdown.md under rejecting: the two derivations disagree on an enclosing opener`). Past the list the same day: dropping the `RejectLongerCloses` guard from `rejects` left everything green, because a parse never emits a longer run as a closer under a group that does not reject; the guard matters only for an array built or edited by hand.

## Test: the independent walk ends a rejected group too
**Purpose:** R355, R418 — the corpus agreement check reaches the rejected-run rule, rather than two derivations sharing an omission
**Input:** the corpus agreement check above, under the rejecting table
**Expected:** the two derivations agree
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 10
**Fire alarm:** drop the rejected-run branch from the test's own walk, leaving the library's in place. Red: the agreement check alone, on a file under the rejecting table.
**Inject:** sdom/context_test.go:independentLinks
@alarm-hash: 767686c4167e9268
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the oracle (R463, R471). Dropping the rejected-run branch from the walk failed only the agreement check: `context_test.go under rejecting: the two derivations disagree on a closer`. *Earlier —* 2026-12-04 — Red, re-pulled after #49 added the heredoc queue to `independentLinks`. Dropping the rejected-run branch from the test's own walk failed the agreement check alone: `../design/test-Markdown.md under rejecting: the two derivations disagree on an enclosing opener`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-09-25 — re-pulled after R360 changed `independentLinks`; rang: the agreement check alone, `context_test.go under rejecting: the two derivations disagree on a closer`. Previously 2026-09-25 — rang: the agreement check alone, `../design/test-Markdown.md under rejecting: the two derivations disagree on an enclosing opener`.

## Test: an enclosing closer ends the groups between
**Purpose:** R356, R357 — a closer of an enclosing group closes it from inside a child, and the derivation pairs it the same way
**Input:** a code table with a demoting angle group, a restricted string that admits braces, and three code brackets; seven sources: one group between, nested so the nearest enclosing group wins, a demoting group between, a restricted string between, a stray with nothing enclosing it, a group already closed that must not enclose, and Lua's `end` through an unclosed parenthesis; and one group between in every shipped table whose parenthesis and brace are both code-mode groups (Go, JavaScript, TypeScript, Lua, Python and shell; Pascal's brace is a comment)
**Expected:** per source, each opener's closer or none, the unpaired closers and the demoted markers, as hand-written in the test; every source round-trips
**Refs:** crc-BracketParser.md, crc-BracketContext.md, seq-parse.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 11
**Fire alarm:** make the parser's `enclosingCloses` always false, so a child never returns for an enclosing closer. ~~Red: this test on every case but the stray.~~ Corrected by pulling it: red **only on the demoting case**. For code brackets the array is the same either way — the child keeps the closer as a stray, and the derivation pairs it with the enclosing group just the same — so the parser's half of R356 shows only where ending early changes how later bytes are read.
**Inject:** sdom/bracket_parser.go:BracketParser.enclosingCloses
@alarm-hash: 5ce18f2dca51906d
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. The parser's enclosingCloses always false failed TestAnEnclosingCloserEndsTheGroupsBetween on the demoting case (`( < ) >` pairs as `() <- | > |`) and TestAPatternCloserAgreesWithItsOpener on the template enclosing block. *Earlier —* 2026-09-25 — rang: `a demoting group between is demoted: "( < ) >" pairs as "() <- | > |"`, only that case.

## Test: an enclosing closer ends the groups between — the parser stops at a restricted group
**Purpose:** R356 — the parser's search never passes below a parse-restricted group
**Input:** the case table above
**Expected:** as above
**Refs:** crc-BracketParser.md, seq-parse.md
**Code:** sdom/context_test.go
**Alarm:** 12
**Fire alarm:** drop the parse-restricted stop from the parser's search. Red: the restricted case, the brace ending at the parenthesis's closer and the string reading it as text.
**Inject:** sdom/bracket_parser.go:BracketParser.enclosingCloses
@alarm-hash: 5ce18f2dca51906d
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. Without the parse-restricted stop, `( "{ ) } " )` pairs as `() "" {- | |`, want `() "" {} | ) |`. *Earlier —* 2026-09-25 — rang: the restricted case, the brace left unclosed and the parenthesis's closer read as string text.

## Test: an enclosing closer ends the groups between — the derivation pairs it
**Purpose:** R357 — `rebuild` pairs an enclosing closer as the parse did
**Input:** the case table above
**Expected:** as above
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 13
**Fire alarm:** drop the enclosing-closer branch from `rebuild`. Red: this test, the enclosing closer reported unpaired, and the corpus agreement check, since the independent walk still pairs it.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestIndexAgreesWithTheIndependentDerivation, TestAnEnclosingCloserEndsTheGroupsBetween, TestAPatternCloserAgreesWithItsOpener, TestASeparatedFrameIsSearchedInItsChildrensMode, TestDeclIndexPageBlocks, TestDeclIndexPageOrder
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: deleting the enclosing-closer branch in `rebuild` failed `TestAnEnclosingCloserEndsTheGroupsBetween`, `TestIndexAgreesWithTheIndependentDerivation` with four more. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Dropping the enclosing-closer branch from `rebuild` failed `TestAnEnclosingCloserEndsTheGroupsBetween`: `"( { )" pairs as "(- {- | ) |"`, the nearest-wins case, and Lua's `end` through a parenthesis, under every shipped language. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — rang: three cases (`"( { )" pairs as "(- {- | ) |"`, the nearest-wins case, and Lua's `end` unpaired), and the agreement check (`lang_test.go under rejecting: the two derivations disagree on a closer`).

## Test: an enclosing closer ends the groups between — the derivation stops at a restricted group
**Purpose:** R357 — the derivation's search never passes below a parse-restricted group
**Input:** the case table above
**Expected:** as above
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 14
**Fire alarm:** drop the parse-restricted stop from the derivation's search. Red: the restricted case, the stray parenthesis paired with the outer one through the string.
**Inject:** sdom/context.go:BracketContext.enclosingCloses
@alarm-hash: 080fb8c3e34f66cb
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the site. Without the derivation's restricted stop, `( "{ ) } " )` pairs as `() "- {- | } " ) |`, and the agreement check disagrees on parser_test.go under js. *Earlier —* 2026-09-25 — rang: the restricted case, the stray parenthesis paired through the string, leaving the string and the brace unclosed.

## Test: an enclosing closer ends the groups between — a closed group encloses nothing
**Purpose:** R356 — the parser's stack holds only the groups open around the position; a closed group's frame is gone
**Input:** the case table above, the closed-group case
**Expected:** as above
**Refs:** crc-BracketParser.md, seq-parse.md
**Code:** sdom/context_test.go
**Alarm:** 15
**Fire alarm:** drop the pop after `parseBody` in `try`, so a closed group's frame leaks. Red: the closed-group case, the angle group ended and demoted by the closed brace's closer. Found past the list: before that case existed the leak was silent, since for code brackets the array is the same either way.
**Inject:** sdom/bracket_parser.go:BracketParser.try
@alarm-hash: f6f62d6ecf5bee45
**Pulled:** 2026-12-14 — rang, the pop now in `try` after #55 moved it there. The full suite panicked first (slice bounds out of range in TestIndexAgreesWithTheIndependentDerivation and in schema), aborting the package; run alone, TestAnEnclosingCloserEndsTheGroupsBetween failed on its own case: `{ } < } >` pairs as `{} | } > | <`, want `{} <> | } |`.
*Pulled at `sdom/bracket_parser.go:BracketParser.open` — 2026-12-14 — Red, re-pulled after R455 restructured `open`. Dropping the pop after `parseBody` failed `TestAnEnclosingCloserEndsTheGroupsBetween`: `a closed group no longer encloses: "{ } < } >" pairs as "{} | } > | <"`; it also failed the demotion tests, the R412 timing test, and panicked the equivalence test and the markdown package on a slice bound. Injected in place, restored from a file copy, `cmp` clean. *Earlier —* 2026-12-04 — Red. Dropping the pop after `parseBody` in `open` failed `TestAnEnclosingCloserEndsTheGroupsBetween`: `a closed group no longer encloses: "{ } < } >" pairs as "{} | } > | <"`, only that case. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — rang: `a closed group no longer encloses: "{ } < } >" pairs as "{} | } > | <"`, only that case. *Earlier —* 2026-12-04 — Red. Dropping the pop after `parseBody` in `open` failed `TestAnEnclosingCloserEndsTheGroupsBetween`: `a closed group no longer encloses: "{ } < } >" pairs as "{} | } > | <"`, only that case. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — rang: `a closed group no longer encloses: "{ } < } >" pairs as "{} | } > | <"`, only that case. — and the site has since moved, so this is history rather than a record.*

## Test: the independent walk pairs an enclosing closer too
**Purpose:** R357, R418 — the corpus agreement check reaches the enclosing-closer rule
**Input:** the corpus agreement check, under every shipped code table and the rejecting table
**Expected:** the two derivations agree
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 16
**Fire alarm:** drop the enclosing-closer search from the test's own walk. Red: the agreement check alone.
**Inject:** sdom/context_test.go:independentLinks
@alarm-hash: 767686c4167e9268
**Pulled:** 2026-12-14 — rang: re-pulled after #55 changed the oracle. Without the walk's enclosing-closer search the agreement check disagrees (specs/declarations.md under pattern-closing) and the template case pairs differently. *Earlier —* 2026-12-04 — Red, re-pulled after #49 added the heredoc queue to `independentLinks`. Dropping the enclosing-closer search from the test's own walk failed the agreement check (`lang_test.go under shell: the two derivations disagree on a closer`) and the pattern-closer case table's walk check (`template, an enclosing block's closer ends the inner one`). Restored from a file copy; `cmp` clean. *Earlier —* 2026-09-25 — re-pulled after R360 changed `independentLinks`; rang: the agreement check (`lang_test.go under rejecting`) and the pattern-closer case table's walk check. Previously 2026-09-25 — rang: the agreement check alone, `doc_test.go under shell: the two derivations disagree on a closer`.

## Test: a pattern closer agrees with its opener
**Purpose:** R358, R360 — a closer of another delimiter, level or hash count is content; a disagreeing closer can still close an enclosing group
**Input:** synthetic tables for C++ raw strings (empty and named delimiters, the four prefixes, parentheses inside, never closed), Lua long brackets (levels 0 to 2, a disagreeing closer inside, an overlapping real closer, a level-1 comment, an index bracket), Rust raw strings (one and two hashes), and a code-mode template block (its own name, an enclosing block's closer, a closer of no open block)
**Expected:** each source's pairing as hand-written, each round-trips, and the independent walk pairs every opener the same way
**Refs:** crc-BracketGroup.md, crc-BracketParser.md, crc-BracketContext.md, seq-parse.md
**Code:** sdom/context_test.go
**Alarm:** 17
**Fire alarm:** make `patterns.agree` return true once the closer matches, comparing no groups. Red: every case where a closer of another delimiter, level or name stands inside, closing early.
**Inject:** sdom/bracket.go:patterns.agree
@alarm-hash: d7097da0f8c0961b
**Pulled:** 2026-12-04 — Red. Making `patterns.agree` return whether the closer matches, comparing no groups, failed `TestAPatternCloserAgreesWithItsOpener`: `R"x( a )" b )x"` pairs as `R"x()" "-`, the never-closed raw string closes, Lua's level-1 bracket closes on `]]`, and the independent walk disagrees in each. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — rang: every case with another delimiter or level inside (`R"x( a )" b )x"` pairs as `R"x()" "-`), the never-closed raw string, and the corpus agreement check under the pattern-closing table.

## Test: a pattern closer agrees with its opener — one byte past a disagreeing match
**Purpose:** R358 — a disagreeing match is content one byte at a time, so an overlapping real closer is found
**Input:** the case table above, the overlapping Lua closer
**Expected:** as above
**Refs:** crc-BracketParser.md, seq-parse.md
**Code:** sdom/context_test.go
**Alarm:** 18
**Fire alarm:** in `parseRestricted`, when the group's `CloseRegex` matches but does not close, advance past the whole match. Red: the overlapping case, the level-2 string running past its closer.
**Inject:** sdom/bracket_parser.go:BracketParser.parseRestricted
@alarm-hash: 856f68bbd8d1a87f
@alarm-red: TestAPatternCloserAgreesWithItsOpener
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. In `parseRestricted`, a `CloseRegex` match that does not close advanced past whole: TestAPatternCloserAgreesWithItsOpener failed on the overlapping Lua case alone, `"[==[ a ]=]==] b" pairs as "[==[- | |", want "[==[]==] | |"`. Only the named test was run. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: re-pulled after #55 changed the site. Advancing past a non-closing CloseRegex match in parseRestricted: `[==[ a ]=]==] b` pairs as `[==[- | |`, want `[==[]==] | |` -- TestAPatternCloserAgreesWithItsOpener alone. *Earlier —* 2026-12-04 — Re-pulled by hand during #47, after #46 changed the site; a file backup, restored and compared clean. Rang: `TestAPatternCloserAgreesWithItsOpener` alone, the overlapping Lua case `[==[ a ]=]==] b` pairing as `[==[-` instead of `[==[]==]`. *Earlier —* 2026-09-25 — rang: the overlapping case alone, `[==[ a ]=]==] b` pairs as `[==[-`.

## Test: a pattern closer agrees with its opener — the independent walk compares groups
**Purpose:** R360, R418 — the second derivation compares the named groups itself
**Input:** the case table above, run through the independent walk
**Expected:** as above
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 19
**Fire alarm:** make the test's `agreeing` return true once the closer is a whole match. Red: the enclosing-block case, the walk pairing the inner block with the outer one's closer.
**Inject:** sdom/context_test.go:agreeing
**Pulled:** 2026-09-25 — rang: `TestAPatternCloserAgreesWithItsOpener`, the walk pairing an opener differently.

## Test: an edited pattern closer pairs only if it agrees
**Purpose:** R360 — the derivation compares groups, which a parse never needs but an edit does
**Input:** a C++ raw string whose closer is replaced with one of another delimiter, then with its own again
**Expected:** unpaired after the first edit, paired after the second
**Refs:** crc-BracketContext.md, seq-pair.md
**Code:** sdom/context_test.go
**Alarm:** 20
**Fire alarm:** drop the `agree` call from the `CloseRegex` branch of `closesAs`, which `closes` asks of each candidate. ~~Red: this test alone; every parsed document pairs the same.~~ Corrected by pulling it: red here and on the template enclosing-block case, where the parent rule has `rebuild` test the inner block against the outer block's closer.
**Inject:** sdom/context.go:BracketContext.closesAs
@alarm-hash: dfc5c61e1894adf7
**Pulled:** 2026-12-14 — rang, the agree call now in `closesAs` after #55 split it from `closes`. TestAPatternCloserAgreesWithItsOpener (the template enclosing block) and TestAnEditedPatternCloserPairsOnlyIfItAgrees (`after replacing the closer with )y": paired true, want false`).
*Pulled at `sdom/context.go:BracketContext.closes` — 2026-09-25 — rang: this test (`paired true, want false`) and, against the prediction, the template enclosing-block case: under the parent rule `rebuild` asks `closes` of the inner block with the outer one's closer, and without the comparison it pairs them. — and the site has since moved, so this is history rather than a record.*

## Test: a rescan per node agrees, on a fixture
**Purpose:** R418 — the same guarantee by a genuinely different algorithm
**Input:** for each node, a rescan from the start of the document counting depth,
taking the innermost opener still unclosed when that node is reached
**Expected:** it agrees with the index, and a closer reports **no** enclosing
opener at all
**Note:** O(n) per node, so a fixture rather than the corpus — and that is the
trade worth making. The corpus check shares an *idea* with the library even though
it shares no code; this shares neither, so it is the one that would catch a
mistake common to both.
**Refs:** crc-BracketContext.md, seq-pair.md#2
**Code:** sdom/context_test.go
**Alarm:** 2
**Fire alarm:** Remove the `bc.closes(o, n)` condition from `rebuild`, so the stack walk pairs any closer with whatever opener is on top. **This is the real defect, hit while implementing:** on `( { )` the parse emits `)` unpaired via the any-close fallback while the walk pairs it with `{`. Red: the two derivations disagree, on most corpus files under most languages. Every other test stays green, because each derivation is individually self-consistent.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestIndexAgreesWithTheIndependentDerivation, TestARejectedRunEndsItsGroupInTheIndex, TestAnEnclosingCloserEndsTheGroupsBetween, TestAPatternCloserAgreesWithItsOpener, TestAnEditedPatternCloserPairsOnlyIfItAgrees, TestRejectLongerClosesEndsTheGroupOnALongerRun, TestUnderLineHeadALongerRunMidLineIsContent, TestARequiredSeparatorComesOnceBeforeTheCloser, TestASeparatedFrameIsSearchedInItsChildrensMode, TestAFailedGroupGivesItsOpenerToTheNext, TestTheContextPairsOverSharedOpeners, TestDeclIndexPageBlocks, TestDeclIndexPageOrder, TestEmphasisNestsAndALongerRunIsRejected, TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired, TestAnOpenerNeverClosedIsText, TestATildeFenceHidesItsBody
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: removing the `bc.closes` condition from `rebuild`'s closer case failed `TestIndexAgreesWithTheIndependentDerivation` with sixteen more, so the other tests no longer stay green as the alarm's text predicts. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Removing the `bc.closes` condition from `rebuild` failed `TestIndexAgreesWithTheIndependentDerivation`: `parser.go under heredoc: the two derivations disagree on separators`; the rescan fixture stayed green, as its record expects. Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R355 added a branch to `rebuild`; rang: `TestIndexAgreesWithTheIndependentDerivation` (`lang.go under rejecting: the two derivations disagree on a closer`), and now also the R309 and R355 tests, whose rejected run gets paired with its span. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `TestIndexAgreesWithTheIndependentDerivation` — `protocol_test.go under shell: the two derivations disagree on a closer`. `closes` now compares one closer, or the opener's own text for a close-is-open group. Previously 2026-09-02 — re-pulled after Item 6.1 typed the pair fields and rang: `indent.go under shell: the two derivations disagree on a closer`, only that test. Previously 2026-09-01 — re-pulled after the vocabulary pass and rang again, at `stencil_test.go under shell: the parse recorded 655 entries; the independent walk found 664`. **Only this test failed**, both packages otherwise green — the claim that each derivation stays individually self-consistent, confirmed a third time. (That message now says *the parse recorded*; the quotes further down keep the wording actually printed on their own dates.) Previously 2026-08-31 — re-pulled after the index consolidation and rang again, disagreeing at the first corpus file it reached: *the scan recorded 192 entries; the independent walk found 194*. The message reads differently from the 2026-08-30 pull because the comparison is now over whole `BracketInfo` entries rather than two separate maps. Originally 2026-08-30 — rang. **Only this test failed**, out of 56, and the message named the divergence exactly: `doc.go under shell: scan recorded 268 enclosings / 77 pairs; the independent walk found 268 / 86`. Enclosings equal, pairs differing by nine — the stray closers the fallback leaves unpaired. Each derivation stays individually self-consistent, which is why nothing but the comparison can see it.

## Test: an opener knows its separators, and each names it back
**Purpose:** R152, R153 — the direction the contract was missing
**Input:** shell's `for x in a b; do echo $x; done` and
`if p; then q; elif r; then s; else t; fi`
**Expected:** the `for` opener reports `in` and `do`, **in document order**; the `if`
opener reports `then`, `elif`, `then`, `else`; and every separator names its own
opener back. A group with no separators reports none rather than nil-versus-empty
confusion
**Refs:** crc-BracketContext.md, seq-pair.md#1.4
**Code:** sdom/context_test.go
**Alarm:** 3
**Fire alarm:** Record separators only from the parse and drop them from `rebuild`'s
independent walk. ~~Red: **not immediately** — the links are right until a structural
edit makes the stamp stale, and then the rebuilt index has none.~~ — **corrected
2026-08-31 by pulling it:** red **immediately**, and in two places at once. See below.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestIndexAgreesWithTheIndependentDerivation, TestAnOpenerKnowsItsSeparators, TestSeparatorsRefreshesLikeEveryOtherAccessor, TestJavaScriptReadsJSX, TestTypeScriptHasNoJSXAndTSXDoes, TestGroupOfResolvesAMarkerWithWhatEnclosesIt, TestANameIsSharedAndGroupForAnswersTheFirst, TestAllowedContentRefusesARun, TestARequiredSeparatorComesOnceBeforeTheCloser, TestASeparatedFrameIsSearchedInItsChildrensMode, TestSeparatedInnerGovernsTheChildren, TestTheContextPairsOverSharedOpeners, TestTSXDeclsReadsAComponentsChildrenAsText
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: leaving separators out of the walk's enclosing step failed `TestAnOpenerKnowsItsSeparators`, `TestIndexAgreesWithTheIndependentDerivation`, `TestSeparatorsRefreshesLikeEveryOtherAccessor` with ten more. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red. Skipping separators in `rebuild`'s default case failed the agreement check (`../design/test-Stencil.md under heredoc: ... disagree on separators`), `TestAnOpenerKnowsItsSeparators` (`separators [], want [in do]`) and `TestSeparatorsRefreshesLikeEveryOtherAccessor` (`before the edit: 0 separators, want 2`). Re-pulled by hand after #49 edited the site; injected in place, restored from a file copy, `diff` clean. *Earlier —* 2026-09-25 — re-pulled after R355 added a branch to `rebuild`, by skipping separators in its default case; rang in the same three places: the cross-check, `separators [], want [in do]`, and `before the edit: 0 separators, want 2`. Previously 2026-09-02 — re-pulled after Item 6.1 typed the pair fields and rang: in the same three places as before — the cross-check, `separators [], want [in do]`, and `before the edit: 0 separators, want 2`. Previously 2026-09-01 — re-pulled after the vocabulary pass and rang in **three** places rather than two: this test (`separators [], want [in do]`), the corpus cross-check, and `TestSeparatorsRefreshesLikeEveryOtherAccessor`, which did not exist when the two-place record below was written — it came out of Item 11's own inject-past-the-list probe, so that probe is still earning its keep. Previously 2026-08-31 — rang, and **more loudly than predicted, which is the widened cross-derivation paying off.** This test failed as designed — `separators [], want [in do]` — and so did `TestIndexAgreesWithTheIndependentDerivation`, immediately, at 43 entries against 42. The prediction of a *delayed* failure assumed separators sat outside `R87`'s cross-check and would only surface once a stale stamp forced a rebuild. They do not: the corpus comparison is over whole `BracketInfo` entries, so a separator recorded by the parse and not by the walk is a disagreement the corpus test sees at once, with no stale stamp needed. *That is the change worth keeping from this item.* Comparing the entry rather than two chosen maps is what put separators inside the cross-derivation **by construction**, and it is why this alarm could not stay quiet. A field added to `BracketInfo` later is covered the same way, without anyone remembering to extend anything.

## Test: a stale stamp rebuilds, and a fresh one does not
**Purpose:** R86 — the context is a derived index like any other
**Input:** a parsed document; a freshness check, a membership change, another
check, and a third
**Expected:** fresh, then stale-and-rebuilt exactly once, then fresh again — and
`Doc` holds no reference to the context throughout
**Refs:** crc-BracketContext.md, seq-pair.md#1.5
**Code:** sdom/context_test.go

## Test: the context inherits the mutation guard without writing one
**Purpose:** R86 — reading the generation is the one call every stamped index
makes
**Input:** a freshness check attempted inside a mutation window
**Expected:** it refuses, surfacing as an error from `Mutate`, and the context
contains no guard of its own
**Refs:** crc-BracketContext.md, seq-pair.md#1.5.1
**Code:** sdom/context_test.go

## Test: a document with no brackets carries no links
**Purpose:** R85 — the reason `Doc` does not own this
**Input:** a markdown file parsed with a language whose table is empty
**Expected:** the document is all `Text`, and no link storage is allocated
**Refs:** crc-BracketContext.md
**Code:** sdom/context_test.go

## Test: Separators refreshes like every other accessor
**Purpose:** R86, R152 — found by injecting past the alarm list, not by design
**Input:** `for x in a b; do echo $x; done`, then remove one separator inside a
mutation window and ask the opener again **without** forcing a rebuild
**Expected:** one separator, not two
**Refs:** crc-BracketContext.md, seq-pair.md#1.5
**Code:** sdom/context_test.go
**Alarm:** 4
**Fire alarm:** Remove `bc.refresh()` from `Separators`. Red: the accessor answers
from an index the document has moved past — *2, want 1*.

**This test exists because that injection was silent.** After the seven recorded
alarms were pulled, the same injection was tried against the suite as it then stood
and **nothing failed**: `TestAnOpenerKnowsItsSeparators` calls `rebuild` itself, so it
never depended on the accessor refreshing, and no other caller existed. Silence at an
unalarmed site is a missing alarm rather than a passing one, which is the whole reason
for injecting past the list.

Note the edit has to **remove** a separator. A merely unrelated structural change
leaves the parse's record still correct, so a missing refresh would return the right
answer for the wrong reason and the test would prove nothing.
**Inject:** sdom/context.go:BracketContext.Separators
**Pulled:** 2026-08-31 — rang, *2, want 1*, with the tree restored clean.

## Test: Opener and Closer are typed
**Purpose:** R193 — the accessors return `*Opener` / `*Closer`, nil for an unmatched marker, with no assertion at the call site.
**Input:** `a(b)c}` parsed with the Go schema.
**Expected:** `Closer(open)` is the `*Closer` for `)`; `Opener` of that closer is the same `*Opener`; `Opener` of the stray `}` is a nil `*Opener`.
**Refs:** crc-BracketContext.md
**Code:** sdom/context_test.go
**Alarm:** 5
**Fire alarm:** make `Opener` hop one entry too far — `return bc.info[bc.info[closer].enclosing].opener`, answering from the closer's enclosing entry rather than its own. A closer records no enclosing opener, so a real closer answers nil; the stray still answers nil. Red: `the ( ) pair does not agree through the typed accessors`. (A first attempt guarded on `bc.info[closer].closer == nil`, which a closer's entry always satisfies — a no-op that left the suite green and proved nothing; recorded so nobody writes it again.)
**Inject:** sdom/context.go:BracketContext.Opener
**Pulled:** 2026-09-02 — rang: `the ( ) pair does not agree through the typed accessors`, plus the pairing test, the cross-derivation, every separator's back-link, and `inner from closer: got ""` — the whole bracket contract reads through this one lookup.

## Test: InnerText and OuterText, from either end and past end of input
**Purpose:** R194, R195 — a group's interior and its whole extent, named by opener or closer, with the open-at-EOF rule.
**Input:** `x = (a, [b]) // tail` parsed with the Go schema, and `f(a` parsed the same way.
**Expected:** `InnerText` of the `(` opener is `a, [b]`; of its `)` closer the same; `OuterText` is `(a, [b])`; for the comment, `InnerText` is ` tail` and `OuterText` is `// tail` (the closer is end of input, so both run to the end); for `f(a`, `InnerText(open)` is `a` and `OuterText` is `(a`.
**Refs:** crc-BracketContext.md
**Code:** sdom/context_test.go
**Alarm:** 6
**Fire alarm:** make `OuterText` stop before the closer — it equals `InnerText` plus the opener and the open-at-EOF case still passes, but `(a, [b])` loses its `)`.
**Inject:** sdom/context.go:BracketContext.OuterText
**Pulled:** 2026-09-02 — rang: `outer: got "(a, [b]", want "(a, [b])"`, only that case; the open-at-EOF cases stayed green exactly as the prose predicts.

## Test: DeclarationNames returns the document's own nodes
**Purpose:** R197, R198 — the typed accessor preserves identity, so a returned name `==` the node skimmed from the array, and it still refuses when stale.
**Input:** `func Foo() {}\nvar Bar = 1` through the Go declaration pass; skim the array for `*DeclarationName`.
**Expected:** for each `*DeclarationType`, `DeclarationNames` returns pointers identical to the skimmed nodes; after a structural mutation the call returns `ErrDeclarationsStale`.
**Refs:** crc-BracketContext.md, seq-declare.md
**Code:** sdom/schema/declaration_test.go
**Alarm:** 7
**Fire alarm:** have `DeclarationNames` return `slices.Clone` of copies built as `&DeclarationName{Text: n.Text}` — the values are equal and the identities are not.
**Inject:** sdom/context.go:BracketContext.DeclarationNames
**Pulled:** 2026-09-02 — rang: `"Foo" is not the node in the document`, `"Bar" is not the node in the document`; the `sdom` package stayed green, since only the identity test can see a faithful copy.

## Test: Opener and Closer refresh like every other accessor
**Purpose:** R86, R193 — found by injecting past the alarm list after Item 6.1, not by design
**Input:** `a(b)(c)`; remove the second closer inside a mutation window and ask its opener again, then remove the first opener and ask its closer — both **without** forcing a rebuild
**Expected:** nil both times: the group is open now, and the closer is stray
**Refs:** crc-BracketContext.md, seq-pair.md#1.5
**Code:** sdom/context_test.go
**Alarm:** 8
**Fire alarm:** Remove `bc.refresh()` from `Opener`. Red: `Opener(close)` still names the removed opener. This is the same hole `Separators` had on 2026-08-31: every other pairing test rebuilds through some other accessor first, so nothing depended on these two refreshing themselves. The edit must **remove** a marker, for the reason the Separators entry gives.
**Inject:** sdom/context.go:BracketContext.Opener
**Pulled:** 2026-09-02 — rang: `Opener(close) = &{{( …}}, want nil`, only this test, both packages otherwise green; the closer half stayed green under this injection since it removes the refresh from `Opener` alone.

## Test: Unclosed names the groups that ran to end of input
**Purpose:** R299 — the lost tail of a document is visible here, one layer below the readers
**Input:** `a(b) \`raw` and `x{y` under Go; a balanced document
**Expected:** the backtick opener alone, then the brace alone, in document order; nil for the balanced document
**Refs:** crc-BracketContext.md
**Code:** sdom/context_test.go
**Fire alarm:** have `Unclosed` skip the refresh. Red: after a mutation that removes a closer, the stale index still pairs it and the opener is not listed — the same hole `Separators` and `Opener` had.
**Inject:** sdom/context.go:BracketContext.Unclosed
**Pulled:** 2026-09-05 — rang in six tests: this one and, above the base, every reader's fixture read-back and unclosed test — with no refresh the index is empty on first ask, and every opener reads as unclosed.

## Test: a group another parser emits still pairs
**Purpose:** R392 — the context resolves every group whatever its `Owner`
**Input:** the synthetic table of the owned-group parser test, parsed by a wrapper that emits the owned group's `@`, a `Text` and its `;` itself where it meets `@`, and otherwise delegates to the bracket parser; source `a @ b ; ( c )`
**Expected:** `Closer` of the `@` opener is the `;` closer and `Opener` of it the `@`; `Enclosing` of the text between is the `@` opener; `InnerText` is ` b `; the parens pair; `Unclosed` and `Unpaired` are empty
**Refs:** crc-BracketContext.md
**Code:** sdom/context_test.go
**Alarm:** 21
**Fire alarm:** have the pairing walk resolve only unowned groups, skipping an owned one when it looks a marker's group up. Red: the `@` opener and `;` closer are left unclosed and unpaired.
**Inject:** sdom/context.go:BracketContext.groupOf
@alarm-hash: fe47d818799dbac3
**Pulled:** 2026-12-04 — rang: with `groupOf` declining an owned group, the `@` opener and `;` closer did not pair and were left unclosed and unpaired, and the inner text ran to end of input, only this test. Pulled by hand with a file backup, restored and compared clean.

## Test: an announcement and its body know each other
**Purpose:** R417 — `Body` and `Announcement` answer the link both ways, nil where there is none, and refresh like every accessor
**Input:** `LangShell`; `cat <<a | (cat <<b)\none\na\ntwo\nb\n`, `Body` asked first; then remove `<<b` in a mutation window and ask again without forcing a rebuild
**Expected:** `Body(<<a)` is the first body's opener and `Announcement` of it `<<a`, likewise for `b`; `Announcement` of the `(` opener is nil; after the removal `Announcement` of `b`'s body opener is nil, read through a fresh index
**Refs:** crc-BracketContext.md, seq-pair.md#2.3a.2
**Code:** sdom/context_test.go
**Alarm:** 22
**Fire alarm:** remove `bc.refresh()` from `Body`. Red: before any other accessor is asked, `Body(<<a)` is nil on a freshly attached context.
**Inject:** sdom/context.go:BracketContext.Body
@alarm-hash: 0d8099d9446ff693
**Pulled:** 2026-12-04 — Red, after the simplification pass. Removing `bc.refresh()` from `Body` failed `TestAnAnnouncementAndItsBodyKnowEachOther` at once: `bodies <nil>, <nil>` on the freshly attached context. Restored; `diff` clean.

## Test: the independent derivation keeps the queue
**Purpose:** R418 — the context's heredoc links agree with a second derivation written outside the library, over the corpus and the heredoc sources
**Input:** the corpus agreement check of R418 with `LangShell`, which carries the heredoc forms, among its languages, and the sources of [test-BracketParser.md](test-BracketParser.md)'s heredoc tests added to its inputs
**Expected:** both derivations agree on every closer, opener, enclosing opener, separator and announcement link
**Refs:** crc-BracketContext.md, seq-pair.md#2.3a
**Code:** sdom/context_test.go
**Alarm:** 23
**Fire alarm:** have `rebuild` take the newest queued announcement for a body. Red: the two derivations disagree on a body — on the first heredoc source, `cat <<a | (cat <<b)` with two bodies in order.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestIndexAgreesWithTheIndependentDerivation, TestAnAnnouncementAndItsBodyKnowEachOther, TestAHeredocBodyFollowsItsLineOldestFirst
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: taking the newest queued announcement where the oldest was meant failed `TestIndexAgreesWithTheIndependentDerivation`, `TestAnAnnouncementAndItsBodyKnowEachOther`, `TestAHeredocBodyFollowsItsLineOldestFirst`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, after the heredoc carve moved to `carves/done/`, which the round-trip corpus does not read. Having `rebuild` take the newest queued announcement failed `TestIndexAgreesWithTheIndependentDerivation` on heredoc source 1 under shell: the two derivations disagree on a body. `TestAnAnnouncementAndItsBodyKnowEachOther` and `TestAHeredocBodyFollowsItsLineOldestFirst` failed with it. Restored; `cmp` clean. *Earlier —* 2026-12-04 — Red, after the simplification pass. Having `rebuild` take the newest queued announcement failed `TestIndexAgreesWithTheIndependentDerivation`: `../carves/heredoc.md under heredoc: the two derivations disagree on a body`. Restored; `diff` clean.

## Test: the context pairs over shared openers
**Purpose:** R471 — the pairing derived from the array takes a closer as the opener's when a group that could have read the opener closes on it — up to the first that does not demote — and reads a body after its separator in `SeparatedInner`'s mode
**Input:** `tagLang` over `<a b/>`, `<a><b/>z</>`, `(<a>x)y</>)`, `<a>(<b/>)</>`; a non-demoting `<…>` before a `<…]` over `<a]`
**Expected:** the four `tagLang` sources have nothing unclosed or unpaired; `<a]` has one unclosed and one unpaired
**Refs:** crc-BracketContext.md
**Code:** sdom/parser_test.go
**Alarm:** 49
**Fire alarm:** let `groupsOf` run past a group that does not demote. Red: `<a]` reads as paired, none unclosed and none unpaired.
**Inject:** sdom/context.go:BracketContext.groupsOf
@alarm-hash: 76ea905a5a97591c
@alarm-red: TestAFailedGroupGivesItsOpenerToTheNext, TestTheContextPairsOverSharedOpeners
**Pulled:** 2026-12-16 — rang, re-pulled after `rebuild` and `groupsOf` gained the group derivation behind `GroupOf` (R476, R477), by a Sonnet agent in the uncommitted checkout after the simplification pass: deleting the `DemoteUnclosed` break in `groupsOf` failed `TestTheContextPairsOverSharedOpeners`, `TestAFailedGroupGivesItsOpenerToTheNext`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: TestTheContextPairsOverSharedOpeners ("<a]": 0 unclosed, 0 unpaired, want 1 and 1) and TestAFailedGroupGivesItsOpenerToTheNext.

## Test: a group in its head pairs no closer
**Purpose:** R463 — the pairing derived from the array takes no closer as the opener's while its group's required separator has not been met, at the top of the stack or below it, so it agrees with the parse that read that closer as a stray
**Input:** `sepLang` over `[a(b]c)|d]` and `[a]b|c]`
**Expected:** `[a(b]c)|d]` has nothing unclosed and one unpaired; the context pairs `[a]b|c]`'s group with its last `]`
**Refs:** crc-BracketContext.md
**Code:** sdom/parser_test.go
**Alarm:** 55
**Fire alarm:** drop the separator condition from `closes`. Red: `[a(b]c)|d]` reports one unclosed and two unpaired, and `[a]b|c]`'s group pairs with the head's `]`.
**Inject:** sdom/context.go:BracketContext.closes
@alarm-hash: 3de4af71ddd37742
**Pulled:** 2026-12-14 — rang: TestARequiredSeparatorComesOnceBeforeTheCloser -- "[a(b]c)|d]" counted 1 unclosed and 2 unpaired, and "[a]b|c]: the group pairs with" the head's `]`, "want the last closer".

## Test: the context searches a separated frame in its children's mode
**Purpose:** R357, R464 — the pairing derived from the array reads a separated group in `SeparatedInner`'s mode when it searches below it. No parse leaves a cut-short separated frame on the stack, since it demotes, so this shows only on an edited tree
**Input:** `headLang` over `(x[a|b{c}d])`, then the `}` replaced by a `)`
**Expected:** the context pairs the outer `(` with the edited `)`
**Refs:** crc-BracketContext.md, seq-pair.md#2.3.2
**Code:** sdom/parser_test.go
**Alarm:** 57
**Fire alarm:** have the context's `restricted` ignore the separator and answer from `AllowedInner` alone. Red: the search stops at the `[`, and the `(` pairs with the last `)`. Found past the list: no alarm named the site.
**Inject:** sdom/context.go:BracketContext.restricted
@alarm-hash: 5da4ce0792705ecb
**Pulled:** 2026-12-14 — rang: TestASeparatedFrameIsSearchedInItsChildrensMode -- `(x[a|b{c)d]): the outer group pairs with` the last `)`, `want the edited closer`. No other test objected; the whole suite was green under this injection before the test existed.
