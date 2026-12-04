# BracketGroup
**Requirements:** R61, R63, R64, R66, R67, R71, R168, R290-292, R309, R346-348, R353, R358, R362, R372-374, R390, R401

One entry in a language's table: a set of matching markers, and the two fields
that decide what may be recognized inside it and where it may be recognized at
all. Code brackets, strings and comments are all this one type.

## Knows
- `Open`, `Separators`, `Close`: its markers — literal openers, mid-group markers, and
  the **one** closer
- `OpenRegex`: a pattern opener, anchored where the parse stands, exclusive with `Open`;
  the marker is whatever it matched
- `CloseIsOpen`: the closer is the text that opened this instance — one word for a
  symmetric group, the only way to say it for a pattern group
- `CloseRegex`: a pattern closer, anchored where the parse stands, exclusive with `Close`
  and `CloseIsOpen`; the capture groups it names must equal the same groups in the text
  that opened this instance, which is how a raw string's delimiter or a long bracket's
  level agrees across the two ends
- `BeforeOpen`, `AfterOpen`, `BeforeClose`: patterns with one role each — against the
  rune before an opener, after an opener, against the rune before a closer — each
  satisfied at the edge of the input
- `RejectLongerCloses`: a longer run inside this close-is-open pattern group is a
  rejected closer that ends the group, not content
- `BeforeOpenSkipsSpace`: `BeforeOpen` reads the last non-whitespace rune before the opener,
  across newlines — a regex literal's slash, decided by the token before it with a space
  between
- `LineHead`: the opener and the closer match only at a line head, with spaces or tabs alone
  before them on their line — a tilde fence, which a run of tildes mid-line never is
- `LineBound`: the group also ends, unclosed and demoted, at a newline — a regex literal,
  which never crosses a line
- `DemoteUnclosed`: an opener of this group whose closer is never found was text — the
  parse rewinds and re-reads what it enclosed; without it the group closes at end of input
- `BlankLineBound`: the group also ends, unclosed and demoted, at a blank line — CommonMark's
  inline rule; blank lines, not newlines, so a wrapped span stays a span
- `LineHeadUnbound`: an opener at a line head — only whitespace before it on its line — takes
  no blank-line bound: a fence, which holds blank lines and demotes at end of input only
- `Escape`: the sequence that consumes itself and the byte after it
- `AllowedInner`: what is recognized inside — **nil is code mode**, non-nil (even
  empty) is parse-restricted
- `AllowedParent`: where it may be recognized — nil is anywhere, non-nil only
  inside the listed openers
- `Owner`: the parser that emits its nodes — empty for the bracket parser, `"indent"` for
  the indent parser, any other value for an extension parser above both; every layer below
  the owner ignores the group

## Does
- reports whether it is restricted, which is exactly `AllowedInner != nil`
- matches one of its markers at a position, **honouring word boundaries**: a
  marker whose first byte is a word character must be neither preceded nor
  followed by one, so `do` does not fire inside `download` — and a pattern opener
  honours the rule on the bytes it matched
- matches an opener only where `BeforeOpen` holds before it and `AfterOpen` after it, and
  a closer only where `BeforeClose` holds before it, which is flanking as a table entry
- closes on its literal `Close`, or with `CloseIsOpen` on the opener's own text — for a
  pattern group, the pattern's match here equal to it, so a run's edges need no field

## Constraints
- **nil and an empty slice are different**, in both mode fields. nil is "no
  restriction"; empty is "a restriction with an empty list". The distinction is
  load-bearing — it separates code mode from pure raw mode
- Nesting is not a field. A block comment nests only if its own opener appears in
  its `AllowedInner`
- Carries no name and no identity a node could point at — see crc-Marker.md. It is
  *named* in `AllowedInner` and `AllowedParent` by any literal opener or by its pattern
- **`Open` and `OpenRegex` are exclusive, `CloseIsOpen` contradicts a non-empty
  `Close`, `BlankLineBound` and `LineBound` need `DemoteUnclosed`, `LineHeadUnbound` needs
  `BlankLineBound`, and `BeforeOpenSkipsSpace` needs `BeforeOpen`**; each is a construction error the
  language's table test sees, never a consumer

- **`Kind` is a label this layer never reads.** An uninterpreted string carried for
  a layer above — indent scope needs to know which groups are transparent to the
  level, and no property of a group's *shape* answers that, a comment and a string
  being the same shape with different markers. Storing and ignoring it is not a
  mode: the parsing rules are identical whatever it says

- **`Owner` is read only for whether it is empty.** An owned group stays in the one table
  so its markers resolve, while the bracket parser leaves it to the parser that emits it;
  what the value says is for the owner, which finds its groups by it

## Collaborators
- BracketLang: holds it, and resolves an opener back to the group that owns it
- BracketParser: asks it what matches here

## Sequences
- seq-parse.md
