# Test Design: the shipped language tables
**Source:** crc-BracketLang.md

## Test: every field of BracketGroup is live somewhere
**Purpose:** R121 — the tables cover the mechanism as well as serving the
languages mini-spec reads, and this is the assertion that keeps the first half
true as they change
**Input:** every shipped table — the six in `sdom`, `LangPython`, and the markdown base's
`LangMarkdown` from `sdom/schema`, which alone uses the flanking, run and demotion fields
**Expected:** every field of `BracketGroup`, read by reflection so a new field is covered the
day it is added, is set by at least one group, and `AllowedInner` is seen in all three modes
(nil, empty, named). A field live in no table is dead code
**Refs:** crc-BracketLang.md
**Code:** sdom/schema/fields_test.go
**Alarm:** 4
**Fire alarm:** drop `LineHeadUnbound` from markdown's backtick and tilde groups, its only users. Red: `LineHeadUnbound is exercised by no shipped table, so it is dead code`, beside the fence fixture tests. Dropped from one group alone, the field is still live and this test stays green.
**Inject:** sdom/schema/markdown.go:LangMarkdown
@alarm-hash: 2dddaf9459d39773
@alarm-red: TestEveryFieldOfBracketGroupIsLiveSomewhere
**Pulled:** 2026-12-18 — red: re-pulled after the BoundBefore work changed the site. `LineHeadUnbound` dropped from the backtick and tilde groups: TestEveryFieldOfBracketGroupIsLiveSomewhere failed, `LineHeadUnbound is exercised by no shipped table, so it is dead code`. Only the named test was run; the fence fixture tests were not. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, re-pulled by hand after #50 moved this test's table list into `shippedTables`, shared with the `Heredoc` field test. Dropping `LineHeadUnbound` from the backtick and tilde groups failed it with `LineHeadUnbound is exercised by no shipped table, so it is dead code`, beside `TestAnOpenerNeverClosedIsText` and `TestATildeFenceHidesItsBody`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, with the brief corrected first. Since #48 the tilde group also sets `LineHeadUnbound`, so dropping it from the backtick group alone left this test green (the run went red only through `TestAnOpenerNeverClosedIsText`); the brief now drops it from both groups. So injected, this test failed with `LineHeadUnbound is exercised by no shipped table, so it is dead code`, beside `TestAnOpenerNeverClosedIsText` and `TestATildeFenceHidesItsBody`'s blank-line case. Restored; `cmp` clean. *Earlier —* 2026-09-25 — rang: this test, naming `LineHeadUnbound`, and `TestAnOpenerNeverClosedIsText`.

## Test: Go
**Purpose:** R59, R62 — comments and strings as groups, not special cases
**Input:** a Go fixture with `//` and `/* */` comments, a `"..."` string with an
escaped quote, and a backtick raw string containing a quote and a brace
**Expected:** the exact node stream — both comment forms are groups, the escaped
quote does not close the string, nothing inside the raw string is recognized — with
nothing unclosed or unpaired
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 12
**Fire alarm:** Make `BracketGroup.Restricted` always report false. Red: the string's
escaped quote and the raw string's quote and `{` are read as openers — the stream
differs, with 7 unclosed and 3 unpaired (measured 2026-12-14). The
injection is broad and fails many tests besides; what it proves here is that this test
is among them — under the same injection on 2026-08-30 its containment form stayed
green (`O6`).
**Inject:** sdom/bracket.go:BracketGroup.Restricted
@alarm-hash: 979ce7154a7233e9
**Pulled:** 2026-12-14 — rang, by hand after the simplification pass (which changed nothing), on the full suite: `TestLangGo` failed its exact stream with 7 unclosed and 3 unpaired, among 48 failing tests — the injection is broad, as predicted. Restored from a file copy; `cmp` and `git diff` clean.

## Test: Shell
**Purpose:** R72 — word brackets with separators, which nothing else exercises
**Input:** `if a; then b; else c; fi` and `while x; do y; done`
**Expected:** the exact node stream for each — `if`/`fi` and `while`/`done` pair;
`then` and `else` separate the `if` group and `do` the `while` group — with nothing
unclosed or unpaired
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 13
**Fire alarm:** Make `BracketGroup.Restricted` always report false — the injection
`O6` measured this test green under. Red: the newline after `fi` and after `done` is
read as a stray closer, one unpaired in each case, while every marker the containment
form looked for (`O"if"`, `S"then"`, `S"else"`, `C"fi"`) is still present; the exact
stream and the pairing check are what see it (measured 2026-12-14).
**Inject:** sdom/bracket.go:BracketGroup.Restricted
@alarm-hash: 979ce7154a7233e9
**Pulled:** 2026-12-14 — rang, by hand after the simplification pass, in the same run as alarm 12: `TestLangShell` failed both cases, the newline after `fi` and after `done` read as a stray closer with 1 unpaired each, while every marker the old containment form checked was still present. Restored clean.

