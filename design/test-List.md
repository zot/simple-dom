# Test Design: List and RequirementList
**Source:** crc-List.md

## Test: items derive from the literal and the literal is preserved
**Purpose:** R199, R200, R202 — nothing normalised on the way in
**Input:** `a,b`, ` a ,  b `, `crc-Store.md, crc-Index.md`
**Expected:** each reads its two items trimmed; each renders back byte-exact; each node has exactly one child; `ParseList` on `a, b | rest` returns remainder ` | rest`
**Refs:** crc-List.md
**Code:** sdom/list_test.go
**Alarm:** 1
**Fire alarm:** make `Items` trim nothing — ` a ,  b ` reads `[" a " "  b "]`.
**Inject:** sdom/list.go:List.Items
**Pulled:** 2026-09-03 — rang — but on the first pull **not on this test**: it asserted a count of two, and two untrimmed items are still two, so only `SetItems`' equality check and the range expansion objected. The test now compares values; re-pulled by hand the same day and it rang here: `" a ,  b ": items [" a " "  b "], want ["a" "b"]`.

## Test: SetItems rewrites canonically and refuses what would not read back
**Purpose:** R201, R203 — the guarded write, here and only here
**Input:** parse ` a ,  b `; `SetItems([x y z])`; then `SetItems([a,b c])` and `SetItems([p q])`
**Expected:** after the first, the literal is `x, y, z` and the node is altered; the second and third return an error and the literal is still `x, y, z`
**Refs:** crc-List.md, seq-anchor.md#3
**Code:** sdom/list_test.go
**Alarm:** 2
**Fire alarm:** drop the re-parse and write unconditionally — `SetItems([a,b c])` succeeds and `Items` reads back four items where two were set. The byte round-trip is blind to it, which is the whole point of the guard.
**Inject:** sdom/list.go:List.SetItems
**Pulled:** 2026-09-03 — rang: both bad writes accepted and `a refused write changed the literal to "p q"`, only this test.

## Test: requirement ranges expand, reversed ranges contribute the low ref
**Purpose:** R204, R206
**Input:** `R4, R5-7, R10-R12, R9-R8`; and `ParseList` over `R5-7`
**Expected:** `Items()` is `[4 5 6 7 10 11 12 8]`; the plain parser reads `R5-7` as the single item `R5-7`, a string
**Refs:** crc-RequirementList.md
**Code:** sdom/list_test.go
**Alarm:** 3
**Fire alarm:** expand a reversed range as an empty run rather than its low ref — `8` goes missing.
**Inject:** sdom/list.go:RequirementList.Items
**Pulled:** 2026-09-03 — rang: `items [4 5 6 7 10 11 12], want [... 8]` — the 8 gone, only this test.

## Test: SetItems condenses
**Purpose:** R205 — maximally condensed, sorted, de-duplicated
**Input:** `SetItems([12 7 8 9 4 4 10 11])`; `SetItems([7 8])`
**Expected:** `R4, R7-12`; `R7, R8`
**Refs:** crc-RequirementList.md
**Code:** sdom/list_test.go
**Alarm:** 4
**Fire alarm:** condense runs of two — `R7, R8` becomes `R7-8`.
**Inject:** sdom/list.go:RequirementText
**Pulled:** 2026-09-30 — re-pulled once the code was committed; rang: `got "R7-8", want "R7, R8"`, only this test. Previously 2026-09-29 — rang: `got "R7-8", want "R7, R8"`, only this test, after `RequirementText` was rewritten over `runs`. First pulled 2026-09-03, same signature. The edit site is `RequirementText`, which `SetItems` delegates to.

## Test: Ranges is the set's shape, not the literal's spelling
**Purpose:** R364 — maximal runs, ascending, pairs and singletons included
**Input:** `R5, R6, R7, R9-R8`; `R10, R4, R4`; `R1-3, R5, R6`
**Expected:** `[[5 8]]` (the reversed range contributes 8, which joins the run); `[[4 4] [10 10]]`; `[[1 3] [5 6]]`
**Refs:** crc-RequirementList.md
**Code:** sdom/list_test.go
**Alarm:** 5
**Fire alarm:** read the literal's spelling instead of the set — one run per literal item, from the item's own ends — so `R5, R6, R7, R9-R8` reads `[[5 5] [6 6] [7 7] [9 8]]`. `runs` is untouched, so `SetItems` stays right and only this test can object.
**Inject:** sdom/list.go:RequirementList.Ranges
**Pulled:** 2026-09-30 — re-pulled once the code was committed; rang: `"R5, R6, R7, R9-R8": ranges [[5 5] [6 6] [7 7] [9 8]], want [[5 8]]`, all three cases, only this test. Previously 2026-09-29 — rang: `"R5, R6, R7, R9-R8": ranges [[5 5] [6 6] [7 7] [9 8]], want [[5 8]]`, all three cases, only this test.

## Test: Contains reaches inside a range
**Purpose:** R365
**Input:** `R2, R5-7`
**Expected:** 2, 5, 6, 7 are members; 1, 3, 4, 8 are not
**Refs:** crc-RequirementList.md
**Code:** sdom/list_test.go
**Alarm:** 6
**Fire alarm:** answer from the literal's items unexpanded — look for `"R"+n` among `List.Items()` — so 2 still reads present and every member of `R5-7` reads absent; red names 5, 6 and 7.
**Inject:** sdom/list.go:RequirementList.Contains
**Pulled:** 2026-09-30 — re-pulled once the code was committed; rang: `Contains(5) = false, want true`, likewise 6 and 7, only this test. Previously 2026-09-29 — rang: `Contains(5) = false, want true`, likewise 6 and 7; 2 still present, only this test.

## Test: an empty set writes an empty literal
**Purpose:** R366 — the documented corner, pinned so a change to it is deliberate
**Input:** parse `R1`; `SetItems([])`; then `ParseRequirementList("")`
**Expected:** the literal is empty and `Items`, `Ranges` are empty; the parse is refused
**Refs:** crc-RequirementList.md
**Code:** sdom/list_test.go
