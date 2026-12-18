# Requirements

## Feature: node protocol
**Source:** specs/node-protocol.md

- **R1:** `sdom` parses a source into a flat array of nodes held in document order.
- **R2:** Bytes the parse does not model are preserved exactly and re-emitted unchanged.
- **R3:** (inferred) The node array tiles the document: spans are contiguous and half-open, the first begins at offset 0 and the last ends at the end of the source.
- **R4:** Nesting is expressed as links owned by the layer that needs them, never as node children.
- **R5:** The package is `sdom`, located in `sdom/`, in Go module `github.com/zot/simple-dom`.
- **R6:** `Node` is an interface declaring exactly `Kids() []Node`, `Location() Loc`, `Render() (string, error)` and `Equals(Node) bool`.
- **R7:** `Kids` returns the node's children in document order; a leaf returns none.
- **R8:** `Render` returns the bytes the node stands for at the time of the call.
- **R9:** `Render` is given neither the document nor any other context.
- **R10:** `Equals` never compares `Location`.
- **R11:** `Parse` is not a method on `Node`; only concrete kinds that genuinely parse from text declare it.
- **R12:** Each schema's parse context is a concrete type rather than an interface.
- **R13:** Every concrete node kind declares its own `Equals`, whose minimum body asserts the argument to that kind and delegates to the embedded `Compound`.
- **R14:** A kind holding state its children do not carry compares that state in its `Equals`; a kind whose state is derived from its children compares nothing beyond them.
- **R15:** `Text` is a leaf node that holds bytes and has no children.
- **R16:** `Compound` is a node whose children tile its span, which renders by concatenating its children's renders and performs no parsing.
- **R17:** `Compound` is embedded by every compound defined in the layers above `sdom`, which supply only how their own children are computed.
- **R18:** A bracket group is never a node; no node kind may model one or be named one.
- **R19:** Compound nodes exist only for stenciling — a region a tool reads or writes as a value.

## Feature: location
**Source:** specs/location.md

- **R20:** A node's location separates provenance — where it was read from — from faithfulness — whether it still renders those bytes.
- **R21:** `Loc.Offset()` returns the source position the node was read from, or −1 when there is no provenance.
- **R22:** `Loc.Length()` returns the node's current rendered extent in bytes.
- **R23:** `Loc.Altered()` reports that the node was read from its offset and no longer renders the bytes there.
- **R24:** `Loc.Faithful()` is true when the node has provenance and is not altered.
- **R25:** A faithful node renders exactly the source span at its offset.
- **R26:** The zero value of a location means "no provenance", and never "offset 0".
- **R27:** A node that has been changed keeps its offset.
- **R28:** A compound is altered if any of its children is, computed on read rather than stamped at edit time and propagated upward. *(Provisional — see gap O1. The implementation also requires the children's spans to run contiguously from the compound's own offset; closing O1 rewrites this requirement and the spec sentence behind it.)*
- **R29:** For an altered node the offset is historical while the length is current, so the pair names a span the node never owned; a consumer uses the offset alone unless the node is faithful.
- **R30:** `Split` divides one node's span into two, each keeping the provenance of the part of the source it now covers.
- **R31:** `Merge` joins two adjacent nodes into one.
- **R32:** `Split` and `Merge` are `Doc` methods, because both change node membership.
- **R33:** `Merge` checks adjacency when both operands are faithful, from their two locations alone at the call site, and does not check it otherwise.
- **R34:** A merged node is faithful only if both operands are faithful.
- **R35:** A merged node takes the first operand's offset when that operand has provenance, and the second operand's offset otherwise.
- **R36:** A split followed by a merge of the same pair returns the original span with its provenance intact.
- **R88:** A node's offset is relative to the source of the document it belongs to; a document's base offset never enters a location.
- **R89:** A location carries the parse it came from, as an `Origin`.
- **R90:** `Origin` is a concrete type carrying a name, rather than an interface or an empty marker.
- **R91:** An origin is minted once per parse and shared by every node that parse produces, so two parses of the same source yield two origins.
- **R92:** Setting a location's origin is a chained operation; the constructor taking an offset and a length is unchanged.
- **R93:** A nil origin is unknown rather than different, and is compatible with any other origin.
- **~~R94:~~** (Retired T2 — see R118) Merging two locations whose origins are both present and different panics.
- **~~R95:~~** (Retired T3 — no replacement) That panic is not the mutation-window sentinel, so `Mutate` re-raises it rather than converting it to an error.

## Feature: document
**Source:** specs/document.md

- **R37:** A `Doc` holds the source bytes, a base offset, the flat document-order node array, an open `data` slot, and two derived indices.
- **R38:** A `Doc`'s base offset is its own position within an outer document. *(See R88, which states the other half: node offsets are relative to the document's own source and never include the base. Tracked as gap O9 until the code matches.)*
- **R39:** A `Doc`'s derived indices cover its own node array and nothing else: one from node to position, one over lines.
- **R40:** A `Doc` holds no schema-specific state; any other derived state is owned by the layer that needs it.
- **R41:** `Prev` and `Next` navigate by node rather than by position.
- **R42:** A `Doc` exposes a monotonic structural generation.
- **R43:** The structural generation is bumped whenever node membership changes.
- **R257:** `Insert(before, n)` places a node before an existing one, or at the end when `before`
  is nil, inside a mutation window; it is the membership verb by which a schema's synthetic
  material enters a document.
- **R44:** A content edit does not bump the structural generation.
- **R45:** A layer holding state derived from document structure stamps itself with the generation it was built against and rebuilds when that stamp is stale.
- **R46:** A `Doc` keeps no registry of derived indices and issues no invalidation callbacks.
- **R47:** `Mutate` brackets a set of edits on the document.
- **R48:** Edits inside a mutation window are applied directly; nothing is queued and nothing is deferred.
- **R49:** Inside a mutation window `Prev`, `Next`, the position lookup, the line lookup and reading the structural generation all refuse, by panicking with a typed sentinel.
- **R50:** `Mutate` converts that typed sentinel into an error.
- **R51:** A panic that is not the typed sentinel is re-raised unchanged.
- **R52:** The derived indices rebuild once, at the exit of a mutation window.
- **R53:** `Mutate` saves and restores its window state rather than counting it, so a nested call is a pass-through.
- **R54:** A mutation window provides no rollback.
- **R55:** An error or a panic escaping the mutation function poisons the document; there is no reset, and recovery is to re-parse.
- **R56:** `sdom` provides no operation log, queued edit plan, transaction or undo.
- **R118:** Every node in a document that names a parse names the same one; building a document from nodes of two different parses panics. A node with no origin makes no claim and is compatible with any document.
- **R119:** A document's nodes must describe its source. Beyond the shared-parse check this is not verified, because the guard would cost more than the failure, which is loud in every other test.
- **R120:** When both operands are faithful, a merged node's text is a slice of the document's source rather than a separate copy of it; when either is altered its bytes are not in the source, so a new string is unavoidable. The *values* are equal either way — what differs, and what is asserted, is whether the result shares the source's storage. *(See gap O12: whether the fast path also avoids building a string it discards is a separate claim, and an unmeasured one.)*
- **R456:** Each structural edit inside a mutation window costs the same however large the document is, so a window making k edits to a document of n nodes costs O(n + k).
- **R457:** `Nodes` stays open inside a mutation window and returns the node sequence as edited so far; it assembles the array only when an edit has changed it since the last read, and a slice taken before an edit does not show it.

## Feature: parser protocol
**Source:** specs/parser-protocol.md

- **R155:** One source is walked once, and several parsers may contribute nodes to that single
  pass rather than a later layer splitting and re-carving the array.
