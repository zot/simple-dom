# BracketContext
**Requirements:** R80-86, R91, R126-128, R152-154, R193-198, R222, R291, R299, R310, R349, R355, R357, R360, R392, R411, R417, R418, R463, R464, R471, R476, R477

The schema's parse context: a concrete type, not an interface. It carries the
language through the parse and **outlives** it to own the pairing links.

## Knows
- the language, during the parse
- the **`Origin` it minted for this parse**, which every node it produces carries
- the pairing links, afterwards — a closer pairs with an opener when it is the group's
  literal `Close`, the opener's own text for a `CloseIsOpen` group, or a whole match of
  `CloseRegex` whose named groups agree with the opener's (R360); a longer run the
  group rejected (R309) ends it unpaired, since the parse ended it there; and under a
  code-mode group a closer of an opener further down pairs with the nearest such, ending
  the openers above it unpaired (R356):
  - an **opener** knows its closer and its enclosing opener
  - a **closer** knows its opener
  - an **opener** also knows the **separators** belonging to its group
  - a **separator** knows its opener
  - an **announcement** knows the opener of its body, and a **body's opener** its
    announcement — a link that is not containment
  - **any other node** knows its enclosing opener
- the **declaration links**: a `*DeclarationType` maps to every `*DeclarationName` it
  declares — one entry for a plain declaration, several for a group; typed at both ends
- the structural generation it was built against

## Does
- mints one origin per parse, before any node exists, and hands it to the parser
- hands the parser the group currently open
- records the pairing as the parse discovers it
- reports whether its links are fresh, and rebuilds them when its stamp is stale
- **holds** the declaration links; it does not derive them — and answers them through
  `DeclarationNames`, a method returning the document's own name nodes, refusing when stale
- **derives the heredoc links with a queue** beside its stack: an announcement joins it, an
  opener met while it is not empty is the oldest one's body, and inside a body only a closer
  agreeing with that announcement, under the form its text matches, is a marker
- answers `Body` and `Announcement`, nil where there is no link
- answers `Opener` and `Closer` as the typed marker kinds, and `Doc`, the document it is
  bound to
- **pairs over shared openers** (R471): an opener's bytes resolve to every group that can
  have read them, in table order, up to the first that does not demote — the end of the
  parser's search — and a closer is the opener's when it closes any of them; a group with a
  `RequiredSeparator` is read in its head's mode until its separator and in `SeparatedInner`'s
  after it (R464), so a stray closer in a restricted body is text here as it was in the parse
  — and its closer is not its closer until that separator is among its separators (R463), at
  the top of the walk's stack or below it, so the head's stray closer pairs with nothing here either
- **resolves every group whatever its `Owner`**: the pairing walk finds a marker's group from
  its bytes through the whole table, so an opener and closer another parser emitted pair as
  any others do
- answers a group's **`InnerText`** and **`OuterText`**, mirroring `innerHTML` / `outerHTML`,
  by rendering the nodes between (or including) the markers; a group open at end of input
  runs to the end of the document
- answers **`Unclosed`** and **`Unpaired`**: the openers with no closer and the closers
  with no opener, in document order — where a document's lost tail, a stray closer and a
  rejected longer run are visible
- answers **`Demoted`**: every opener the parse demoted to text, and every announcement a
  failed body gave back — marker, the `Text` run
  it was folded into, its offset there — recorded at the rewind rather than derived, since
  the node no longer exists, and anchored to the run so a mutation elsewhere does not move
  it

## Constraints
- **`Doc` does not own these links.** Not every document has brackets, and a
  markdown DOM would carry two dead maps forever. The layer that needs the state
  owns it
- **Stamped, not registered.** The context stamps itself with the document's
  structural generation and rebuilds when stale — so `Doc` keeps no registry and
  issues no callbacks, and reading the generation inside a mutation window refuses,
  which reaches this index without it knowing a guard exists
- **The index is checkable, not merely believed.** Every link is derivable from the
  flat array alone, so a consumer walking it with a stack, and a queue for heredocs,
  reaches the same answers. An index
  nothing outside can contradict is an assertion
- **It is the only derivation, and that is the simplification.** The parse records
  no fact the array implies — one copy of it, built on demand. What
  checks it is a walk written *outside* the library, since an index verified by code
  sharing its author and its helpers is verified by something liable to share its
  misconceptions
- **One index, not four.** The pairing, the enclosure and the declaration links live
  in a single `map[Node]BracketInfo` rather than four maps. It is a **flat value
  struct**, and it won on allocations rather than size: a boxed `NodeInfo` hierarchy
  is the smaller index — plain nodes carry 16 bytes rather than 96 — but an interface
  value cannot hold a struct inline, so every entry becomes its own heap object.
  Measured over 15,747 nodes: **111 allocations against 15,858**, on an index
  `rebuild` recreates at every structural change. The flat struct also allocates less
  than the three maps it replaces
- **How the links are stored is not part of the contract.** What the context owes is
  the answers; one map or several is its own business, which is what makes the
  consolidation a free change
- **The declaration links are the one index this context cannot rebuild.** The
  pairing is recoverable from the finished array; declarations are not, because
  `sdom` does not know what announces one in any language. Storage is here and
  **freshness is answered at the accessor**, which is the one call every reader
  makes — and a stale accessor **refuses** rather than returning the old map or an
  empty one. An empty answer reads identically to *this keyword declares nothing*,
  which is the plausible wrong answer `IndexOf` already refuses on the same grounds

- **Slices are handed back live, by design.** `Separators` and `DeclarationNames` return
  the stored slice. Every consumer of `sdom` is fire-and-forget — mini-spec is a CLI that
  builds, uses and exits; microfts2 indexes and searches and caches no slices — so there is
  no lifetime in which aliasing is a hazard, and a copy per call buys nothing. Documented at
  the accessor, not guarded

- **answers which group read a marker**, `GroupOf(n)` (R476, R477): an opener's own, a
  closer's or separator's opener's, none for any other node or a heredoc body's opener.
  The walk derives it, since a node holds no group pointer and the bytes alone do not
  say: candidates are the enclosing body's hatches where restricted, else every group
  its `AllowedParent` admits, and the closer settles which of several read it.
  `BracketLang.GroupFor` has only the bytes and cannot tell a regex's class from the
  code bracket; the pairing itself still resolves by bytes (see gap `O37`)

## Collaborators
- Doc: supplies the nodes and the generation this stamps against
- BracketParser: the parse that populates it
- Marker: the nodes the links pair

## Sequences
- seq-parse.md
- seq-pair.md