## Test: Pascal
**Purpose:** R59 — the other word-bracket shape
**Input:** nested `begin` … `end` with a `{ comment }`, a call holding a `'string'`,
and a `(* comment *)`
**Expected:** the exact node stream, with nothing unclosed or unpaired: the word
brackets nest, the brace-comment's interior is literal, and `(*` is matched before
the call's bare `(`
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 1
**Fire alarm:** Move the `(*` group after the bare `(` group in `LangPascal`. Red: `(*` never fires, because `(` matches first and wins — Pascal's block comments stop being recognized and their interiors parse as code. The round-trip stays green and no byte moves; only the recognition assertions see it — this test's exact stream since 2026-12-14, the recognition count, and the comment-kind test. This is what the ordering comment in the table is protecting.
**Inject:** sdom/lang.go:LangPascal
@alarm-hash: 9b55870ce3bb8bb6
@alarm-red: TestLangPascal, TestEveryCommentStyleConstructsItsOwnKind, TestRecognitionCountPerLanguage
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: moving Pascal's block-comment group after the bare paren group in `LangPascal` failed `TestLangPascal`, `TestEveryCommentStyleConstructsItsOwnKind`, `TestRecognitionCountPerLanguage`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang, by hand after the simplification pass and the test's move to an exact stream: with `(*` reordered after the bare `(` inside `LangPascal`, `TestLangPascal`, `TestEveryCommentStyleConstructsItsOwnKind` and `TestRecognitionCountPerLanguage` failed (`pascal: recognized 0 of "O(*", expected 1`), and nothing else. Restored clean. A first attempt deleted the group instead of moving it, because the bare `(` group is not unique in the file; that run was discarded and is not this record. *Earlier —* 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: this test, the recognition count and the comment-kind test, exactly as before; the table's `Close` is a string now and the ordering it protects is unchanged. Previously 2026-09-03 — re-pulled after `CommentStyle` landed on the table and rang in three tests, the new kind test among them (`pascal: opener "(" parses as kind …, want "comment"`). Previously 2026-09-01 — re-pulled after `LangPascal`'s comment groups were marked with a `Kind`, and rang again, on this test and `TestRecognitionCountPerLanguage`. **The prediction held exactly:** every failure was a recognition assertion — `(*` recognized 0 times and `(` twice — and the round-trip stayed green throughout. Marking the groups moved no property. Originally 2026-08-30 — rang, but **only on this test**, out of 56 — and that corrected the alarm's own prediction. `TestRecognitionCountPerLanguage` stayed GREEN, because the reorder swapped `(*` for a bare `(` and the *kind* counts did not move: five openers before, five after. The count was measuring how many rather than what. It has since been rewritten to tally **per marker**, and now reports `0 of "O(*", expected 1`; re-verified against this same injection on 2026-08-30. Both corpus round-trips stayed green throughout.

## Test: JavaScript
**Purpose:** R64, R66 — the only table exercising both mode fields together
**Input:** `` `a ${b + `c ${d}`} e` `` — an interpolation containing a nested
template containing another interpolation
**Expected:** the modes alternate correctly to full depth, and `${` at top level
is not an interpolation opener
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go