- **R156:** `ParserState` owns the walk — the position and the nodes emitted so far, the last of
  which is always current — and exposes `Src`, `Pos`, `SetPos`, `Advance`, `At`, `Emit`,
  `NodeCount` and `Last`.
- **R157:** `ParserState` mints and owns the parse's `Origin`, so a document produced by several
  collaborating parsers carries exactly one.
- **R158:** `ParserState` exposes `Emit`, `NodeCount` and `Last` rather than the emitted node slice,
  so no live array is handed to a parser.
- **R224:** The array is the only parse state: the first byte nobody recognizes creates a `Text` and
  every further byte consumed as text extends it, so the last node is always current; `Advance`
  consumes and extends, `SetPos` only moves.
- **~~R225:~~** (Retired T24 — see R421) `Emit` ends the live text run and does not shrink it; a parser never emits a node over
  bytes already in the run — stated, not guarded; the one parser that backs up does so through
  `Rewind` (R350), which keeps the run true.
- **R350:** `Rewind(count, pos)` truncates the array to `count` nodes, moves the position back to
  `pos`, and makes the last remaining node the live text run when it is a `Text`, so bytes re-read
  from there extend it as declined bytes do; after a rewind to a marker the next declined byte
  starts a new run.
- **R159:** A `Parser` either recognizes something at the head of the input and emits it, or does
  nothing at all.
- **R160:** `Parser.NodeType` reports the kind of the node `Parse` would emit at this position
  without emitting it, and reports separately that it would emit nothing — the two being different
  claims.
- **R161:** `Parse(src, base, parser)` returns only the document; each parser owns its own context,
  which a caller reads from the parser it constructed.
- **R162:** `ParserState` holds one parser, which may delegate to others. Composition and
  precedence are the parser's own business and the walk arbitrates nothing.
- **R163:** Each position is offered to the parser exactly once.
- **R164:** A position counts as unrecognized only when **neither** the position **nor** the
  emitted-node count changed, and the loop then takes one byte as text. Position alone misses a
  zero-length node; node count alone misses a parser that advances without emitting.
- **R165:** A parser may recognize one thing and return, leaving the loop to offer the next
  position, or take the loop and recurse until its own terminator.
- **R166:** A parser registered only in the outermost loop is offered no position inside a group,
  which is what makes suppression structural rather than a check.
- **R192:** `Parser.Done` is called once after the document is built, which is where a parser
  binds a derived index to it — nothing earlier can, the nodes being emitted first.
- **R167:** Progress is a byte or a node, so the loop terminates. A parser that emits at one
  position without ever advancing is a parser bug and is stated rather than guarded.
- **R420:** `ParserState.Retext(n)` turns an emitted marker into text where it stands, joined with the text runs on either side into one, and makes the joined run the live one when it is last; it returns the joined run, which is the run before the marker, extended, when there is one.
- **R421:** `Emit` ends the live text run and does not shrink it; a parser never emits a node over bytes already in the run, stated rather than guarded; a parser that backs up does so through `Rewind` (R350) or `Retext`, which keep the run true.
- **R422:** A parser records no fact the array implies: the context derives what it owes from the array on demand. State that only steers the parse, read by nothing once the parse ends, is not a record: the bracket parser's recursion stack, its heredoc queue, its memory of bodies that failed to close, and its memory of restricted groups that demoted (R455).

## Feature: bracket parser
**Source:** specs/bracket-parser.md

- **R57:** The bracket parser parses a source into a flat, document-order stream of `sdom` nodes.
- **R58:** The parser is table-driven: supporting a new language means adding a table entry, not code.
- **R59:** Strings and comments are expressed as bracket groups rather than as special cases.
- **R60:** `BracketLang` carries the language's bracket groups and no other language configuration.
- **R61:** `BracketGroup` declares `Open`, `Separators`, `Close`, `Escape`, `AllowedInner` and `AllowedParent`.
- **R62:** There is no comment configuration: a line comment is a group closing on a newline, and a block comment a group closing on its terminator.
- **R63:** A block comment nests only when its own opener is listed in its `AllowedInner`.
- **R64:** `AllowedInner` nil means code mode — every group's openers are recognized inside the group.
- **~~R65:~~** (Retired T6 — see R294) `AllowedInner` non-nil, including empty, means parse-restricted — only the group's own `Close`, its `Escape`, and the listed openers are recognized, and every other byte is literal.
- **R66:** `AllowedParent` nil means the group is recognized in any context; non-nil means it is recognized only while parsing inside one of the listed openers.
- **R67:** nil and an empty slice are semantically distinct in both `AllowedInner` and `AllowedParent`.
- **R68:** `BracketLang` carries no indent parameters and no flag enabling indentation; a language needing indent scope is described by a type that embeds `BracketLang`, and the type is the flag.
- **~~R69:~~** (Retired T1 — see R121) The package exports the language tables `LangGo`, `LangShell`, `LangPascal` and `LangJavaScript`, chosen so that every field of `BracketGroup` is exercised by at least one of them.
- **R70:** Language tables are Go values; the package ships no config-file format or loader for them.
- **R71:** A marker whose first byte is a word character is recognized only at a word boundary — neither preceded nor followed by a word character.
- **R72:** A group's separators are recognized only while that group is the one currently open.
- **R73:** When no other marker matches and no enclosing group closes here (R356), any code-mode group's closer is recognized, so a stray closer lands as a bracket rather than derailing the parse.
- **R356:** In code mode, a closer that does not close the current group but closes an enclosing one ends every group in between and pairs with that one, the nearest if several would; each group in between ends as at end of input, demoted if `DemoteUnclosed` and otherwise unclosed. It applies to every closer, and not inside a parse-restricted group; the search for an enclosing group stops at a parse-restricted one, whose own closer can still end it.
- **R74:** The parse always consumes at least one byte.
- **R75:** A group left open at end of input closes there unless its group demotes (R346), and no
  bytes are dropped either way.
- **R76:** Whitespace is not a node of its own: it folds into text, so a text run is everything between two recognized markers.
- **R77:** The emitted stream is flat and in document order — an opener, everything between it and its closer, and the closer are siblings in the array.
- **~~R78:~~** (Retired T22 — see R416) The parser adds the node kinds `Opener`, `Closer` and `Separator`; every other byte becomes `Text`.
- **R79:** A marker node holds the bytes it matched and no reference to its bracket group; the active group comes from the parse context.
- **R80:** The parser's parse context is a concrete type, carrying the language during the parse.
- **R81:** The parse context outlives the parse and owns the bracket pairing links.
- **R82:** An opener knows its closer and its enclosing opener.
- **R83:** A closer knows its opener.
- **R84:** Any node that is not a bracket marker knows its enclosing opener.
- **R85:** The pairing links are owned by the parse context and never by `Doc`.
- **R86:** The pairing links are a derived index: the context stamps itself with the document's structural generation and rebuilds when that stamp is stale.
- **~~R87:~~** (Retired T23 — see R418) Every bracket link is derivable from the flat array alone: a consumer walking it with
  its own stack reaches the same closer, opener, enclosing opener and separators the context
  reports. The index is a convenience over structure the array already carries, never a fact
  only the index holds.
- **R355:** The derivation ends a group wherever the parse did: a closer that does not pair with
  the opener on top, but is a whole match of that group's pattern longer than the opener's text
  in a `RejectLongerCloses` group, pops the opener unclosed and pairs with nothing, so later
  closers pair with the enclosing group as they did in the parse.
- **R357:** When the group on top is in code mode, the derivation pairs a closer that neither
  pairs with nor was rejected by the opener on top with the nearest opener further down that it
  closes, popping every opener above that one unclosed, as the parse ended them (R356), and
  never searching below a parse-restricted group.
