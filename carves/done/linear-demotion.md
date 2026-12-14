# Carve: linear-demotion

An opener that demotes makes the parser rewind and re-read its span, and inside a list nothing
bounds an emphasis group before the list ends, so each unpaired marker there opens a nested group
that fails and re-reads, and its parent fails and re-reads it all again: the parse doubles with
every lone marker. Measured 2026-12-14 from mini-spec, whose `validate` spent 36 seconds on
microfts2, all of it in one 155-line CRC card, `design/crc-DB.md`, about twenty of whose list items
hold a Go pointer type written outside backticks: that card parses in 18.6 seconds, and in
milliseconds with those stars in backticks. A reproduction of `n` items `- x: *T handle` takes 1.2
ms at 8, 18 ms at 12 and 67 ms at 14, four times per two items; the same lines as separate
paragraphs stay at 0.1 ms, since a blank line bounds the group. The input is malformed, and mini-spec
already reports those stars as delimiter findings, but no input should make the parse exponential.

## Status

- [x] ~~**Item 1 — a demotion is decided once.**~~ **LANDED (2026-12-14 — `#51`.)**

## Decisions

**DECIDED (Bill, 2026-12-14): fix it in simple-dom**, rather than in the documents that trigger it,
by remembering demotions (Item 1). Asked from mini-spec's `#232 (micro-spec.md item 70)`, whose
`validate` it slows; the fix is made by a mini-spec subagent, and Bill stages it.

<a id="1"></a>

## Item 1

**Item 1 — a demotion is decided once.** The parser remembers each opener that demoted because its
body ran to **its own bound** without a closer, keyed by the group, the opener's position and the
bound; meeting the same opener again with the same bound, it demotes at once without parsing the
body, producing exactly what the slow path produces — the same text, the same recorded
`DemotedOpener`, the same heredoc queue. Only that failure is remembered: a body cut short by an
enclosing group's closer (R356) may close when read in another context. The memo lives for one
parse. Needs a guard that a 40-item list of lone markers parses well under a second, with a fire
alarm that removes the memo lookup, and a check that the parse is byte-identical to the slow path's
on nested and mixed cases. Does not change what demotes, only how often it is decided.
