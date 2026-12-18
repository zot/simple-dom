# BracketParser
**Requirements:** R57, R72-78, R165, R166, R192, R294, R297, R309, R346, R347, R353, R356, R358, R362, R373, R391, R401, R407-414, R419, R422, R455, R458, R462-464, R466, R467, R480, R482

The parser. It walks a source once and appends nodes to the document in the
order it meets them.

## Knows
- its language table, its `BracketContext`, and its stack of open groups — each frame
  the group and the text that opened it, pushed and popped by `open`, empty when the
  parse ends — all three being **its own** rather than the walk's, since the walk holds
  no language
- the group currently open, which it receives rather than looks up — the node
  driving the loop *is* the enclosing context

- the **queue of announced bodies** waiting to open, oldest first — a head and a tail, so a
  demotion restores both — and its **memory of failed bodies**, each a form and delimiter
  with the position its scan started from. Both steer the parse and are read by nothing once
  it ends (R422)
- its **memory of restricted openers that demoted** — each the group, the opener's position
  and its bound — kept for one parse and dropped by `Done`; it too only steers (R422, R455)

The source and the position belong to `ParserState`, which it is handed.

## Does
- parses in **code mode**: recognizes every group's openers subject to
  `AllowedParent`, then the open group's closer, then its separators
- parses in **parse-restricted mode**: recognizes only the open group's closer,
  its `Escape`, and the openers of the groups its `AllowedInner` names; every other
  byte accumulates as literal text
- **carries the opener's text down to the closer check**, so a `CloseIsOpen` group
  closes on exactly the bytes that opened it — checked before any opener in either
  mode — and every opener is matched under its group's `BeforeOpen` and `AfterOpen`, in
  code mode and among a restricted group's `AllowedInner` alike, every closer under its
  `BeforeClose`; with `BeforeOpenSkipsSpace` `BeforeOpen` reads the last token past the
  whitespace, a word or one rune, matched whole — a backward step bounded by the whitespace
  run and the word; with `LineHead` an
  opener and a closer match only at a line head, the same test `LineHeadUnbound` makes
  of an opener
- **ends a `LineBound` group unclosed at a newline**, and it is demoted there as at end of
  input, so a slash misread as a regex gives its line back
- **matches a `CloseRegex` closer only where its named groups agree** with the opened
  text, matched against `OpenRegex` again rather than remembered; a match that disagrees
  is content, and the parse moves one byte on, so an overlapping real closer is still
  found. A pattern closer never lands as a stray
- **takes a run that is not the opener's text whole**, inside a close-is-open pattern
  group: shorter as content, longer as content or — with `RejectLongerCloses` — as an
  unbalanced closer that ends the group; the hatches are tried first, so emphasis nests
- **closes an enclosing group from inside a child**, in code mode: a closer that is not
  the open group's but closes a group further down its stack, the nearest first, makes
  the loop return unclosed without consuming; each group in between ends as at end of
  input, and the frame whose closer it is closes on it
- **leaves an owned group alone**: a group whose `Owner` is not empty is never matched, as
  an opener, a closer, a separator or a stray, and never reported from `NodeType`; another
  parser emits its nodes
- compiles each group's `OpenRegex`, `BeforeOpen`, `AfterOpen` and `BeforeClose` once, at
  construction;
  markers stay byte comparisons
- **reads heredocs** (`sdom/heredoc.go`), in code mode at any depth and before any group's
  opener:
  - **announces**: a form's `OpenRegex` matching here, under its `BeforeOpen` and the
    word-boundary rule, the forms in table order, emits an `Announcement` and queues it
  - **opens the oldest body** at a newline while bodies wait: emits an `Opener` holding the
    newline, then scans raw for a closing line — a whole match of the form's `CloseRegex` at
    the head of a body line, the first included, ending its line or the input, its named
    groups agreeing with the announcement's — and emits it as the `Closer`
  - **opens it with an empty opener** right after a closer whose text ends in a newline,
    emitted while bodies wait — a comment on the announcement line
  - **gives a failed body back**: a body reaching end of input rewinds as a demoted group
    does, its announcement is retexted where it stands, and the demotion is recorded as the
    announcement's; the form and delimiter are remembered with the scan's start, so a later
    body that could only fail the same way fails without scanning
  - **keeps what follows the announcement true when it gives a body back**: the retext
    joins up to three nodes into one, so a group opened after the announcement and still
    open — each frame carries its opener's node count — has that count lowered, a
    demotion anchored to the run after it is anchored to the joined run, and the
    announcement's own record is inserted in document order. All are found by byte
    position, which no retext moves. The body is marked given back, so a demotion that
    puts it back in the queue does not open it again, and the demotion keeps the
    records of announcements before its opener, which nothing re-reads
  - **queues and opens nothing** inside a parse-restricted group, and leaves an announcement
    whose line has no newline an announcement