- **R360:** The derivation pairs a `CloseRegex` closer with an opener only when the closer's
  text is a whole match of `CloseRegex` and every named group agrees with the opener's text
  matched against `OpenRegex`, so an edit cannot pair an opener with a closer of another
  instance.
- **R121:** The package exports the language tables `LangGo`, `LangShell`, `LangPascal`,
  `LangJavaScript`, `LangTypeScript`, `LangTSX` and `LangLua`, chosen both so that every field of
  `BracketGroup` is exercised by at least one of them or by the markdown base's table that
  `sdom/schema` ships, and so that the languages mini-spec reads are covered.
- **R361:** `LangLua` reads long strings and block comments at every level, `[==[ … ]==]` and
  `--[==[ … ]==]`, each closing only on a closer with the same number of `=`; a closer of
  another level inside is content.
- **R363:** `LangShell` opens a `#` comment only at the start of input or after whitespace or
  one of `;&|()<>`, so a `#` inside a word — `a#b`, `$#`, `${#x}` — is text.

- **R152:** An opener knows the separators belonging to its group.
- **R153:** A separator knows its opener.
- **R154:** How the parse context stores its links is not part of its contract: what it owes is
  the answers, and whether it keeps one map or several is its own business.

- **R168:** `BracketGroup` carries an uninterpreted `Kind` label, which the bracket parser never
  reads and which leaves a group's shape and the parsing rules unchanged.
- **R169:** `LangPython` is shipped, and is the first `IndentLang`.
- **R170:** Only Python's `f`-prefixed string forms get groups of their own, parse-restricted with
  `{` as the one escape hatch; other prefixes need none, since the prefix falls through as text
  and the quote that follows opens the ordinary group.
- **R171:** Every Python string group carries the same escape, because a backslash escapes the
  closing quote even in a raw string.
- **R172:** Python's `f` groups precede the plain forms, longest quote form first, so `f"""` is
  matched before `f"`.
- **R173:** Python's f-string interpolation names the language's own code brace in `AllowedInner`
  and needs no group of its own, so the inside of `{…}` is full code mode.
- **R193:** `Opener` and `Closer` return the typed marker kinds, `*Opener` and `*Closer`, and nil
  for an unmatched marker.
- **R194:** `InnerText(n)` returns the bytes between a group's opener and its closer, where `n` is
  either; a group left open at end of input runs to the end of the source.
- **R195:** `OuterText(n)` returns the bytes from a group's opener through its closer, under the
  same rules as `InnerText`.
- **R196:** Accessors that return a slice return the context's own slice, and a consumer does not
  write through it; this is documented, not guarded, because every consumer discards its document
  within one operation.
- **R222:** `Doc()` returns the document the context is bound to, nil before the parse's `Done`.
- **R207:** `BracketLang` carries `Comment CommentStyle{Prefix, Suffix, Kind}`: how the language
  writes a comment, distinct from how its table recognizes one.
- **R208:** A comment constructed as `Prefix + body + Suffix` parses as a group whose kind equals
  `Comment.Kind`; the agreement is guarded by a per-language test, not a runtime check.
- **R209:** A language with no comment style has an empty `Prefix` and constructs nothing; `sdom`
  compares `Comment.Kind` and never branches on its value.

- **R290:** `Close` is a single string, one closer per group; a language whose brackets close
  on different words is several groups.
- **R291:** `CloseIsOpen` makes the closer the text that opened this instance of the group, checked
  before any opener in either mode so the marker closes rather than reopens; a symmetric literal
  group may say so instead of repeating its marker, and a pattern group must.
- **R292:** `OpenRegex` is a pattern opener, matched anchored where the parse stands and
  exclusive with `Open`; the marker node holds the bytes it matched, which honour the
  word-boundary rule.
- **~~R293:~~** (Retired T11 — see R309) `Lookahead` is an anchored pattern the bytes after an opener or a closer must
  satisfy for the marker to match there, satisfied at end of input, applied to literal and
  close-is-open closers alike, and additive to the word-boundary rule; inside a close-is-open
  pattern group, a match of the pattern that is not the opener's text is literal, consumed
  whole, so a run is delimited on its leading edge without a lookbehind.
- **R294:** `AllowedInner` non-nil, including empty, means parse-restricted — only the group's
  own closer, its `Escape`, and the openers of the groups its list names are recognized, and
  every other byte is literal.
- **R295:** `AllowedInner`, `AllowedParent` and `GroupFor` name a group by any of its literal
  openers or by its pattern, and matching then uses that group's own opener rather than the
  naming string.
- **R296:** A pattern that does not compile, an `OpenRegex` beside a non-empty `Open`, or
  `CloseIsOpen` beside a non-empty `Close` is a construction error: `NewBracketParser` panics
  naming the group, and a test over every shipped table keeps the panic from a consumer.
- **R297:** The any-close fallback recognizes literal closers only; a close-is-open marker
  outside its group is an opener and has already matched as one, and a `CloseRegex` closer is
  never a stray.
- **R358:** `CloseRegex` is a pattern closer, matched anchored where the parse stands and under
  `BeforeClose`; when the patterns name groups, it matches only where every named group equals
  the same group in the opened text, matched against `OpenRegex` again rather than stored. A
  match that disagrees is content, and the parse advances one byte past its start, so a real
  closer overlapping it is still found.
- **R359:** A `CloseRegex` beside a non-empty `Close` or `CloseIsOpen`, or naming a different set
  of groups from `OpenRegex` (none, for a literal `Open`), is a construction error, reported as
  R296's are.
- **R299:** `BracketContext.Unclosed` returns the openers whose group ran to end of input rather
  than to a closer, in document order, derived from the pairing.
- **R309:** `AfterOpen` must match after an opener and `BeforeClose` against the one rune before a
  closer, both satisfied at the edge of the input and additive to the word-boundary rule; a
  close-is-open pattern group's closer is the pattern's match here equal to the opened text; inside
  such a group a shorter match is content taken whole, and a longer match is content unless
  `RejectLongerCloses`, when it is an unbalanced closer that ends the group; inside a restricted
  group the hatches are tried before the run rule.
- **R362:** `BeforeOpen` must match against the one rune before an opener, satisfied at the start
  of input and additive to the word-boundary rule; it governs a literal `Open` and an `OpenRegex`
  alike, wherever an opener is matched — in code mode and among a restricted group's
  `AllowedInner` — and not a run met inside its own close-is-open group, which is content or a
  closer.
- **R310:** `BracketContext.Unpaired` returns the closers that pair with no opener, in document
  order, derived from the pairing; `Unclosed` likewise the openers never closed.
- **R346:** With `DemoteUnclosed`, a group that reaches end of input without its closer is demoted:
  the parse rewinds to the byte after the opener, drops the opener and every node emitted since,
  folds the opener's bytes into the preceding text run, and continues in the enclosing group's
  mode, so every marker the group had enclosed is offered again and a later opener of the same
  group opens afresh; a group without the flag closes at end of input as before.
- **R347:** With `BlankLineBound`, the group also ends unclosed, and is demoted, at a blank line — a
  newline followed by a line of only spaces or tabs — bounding the re-parse to one paragraph.
- **R348:** `BlankLineBound` without `DemoteUnclosed`, or `LineHeadUnbound` without `BlankLineBound`,
  is a construction error, reported as R296's are.
- **R354:** `BracketLang.Check` returns the construction error `NewBracketParser` would panic
  with, naming the group, or nil, so a table that is caller input is checked without a panic;
  an `IndentLang` answers it through its embedded `BracketLang`.
