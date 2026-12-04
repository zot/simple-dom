# ParserState
**Requirements:** R155, R156, R157, R158, R161, R162, R163, R164, R167, R224, R350, R420, R421

One pass over one source. It owns the walk and the loop; it knows nothing about
any language.

## Knows
- the source and the position
- the nodes emitted so far — as a count, an appender and the **last node**, never as
  an array; the last node is the **live text run** while the walk is inside one
- the **`Origin`** for this parse, which every node it produces carries
- the one `Parser` driving it

## Does
- offers each position to the parser **exactly once**
- treats a position as unrecognized only when **neither** the position **nor** the
  node count changed, and then **advances** one byte — creating the text run on the
  first declined byte and extending it on every later one, a substring and a length
  bump, so the array is in document order without anyone ordering it
- distinguishes **`Advance`**, which consumes bytes as text, from **`SetPos`**, which
  only moves — a lookahead goes forward and back and changes nothing
- ends the live run at `Emit`; the next declined byte starts a new one
- **rewinds** on request to a node count and a position, truncating the array and making
  the last remaining node live again when it is a `Text`
- **retexts** an emitted marker on request: the marker becomes text where it stands,
  joined with the text runs on either side into one, so a run is still everything
  between two markers; the joined run is live when it is last, and is returned. The run
  before the marker is extended in place when there is one, so a record anchored to it
  stays good. With `Rewind`, the two
  ways back, and both keep the run true
- builds the document from what was emitted, and returns it alone

## Constraints
- **`Emit`, `NodeCount` and `Last`, never the slice.** A parser appends, asks how
  many, and looks at the node before the position; it never needs the array, and
  handing out the live one is the aliasing shape two gaps already record
- **A parser never emits over bytes already in the live run** — stated at `Emit`,
  not guarded. The run is not shrunk there, and a parser that backs up does so
  through `Rewind` or `Retext`
- **One parse, one `Origin`.** With several parsers collaborating there is still
  one pass. A per-context origin would mint two for a single document, and merging
  a location from one with a location from the other is defined to panic
- **The walk arbitrates nothing.** It holds one parser; which language rule wins is
  that parser's business, and a loop deciding between parsers would be a second
  place to encode precedence
- **Progress is a byte or a node**, so the loop terminates. A parser that emits at
  one position without ever advancing would spin — a parser bug, stated rather
  than guarded, since the check would cost every position of every parse to catch
  what a first run makes obvious

## Collaborators
- Parser: the one it drives, which may delegate to others
- Doc: receives the emitted nodes, in order
- Loc / Origin: every node's provenance comes from this pass

## Sequences
- seq-collaborate.md