- **saves and restores the queue around a demotion**: `open` takes its head and tail beside
  `len(demoted)` and puts both back when the group demotes, so a re-read queues its
  announcements afresh and a body the group opened is waiting again
- reports from `NodeType` an announcement as a marker with no kind, and a body's opener with
  its form's `Kind`
- emits `Opener`, `Closer`, `Separator`, `Announcement` and `Text`, appending each to the
  document's flat array

## Constraints
- **Output is flat and in document order.** An opener, everything between it and
  its closer, and the closer are **siblings**. The nesting is real while the parse
  is happening — it lives on the call stack — and is simply absent from the data
- **The parse always consumes at least one byte**, so nothing stalls on input it
  does not understand. This holds structurally rather than by a check: the text
  branch is only reached once no marker matched here, so its first advance
  always fires
- **An any-close fallback.** When nothing else matches and no enclosing group closes
  here, any code-mode group's
  **literal** closer is recognized, so a stray `}` lands as a bracket rather than
  derailing the parse; a close-is-open marker outside its group is an opener and has
  already matched as one
- **A group left open at end of input closes there**, with no bytes dropped — unless it
  demotes: then the opener was text, and the parser **rewinds** to the byte after it, drops
  the opener and everything since, and returns to the enclosing loop, which re-reads the
  bytes in its own mode; a `BlankLineBound` group demotes at a blank line the same way,
  unless `LineHeadUnbound` and its opener stood at a line head — decided once, at the
  opener, and carried down with the opener's text; and a blank-line-bound instance of a
  group with `BoundBefore` demotes the same way at a newline whose next line begins with a
  match, tested beside the blank line at the top of the body loop, before any closer or
  opener is sought, with the compiled pattern carried in the body's phase. The
  indent parser and the markdown wrapper are never offered a position inside a group, so
  their state needs no rewind
- **decides a restricted group's demotion once** (R455): a parse-restricted group whose body
  ran to its own bound without ending, with no heredoc body waiting at its opener, is
  remembered by group, position and bound; `open` meeting the same opener with the same bound,
  no body waiting, demotes it at once through the same rewind, queue restore and record,
  without emitting its opener or reading its body. A restricted body never consults a frame
  below its own — only its closer or a rejected run ends it, and the closer search from a
  group inside it stops at it — so its outcome is the source's. A code-mode group is not
  remembered: a frame below it can cut a child short (R356) and change what its body reads.
  The re-reads then cost the span once per demotion rather than once per nesting
- **tries the candidates at a position in turn** (R466): every group that may open here, in
  table order; when the one tried **fails** — its body ran to its bound unclosed, its content
  was refused, or it never met its required separator — it rewinds as a demotion does,
  records nothing, and the next whose opener matches here is tried. Only when none remains is
  the opener text, and the demotion recorded is the first candidate's, so a table whose
  candidates all fail parses as if only the first had been tried. A group that does not
  demote closes at end of input and ends the search
- **keeps the memory per candidate, a choice point** (R467): a re-read meeting a position
  skips every candidate remembered to fail there and goes on to the next. A refused content
  run and a missing separator are remembered as a bound is, the source alone deciding them; a
  group whose children are code mode is not
- **reads a group's head, then its children** (R462-464): before a `RequiredSeparator` the
  closer is not recognized, the inner groups are `AllowedInner`'s, and every other byte is
  content, read in matches of `AllowedContent` — a byte where no match stands fails the group
  there; the separator emits a separator node and switches the inner groups to
  `SeparatedInner`, after which content is free and the closer is live
- **records each demotion on the context** at the rewind — marker, the run it folded into,
  its offset there — and drops the records made inside a group it then demotes itself
- **Whitespace is not a node of its own.** A text run is everything between two recognized
  markers, not a run of non-whitespace. A layer wanting line or indent boundaries
  contributes a parser to the same pass and emits them where they occur, rather than
  splitting text afterwards
- **It is a `Parser`**, and it **takes the loop** on an opener — recursing until the
  matching closer. That is what makes a restricted group's exclusivity structural
  rather than a flag, and what leaves a parser registered only in the outermost loop
  with no position offered inside a group at all

- **Heredocs are its own, not an indent parser's.** Under an `IndentParser` a newline at
  bracket depth 0 is read by the indent parser first, so a body does not open there —
  stated, not guarded; no shipped language has both

## Collaborators
- ParserState: the walk it is handed; the source, the position, `Emit`, `Rewind` and
  `Retext`
- BracketLang / BracketGroup: the table it parses by
- BracketContext: the index it hands to a caller, and which it does not write to
- Doc: receives the nodes, in order

## Sequences
- seq-parse.md
- seq-collaborate.md