- **R353:** With `LineHeadUnbound`, an opener with only spaces or tabs between the previous newline
  and it takes no blank-line bound and demotes at end of input only — a fence; an opener elsewhere on
  its line takes the bound.
- **R349:** `BracketContext.Demoted` returns every demotion the parse recorded, in document order —
  the marker, the `Text` run it was folded into, and the marker's offset within that run — anchored
  to the node rather than a byte offset; a demotion inside a group later demoted itself is recorded
  once, from the outer re-parse.
- **R455:** A parse-restricted `DemoteUnclosed` group whose body ran to its own bound — end of
  input, or its blank-line or newline bound — without the group ending is remembered for the
  parse by its group, its opener's position and the bound, when no heredoc body was waiting at the
  opener; meeting the same opener with the same bound again, with no body waiting, the parser
  demotes it at once without reading its body, with the same text, demotion record and heredoc
  queue that reading it gives. A code-mode group is never remembered, since a group open below it
  can end a group inside its body (R356) and change what the body reads. The memory is dropped
  when the parse is done.
- **~~R372:~~** (Retired T25 — see R458) With `BeforeOpenSkipsSpace`, `BeforeOpen` is tested against the last non-whitespace rune before an opener, newlines included, and is satisfied when only whitespace precedes the opener.
- **R373:** With `LineBound`, the group also ends unclosed, and is demoted, at a newline.
- **R374:** `LineBound` without `DemoteUnclosed`, or `BeforeOpenSkipsSpace` without `BeforeOpen`, is a construction error, reported as R296's are.
- **~~R375:~~** (Retired T26 — see R459) `LangJavaScript` reads a regex literal as a raw, line-bound group: a `/` opens one at the start of input or when the last non-whitespace rune before it is one of `( , = : [ ! & | ? { ; >`, its body escapes with a backslash, and a character class inside it is a raw group closing on `]`.
- **R390:** `BracketGroup` carries `Owner`, naming the parser that emits the group's nodes: empty is the bracket parser, `"indent"` the indent parser, any other value an extension parser wrapping the indent parser; every layer below the owner ignores the group.
- **R391:** The bracket parser never matches a group whose `Owner` is not empty, as an opener, a closer, a separator or a stray, and never reports one from `NodeType`; it reads only whether `Owner` is empty.
- **R392:** The context resolves every group whatever its `Owner`: an opener another parser emitted pairs with its closer by the table, and the context answers for that group as for any other.
- **R401:** With `LineHead`, an opener of the group matches only where spaces or tabs alone lie between the previous newline, or the start of input, and it, and so does its closer; the test is additive to `BeforeOpen` and `BeforeClose`.
- **R406:** `BracketLang` carries `Heredocs`, a list of heredoc forms; a `Heredoc` has `OpenRegex`, the announcement, anchored where the parse stands; `CloseRegex`, the closing line from its head; `BeforeOpen`; and `Kind`, which the parser never reads.
- **R407:** An announcement is recognized in code mode at any depth, before any group's opener, the forms tried in table order, honouring the form's `BeforeOpen` and the word-boundary rule as a pattern opener does; it is emitted as an `Announcement` marker that encloses nothing, and joins the parse's queue of bodies waiting to open.
- **R408:** With bodies waiting, a newline met in code mode at any depth opens the oldest one's body: a parse-restricted group with nothing allowed inside, whose opener is that newline. The queue belongs to the parse, not to a group, and nothing queues or opens inside a parse-restricted group.
- **R409:** A body ends at a whole match of its form's `CloseRegex` at the head of a body line, the line right after the opener included, that ends its line or the input and whose named groups agree with the announcement's; with bodies still waiting, the newline ending that line opens the next.
- **R410:** A closer whose text ends in a newline, emitted while bodies wait, is followed at once by the oldest one's body with an empty opener.
- **R411:** A body that reaches end of input without its closer is demoted as a `DemoteUnclosed` group is (R346), and its announcement becomes text where it stands, joined with the text on either side; nothing after the announcement is re-read. `Demoted` reports it as the announcement's: its bytes, the run they joined, and their offset in it.
- **R412:** A body that failed to close proves no closing line for its form and delimiter from its opener to end of input, so a later body of the same form whose announcement agrees, opening further on, fails without scanning, and failed bodies cost linear time in all.
- **R413:** An announcement whose body never opens, because no newline follows it, stays an announcement and is linked to no body.
- **R414:** `NodeType` reports an announcement as a marker with no kind, and a body's opener with its form's `Kind`.
- **R415:** A heredoc form with an empty or uncompilable `OpenRegex` or `CloseRegex`, or a `CloseRegex` naming a different set of groups from its `OpenRegex`'s, is a construction error, reported as R296's are, naming the form.
- **R416:** The parser adds the node kinds `Opener`, `Closer`, `Separator` and `Announcement`; every other byte becomes `Text`.
- **R417:** An announcement knows the opener of its body and a body's opener knows its announcement, through `Body` and `Announcement`, nil when there is none; the link is not containment.
- **R418:** Every bracket link is derivable from the flat array alone: a consumer walking it with its own stack, and a queue of announcements whose oldest owns any opener met while it is not empty, reaches the same closer, opener, enclosing opener, separators and announcement links the context reports. The index is a convenience over structure the array already carries, never a fact only the index holds.
- **R419:** Under an `IndentParser` a newline at bracket depth 0 is read by the indent parser first, so a body does not open there; this is stated, not guarded.
- **R423:** `LangShell` reads heredocs through two forms, `<<-` tried before `<<`, each with `Kind: "heredoc"`; an announcement is `<<` or `<<-`, optional spaces or tabs, and a delimiter that is a word (`\w+`), bare or quoted as `'EOF'`, `"EOF"` or `\EOF`.
- **R424:** Under `LangShell` a body's closing line is its delimiter alone, after any number of tabs under `<<-` and none under `<<`.
- **R425:** `LangShell`'s heredoc forms refuse a `<` before the announcement, so the here-string `<<<"x"` announces nothing.
- **R426:** Under `LangShell` a body is raw whether or not its delimiter is quoted; an arithmetic shift such as `$((1<<2))` announces a body named `2`, given back when no later line is `2` alone and closed by the first such line when one is.
- **R427:** Every field of `Heredoc` is set by a shipped table, `Kind` included, and the field test that checks `BracketGroup`'s fields (R121) checks the heredoc forms the same way.
- **R458:** With `BeforeOpenSkipsSpace`, `BeforeOpen` is tested against the last token before an opener, past any whitespace, newlines included — a run of letters, digits, `_` and `$` when the rune before is one of them, or else that one rune — and must match it whole; it is satisfied when only whitespace precedes the opener.
- **R459:** `LangJavaScript` reads a regex literal as a raw, line-bound group: a `/` opens one at the start of input or when the token before it, read as R458 reads it, is one of `( , = : [ ! & | ? { ; >` or the keywords `return typeof instanceof in of new delete void throw case do else yield await`; its body escapes with a backslash, and a character class inside it is a raw group closing on `]`.
- **R460:** `LangJavaScript` reads its `'` and `"` strings as line bound and demoting, so a quote that does not close on its line gives back the rest of the line; an escaped newline continues a string, and a template literal is not bound.
- **R461:** `Name` names a group for `AllowedInner`, `AllowedParent`, `SeparatedInner` and `GroupFor`, beside its openers and its pattern; several groups may share a name, which then admits them all in table order, and `GroupFor` answers the first.
- **R462:** `AllowedContent` is a pattern a group's content is read in, a match at a time, each anchored where the parse stands; where no closer, escape, separator, inner opener or match of the pattern stands, the group fails there. With `RequiredSeparator` it governs only the content before the separator.
- **R463:** `RequiredSeparator` is a marker a group must meet once, before its closer: before it the closer is not recognized, after it the separator is not; it emits a separator node; a group that reaches its bound or the end of input without meeting it fails.
- **R464:** `SeparatedInner` replaces `AllowedInner` after a group's required separator, with the same meaning: nil is code mode, non-nil is parse-restricted with the groups it names as hatches.
- **R465:** `AllowedContent` or `RequiredSeparator` without `DemoteUnclosed`, and `SeparatedInner` without `RequiredSeparator` or naming a group no group carries, are construction errors, reported as R296's are.
- **R466:** Where several groups can open at a position — in code mode every group allowed there, inside a restricted group the ones its list names — they are candidates in table order: the first whose opener matches is tried, and when it fails, by reaching its bound or the end of input unclosed, by refused content, or by a missing required separator, the parse rewinds to the opener and tries the next candidate whose opener matches there. When none remains the opener is text and the first candidate's demotion is recorded; a group without `DemoteUnclosed` does not fail and ends the search.
- **R467:** The memory of R455 is kept per candidate, a choice point: a re-read skips every candidate already known to fail at a position and tries the next, a refused content run or a missing separator is remembered as a body run to its bound is, and a group whose body after its separator is code mode is not remembered.
- **R468:** `LangJavaScript` reads JSX: an element opens on `<` and a tag, or `<>` for a fragment, where an operand starts by R459's token rule, and is two candidates on that opener — one requiring the `>` separator and closing on `</tag>` agreeing with its opener's tag, one closing on `/>`; before the separator its content is whitespace and bare attribute names, its inner groups the attribute values `name="…"`, `name='…'` and `name={…}` and a spread `{…}`; after it its children are any text, with `{…}` and child elements as the only hatches. Child elements are the same two groups without the token rule, recognized only among an element's children.
- **R469:** `LangTypeScript` is `LangJavaScript` without JSX, and the package exports `LangTSX`, which is `LangJavaScript`, for `.tsx` files.
- **R471:** Where several groups open on an opener's bytes, the pairing derived from the finished array takes a closer as the opener's when it is the closer of any of them up to the first that does not demote, which ends the search, and reads the opener's body as restricted by its group's mode in the phase the walk stands in — `SeparatedInner`'s once its required separator is among its separators.
- **R472:** Every string group in a shipped table carries `Kind: "string"`: quoted and raw strings, Go's rune literal, Lua's long-bracket string, Python's plain and f-string groups, the template literal, and JSX attribute values in quotes.
- **R473:** JavaScript's regex literal group and its character-class group carry `Kind: "regex"`.
- **R474:** An interpolation group inside a string — `${`, Python's `{`, a JSX `name={…}` value — carries no `Kind`, so a layer above classifies a text by the `Kind` of its innermost enclosing group.
- **R475:** (inferred) Every parse-restricted group in a shipped `sdom` table carries a `Kind`, except `LangHTML`'s `<style`, so a new literal form cannot ship unlabelled.
- **R476:** `BracketContext.GroupOf(n Node) *BracketGroup` returns the group that read a marker: an opener's own, a closer's or a separator's opener's, and nil for any other node and for a heredoc body's opener. A layer above classifies a text by `GroupOf(Enclosing(text))`, and `BracketLang.GroupFor`, given only bytes, is unchanged.
- **R477:** The context derives an opener's group from the finished array and the table: the candidates are the enclosing body's hatches where it is restricted in the phase the opener stands in, and otherwise every group whose `AllowedParent` admits the enclosing group, in table order; of those that open on the opener's bytes, the group is the first whose closer the opener's closer is, and for an opener never closed the first that does not demote.
- **R478:** `LangShell` reads a command substitution inside a double-quoted string as code: the `"` group is parse-restricted with `$(` as its one hatch, and the `$(` group closes on `)`, carries no `Kind`, and is recognized only inside a `"` string, so outside one `$(` is a `$` in text and the `(` code bracket; an escaped `\$(` opens nothing.
- **R479:** Inside a double-quoted string `LangShell` reads a backquoted command and `${…}` as string text, and a `$(` inside a `${…}` there still opens; the backquoted form is provisional, see gap O38.
- **R480:** With `BoundBefore`, a pattern, an instance of the group that is blank-line bound also ends unclosed, and is demoted, at a newline whose next line begins with a match of the pattern, anchored at the line's first byte; a line that holds a match only further along bounds nothing.
- **R481:** `BoundBefore` without `BlankLineBound`, or a `BoundBefore` that does not compile, is a construction error naming the group.
- **R482:** An opener `LineHeadUnbound` exempts from the blank-line bound takes no `BoundBefore` bound either: a fence holds a line the pattern matches as it holds a blank one.

