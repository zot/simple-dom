# DeclIndex: DeclLang, DeclEnds, Decl, IndexDeclarations
**Requirements:** R428, R429, R430, R431, R432, R438, R444, R448, R449, R450, R451, R452

Where each declaration in one source is. A schema says *that* a keyword declares names;
this says on which lines each one lies, once, for every consumer.

## Knows
- nothing between calls: the index is a function over one source, returning a slice. No
  derived state is kept, so there is nothing to stamp
- `Decl`: a name as declared, its keyword, its owner (`""` for none), and its 1-based,
  inclusive start and end lines

## Does
- `IndexDeclarations(l, src)`: for each of `l.Sources(src)` in order, parse with `l.Parse`,
  mark with `l.Mark`, build `l.Ends` once, then walk the document's `DeclarationType`s in
  node order and, for each name `DeclarationNames` gives, record a `Decl`
- start: the keyword's line, or the name's own line when the keyword declares more than one
  name (R430)
- floor: from the name, the last line a bracket group opened within the extent closes on;
  the walk stops at the first node that begins past the extent (R431)
- end: `max(floor, ends.End(…))`, so a language extends the floor and can never shorten it
  (R432)
- owner: `ends.Owner(…)`

## Constraints
- **Every language method is called through the interface** (R448). Go embedding is not
  virtual: a default method calling another method gets the base's, never the override, so
  the index is the only caller and no default calls a sibling expecting the language's own
- **"Never shorten" is enforced here, by the `max`**, not left to each language. One line,
  local, and the violation — a range that silently misses an edited line — is expensive and
  quiet. That is the bar for a guard
- **No comment is in a range** (R438), and no step adds one: the floor stops at the first
  node past the extent, which is what keeps the successor's doc comment out, and the start is
  the keyword's line, never a line above it. The language rules keep it on their side
- **A refusal is an error, not an empty index** (R451): a parse or pass that fails, or
  `DeclarationNames` answering `ErrDeclarationsStale`. An empty slice means *this source
  declares nothing*, which a consumer must be able to tell apart from *could not read it*
- **Names and extents only** (R429). No lookup, no `Type.Method`, no count, no extension
  table, no exported flag: each consumer asks those on top
- `DeclLang`, `DeclEnds`, `Decl`, `IndexDeclarations` and the shared end rules (the floor,
  and the indent frame on `IndentLang`) are `sdom`'s; the bundled languages are `schema`'s,
  since `sdom` cannot import the passes they mark with (R452)

## Collaborators
- BracketLang: the base every `DeclLang` method defaults to
- IndentLang: overrides `Parse` and `Ends` for an indent language
- BracketContext: `DeclarationNames` for a keyword's names, `Closer` for the floor
- Doc: the node array, `Line`, `IndexOf`
- DeclSchema: the bundled languages, each a `DeclLang`

## Sequences
- seq-index.md