## Test: every comment style constructs a comment of its own kind
**Purpose:** R207, R208, R209 — the agreement between how a language writes a comment and how it recognizes one, guarded here rather than at runtime
**Input:** for every shipped `BracketLang` (Python's through its `IndentLang`) with a non-empty `Comment.Prefix`: parse `Prefix + "x" + Suffix`
**Expected:** the first node is an `*Opener` whose group, resolved through `GroupFor`, has `Kind == Comment.Kind`; the interior is the single text `x`; a table with an empty `Prefix` is skipped and counted
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 2
**Fire alarm:** set Lua's `Prefix` to `--[[ ` with `Suffix` `\n` — the opener is the block form, whose closer is `]]`, so the constructed comment does not close and the kind check still passes; make the test also require `ctx.Closer(opener)` to render `Suffix`, and then this injection is red.
**Inject:** sdom/lang.go:LangLua
@alarm-hash: 8b5f2b1e8731a025
@alarm-red: TestEveryCommentStyleConstructsItsOwnKind
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: changing `LangLua`'s comment style prefix to the block-comment opener failed `TestEveryCommentStyleConstructsItsOwnKind`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-09-25 — re-pulled after R361 made the block comment a pattern group; rang: this test. Previously 2026-09-05 — re-pulled after backtick-runs Item 1 touched the site; rang: `lua: the constructed comment never closes`, only that case. Previously 2026-09-03 — rang: `lua: the constructed comment never closes`, only that case; the test already asserted the closer, so the injection's own caveat did not apply.

## Test: every shipped table constructs
**Purpose:** R296 — the construction check runs over every shipped `BracketLang` so a consumer never meets the panic
**Input:** each shipped table in `sdom`, Python's through its `IndentLang`; `LangMarkdown` is constructed by every markdown test and needs no case of its own
**Expected:** `NewBracketParser` returns without panicking for each
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go

## Test: a shell comment opens only at the start of a word
**Purpose:** R363 — `LangShell`'s `#` is a comment after whitespace, an operator character or the start of input, and text inside a word
**Input:** `LangShell` over `echo a#b; x`, `echo $# ; x`, `echo ${#x} ; x`, `"a"#b`, `x;#c`, `#!/bin/sh` and `echo 1 # c`, each ending in a newline
**Expected:** the first four have no comment and `${#x}`'s braces pair; the last three open a comment at their `#`
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Fire alarm:** drop `BeforeOpen` from the `#` group. Red: the four in-word sources open a comment, and `${#x}` leaves `{` unclosed.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestShellCommentOpensOnlyAtTheStartOfAWord
**Pulled:** 2026-12-16 — rang, re-pulled after `LangShell` gained the command-substitution group, by a Sonnet agent in the uncommitted checkout: removing `BeforeOpen` from the comment group failed `TestShellCommentOpensOnlyAtTheStartOfAWord`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: removing `BeforeOpen` from the shell comment group failed `TestShellCommentOpensOnlyAtTheStartOfAWord`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, re-pulled by hand after #50 added the heredoc forms to `LangShell`. Dropping `BeforeOpen` from the `#` group failed this test on `a#b`, `$#`, `${#x}` (its `}` inside the comment) and `"a"#b`. R121's field test no longer rings: `BeforeOpen` now has other users, JavaScript's regex group among them. Restored from a file copy; `cmp` clean. *Earlier —* 2026-09-27 — rang: this test on `a#b`, `$#`, `${#x}` (the `}` inside the comment) and `"a"#b`, and R121's field test, `BeforeOpen` live in no shipped table.
**Alarm:** 3

## Test: LangShell's heredoc forms
**Purpose:** R423, R424 — every announcement shape `LangShell` reads, and each form's closing line
**Input:** `LangShell` over `cat <<EOF\na\nEOF\n`, `cat << 'EOF'\na\nEOF\n`, `cat <<"EOF"\na\nEOF\n`, `cat <<\EOF\na\nEOF\n`, `f() {\n\tcat <<-END\n\ta\n\tEND\n}\n`, `cat <<EOF\n\tEOF\nEOF\n` and `cat <<-EOF\n \tEOF\nEOF\n`
**Expected:** each announces one body, `NodeType` reports `heredoc` at the newline that opens it, and a quoted delimiter is closed by the bare word; the `<<-` body in `f` closes at its tab-indented `END` and the braces pair around it; under `<<` a tab before `EOF`, and under `<<-` a space, leave that line in the body, which closes at the last line
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Fire alarm:** drop the tabs from the `<<-` form's closing line, so it closes like `<<`. Red: the `f` case gives its body back, and `\tEND` is code.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestLangShellsHeredocForms, TestAHeredocBodyFollowsItsLineOldestFirst, TestAHeredocBodyHidesWhatItHoldsFromTheShellSchema
**Pulled:** 2026-12-16 — rang, re-pulled after `LangShell` gained the command-substitution group, by a Sonnet agent in the uncommitted checkout: dropping the leading tabs from the `CloseRegex` of the dash heredoc form failed `TestLangShellsHeredocForms` and 2 more. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: dropping the leading tabs from the dash heredoc form's `CloseRegex` failed `TestLangShellsHeredocForms`, `TestAHeredocBodyFollowsItsLineOldestFirst`, `TestAHeredocBodyHidesWhatItHoldsFromTheShellSchema`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, by hand after the simplification pass. Dropping the tabs from the `<<-` form's closing line failed `TestLangShellsHeredocForms` on the `f` case alone, and with it `TestAHeredocBodyFollowsItsLineOldestFirst` on its own `<<-'END'` source (2 unclosed, 1 demoted) and the four-function script (2 unclosed), whose `three` closes on a tab-indented `END`. Restored from a file copy; `cmp` clean.
**Alarm:** 8

## Test: a here-string announces nothing
**Purpose:** R425 — both forms' `BeforeOpen` keeps `<<<` out
**Input:** `LangShell` over `cat <<<"x"\nx\n` and `cat <<<x\nx\n`
**Expected:** no announcement and no body in either; the first holds a `"` group, and the line `x` is text in both
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Fire alarm:** drop `BeforeOpen` from both of `LangShell`'s forms. Red: each source announces at its second `<`, the line `x` closes a body, and the first loses its string group; the `Heredoc` field test names `BeforeOpen` too.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestAHereStringAnnouncesNothing, TestEveryFieldOfHeredocIsLiveSomewhere
**Pulled:** 2026-12-16 — rang, re-pulled after `LangShell` gained the command-substitution group, by a Sonnet agent in the uncommitted checkout: removing `BeforeOpen` from both heredoc forms failed `TestAHereStringAnnouncesNothing` and `TestEveryFieldOfHeredocIsLiveSomewhere`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: removing `BeforeOpen` from both heredoc forms failed `TestAHereStringAnnouncesNothing`, `TestEveryFieldOfHeredocIsLiveSomewhere`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, by hand after the simplification pass. Dropping `BeforeOpen` from both forms failed `TestAHereStringAnnouncesNothing` on both sources: each announced at its second `<` and the line `x` closed a body (`T"cat <" A"<<\"x\"" O"\n" C"x" T"\n"`, the string group gone), and `TestEveryFieldOfHeredocIsLiveSomewhere` named `Heredoc.BeforeOpen is exercised by no shipped table`. Restored from a file copy; `cmp` clean.
**Alarm:** 9

## Test: a heredoc body hides what it holds from the shell schema
**Purpose:** R426 — a body is raw, so an apostrophe or a `#` inside it changes nothing after it; carve Item 2's four-function script
**Input:** `schema.Shell` over `LangShell` and this script, whose first body holds an apostrophe and a `$x`, whose third is a `<<-'END'` body holding `isn't # not a comment` above a tab-indented `END`, and whose last function holds a shift and a here-string:
`one() {\n  cat <<EOF\nit's $x\nEOF\n}\n# CRC: crc-Shell.md\ntwo() {\n  echo two\n}\nthree() {\n\tcat <<-'END'\n\tisn't # not a comment\n\tEND\n}\nfour() {\n  echo $((1<<2)) <<<"y"\n}\n`
**Expected:** `one`, `two`, `three` and `four` are declared, every brace pairs, the `# CRC:` line is the one comment group, and the round trip is exact
**Refs:** crc-BracketLang.md, crc-ShellSchema.md
**Code:** sdom/schema/declaration_test.go
**Fire alarm:** drop `Heredocs` from `LangShell`. Red: the apostrophe in the first body opens a string that closes at the quote before `END`, so `two` and `three` are not declared and the `# CRC:` line is no comment; `END'` opens another that closes at `isn't`, which leaves `# not a comment` a comment.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestAnAnnouncementAndItsBodyKnowEachOther, TestLangShellsHeredocForms, TestGroupOfResolvesAMarkerWithWhatEnclosesIt, TestAHeredocBodyFollowsItsLineOldestFirst, TestNothingQueuesOrOpensInsideARestrictedGroup, TestAClosingLineAgreesAndEndsItsLine, TestACommentOnTheAnnouncementLineOpensTheBodyEmpty, TestABodyNeverClosedGivesItsAnnouncementBack, TestADemotionReReadsItsAnnouncementsAfresh, TestAGiveBackInsideADemotingGroupKeepsItsRewindTrue, TestAnAnnouncementOnALastLineStaysOne, TestNodeTypeReportsAnnouncementsAndBodies, TestAHeredocBodyHidesWhatItHoldsFromTheShellSchema, TestEveryFieldOfHeredocIsLiveSomewhere
**Pulled:** 2026-12-16 — rang, re-pulled after `LangShell` gained the command-substitution group, by a Sonnet agent in the uncommitted checkout: emptying the `Heredocs` list failed `TestAHeredocBodyHidesWhatItHoldsFromTheShellSchema` and 13 more. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: emptying `LangShell`'s `Heredocs` list failed `TestAHeredocBodyHidesWhatItHoldsFromTheShellSchema`, `TestEveryFieldOfHeredocIsLiveSomewhere`, `TestLangShellsHeredocForms` (10 more failed with them). Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, by hand after the simplification pass. With both forms commented out, the four-function script declared `[one] [four]` and its one comment was ` not a comment`, as predicted; thirteen tests rang in all, #49's heredoc tests among them now that they run on `LangShell`. The first run reported ten: `TestAnAnnouncementOnALastLineStaysOne` indexed an empty announcement list and its panic ended the binary before `TestNodeTypeReportsAnnouncementsAndBodies` ran. That test now fails rather than panics, and the rerun rang it too. Restored from a file copy; `cmp` clean.
**Alarm:** 10

## Test: every field of Heredoc is live somewhere
**Purpose:** R427 — R121's assertion for the heredoc forms, which no group's field can stand in for: four of their names are a group's names too
**Input:** every shipped table's `Heredocs`, the same tables the `BracketGroup` field test reads
**Expected:** every field of `Heredoc`, read by reflection, is set by at least one form; a field live in no table is dead code, named as `Heredoc.` and the field
**Refs:** crc-BracketLang.md
**Code:** sdom/schema/fields_test.go
**Fire alarm:** drop `Kind` from both of `LangShell`'s forms. Red: `Heredoc.Kind is exercised by no shipped table, so it is dead code`, while the `BracketGroup` test stays green on the groups' `Kind`. Dropped from one form alone, the field is still live and this test stays green.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestNodeTypeReportsAnnouncementsAndBodies, TestEveryFieldOfHeredocIsLiveSomewhere
**Pulled:** 2026-12-16 — rang, re-pulled after `LangShell` gained the command-substitution group, by a Sonnet agent in the uncommitted checkout: removing `Kind` from both heredoc forms failed `TestEveryFieldOfHeredocIsLiveSomewhere` and `TestNodeTypeReportsAnnouncementsAndBodies`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: removing `Kind` from both heredoc forms failed `TestEveryFieldOfHeredocIsLiveSomewhere`, `TestNodeTypeReportsAnnouncementsAndBodies`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-04 — Red, by hand after the simplification pass. Dropping `Kind` from both forms failed `TestEveryFieldOfHeredocIsLiveSomewhere` with `Heredoc.Kind is exercised by no shipped table, so it is dead code`, and `TestNodeTypeReportsAnnouncementsAndBodies` at the body's newline (`("", true)`, want `heredoc`); the `BracketGroup` field test stayed green. Dropped from the `<<-` form alone, the field test stayed green, as the brief says. Restored from a file copy; `cmp` clean.
**Alarm:** 11

## Test: Lua long brackets at every level
**Purpose:** R361 — a level-n long string or block comment closes only on a closer of level n
**Input:** `LangLua` over the morning's three probes (a level-1 string and comment holding a level-0 closer, a level-0 string holding a level-1 closer), an `end` inside a level-1 comment and inside a level-1 string, and index brackets beside a long string
**Expected:** each source's pairing as hand-written, and each round-trips
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 5
**Fire alarm:** turn the long-string group back into the literal `[[`/`]]` group. Red: the level-1 string cases, `[=[` read as two index brackets.
**Inject:** sdom/lang.go:LangLua
@alarm-hash: 8b5f2b1e8731a025
@alarm-red: TestLuaLongBracketsAtEveryLevel, TestEveryShippedStringFormIsLabelled
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: replacing Lua's long-string pattern group with a literal two-bracket group failed `TestLuaLongBracketsAtEveryLevel`, `TestEveryShippedStringFormIsLabelled`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-09-25 — rang: the two level-1 string cases (`[] [] | ] ] |`; the `end` still reaches its `if`, now by the parent rule through two unclosed index brackets).

## Test: Lua long brackets at every level — the block comment
**Purpose:** R361 — the block comment takes every level too
**Input:** the case table above, the two comment cases
**Expected:** as above
**Refs:** crc-BracketLang.md, crc-LuaSchema.md
**Code:** sdom/lang_test.go
**Alarm:** 6
**Fire alarm:** turn the block-comment group back into the literal `--[[`/`]]` group. Red: the comment cases, `--[=[` read as a line comment and the `end` on its next line closing the function.
**Inject:** sdom/lang.go:LangLua
@alarm-hash: 8b5f2b1e8731a025
@alarm-red: TestLuaLongBracketsAtEveryLevel
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: replacing Lua's block-comment pattern group with a literal one failed `TestLuaLongBracketsAtEveryLevel`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-09-25 — rang: both comment cases; the function closed on the commented `end` and the real one was left unpaired.


## Test: a JavaScript regex literal is a raw group
**Purpose:** R459 — a regex's brackets, quotes and slashes are content, and division is still division
**Input:** `LangJavaScript` over `const RGB = /^rgba?\(\s*(\d+)/i;` ⏎ `function f(x) { return x; }`, `const u = /https:\/\//;` ⏎ `let y = (1);`, `const c = /[/]/;`, `ok = s.filter(x => /'/.test(x));`, `a = (b + c) / 255 / 2;`, and `if (a) { x = b ? /c : d }` ⏎ `y()`
**Expected:** the first has no unclosed group and `f`'s parens and braces pair at depth 0; the second has no comment group; the third's regex closes at its last slash; the fourth's `'` opens no string; the fifth has no regex group; the sixth demotes the `/` at the line's end and its braces pair
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 7
**Fire alarm:** drop the regex-literal group from `jsGroups`. Red: the first source leaves `(` unclosed and `f` at depth 1, the second opens a line comment at `//`, the fourth opens a string at `'`.
**Inject:** sdom/lang.go:jsGroups
@alarm-hash: e638736e2f0dfa92
@alarm-red: TestAJavaScriptRegexLiteralIsARawGroup, TestAJavaScriptRegexOpensAfterAKeyword, TestEveryShippedStringFormIsLabelled, TestInterpolationInsideAStringIsCode, TestArkInjectSitesAreEachFoundOnce, TestTypeScriptOverArkAgainstAnIndependentCount
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: removing the regex-literal group from `jsGroups`, its class group left in place failed `TestAJavaScriptRegexLiteralIsARawGroup`, `TestAJavaScriptRegexOpensAfterAKeyword`, `TestEveryShippedStringFormIsLabelled`, `TestInterpolationInsideAStringIsCode`, `TestArkInjectSitesAreEachFoundOnce`, `TestTypeScriptOverArkAgainstAnIndependentCount`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang, the group now in `jsGroups` after #55 built the table there. The first regex source leaves a group open, and the keyword, URL and class cases fail; the ark TypeScript tests fail too. *Pulled at `sdom/lang.go:LangJavaScript` — 2026-12-01 — rang: this test on four of its six sources (`/^rgba?\(` left `(` unclosed, `https:\/\/` opened a line comment, `[/]` read as a code bracket, `/'/` opened a string), R121's field test (`BeforeOpenSkipsSpace` and `LineBound` live in no shipped table), and both TypeScript tests reading `appearance.ts`. — and the site has since moved, so this is history rather than a record.*

## Test: a JavaScript regex opens after a keyword
**Purpose:** R459 — a slash opens a regex after punctuation or a keyword, read as a whole token, and divides after a name, a member or a number
**Input:** `LangJavaScript` over `return /don't/i`, `typeof /x/`, `xreturn / 2 / 3`, `a.b / 3 / c`, `inner / 2 / 3`
**Expected:** the first two open a regex — the apostrophe inside is content; the last three are one run of text
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 50
**Fire alarm:** drop the keywords from `jsOperandStart`. Red: `return /don't/i` divides and opens a string at the apostrophe.
**Inject:** sdom/lang.go:jsOperandStart
@alarm-hash: 2a97d15fb190db91
**Pulled:** 2026-12-14 — rang: TestAJavaScriptRegexOpensAfterAKeyword ("return /don't/i", "typeof /x/") and TestTSXDeclsReadsAComponentsChildrenAsText (Card 1-1, n not found).

## Test: a JavaScript quote is line bound
**Purpose:** R460 — a quote that does not close on its line gives the rest of the line back; an escaped newline continues a string, and a template literal crosses lines
**Input:** `LangJavaScript` over `x = it's (1)` ⏎ `f(x)`, `x = it's (1)` ⏎ `f('y')`, `x = "un (1)` ⏎ `(2)`, `x = 'a\` ⏎ `b' (c)`, and a template spanning two lines
**Expected:** the first three demote the quote and pair every paren, and the quote on the next line is a string of its own; the escaped newline stays inside its string; the template is one group
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 51
**Fire alarm:** clear `LineBound` on the quote groups in `jsGroups`. Red: the apostrophe pairs with the quote on the next line. Only that case shows it: a quote left open to the end of input demotes either way.
**Inject:** sdom/lang.go:jsGroups
@alarm-hash: e638736e2f0dfa92
@alarm-red: TestAJavaScriptQuoteIsLineBound
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: removing `LineBound` from the two quote groups in `jsGroups` failed `TestAJavaScriptQuoteIsLineBound`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: TestAJavaScriptQuoteIsLineBound at `x = it's (1)\nf('y')` -- the apostrophe paired with the quote on the next line. The cases ending at end of input could not ring: an unclosed quote demotes there either way.

## Test: JavaScript reads JSX
**Purpose:** R468 — an element opens where an operand starts, pairs or self-closes, reads attribute values and spreads in its head and any text among its children, with braces and child elements its only hatches; a `<` that starts no operand, or no tag, is text
**Input:** `LangJavaScript` over a self-closing element in a call, `<p>Let's go</p>`, an element with string, brace and bare attributes, a fragment, a nested element with a spread and an apostrophe, `/* no */` and a stray `/>` among children, `<T,>(y) => y`, and `a < b && c << 2`
**Expected:** each stream as the test pins it, nothing unclosed, unpaired or demoted
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 52
**Fire alarm:** return no groups from `jsx`. Red: every element case is text, the apostrophes demote, and `/* no */` opens a comment.
**Inject:** sdom/lang.go:jsx
@alarm-hash: a5ce16dc6cef3cf0
@alarm-red: TestJavaScriptReadsJSX, TestTypeScriptHasNoJSXAndTSXDoes, TestEveryShippedStringFormIsLabelled, TestInterpolationInsideAStringIsCode, TestTSXDeclsReadsAComponentsChildrenAsText, TestEveryFieldOfBracketGroupIsLiveSomewhere
**Pulled:** 2026-12-16 — rang, re-pulled after the string and regex labels were added to the tables (R472-R475), by a Sonnet agent in the uncommitted checkout after the simplification pass: making `jsx()` return nil failed `TestJavaScriptReadsJSX`, `TestTypeScriptHasNoJSXAndTSXDoes`, `TestEveryShippedStringFormIsLabelled`, `TestInterpolationInsideAStringIsCode`, `TestTSXDeclsReadsAComponentsChildrenAsText`, `TestEveryFieldOfBracketGroupIsLiveSomewhere`. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-14 — rang: TestJavaScriptReadsJSX, TestTypeScriptHasNoJSXAndTSXDoes, TestTSXDeclsReadsAComponentsChildrenAsText and TestEveryFieldOfBracketGroupIsLiveSomewhere.

## Test: TypeScript has no JSX and TSX does
**Purpose:** R469 — `LangTypeScript` reads no JSX, so a cast or generic stays text; `LangTSX` reads it as JavaScript does, and only the JSX tables carry the element groups
**Input:** `LangTypeScript` over `<Foo>bar;` and `x = <p>it's</p>`; `LangTSX` over the latter; `GroupFor("ELEMENT")` on all three tables
**Expected:** TypeScript leaves both as text and demotes the apostrophe; TSX reads the element; JavaScript and TSX carry `ELEMENT`, TypeScript does not
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Alarm:** 53
**Fire alarm:** build `LangTypeScript` with JSX. Red: `<Foo>bar;` and `<p>it's</p>` read as elements under TypeScript.
**Inject:** sdom/lang.go:LangTypeScript
@alarm-hash: e942ac94d13437fe
**Pulled:** 2026-12-14 — rang: TestTypeScriptHasNoJSXAndTSXDoes ("<Foo>bar;", "typescript: carries ELEMENT true, want false") and TestTSXDeclsReadsAComponentsChildrenAsText ("typescript found n").

## Test: every shipped string form is labelled
**Purpose:** R472, R473 — a layer above tells a string and a regex from code by the opener's label
**Input:** for every shipped table, each literal form it reads, parsed: quotes, Go's raw string and rune, Lua's long brackets, Python's plain and f-string forms, the template literal, a JSX attribute value in quotes, a regex after `=`; and one code bracket per table. The regex class is read from the table by its name
**Expected:** the opener the parse emitted resolves through `GroupFor` to a group whose `Kind` is `string`, `regex` for the regex literal and its class, and empty for the code bracket
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Tests:** TestEveryShippedStringFormIsLabelled
**Alarm:** 54
**Fire alarm:** drop `Kind` from `LangGo`'s rune group. Red: `go: "'x'" opener "'" has kind "", want "string"`, and the restricted-group guard beside it.
**Inject:** sdom/lang.go:LangGo
@alarm-hash: ebbb69fcecfdee39
@alarm-red: TestEveryShippedStringFormIsLabelled, TestEveryRestrictedShippedGroupCarriesAKind
**Pulled:** 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout after the simplification pass: dropping `Kind` from Go's rune group in `LangGo` failed `TestEveryShippedStringFormIsLabelled`, `TestEveryRestrictedShippedGroupCarriesAKind`. Restored from a file copy; `cmp` clean.

## Test: an interpolation inside a string is code
**Purpose:** R474 — a text is classified by its innermost enclosing group, so an interpolation's interior is code and a string inside it a string again
**Input:** a JavaScript template literal holding `${b("c")}`, the same in an HTML script, a Python f-string holding `{b}`, a JSX `b={c}`; a regex with a character class, and a `[` in code at top level and inside parentheses
**Expected:** each text's `Enclosing` opener is the one named, and its group through `GroupOf` has `Kind` `string` for literal text and empty for the interpolation; the class is `regex` and the code `[` has no label
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Tests:** TestInterpolationInsideAStringIsCode
**Alarm:** 55
**Fire alarm:** label `jsGroups`' interpolation group a string. Red: `text "b" is in a group of kind "string", want ""`, for the JavaScript case only.
**Inject:** sdom/lang.go:jsGroups
@alarm-hash: e638736e2f0dfa92
@alarm-red: TestInterpolationInsideAStringIsCode
**Pulled:** 2026-12-16 — rang, re-pulled by hand after the simplifier moved the test's assertions into the shared helper `assertEnclosed`: labeling the interpolation group of `jsGroups` a string failed `TestInterpolationInsideAStringIsCode`, for the JavaScript case. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, re-pulled after the test was rewritten to read through `GroupOf`, by a Sonnet agent in the uncommitted checkout after the simplification pass: labeling the template literal's interpolation group in `jsGroups` as a string failed `TestInterpolationInsideAStringIsCode`; a second break in the same pull, making `reads` ignore `parentAllowed`, failed it too, on the code bracket read as the regex class. Restored from a file copy; `cmp` clean. *Earlier —* 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout after the simplification pass: labeling the template literal's interpolation group in `jsGroups` as a string failed `TestInterpolationInsideAStringIsCode`. Restored from a file copy; `cmp` clean.

## Test: every restricted shipped group carries a kind
**Purpose:** R475 — a literal form cannot ship unlabelled
**Input:** every group of every shipped table
**Expected:** each parse-restricted group has a non-empty `Kind`, except `LangHTML`'s `<style`, which is matched exactly once
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Tests:** TestEveryRestrictedShippedGroupCarriesAKind
**Alarm:** 56
**Fire alarm:** drop `Kind` from `LangLua`'s long-bracket string. Red: `lua: restricted group 2 … carries no Kind`, and the form test beside it.
**Inject:** sdom/lang.go:LangLua
@alarm-hash: 8b5f2b1e8731a025
@alarm-red: TestEveryShippedStringFormIsLabelled, TestEveryRestrictedShippedGroupCarriesAKind
**Pulled:** 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout after the simplification pass: dropping `Kind` from Lua's long-bracket string group failed `TestEveryRestrictedShippedGroupCarriesAKind`, `TestEveryShippedStringFormIsLabelled`. Restored from a file copy; `cmp` clean.

## Test: GroupOf resolves a marker with what encloses it
**Purpose:** R476, R477 — the context answers which group read a marker where the bytes alone do not say
**Input:** `LangJavaScript` over a regex with a character class, a self-closing element and a paired one; `LangShell` over an `if` with its separator and over a heredoc
**Expected:** `GroupFor` answers the code bracket for the class's bytes and `GroupOf` the regex class, for the class's opener and its closer; a text answers no group; each element resolves to the form its closer closes; a separator answers its opener's group; a heredoc body's opener answers none
**Refs:** crc-BracketContext.md, seq-pair.md#2.3b
**Code:** sdom/lang_test.go
**Tests:** TestGroupOfResolvesAMarkerWithWhatEnclosesIt
**Alarm:** 57
**Fire alarm:** drop the settling of a paired opener's group in `rebuild`. Red: the self-closing element resolves to the paired form, `want the form closing on "/>"`.
**Inject:** sdom/context.go:BracketContext.rebuild
@alarm-hash: 5120f1e6979a024a
@alarm-red: TestGroupOfResolvesAMarkerWithWhatEnclosesIt
**Pulled:** 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout after the simplification pass: deleting the first `settle` call in `rebuild` failed `TestGroupOfResolvesAMarkerWithWhatEnclosesIt` alone, on the element form that closes on a slash. Restored from a file copy; `cmp` clean.

## Test: a shell command substitution inside double quotes is code
**Purpose:** R478 — `$(` is a hatch in `LangShell`'s `"` string, so what a substitution holds is code and a string inside it a string again
**Input:** `LangShell` over `echo "a $(foo "c") b"`, `echo "$((1+2))"` and `echo "${x:-$(foo)}"`
**Expected:** each text's `Enclosing` opener is the one named and its group through `GroupOf` has the kind named: `a ` and ` b` in the `"` string, `foo ` in `$(` with no kind, `c` in a `"` string again; `1+2` in the `(` bracket; `foo` in `$(` with the text either side of it in the string
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Tests:** TestShellCommandSubstitutionInsideDoubleQuotesIsCode
**Alarm:** 58
**Fire alarm:** empty the `AllowedInner` of `LangShell`'s `"` group. Red: `no text "foo "`, with the stream showing the interior as string text again and the quotes of the first case paired inside out.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestShellCommandSubstitutionInsideDoubleQuotesIsCode, TestAQuoteInsideACommandSubstitutionHidesNoDeclaration
**Pulled:** 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout: emptying `AllowedInner` of the double-quote group in `LangShell` failed `TestShellCommandSubstitutionInsideDoubleQuotesIsCode`. Restored from a file copy; `cmp` clean.

## Test: shell double quotes admit only the command substitution
**Purpose:** R478, R479 — `$(` is the one hatch, and its group opens nowhere but in a `"` string
**Input:** `LangShell` over a double-quoted string holding a backquoted command, one holding `${x}`, one holding an escaped `$(`, and `x=$(foo)` outside any string
**Expected:** each string is an opener, one text and a closer; the unquoted source is the text `x=$`, the `(` bracket, `foo` and its closer; nothing is unclosed or unpaired
**Refs:** crc-BracketLang.md
**Code:** sdom/lang_test.go
**Tests:** TestShellDoubleQuotesAdmitOnlyDollarParen
**Alarm:** 59
**Fire alarm:** drop `AllowedParent` from `LangShell`'s `$(` group. Red: the unquoted source reads `T"x=" O"$("`, a stream mismatch on the last case only.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestShellDoubleQuotesAdmitOnlyDollarParen, TestABodyNeverClosedGivesItsAnnouncementBack
**Pulled:** 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout: removing `AllowedParent` from the command-substitution group in `LangShell` failed `TestShellDoubleQuotesAdmitOnlyDollarParen` and one bystander. Restored from a file copy; `cmp` clean.

## Test: a quote inside a command substitution hides no declaration
**Purpose:** R478 — the defect the hatch repairs as the shell schema sees it: read as string text, `"$(echo "it's")"` paired inside out, its apostrophe stood in code and opened a string to the end of the file. *Measured 2026-12-16* over 109 scripts in one `/usr/bin`: `distrobox-export` went from 10 declarations to 26
**Input:** `schema.Shell` over `LangShell` and an assignment whose value is that string, then a line declaring the function `foo`
**Expected:** `x` and `foo` are declared
**Refs:** crc-BracketLang.md, crc-ShellSchema.md
**Code:** sdom/schema/declaration_test.go
**Tests:** TestAQuoteInsideACommandSubstitutionHidesNoDeclaration
**Alarm:** 60
**Fire alarm:** empty the `AllowedInner` of `LangShell`'s `"` group. Red: `got "[x] "`, `foo` swallowed by the string the apostrophe opened.
**Inject:** sdom/lang.go:LangShell
@alarm-hash: 72b9a234187a4ca5
@alarm-red: TestShellCommandSubstitutionInsideDoubleQuotesIsCode, TestAQuoteInsideACommandSubstitutionHidesNoDeclaration
**Pulled:** 2026-12-16 — rang, first pull, by a Sonnet agent in the uncommitted checkout: emptying `AllowedInner` of the double-quote group in `LangShell` failed `TestAQuoteInsideACommandSubstitutionHidesNoDeclaration`. Restored from a file copy; `cmp` clean.