## Feature: indent scope
**Source:** specs/indent-parser.md

- **R174:** Indentation is significant only at bracket depth 0.
- **R175:** `IndentLang` embeds `BracketLang` and adds `Tab`, `Transparent` and `Continuation`;
  the type is the flag and there is no boolean.
- **R176:** `Transparent` names a `Kind` value rather than a syntax, so this package compares two
  configured strings and never learns what a comment is.
- **R177:** An `Indent` node holds the leading whitespace of the line whose level it announces.
- **R178:** One `Indent` node is emitted at every change of level and none where the level is
  unchanged; consecutive lines at one column share the frame opened by the last change, and their
  leading whitespace stays ordinary text.
- **R179:** A non-empty indent-parsed source opens with a zero-length root `Indent`, emitted by the
  indent parser when no node has yet been emitted; an empty source produces no nodes at all.
- **R180:** A return to column 0 is a zero-length `Indent`, having no whitespace to own.
- **R181:** A dedent is not a node of its own: the column is the level, so closing several levels
  at once is one node with a smaller column.
- **R182:** An `Indent` node's column is derived from its text with tabs expanded by `Tab`, and is
  never stored.
- **R183:** A blank line, and a line holding only groups of the `Transparent` kind, do not change
  the level.
- **R184:** A line following a `Continuation` marker is not indented, and the marker counts only at
  bracket depth 0 — so one inside a comment group does not continue, and one inside a string needs
  no rule because the group is still open at the next line start.
- **R185:** An indent frame's parent is the nearest preceding `Indent` with a strictly smaller
  column, so two frames at one column under one parent are siblings.
- **R186:** The indent context answers a frame's parent and its direct children, and owns one index.
- **R187:** Every indent link is derivable from the flat array alone: an `Indent` node carries its
  own whitespace, so a consumer walking with a stack of open columns reaches the same parent and
  children the context reports, needing no language knowledge to do it.
- **R188:** A dedent to a column matching no open level parents to the nearest smaller column
  rather than being refused, `sdom` being no syntax checker.

## Feature: stencils
**Source:** specs/stencils.md

- **R96:** A stencil is a compound that parses itself from text with a regex whose named groups are the fields its schema binds.
- **R97:** `NewStencilBuilder` reports whether the regex matched; what a non-match means is the schema's decision, not the builder's.
- **R98:** On construction the builder lays out a `Text` for the head of the match, one for every gap between consecutive participating named groups, and one for the tail.
- **R99:** Each participating named group starts as a nil slot for the schema to fill, rather than defaulting to a `Text`.
- **R100:** A named group that did not participate in the match is given no slot and no glue, and owes nothing.
- **R101:** `Group` returns a participating group's matched text and its provenance, and the zero location for a group that did not participate.
- **R102:** `Put` patches a node the schema built into its group's slot.
- **R103:** `Omit` folds a participating group's span into the surrounding glue, so a schema need not bind a group it does not want as a field.
- **R104:** `Done` returns the children and the text the match did not consume.
- **R105:** `Done` panics when a group's slot was left nil.
- **R106:** `Done` panics when a plugged node's span does not match its group's.
- **R107:** The builder returns no name-to-node map; a schema keeps references to the nodes it built as it builds them.
- **R108:** Binding is by group name, never by position.
- **R109:** Nested capture groups are skipped rather than rejected.
- **R110:** A stencil's group indices are half-open, and a zero-length group is a valid `[k,k)` needing no special case.
- **R111:** `Bool` is a typed view over a `Text` node and stores no value of its own.
- **R112:** `Bool.Value` derives the value from the text on every read.
- **R113:** `Bool.Set` writes through to the text, which keeps its offset and becomes altered.
- **R114:** A bound value points at the node already in the child list rather than replacing it.
- **~~R115:~~** (Retired T4 — see R223) Only what a tool writes into is a bound field; minimality constrains a stencil's span, never the number of children within it.
- **R116:** Stenciled parts separated by text become several stencil nodes rather than one span wide enough to swallow the text between them.
- **R223:** A bound field is what a tool reads or writes through a typed view — binding serves
  access as well as editing; minimality constrains a stencil's span, never the number of
  children within it.
- **R117:** `Done` leaves no two adjacent children that are both plain glue: an omitted group's text is merged with its neighbours, so omitting a group produces the identical child list to a regex that never named it.

## Feature: declarations
**Source:** specs/declarations.md

- **R122:** A declaration is not a node with a span: it is a `DeclarationType` carrying the
  keyword and one or more `DeclarationName`s carrying the names, all ordinary siblings in the
  flat array.
- **R123:** `DeclarationType` and `DeclarationName` are node kinds over `Text`.
- **R124:** A declaration pass only splits text nodes and re-types halves, so the flattened
  array is identical with and without it and no marker stops being recognized.
- **R125:** `Doc.Replace` swaps one node for another in the document, preserving position; it
  changes membership, so it bumps the structural generation and requires an open mutation
  window.
- **R126:** A `DeclarationType` holds no reference to its names; the declaration links live on
  `BracketContext`.
- **R127:** The declaration link is one-to-many: a keyword maps to every name it declares, one
  for a plain declaration and several for a group.
- **R128:** `sdom` provides the declaration link map and a schema fills it in, because filling
  it in requires knowing what announces a declaration.
- **R197:** The declaration link is typed at both ends: a schema records
  `map[*DeclarationType][]*DeclarationName`, and the context stores it so.
- **R198:** `DeclarationNames(t *DeclarationType) ([]*DeclarationName, error)` is a method on the
  context returning the document's own name nodes, and it refuses with `ErrDeclarationsStale`
  when the document has changed since the links were recorded.

## Feature: declaration schemas
**Source:** specs/declaration-schemas.md
- **R129:** The package bundles declaration schemas for Go, TypeScript, JavaScript, Python, Lua
  and Shell.
- **R130:** There is no shared recognition rule: each schema recognizes its own language's
  declarations from the parse it is given.
- **R131:** A declaration keyword may be a substring of a text node or a bracket marker node,
  and a schema handles whichever its language uses.
- **R132:** A declaration's name is found by walking forward in document order from whatever
  announced it, which may be inside the group that keyword opened.
- **R133:** Commented-out code is never recognized as a declaration, because a comment is a
  bracket group and its interior is not a top-level text node.
- **R134:** A match at the start of a top-level text node begins a statement when the preceding
  top-level content, after the skipping of R145, ends with a statement separator.
- **R135:** A schema whose language announces declarations both by keyword and by keyword-less
  shape uses one alternation, whose non-participating branch yields the zero location.
- **R136:** Shell's assignment form forbids whitespace around `=` and Lua's permits it, so the
  two schemas do not share a pattern.
- **R137:** A declaration pattern consumes its statement separator and ends on a word boundary,
  because Go's regexp supports neither lookbehind nor lookahead.
- **R138:** `import` is in no schema's keyword set.
- **~~R139:~~** (Retired T14 — see R387) A grouped declaration's names come from a second pass over the single text node
  inside its parens, and each name becomes its own `DeclarationName`.
- **R140:** A name list is captured as one group and split into identifiers afterwards, because
  a repeated capture group reports only its last iteration.
- **R141:** Declarations are sought over top-level nodes; scanning another depth is the same
  operation against a different node set.
- **R142:** Indentation is not part of a declaration: a declaration has no indent field and no
  indent node of its own. Where indentation carries scope it is a separate mechanism with its
  own nodes, and not a declaration's business.
- **R143:** Which declarations ought to carry a traceability comment is a reader's policy, not a
  schema's.
- **R144:** Each schema carries its own recognition pass, and generalizing them into a shared
  tool waits until three schemas exist.
- **R145:** A schema skips whole comment groups and whitespace-only text nodes, in any number
  and any interleaving, whenever it walks the array — backward to test whether a match begins
  a statement, and forward to find a name. Skipping a comment group backward is one hop, because
  a closer names its opener.
- **R146:** Which groups are comments is the language layer's business, said once in the table: a
  language marks its comment groups with a `Kind` and a schema reads that back from an opener. A
  comment and a string remain the same shape, which is why no property of a group could answer it.
- **R147:** The skip of R145 runs before every decision in the walk, not once at its start; a
  receiver group is recognized as an opener met after skipping, and is jumped to its closer
  before skipping again.
- **R148:** A name is an identifier inside a text node that may carry whitespace on either side,
  so slicing it out splits that node at both edges rather than retyping it whole.
- **R149:** Skipped whitespace may contain statement separators, so a declaration may span lines
  and the forward walk does not stop at one; the backward statement-start test is a different
  question and is unaffected.
- **R150:** `sdom` neither validates text nor requires a schema to be lax about it: nothing in
  `sdom` is a syntax checker, and how strict a schema's own walk is, is that schema's choice.
- **R151:** Go's schema requires a func's name to reach its opening parenthesis without
  crossing a newline — not to abut it, since a space or a comment between them is legal while a
  comment carrying a newline is not; the rule binds func alone and no other schema inherits it.
- **R189:** Python announces a declaration with `def` or `class` at a statement start, and the
  name follows in the same text with no group intervening.
- **R190:** Python's declarations sit at bracket depth 0 at any indent depth, indent frames not
  being bracket groups, so the top-level predicate is unchanged.
- **R191:** Which depths a language's declarations live at is a fact about that language rather
  than a parameter, which is why recognition is a per-schema pass and not a shared driver setting.
- **R367:** Go's pass finds every declaration in **one scan over the unsplit document**, then carves them all in **one mutation window**; the declarations it finds are the ones a pass carving each in its own window would find, node for node
- **R368:** The hits are carved **right to left**, and a hit naming a node that a later hit's carve split is resolved to that node's **left remainder**, at the same offsets — `Split`'s left begins where the original began, and every hit's nodes lie at or after its keyword
- **R369:** A **generic** `func` is a declaration: its name reaches the `[` of its type-parameter list without crossing a newline, and the list's `]` reaches the opening parenthesis the same way; what lies inside the brackets is not examined
- **R370:** The Python, Lua and Shell passes likewise find every hit in **one scan** and carve them all in **one mutation window**, in **descending offset order** — not the order the scan met them — resolving split nodes to their left remainders through one helper the schemas share; the declarations found are the ones the per-hit passes found, node for node
- **R371:** A Lua function's body is **not scanned**: only what the parse puts at top level is sought, so a statement inside `function` … `end` is never a declaration, however it is laid out; a name one hit has taken (`local function f`) is not taken again by the `function` opener that follows it
- **R376:** `TypeScript` recognizes, at bracket depth 0 and at a statement start, the keywords `function`, `class`, `interface`, `type`, `enum`, `const enum`, `namespace`, `const`, `let` and `var`, after any number of the same-line modifiers `export`, `default`, `async`, `declare` and `abstract`; the `DeclarationType` is the keyword alone.
- **R377:** The TypeScript name walk crosses whitespace, newlines and comments and steps over a generator's `*`, except that `type`, `interface` and `namespace` take their name only on the same line; a name may contain `$`.
- **R378:** In TypeScript a statement also starts after a `}` closer.
- **R379:** A TypeScript keyword with no name after it declares nothing, and no class is named `extends` or `implements`.
- **~~R380:~~** (Retired T13 — see R386) Each TypeScript overload signature is a declaration of its own; a binding declares its first name only, and a destructuring pattern declares nothing.
- **R381:** `TypeScript` finds the methods directly in a top-level class's body: at a member start — the body's opener, after a newline or `;`, or after a `}` closer — any modifiers, each followed by another name, then an identifier or `#` name, an optional `?` or `!` and type parameters, and past whitespace and comments the `(` of its parameters.
- **R382:** A TypeScript method's `DeclarationType` is zero-length, at its name.
- **R383:** `ClassOf(d, ctx, name)` returns the class's `DeclarationName` for a method's name, and nil for any other.
- **R384:** The TypeScript pass does not seek properties, index signatures, computed or quoted member names, static blocks, methods of a class not at top level, object-literal methods, prototype assignments or interface members.
- **R385:** `JavaScript` runs the TypeScript pass.
- **R386:** Each TypeScript overload signature is a declaration of its own; a `const`, `let` or `var` declares every name in its list — after the first, a comma outside every group introduces a binding when the name after it is followed by `=`, `:`, `,`, `;`, `!` or its line's end, and the list ends at `;` or at a line's end unless the next line opens with `,` — and a destructuring pattern declares nothing.
- **R387:** A grouped declaration's names come from a second pass over every text node directly inside its parens — a member's value may hold groups of its own, each splitting that text — reading a name list only at a line's start: in the first such node, or after a separator, and never where text resumes mid-line after a nested group; each name becomes its own `DeclarationName`.
- **R388:** A Lua `function` statement's `DeclarationType` is zero-length, inserted before its `function` opener, which stays an opener paired with its `end`, so the function's group spans its body.
- **R389:** Shell's pass recognizes bash's keyword form `function NAME { … }`: `function` and a name at a statement start ending a top-level text node, followed by a `{` opener; its `DeclarationType` is zero-length, at the name, as for `NAME() { … }`.

## Feature: lists
**Source:** specs/lists.md

- **R199:** A `List` is a compound with exactly one child, the `Text` of the whole field.
- **R200:** `Items` derives the values from the literal on every call — split on commas, whitespace
  trimmed — and stores nothing.
- **R201:** `SetItems` rewrites the whole literal canonically, items joined by `", "`; an unedited
  field is never touched by an edit to another.
- **R202:** A list parses `WS? item ( WS? "," WS? item )* WS?`, an item being a run with no
  whitespace and no comma; `ParseList` returns what it did not consume.
- **R203:** `SetItems` is guarded by re-parsing its own render: the re-parse must consume all of it
  and yield the same items, or the write is refused with an error and the literal is unchanged.
- **R204:** A `RequirementList` item is `Rn`, `Rn-Rm` or `Rn-m`; `Items() []int` expands ranges,
  and a reversed range contributes only its low ref.
- **R205:** `RequirementList.SetItems([]int)` sorts, de-duplicates and condenses runs of three or
  more consecutive numbers to `Rn-m`; it cannot be refused.
- **R206:** Only the requirement-list parser accepts ranges; the plain parser does not, so a range
  in a plain list cannot exist by construction.
- **R364:** `RequirementList.Ranges() [][2]int` returns the maximal runs of the members, ascending,
  as `{low, high}` — a pair or a single ref is a run — derived from the literal on every call.
- **R365:** `RequirementList.Contains(n)` reports whether `n` is a member, derived from the literal
  on every call.
- **R366:** `SetItems` of an empty set writes an empty literal, which the list grammar does not read
  back; dropping an emptied field is the enclosing stencil's.

## Feature: markdown base
**Source:** specs/markdown.md

- **R226:** `LangMarkdown` is an `IndentLang` in `sdom/schema`, embedded by the trajectory file
  schemas and never used to parse a file alone; it models only what those schemas bind.
- **~~R227:~~** (Retired T7 — see R298) Its bracket groups are the fence and the code span, both restricted with kind `code`,
  and `**` and `~~` restricted with escape hatches — bold admits code spans, strike admits bold
  and code spans — in that match order; links are not groups. A symmetric marker is never a
  code-mode group, since there it reopens rather than closes.
- **~~R228:~~** (Retired T16 — see R394) `MarkdownParser` implements `Parser`, holds an `IndentParser`, and delegates first; when
  the delegate emitted nothing and moved nothing at a line head, it emits a line-head marker.
- **~~R229:~~** (Retired T17 — see R395) A line head is read from the array: `Last()` is an `Indent`, or a `Text` ending in a
  newline followed only by spaces or tabs; no state is kept for it.
- **R230:** `Heading` holds one to six `#` and the space and derives its level from them; `ListItem`
  holds `- `; `Checkbox` holds `[ ]` or `[x]`, is recognized only immediately after a `ListItem`,
  and derives `Checked` from its bytes with `SetChecked` writing the interior through.
- **~~R231:~~** (Retired T21 — see R405) No line-head marker shares a first byte with any bracket opener in the table, and the
  code group's pattern matches at none of them, which is what lets the wrapper check after
  delegating; guarded by a test over the table.
- **R232:** Inside a fence or a code span the wrapper is never offered a position, so a line-head
  shape there is text with no rule needed.
- **~~R233:~~** (Retired T18 — see R396) `NodeType` answers for the three line-head kinds and otherwise delegates; `Done`
  delegates.
- **R234:** A marker holds only the bytes it matched; extents — a heading's line and region, a list
  item's body — are a consumer's derivation from the array, and the base records nothing.
- **R235:** Each marker kind is its own type embedding `Text`, with its own `Equals`.

- **~~R298:~~** (Retired T12 — see R312) Its bracket groups are one code group — a pattern opener of one or more backticks,
  `CloseIsOpen`, a lookahead refusing a following backtick, restricted, kind `code` — then `**`
  and `~~` restricted with escape hatches, bold admitting code and strike admitting bold and
  code; links are not groups. Bold and strike are restricted so that only their hatches are
  recognized inside them.
- **~~R312:~~** (Retired T15 — see R393) Its bracket groups are one code group — a pattern opener of one or more backticks,
  `CloseIsOpen`, `RejectLongerCloses`, restricted, kind `code` — then emphasis, a pattern opener of
  one or more asterisks, `CloseIsOpen`, opening only before and closing only after non-whitespace,
  restricted, naming itself and code, then `~~` restricted naming emphasis and code; links are not
  groups.

- **~~R352:~~** (Retired T20 — see R403) All three groups set `DemoteUnclosed` and `BlankLineBound`; the code group alone sets
  `LineHeadUnbound`, so a fence holds blank lines and is demoted at end of input only, while a span
  ends at a blank line.
- **~~R393:~~** (Retired T19 — see R402) Its bracket groups are one code group — a pattern opener of one or more backticks, `CloseIsOpen`, `RejectLongerCloses`, restricted, kind `code` — then emphasis, a pattern opener of one or more asterisks, `CloseIsOpen`, opening only before and closing only after non-whitespace, restricted, naming itself and code, then `~~` restricted naming emphasis and code; and an indented code group, owned by `MarkdownParser` (`Owner: "markdown"`), raw, kind `code`, opened by a region's indentation and closed by a newline or a zero-width closer. Links are not groups.
- **R394:** `MarkdownParser` implements `Parser` and holds an `IndentParser`; it takes an indented code region where one starts and otherwise delegates, and when the delegate emitted nothing and moved nothing at a line head, it emits a line-head marker.
- **R395:** A line head is read from the array: `Last()` is an `Indent`, a `Text` ending in a newline followed only by spaces or tabs, or a `Closer` ending in a newline; no state is kept for it.
- **R396:** `NodeType` answers `code` where an indented code region starts, answers for the three line-head kinds, and otherwise delegates; `Done` delegates.
- **R397:** An indented code region starts at a line indented by four spaces or a tab, when the line before it is blank or it is the first line of the document, and the last non-blank line before it is neither a `- ` item nor indented.
- **R398:** A region runs over every following line indented by four spaces or a tab, and takes a blank line only when another indented line follows it.
- **R399:** A region is emitted in one call: an `Opener` holding the first line's indentation, one `Text` holding the rest, and a `Closer` holding the last newline, zero-width when the document ends without one.
- **R400:** A region is taken before delegating, since the indent parser would read its indentation as depth, and after the indent parser's root, which seeds that parser's levels.
- **R402:** Its bracket groups are one code group — a pattern opener of one or more backticks, `CloseIsOpen`, `RejectLongerCloses`, restricted, kind `code` — then a tilde fence, a pattern opener of three or more tildes, `CloseIsOpen`, `RejectLongerCloses`, `LineHead`, restricted, kind `code`; then emphasis, a pattern opener of one or more asterisks, `CloseIsOpen`, opening only before and closing only after non-whitespace, restricted, naming itself and code, then `~~` restricted naming emphasis and code; and an indented code group, owned by `MarkdownParser` (`Owner: "markdown"`), raw, kind `code`, opened by a region's indentation and closed by a newline or a zero-width closer. Links are not groups.
- **R403:** All four groups the bracket parser matches set `DemoteUnclosed` and `BlankLineBound`; the code group and the tilde fence set `LineHeadUnbound`, so a fence holds blank lines and is demoted at end of input only, while a span ends at a blank line.
- **R404:** A tilde fence opens and closes only at a line head, so a run of tildes mid-line opens nothing and a fence indented in a list item is a fence; it is matched before the strike group, so a fence's first two tildes never open a strike.
- **R405:** No line-head marker shares a first byte with any bracket opener in the table, and neither fence's pattern matches at any of them, which is what lets the wrapper check after delegating; guarded by a test over the table.
- **R483:** The code, emphasis and strike groups set `BoundBefore` to the list-item and heading markers after any spaces or tabs, built from the patterns the wrapper reads those markers by, so outside a code group every list item and heading at a line head is a `ListItem` or a `Heading`; the tilde fence does not set it.
- **R484:** A line beginning with neither marker bounds no group: a span wrapped onto a continuation line stays one group, and numbered items, other bullets and block quotes do not bound.
- **R485:** An opener a list item or a heading leaves unclosed is demoted to text and listed by the context like any opener never closed, and a marker of the same group on the line head's own line opens afresh.

## Feature: declaration index
**Source:** specs/declaration-index.md
- **R428:** The index gives, for one source, every declaration's name and its 1-based, inclusive line range, in source order.
- **R429:** The index answers names and extents only: looking a name up, qualifying it as `Type.Method`, refusing a name two declarations answer to, which file extension means which language, and any exported flag are each consumer's own questions.
- **R430:** A declaration starts at its keyword's line; a member of a grouped declaration starts at its own name's line.
- **R431:** A declaration's end is at least the group floor: from the name, the line on which every bracket group opened within the extent has closed, the walk stopping at the first node past the extent, so the successor's doc comment is not reached.
- **R432:** A language may extend a declaration's end past the group floor, never shorten it.
- **R433:** Lua: a declaration whose body opens between its keyword and its name (`local function g`) ends with the group enclosing the name, when that group was opened at or after the keyword; a group opened before the keyword is the declaration's surroundings, not its body.
- **R434:** Python: a declaration ends on the last line with code on it before the first line starting at or left of the declaration's own indentation, a tab advancing to the next multiple of eight.
- **R435:** TypeScript and JavaScript: a `const`, `let`, `var` or `type` ends at its `;`, or at the newline ending a complete statement — code has followed the name, the last code character does not continue the statement, and the next code line does not begin with one that does.
- **R436:** TypeScript and JavaScript: a binding in a `const a = …, b = …` list ends at its `,`, and no statement reaches the next top-level declaration.
- **R437:** TypeScript and JavaScript: a function, class, interface, namespace, enum of any kind, and method end at their body's close, which the group floor finds.
- **R438:** No comment is in a declaration's range: a doc comment above it, and trailing comment or blank lines below it, belong to no declaration.
- **R439:** An HTML page is indexed as its inline `<script>` blocks, each parsed and indexed separately as TypeScript, with line numbers that are the page's.
- **R440:** A page's blocks are indexed in page order, so a name declared in two blocks is two declarations, and an unclosed brace stays inside its own block.
- **R441:** A `<script` inside a comment or a stylesheet is not a block.
- **R442:** A declaration may carry an owner, the type it belongs to; in Go that is the type named by a `func`'s receiver group — `(d *Doc)` and `(Doc)` both give `Doc`, and a type parameter list is dropped.
- **R443:** Every bundled language other than Go reports no owner.
- **R444:** A language's declaration reading is a value of a named interface, `DeclLang`, not a struct of functions.
- **R445:** A base gives every `DeclLang` method a default: parse with the language's bracket table, mark nothing, end at the group floor, report no owner, and read the source as one whole.
- **R446:** A language that only defines bracket groups and has no declaration sites is the base alone, and its index is empty.
- **R447:** A language with declarations embeds the base and overrides only what it needs.
- **R448:** The index calls every language method through the interface, and no default method calls another method expecting the language's override, because Go embedding is not virtual.
- **R449:** A language ends declarations through a `DeclEnds` built once per parsed source, which holds any per-source state its rule needs (TypeScript's top-level keywords).
- **R450:** `IndexDeclarations(l DeclLang, src string) ([]Decl, error)` returns every declaration as a `Decl` carrying its name, keyword, owner, start and end.
- **R451:** A source the parse or the language's pass refuses is an error from `IndexDeclarations`, not an empty index.
- **R452:** `DeclLang`, `DeclEnds`, the base, `Decl`, `IndexDeclarations` and the shared end rules are in `sdom`; the bundled languages are in `sdom/schema`, beside the pass each one marks with.
- **R453:** The bundled languages are Go, TypeScript, TSX, JavaScript, Lua, Python, Shell, and HTML read through its inline scripts.
- **R454:** `sdom` provides a bracket table for HTML pages, the one HTML's script blocks are found with.
- **R470:** `schema` bundles `TSXDecls`: the TypeScript pass over `LangTSX`.

## Note: the minispecsdom readers moved out on 2026-09-14

The nine features that owned R210–R355 (less the sdom numbers among them: R222–R225, R257, R290–R297, R299, R309–R310, R346–R350, R353) — traceability comment, part line, and the carve, pending, done, current, test-design, gaps and requirements schemas — moved to mini-spec's `tool/internal/minispecsdom` with their specs and design, renumbered there (mini-spec's `carves/minispecsdom-move.md`). The numbers are a hole here on purpose: never reuse them.
