# The bracket parser

A **table-driven** parser that turns a source into a flat, document-order stream
of `sdom` nodes. Adding a language means adding a table entry, not code.

A string is not a special case: it is a bracket group with parsing turned off.
Neither is a comment. That is why interpolation, word brackets, shell
`if`/`then`/`fi` and `/* … */` all fall out of one mechanism.

## The table

```go
// BracketLang is the bracket table for one language.
type BracketLang struct {
    Brackets []BracketGroup
    Heredocs []Heredoc // bodies announced on a line and following it; nil for none
}

// BracketGroup is one set of matching markers — code, string, or comment.
type BracketGroup struct {
    Open        []string // literal openers: {"{"}, {"if","while"}, {"\""}, {"//"}
    OpenRegex   string   // a pattern opener, anchored where the parse stands; exclusive with Open
    Separators  []string // mid-group markers: {"else","elif","then"}
    Close       string   // the one closer: "}", "end", "\n"; "" when CloseIsOpen
    CloseIsOpen bool     // the closer is the text that opened this instance of the group
    CloseRegex  string   // a pattern closer, anchored where the parse stands; exclusive with Close and CloseIsOpen
    BeforeOpen  string   // a pattern the rune before an opener must satisfy; "" for none
    BeforeOpenSkipsSpace bool // BeforeOpen reads the last token before the opener, past whitespace; needs BeforeOpen
    AfterOpen   string   // a pattern the bytes after an opener must satisfy; "" for none
    BeforeClose string   // a pattern the rune before a closer must satisfy; "" for none
    LineHead    bool     // an opener or closer matches only with spaces or tabs alone before it on its line
    RejectLongerCloses bool // a longer run inside a close-is-open pattern group is a rejected closer, not content
    DemoteUnclosed bool  // an opener whose closer is never found was text: rewind and re-parse
    BlankLineBound bool  // the group also ends, unclosed, at a blank line; needs DemoteUnclosed
    LineHeadUnbound bool // an opener with only whitespace before it on its line takes no blank-line bound; needs BlankLineBound
    BoundBefore string   // a pattern: the group also ends, unclosed, at a newline whose next line begins with a match; needs BlankLineBound
    LineBound   bool     // the group also ends, unclosed, at a newline; needs DemoteUnclosed
    Escape      string   // escape sequence inside the group; "" for none

    AllowedInner  []string // nil = code mode; non-nil (even empty) = parse-restricted
    AllowedParent []string // nil = anywhere; non-nil = only inside these openers

    Name              string   // a name AllowedInner, AllowedParent and SeparatedInner can use; "" for none
    AllowedContent    string   // a pattern every byte of content must be read in; "" for any; needs DemoteUnclosed
    RequiredSeparator string   // a marker the group must meet once, before its closer; needs DemoteUnclosed
    SeparatedInner    []string // AllowedInner after the required separator; needs RequiredSeparator

    Kind  string // an uninterpreted label for a layer above; never read here
    Owner string // the parser that emits this group's nodes; "" for this one
}
```

```go
// Heredoc is one heredoc form: an announcement, and the line that closes its body.
type Heredoc struct {
    OpenRegex  string // the announcement, anchored where the parse stands: `<<[ \t]*(?P<d>\w+)`
    CloseRegex string // the closing line, from its head; its named groups agree with the announcement's
    BeforeOpen string // a pattern the rune before an announcement must satisfy; "" for none
    Kind       string // an uninterpreted label for a layer above, as a group's is
}
```

**One closer, not a list.** A group has one closer, and nothing about which closer pairs
with which opener is left to be read out of two lists. A language whose word brackets
close on different words — `do`/`done` beside `if`/`fi` — is two groups, which is what
they are.

### Runs, and markers that close themselves

CommonMark's code span is a run of N backticks closed only by a run of exactly N, for any
N; a template literal, a Python triple quote and a markdown `**` are all markers that
close with their own text; and emphasis opens and closes by what surrounds the marker.
Four fields say all of this without a group per length or a rule in the parser:

- **`OpenRegex`** is a pattern opener, matched anchored at the position the parse has
  reached and exclusive with `Open`; the marker is whatever the pattern matched, and the
  node holds those bytes like any other. A run is the pattern *backtick, one or more*.
- **`CloseIsOpen`** says the closer is the text that opened this instance of the group,
  and it is checked before any opener in either mode, so the marker closes rather than
  reopens. For a pattern group the closer is **the pattern's match here, equal to the
  opened text**: a greedy run match settles both edges of a run by itself, so a two-run
  inside a three-run fails equality and is content, and backticks need no edge field.
- **`BeforeOpen`**, **`AfterOpen`** and **`BeforeClose`** are patterns with one role each —
  the first against the one rune before an opener, the second after an opener, the third
  against the one rune before a closer, each satisfied at the edge of the input. Flanking is
  then a table entry: emphasis opens only before non-whitespace and closes only after it, and
  an Emacs Lisp character literal's `?` opens only at the start of a token, never inside
  `f-exists?`. One rune is all a flanking rule needs, so the check before a marker is bounded
  rather than a pattern over the prefix. All three are additive to the word-boundary rule
  below, which guards only a marker edge that is itself a word character.
- **`BeforeOpenSkipsSpace`** moves `BeforeOpen` back past whitespace, newlines included:
  the rune it tests is the last non-whitespace one before the opener, and the start of
  input still satisfies it. A JavaScript regex literal needs it. Whether `/` opens one is
  decided by the token before it, and a space usually stands between: `x = /re/` opens and
  `(a + b) / 255` divides. One rune before the slash is the space in both. Still one rune,
  so the check stays bounded, by the whitespace run before the opener. The flag without
  `BeforeOpen` is a construction error.
- **`LineHead`** says the group's opener and closer stand only at a line head: each matches
  only where spaces or tabs alone lie between the previous newline, or the start of input,
  and it. A Markdown tilde fence needs it. `~~~` opens a fence only where a line starts, and
  the same run mid-line is prose about fences (measured 2026-12-04: 8 mid-line runs in 1,499
  markdown files, every one a mention). `BeforeOpen` cannot say it, since the one rune before
  an indented fence is a space, as it is before a mention, and `BeforeOpenSkipsSpace` skips
  newlines. The test is the one `LineHeadUnbound` makes of an opener, and it is additive to
  `BeforeOpen` and `BeforeClose`.
- **`RejectLongerCloses`** decides what a run *longer* than the opener is, inside a
  close-is-open pattern group. By default it is content, which is CommonMark's reading;
  with the flag it is rejected — an unbalanced closer that ends the group, paired with
  nothing, reported through the context — because a fence or span that swallows a longer
  run is the malformation the readers most need named. A shorter run is content either
  way, taken whole, so the parse never stands one byte into a run and reads its tail as a
  marker. **A deliberate departure from CommonMark** for the tables that set it: CommonMark
  reads block structure first, so a line of three backticks interrupts a paragraph and
  opens a fence even inside an open span; this base has no block level.

### Closers that must agree with their opener

Some closers are different text from their opener but must agree with it on one part: a C++
raw string `R"delim( … )delim"`, a Lua long bracket `[==[ … ]==]`, a Rust raw string
`r#"…"#`. `CloseIsOpen` cannot say this, since the closer is not the opener's text.

- **`CloseRegex`** is a pattern closer, matched anchored at the position the parse has
  reached, like `OpenRegex`, and under the group's `BeforeClose`. It is exclusive with
  `Close` and with `CloseIsOpen`.
- **Named groups are the agreement.** When `OpenRegex` and `CloseRegex` name capture
  groups, the closer matches only where every named group it captures equals the same
  group in the text that opened this instance. Nothing is stored at the open: the opened
  text is matched against `OpenRegex` again when the closer is tried. Patterns that name
  no groups make a plain pattern closer.
- **A match that disagrees is content**, and the group stays open. `R"x( a )" b )x"`
  closes only at `)x"`. The parse moves one byte past such a match, not past all of it,
  because a real closer can overlap it: inside a level-2 Lua string, `]=]==]` closes at the
  second `]`. In code mode a disagreeing match can still close an enclosing group, as any
  closer can.
- **The two patterns name the same groups, or the table is refused.** A closer that
  misspells or forgets a name would otherwise never close, so this is a construction error.
  A literal `Open` names none, so a `CloseRegex` under it may name none.

`GroupFor` stays opener-only: a consumer holding a closer has its opener through the context.

### A group with a head: content it may hold, and a separator it must meet

A markup element is a group whose inside has two parts, read by different rules: a head of
attributes, and after a separator a body of anything at all. `<maluba x="1">…</maluba>` and
`<maluba x="1"/>` are the shapes. Four fields say it, and none of them names markup:

- **`Name`** names the group for `AllowedInner`, `AllowedParent` and `SeparatedInner`, beside
  its openers and its pattern. Several groups may share a name, and the name then admits them
  all, in table order — as one group's several openers do. It is how a table refers to a group
  whose pattern is long, or to two groups whose openers are the same.
- **`AllowedContent`** is a pattern the group's content must be read in. Content is every byte
  the body takes as text: not the closer, an escape, the separator, or an inner group. It is
  read a match at a time, each anchored where the parse stands, and where none of those things
  and no match of the pattern stands, **the group fails**. So `\s+|[-\w]+` admits the
  whitespace and the bare attribute names between an element's attribute groups, and a `,` or
  a `/` fails the element at that byte. A failure is found where it happens, not at the end of
  input. With a required separator the pattern governs only the head, before the separator.
- **`RequiredSeparator`** is a marker the group must meet once, before its closer. Before it,
  the closer is not recognized; after it, the separator is not. It emits a separator node, so a
  reader can see where the head ended. A group that reaches its bound, or the end of input,
  without meeting it **fails**.
- **`SeparatedInner`** replaces `AllowedInner` after the separator, with the same meaning:
  nil is code mode, non-nil is parse-restricted with these hatches. An element's children are
  any text, its `{…}` expressions and its child elements: `SeparatedInner` lists the two.

Every field is checked at construction: `AllowedContent` or `RequiredSeparator` without
`DemoteUnclosed`, since a group that can fail must say what its opener was, and
`SeparatedInner` without `RequiredSeparator`. A name in `SeparatedInner` that no group
carries is a construction error too — unlike `AllowedInner` and `AllowedParent`, which pass
over such a name today, a rule this change leaves alone.

Element names agree as a long bracket's level does (*Closers that must agree with their
opener*): the opener's pattern captures the tag, and the closer's must capture the same text.
A self-closing element is a second group on the same opener, closing on `/>`, whose content
refuses `>`; the paired one refuses `/`. Which of the two it was is decided by trying them, as
*A failed group gives its opener to the next* says, below.

### An opener never closed was text

A code bracket left open at the end of a Go file is an error a reader should keep seeing.
An asterisk in a markdown paragraph that nothing closes was never a marker — a glob, a
pointer type, a typographer's star — and CommonMark reads it as literal text, resolving
its inline delimiters after the paragraph is read. Which of the two a group is, the table
says:

- **`DemoteUnclosed`** says an opener of this group whose closer is never found was text.
  When the group reaches end of input without its closer, the parse **rewinds** to the
  byte after the opener, drops every node emitted since the opener and the opener itself,
  folds the opener's bytes into the text run that preceded it, and continues in the
  enclosing group's mode from there — so every marker the failed group had swallowed is
  offered to the parser again, a heading inside it is read as a heading, and a later
  opener of the same group opens afresh. A group demoted inside a group that is then
  demoted itself is re-read on the outside, where its opener is met again — see *A
  demotion is decided once*, below; a group without the flag closes at end of input as
  before, and no rewind touches it.
- **`BlankLineBound`** says the group also ends, unclosed, at a blank line — a newline
  followed by a line holding only spaces or tabs — and is demoted there, which bounds the
  re-parse to one paragraph. It is CommonMark's inline rule, and it is a rule about blank
  lines rather than newlines: a span wrapped at the column limit stays a span (measured
  2026-09-07 across three repositories: 264 inline spans cross one line break, 17 cross a
  blank line, and the 17 are all wrong pairings). The flag without `DemoteUnclosed` is a
  construction error.
- **`LineHeadUnbound`** exempts an opener standing at a line head — only spaces or tabs
  between the previous newline and it — from the blank-line bound. That is CommonMark's
  fence: a fenced block routinely holds a blank line (133 of 739 fences, same measurement),
  and it fails to terminate in exactly two ways — end of input, which demotes it, and a
  longer run inside it, which `RejectLongerCloses` ends it on. A run anywhere else on its
  line is a span and takes the bound. The flag without `BlankLineBound` is a construction
  error.
- **`BoundBefore`** is a pattern, and says a blank-line-bound instance of the group also
  ends, unclosed, at a newline whose next line begins with a match of it — anchored at the
  line's first byte, so a pattern that allows indentation says so itself — and is demoted
  there. It is the other half of CommonMark's inline rule: inline content never crosses a
  block boundary, and a blank line is only one of the boundaries. Markdown names its list
  item and heading markers, so a marker left open in one list item cannot pair with one in
  the next and take the item's own marker into its text (found 2026-12-18 by mutating
  mini-spec's requirements: a `~~` in each of two neighboring entries hid the second from a
  reader of `ListItem` nodes). A line that merely holds a match further along bounds
  nothing, so a span wrapped onto a continuation line stays a span. An opener
  `LineHeadUnbound` exempts from the blank-line bound, a fence, is exempt from this one too
  and holds such lines as it holds blank ones. The bound is tested where the blank line is,
  before any closer is sought, and costs one anchored match per newline inside an open
  group and nothing outside one. The field without `BlankLineBound`, or a pattern that does
  not compile, is a construction error.
- **`LineBound`** says the group also ends, unclosed, at a newline, and is demoted there. A
  JavaScript regex literal never crosses a line, so a `/` misread as one gives back its
  line instead of swallowing the brackets below it. The flag without `DemoteUnclosed` is a
  construction error.

**A failed group gives its opener to the next.** Where more than one group can open at a
position, they are candidates in table order: in code mode every group allowed here, inside a
restricted group the ones its list names. The first whose opener matches is tried. When it
**fails** — it ran to its bound or the end of input unclosed, its content was refused, or it
never met its required separator — the parse rewinds to its opener as a demotion does, and the
next candidate whose opener matches there is tried. Only when none remains is the opener text,
and the demotion recorded is the **first** candidate's: a table whose candidates all fail parses
as it did when only the first was ever tried. A group without `DemoteUnclosed` does not fail —
it closes at end of input — so it ends the search. The pairing derived from the finished array
resolves a group from its opener's bytes, so where several groups open on the same bytes, a
closer ends the opener when it is the closer of **any** of them that could have been tried —
those up to the first that does not demote, which ends the search. A candidate that failed
left nothing in the array, so the closer is the one that ended's own, or a stray closer in a
code-mode body. A stray that is the closer of an earlier candidate which failed is credited
to the opener; so is a candidate that its `AllowedParent` kept out of the search there. No
shipped table has either shape. Measured 2026-12-14 over 2,721 files of this repository, ark, respec and
mini-spec: Go, Shell, Pascal, Lua, HTML, Python and markdown parse every file exactly as they
did before the rule, so it changes no table but the JavaScript family it was written for.

**Cost grows with nesting depth, and that is accepted.** A group that fails is known to fail
only where its body stops, and each failure re-reads what followed its opener. Groups nested
`d` deep that all fail within one bound cost about `d²`: measured 2026-12-14, `*a ` repeated
on one markdown line took 28 ms at 200 and 450 ms at 800, as it did before this rule. Unclosed
JSX elements whose children are braces, `<a>{` repeated, cost about `d³`, since a brace never
fails and so is read again under every element around it, and each byte it reads checks the
closers of every brace still open: 0.1 s at 200, 3 s at 800, 31 s at 2,000. Neither shape
occurs in a file anyone writes, and a parse that stays correct on it is preferred to machinery
that would make it fast.

**A demotion is decided once.** Each re-read meets the openers of the groups demoted inside
the span again, and reading each one's body again made the cost double with every opener: in a
markdown list nothing bounds an emphasis group before the list ends, so each lone `*` nests
inside the one before, fails, and is re-read by every group around it. Measured 2026-12-14:
`n` list items of the form `- x: *T handle` took 4 ms at 10 items, 66 ms at 14 and 2.8 s at
20, and one twenty-item design file 18.6 s. So the parser remembers an opener of a
**parse-restricted** group whose body ran to its own bound — end of input, or the blank line
or newline its group stops at — without the group ending: the group, the opener's position,
and the bound. Meeting the same opener with the same bound again, it fails it at once
without reading the body, and the result is exactly what reading it gives: the same text, the
same recorded demotion, the same heredoc queue. What decides a restricted body is the source
alone: nothing ends it but its own closer or a rejected run, and a search for an enclosing
closer from a group inside it stops at it, so no group open below it is ever consulted. Two
cases are not remembered, because there the context can change the outcome:

- **A code-mode group.** An enclosing group's closer ends a group inside its body (see
  *Parsing rules*), so a group open below it can cut a child short and change what the body
  goes on to read. Measured 2026-12-14 with a synthetic table: `{([ " } " ' " ' ] ) "`, where
  the `(` body runs to end of input while `{` is open below it, and closes on `)` when the
  `{` has demoted and the span is re-read without it. No shipped table has a code-mode group
  that demotes.
- **An opener met while heredoc bodies wait**, since a group inside it could open one at a
  newline.

**The memory is a choice point.** It is kept per candidate, so a position whose candidates
fail one after another remembers each: a re-read skips every candidate already known to fail
there and goes on to the next, as backtracking does, and only the last of them reads its body
again. A refused content run or a missing separator is remembered as a body run to its bound
is, since the source alone decides both. A group whose body is code mode after its separator is
not remembered, for the reason a code-mode group is not.

The memory belongs to one parse and is dropped when the parse is done. With it, the lone
openers cost one re-read of the span each rather than one per nesting, which is quadratic: 40
items parse in about 3 ms, and 1,000 in about a second.

**A demoted opener is still reported.** The reader cannot tell a typographer's asterisk
from a forgotten marker and does not guess: the context records every demotion — the
marker, the text run its bytes were folded into, and the marker's offset within that run —
and answers `Demoted()` beside `Unclosed()` and `Unpaired()`. A demotion inside a group
that is then demoted itself is recorded once, from the outer re-parse; the inner record is
dropped with the inner nodes. The record is anchored to a node rather than a byte offset so
that a mutation elsewhere in the document does not move it.

Markers stay byte comparisons; only the patterns are compiled, once, when the parser is
constructed. A pattern that does not compile, an `OpenRegex` beside a non-empty `Open`,
`CloseIsOpen` beside a non-empty `Close`, a `CloseRegex` beside a non-empty `Close` or
`CloseIsOpen`, a `CloseRegex` naming a different set of groups from the opener's,
`BlankLineBound`, `LineBound`, `AllowedContent` or `RequiredSeparator` without
`DemoteUnclosed`, `LineHeadUnbound` or `BoundBefore` without `BlankLineBound`, `BeforeOpenSkipsSpace` without
`BeforeOpen`, `SeparatedInner` without `RequiredSeparator` or naming no group, or a heredoc form with an empty
`OpenRegex` or `CloseRegex`, or a `CloseRegex` naming a different set of groups from its
`OpenRegex`'s, is a construction error: `NewBracketParser` panics naming the group or form, and every shipped table is checked by a test so the panic is never seen by
a consumer.

**A table that is caller input is checked before it is used.** A table read from a user's
configuration is not a library invariant, and its errors belong to the caller rather than to a
panic. `func (l *BracketLang) Check() error` returns the construction error `NewBracketParser`
would panic with, naming the group, or nil. An `IndentLang` answers it too, since it embeds its
`BracketLang` and adds no checks of its own. `NewBracketParser` still panics on a table that
fails.

The any-close fallback recognizes literal closers only — a close-is-open marker
outside its group is an opener, and has matched as one before the fallback is reached, and
a pattern closer is never a stray, since there is no opener for its groups to agree with.

**A group is named by any of its openers, by its pattern, or by its `Name`.** `AllowedInner`,
`AllowedParent`, `SeparatedInner` and `GroupFor` resolve a string to the groups whose `Open`
lists it, whose `OpenRegex` it is, or whose `Name` it is, and then match *that group's* opener — pattern or list — rather
than the naming string as a prefix. Inside a restricted group the hatches are tried before
the run rule, so an inner run of another length can open a nested group: emphasis names
itself and nests. A group with several openers, named by one, admits them all.

**There is no comment configuration.** A line comment is a group opening `//` and
closing `\n`; a block comment opens `/*` and closes `*/`. Both are
parse-restricted, which is exactly what makes a comment non-nesting and its
interior literal. A language whose block comments *do* nest says so by listing its
own opener in `AllowedInner`.

**`Kind` does not change that, because this parser never reads it.** It is an
uninterpreted string carried through for a layer above — indent scope needs to know
which groups are transparent to the level, and no property of a group's *shape*
answers that, since a comment and a string are the same shape with different markers.
A label the parser stores and ignores is not a mode: the parsing rules below are
identical whatever it says, and a language that labels nothing parses the same.

**A group can belong to a parser above this one.** `Owner` names the layer that emits the
group's nodes, and every layer below the owner ignores the group. Empty, the group is this
parser's, matched as every group here is. `"indent"` gives it to the indent parser. Any
other value names an extension parser that wraps the indent parser, such as the markdown
base's, and both lower layers ignore it. This parser never matches an owned group, as an
opener, a closer, a separator or a stray, and never reports one from `NodeType`. The indent
parser reaches groups only through this parser, so it sees none either. **The context
resolves every group whatever its owner:** an owned group stays in the one table so that an
opener another parser emitted pairs with its closer, and a consumer asks the context about
it as about any group. The parser reads only whether `Owner` is empty. What it says is for
the owner, which finds its groups in the table by it. An owned group's patterns are never
matched here, so a pattern that can match nothing, such as a closer that is zero-width at
end of input, is safe in one.

### The two mode fields

**`AllowedInner` decides what is recognized inside the group.**

- **nil — code mode.** Full parsing: every other group's openers are recognized.
- **non-nil, including empty — parse-restricted.** Only three things are
  recognized: this group's closer, its `Escape`, and the openers of the groups the
  list names. Every other byte is literal. An empty list is pure raw mode; a
  non-empty one names the escape hatches back into code.

**`AllowedParent` is its dual, and it is not optional.** With a flat table, code
mode recognizes every group's openers — so without it `${` fires at top level,
where it is really a `$` followed by a `{`. A group naming allowed parents is
recognized only inside them.

**nil and an empty slice mean different things** in both fields. nil is "no
restriction"; empty is "a restriction with an empty list." Be deliberate.

### The table is extended by embedding, never by flags

`BracketLang` carries **no** indent parameters and no switch that turns
indentation on. A language that needs indent scope is described by a type that
**embeds** `BracketLang` and adds what it needs, and **the type is the flag**. A
brace language then carries no indent parameters at all, rather than meaningless
zeroed ones.

### Heredocs: a body that follows its line

A heredoc is announced in one place and its body follows somewhere else. `cat <<EOF | while
read l; do` announces a body that starts on the next line, inside the `while` the rest of
the line opened, and ends at a line reading `EOF`; `cat <<a | cat <<b` announces two, whose
bodies follow in that order. Brackets pair by stack and bodies pair by queue, so a heredoc
is not a group: it is two things that each nest, and a link between them that does not.

- **The announcement** is a marker, `Announcement`, holding the bytes a form's `OpenRegex`
  matched. It encloses nothing. It is recognized in code mode at any depth, before any
  group's opener, the forms tried in table order, honouring the form's `BeforeOpen` and the
  word-boundary rule as a pattern opener does. It joins a queue of bodies waiting to open.
- **The body** is a raw group. With bodies waiting, a newline met in code mode at any depth
  opens the oldest one: its opener is that newline. The body is parse-restricted with
  nothing allowed inside, and ends at its closer: a whole match of the form's `CloseRegex`
  at the head of a body line — the line right after the opener included, so a body can be
  empty — that ends its line or the input, and whose named groups agree with the
  announcement's (as R358 ties a group's ends). With bodies still waiting, the newline
  ending the closer's line opens the next.
- **A closer that ends in the newline opens the body itself.** In `cat <<EOF # note` the
  comment's closer is the newline that would open the body, and one node cannot be both. A
  closer whose text ends in a newline, emitted while bodies wait, is followed at once by the
  oldest one's body with an **empty** opener. The comment keeps its newline.
- **The queue belongs to the parse, not to a group.** In `cat <<a | (cat <<b)` the `(`
  closes before the line ends, and `b`'s body still follows `a`'s. Nothing opens or queues
  inside a parse-restricted group: a newline inside a string on the announcement line opens
  nothing, and neither does one inside a body.
- **A body whose closer never comes was never a body.** At end of input without its closer,
  the body is demoted as a `DemoteUnclosed` group is — the parse rewinds to its opener and
  re-reads what it enclosed — and its announcement becomes text where it stands, joined
  with the text on either side. Nothing after the announcement is re-read: it encloses
  nothing, so the code after it parsed the same either way. `$((1<<2))` announces a body
  named `2`, and gives it back. The demotion is reported in `Demoted()` as the
  announcement's: its bytes, the run they joined, and their offset in it.
- **A failed body costs one scan, once.** A body that never closed proves that no line from
  its opener to end of input closes that form with that delimiter, so a later body of the
  same form whose announcement agrees, opening further on, fails without scanning. A file
  of arithmetic shifts parses in linear time.
- **An announcement whose body never opens stays an announcement.** Its line is the last and
  has no newline, so no body follows it, and the context links it to none.
- **`NodeType` reports an announcement as a marker with no kind**, as it does a closer, and
  a body's opener with its form's `Kind`.

The forms are this parser's alone, and an `IndentParser` does not see them: it reads a
newline at bracket depth 0 before this parser is offered it, so a body would not open
there. No language the package ships has both.

## The languages the package ships

Tables are **Go values**, exported from the package:

- **`LangGo`** — code brackets, both comment forms, a symmetric string with an
  escape, and a raw string without one.
- **`LangShell`** — word brackets with separators: `if`/`then`/`else`/`fi`,
  `while`/`do`/`done`; and a `#` comment that opens only at the start of a word — after
  whitespace or an operator character — so `a#b`, `$#` and `${#x}` are not comments. It
  is the table's use of `BeforeOpen`. It reads **heredocs** through two forms, `<<-` tried
  before `<<`, each labelled `Kind: "heredoc"`:
  - the announcement is `<<` or `<<-`, optional spaces or tabs, and a delimiter that is a
    word (`\w+`), bare or quoted as `'EOF'`, `"EOF"` or `\EOF`;
  - the closing line is the delimiter alone, after any number of tabs under `<<-` and
    none under `<<`;
  - `BeforeOpen` refuses a `<` before the announcement, so the here-string `<<<"x"`
    announces nothing.

  Bodies are raw, quoted delimiter or not: `sdom` does not expand `$x` in an unquoted
  body, since nothing here operates on it. An arithmetic shift such as `$((1<<2))`
  announces a body named `2`. With no later line that is `2` alone it never closes and is
  given back; with one, the body closes there and the lines between are read raw. That
  corner is stated, not guarded: no byte is lost, only the structure between. *Measured
  2026-12-04:* over 593 `.sh` files, every heredoc delimiter is a word, bare or quoted;
  every other `<<` run is a here-string, text inside a string, or a shift, and no shift
  outside a string announces: all 300 announcements are heredocs.

  A **command substitution inside double quotes is code**. The `"` string is
  parse-restricted with one hatch, `$(`, closing on `)` — the template literal's shape —
  so in `"a $(foo "c") b"` the text `foo` is code and `c` a string again. The `$(` group
  is recognized nowhere else: outside a string `$(` stays a `$` in text and the `(` code
  bracket, as before. An escaped `\$(` opens nothing. Two other forms inside double
  quotes **stay string text**: `${…}`, whose interior is not command code (an apostrophe
  in `"${x:-it's}"` is literal), though a `$(` inside one still opens; and a backquoted
  command, which the table cannot yet say without making every backquote outside a string
  a stray closer (tracked as a gap). *Measured 2026-12-16:* over the 109 shell scripts in
  one `/usr/bin`, the hatch changed two files and only for the better — a quote inside a
  substitution, as in `"$(echo ")")"`, used to pair inside out.
- **`LangPascal`** — `begin`/`end`, the other word-bracket shape.
- **`LangJavaScript`** — the only one exercising `AllowedInner` and `AllowedParent`
  together, through `` `text ${expr} more` ``. It reads a **regex literal** as a raw group,
  so `/^rgba?\(/` opens no paren and `/https:\/\//` opens no comment. A `/` opens one only
  where an operand starts: at the start of input, or after a token that cannot end one.
  `BeforeOpenSkipsSpace` reads that token past any whitespace, newlines included — a run of
  letters, digits, `_` and `$` if the rune before is one of them, or else that one rune — and
  `BeforeOpen` must match it whole. The tokens are `( , = : [ ! & | ? { ; >` and the keywords
  after which an expression starts: `return typeof instanceof in of new delete void throw
  case do else yield await`. After an identifier, a number, `)`, `]` or `}` it is division,
  and `xreturn / 2` divides, since the token is the whole word. The body is raw with `\` as
  its escape, and a character class inside it is a raw group of its own closing on `]`, so
  `/[/]/` closes at its second slash. The group is `LineBound`: a slash misread as a regex
  demotes at the end of its line. **Strings are line bound too**: a `'` or `"` that does not
  close on its line was not a string — JavaScript's quoted strings cannot cross a line except
  by an escaped newline, which the escape consumes — so a stray quote gives back the rest of
  its line instead of the rest of the file. A template literal crosses lines and is not
  bound.

  **It reads JSX.** An element is two groups on one opener — `<` and a tag where an operand
  starts, by the same token rule, both named `ELEMENT`: one needs the `>` separator and
  closes on `</tag>` agreeing with its opener, the other closes on `/>`; a fragment `<>…</>`
  is the paired form with an empty tag. Before the separator the content is
  `\s+|[-\w:.]+` — whitespace and bare attribute names — and the inner groups are the
  attribute values, `name="…"`, `name='…'` and `name={…}`, raw, raw and code respectively,
  and the spread `{…props}`; the attribute groups open only inside an element. After it, the children are any text: an apostrophe or a `//` in
  them is text, and only `{…}` and child elements open. Child elements are the same two
  groups without the token rule, recognized only inside an element's children, since the
  text before a child tag is anything at all; they are named `CHILD-ELEMENT`. A `<` that is not an element — a generic
  arrow's `<T,>` in a `.tsx` file — fails at the first byte a head cannot hold and is text.
  **What it still misreads, measured rather than guessed:** a `/` after `}` is division even
  where the `}` ended a block; and a `/` after a property named like a keyword —
  `a.return / 2` — opens a regex. *Measured 2026-12-01:* 2 of ark's 45 hand-written TS and
  JS files left a paren open to end of input before the regex rule, both through `/^rgba?\(`.
  *Reported 2026-12-14 by respec:* `return /don't/i` and an apostrophe in JSX text each hid
  every bracket below them.
- **`LangTypeScript`** — JavaScript without JSX: in a `.ts` file `<T>x` is a cast, and a
  head there would be one. Types add no brackets.
- **`LangTSX`** — JavaScript's table, JSX included: types add no brackets, and a `.tsx` file
  has no casts by angle bracket.
- **`LangLua`** — `function`/`do`/`if` … `end`, `repeat`/`until`, and long strings and
  block comments at every level, `[==[ … ]==]` and `--[==[ … ]==]`, each closing only on
  the same number of `=` — the table's use of `CloseRegex`.
- **`LangPython`** — the first `IndentLang`, and the only table modelling string
  **prefixes**. See below.

**Every literal group in a shipped table says what it is.** A string group carries
`Kind: "string"`: quoted strings, raw strings, Go's rune literal, Lua's long brackets,
Python's plain strings and f-strings, a template literal, and a JSX attribute value in
quotes. JavaScript's regex literal and its character class carry `"regex"`. Comments carry
`"comment"` and heredoc forms `"heredoc"`. An interpolation group — `${…}`, an f-string's
`{…}`, a JSX `name={…}`, shell's `$(…)` in double quotes — carries no `Kind`, because its interior is code. So a layer
above classifies a text by the `Kind` of its **innermost** enclosing group: `"comment"`,
`"string"`, `"regex"` and `"heredoc"` are literal text, and a group with no label is code.
Every parse-restricted group these tables hold carries a label, except `LangHTML`'s
`<style`, whose interior is a stylesheet. The labels change no parsing rule; this parser
still never reads them.

**The label is read through the context, not from the bytes.** A regex's character class
opens on `[`, the code bracket's bytes, and `GroupFor` is given only bytes, so it answers
the code bracket. `BracketContext.GroupOf` resolves an opener with what encloses it (see
*The context, and the links it owns*), so the rule needs no special case: a text's kind is
`ctx.GroupOf(ctx.Enclosing(text)).Kind`, and a nil group, at top level, is code.

**The set has two jobs, and it used to have one.** It still covers the mechanism:
between them, with the markdown base's table that `sdom/schema` ships, every field of
`BracketGroup` is live — the run and blank-line fields are markdown's alone, and so is
flanking but for `LangShell`'s `BeforeOpen` and `LangJavaScript`'s regex literal, which
demotes at a line's end — so no
mode is dead code and the
recognition count has languages that actually recognize something. It now also
**serves the languages mini-spec reads** — Go, TypeScript, JavaScript, Lua and
Shell, with Python following the indent parser. `LangPascal` earns its place under
the first job alone. A consumer needing a language outside the set still constructs
its own `BracketLang`.

**Every field of `Heredoc` is live too.** `LangShell`'s forms set each of them, `Kind`
included, so the field test reads the heredoc forms as it reads the groups.

### Python's string prefixes, and why only some are modelled

Python writes a string as an optional prefix, then one of four quote forms —
`"""`, `'''`, `"`, `'`. The prefixes are `r`, `b`, `u`, `f` and the legal pairs of
`f` or `b` with `r`, in either order and either case.

**Only the `f` forms get groups**, because only they change how the text parses: an
f-string interpolates, so it is parse-restricted **with `{` as its one escape hatch**
— the same shape as a JavaScript template literal. Everything else is a plain
restricted group whatever its prefix, so `r`, `b` and `u` need nothing: the prefix
letter falls through as text and the quote that follows opens the ordinary group. The
string still parses correctly; only the prefix sits outside the literal's node.

**Raw does not mean unescaped.** `r"\""` compiles and `r"\"` does not — a backslash
still escapes the closing quote even in a raw string, which is a lexical rule rather
than a semantic one. So every string group carries the same `Escape`, and raw strings
need no group of their own.

**The `f` groups come first, longest quote form first**, so `f"""` is matched before
`f"`. The plain forms follow under the ordering they already need, `"""` before
`"`. Groups are tried in order and openers are matched at the position the parse has
reached, so a plain `"""` never competes with `f"""`: at the `f` it cannot match at
all.

**Interpolation needs no group of its own.** `AllowedInner` names `{`, which is
already Python's code-brace group — so the inside of `{…}` is full code mode, and a
dict display within an interpolation parses like any other.

**All ten `f` spellings are listed rather than the six that are strictly necessary.**
`rf"` would parse correctly without one, because `r` falls through as text and `f"`
matches at the next byte; but the prefix would then straddle two nodes, and a literal
is one thing.

**They are code, not a config-file format**, and `sdom` ships no loader for one.
The decisive reason is that **`nil` and an empty slice are semantically distinct
in both mode fields** — code mode versus pure raw mode — and that distinction is
exactly what a document format loses: an absent key and an empty list are the same
thing to most readers of most formats. Go source keeps it honest at compile time.
Beyond that, a format would mean a parser, a validator and error reporting for
data that changes rarely and is written by developers.

A consumer that needs *per-project* language settings manages its own
configuration. Mini-spec already does this, in `.minispec/config.yaml`.

## How it is driven

The bracket parser is one implementation of the **`Parser`** interface — see
[the parser protocol](parser-protocol.md), which owns the entry point, the walk, and
the rule for when a position was not recognized. What belongs here is only what this
parser recognizes.

It **takes the loop** on an opener, recursing until the matching closer, which is
what makes a restricted group's exclusivity structural rather than a flag — and what
lets a layer registered in the outermost loop, such as indent scope, be offered no
position inside a group at all.

## Parsing rules

- **Word-boundary matching for alphanumeric markers**, so `do` does not fire
  inside `download` nor `fi` inside `file`. A marker whose first byte is a word
  character must not be preceded or followed by one.
- **Separators** are matched against the group currently open, between its opener
  and its closer.
- **A closer of an enclosing group closes it.** In code mode, a closer that does not
  close the current group but closes one enclosing it ends every group in between and
  pairs with that one, the nearest if several would. The groups in between end as they
  would at end of input: a `DemoteUnclosed` group is demoted, and any other is left
  unclosed, which is how `( { )` reports `{`. This holds for every closer. Inside a
  parse-restricted group nothing changes, since only its own closer is recognized there,
  and for the same reason the search for an enclosing group stops at one: a restricted
  group can be ended by its own closer, but reads any other as text.
- **An any-close fallback**: when nothing else matches and no enclosing group closes
  here, any code-mode group's closer is recognized, so a stray `}` lands as a bracket
  rather than derailing the parse.
- **The parse always consumes at least one byte**, so nothing stalls on input it
  does not understand.
- **A group left open at end of input closes there** — unless its group demotes, in
  which case the opener was text and the parse rewinds to re-read what it enclosed (see
  *An opener never closed was text*). Either way the bytes are already accounted for;
  nothing is dropped.
- **A pattern opener honours the word-boundary rule on the bytes it matched**; an opener
  honours its group's `BeforeOpen` and `AfterOpen` wherever it is matched, in code mode or
  as one a restricted group allows inside it, and a closer its `BeforeClose`. A run met
  inside its own close-is-open group is content or its closer, never an opener, so
  `BeforeOpen` does not govern it.

**Whitespace is not a node of its own.** It folds into text, so a text run is *everything
between two recognized markers* rather than a run of non-whitespace. A layer that needs
line or indent boundaries **contributes a parser to the same pass** and emits them where
they occur — see [the parser protocol](parser-protocol.md). It does not split text
afterwards: a boundary is per line rather than per declaration, and re-carving them one
mutation window at a time is quadratic in a way the pass is not.

## Output

**Flat and document-order**, always. The parser tracks nesting while it works and
the emitted stream carries none: an opener, everything between it and its closer,
and the closer are **siblings in the array**.

The kinds the parser adds to `sdom`:

- **`Opener`**, **`Closer`**, **`Separator`** — marker nodes.
- **`Announcement`** — a heredoc's announcement, a marker that encloses nothing.
- Everything else is `Text`.

Three kinds rather than one with a role, because a symmetric group's `"` is
byte-identical opening and closing, so a role cannot be derived from the bytes. As
separate types the discrimination is the type assertion every `Equals` already
does, and nothing extra is stored or compared.

**A marker holds the bytes it matched and no pointer to its group.** Holding the
group would make `Equals` compare pointers, so two documents parsed with
independently constructed languages would never be equal and the structural
round-trip would fail on every bracketed document. The active group comes from the
parse context.

## How a language writes a comment

```go
type BracketLang struct {
    Brackets []BracketGroup
    Comment  CommentStyle      // how this language WRITES a comment
}

type CommentStyle struct {
    Prefix, Suffix string      // "// " and "\n" for Go
    Kind           string      // what a written comment must parse back as: "comment"
}
```

A table says how a comment is *recognized*; `CommentStyle` says how one is
**constructed**, and the two are not redundant. The group's opener is `//`, but a
written comment wants `// ` with the customary space; the group's closer is a
structural `\n`. `Kind` is what the constructed comment must parse back as, and
equals the `Kind` of the group that recognizes `Prefix`. **That agreement is
guarded by a test, not a runtime check**: for every shipped language, construct a
comment, parse it, and assert the group's kind. A language with several comment
forms designates one for construction — Go's `//`, not `/*` — and the others still
parse. A language with no comment style has an empty `Prefix`, and nothing can be
constructed for it.

`sdom` still never spells "comment" in a branch: `Kind` is a configured string it
compares, never reads.

## The context, and the links it owns

Each schema has its own parse context, a concrete type rather than an interface.
The parser's carries the language during the parse, and **outlives** it to
carry the pairing links:

- an opener knows its **closer**, its **separators**, and its **enclosing opener**
- a closer knows its **opener**
- a separator knows its **opener**
- an announcement knows its **body**, the opener of the body it announced, and a body's
  opener knows its **announcement**
- any other node knows its **enclosing opener**

**The context also answers which group read a marker.**

    func (bc *BracketContext) GroupOf(n Node) *BracketGroup

An opener answers its own group, a closer or a separator its opener's, and any other node
none; a heredoc body's opener answers none, since a form is not a group. `GroupFor(text)`
cannot always say, because two groups may open on the same bytes and the table tells them
apart by where they stand: JavaScript's `[` is a code bracket, and inside a regex it is the
character class. `GroupOf` derives the answer as the pairing is derived, from the finished
array and the table, by the parse's own rule. The candidates are the hatches of the
enclosing group's body where that body is restricted, in the phase the opener stands in,
and otherwise every group whose `AllowedParent` admits the enclosing group, in table
order. Among those that open on the opener's bytes, the group is the first whose closer
the opener's closer is; an opener never closed is the first that does not demote.
`GroupFor` is unchanged, and is still right wherever one group opens on the bytes.

**An announcement encloses nothing**, and the link to its body is not containment: a
consumer must not read the bytes between an announcement and its body as belonging to
either. `Body(a *Announcement) *Opener` and `Announcement(body *Opener) *Announcement`
answer the link, nil when there is none.

**The separator direction completes an asymmetry, and it is a contract matter.** A
separator could always be traced back to its opener, because it is enclosed by one;
nothing could ask an opener which separators belong to it without scanning forward.
A library answers the questions its structure makes meaningful, and `for x in a b;
do … done` makes that one meaningful whether or not a consumer is asking yet.

These links are owned by the context, **not by `Doc`** — not every document has
brackets, and a markdown DOM would carry dead maps forever. They are a derived
index: the context stamps itself with the document's structural generation and
rebuilds when the stamp is stale.

**How they are stored is not part of this contract.** Whether the context keeps one
map or several is its own business; what it owes is the answers above.

**The accessors are typed.** `Opener(closer) *Opener` and `Closer(opener) *Closer`
return the marker kinds, not `Node`, so a consumer never asserts a type the context
already knew. Both return nil for an unmatched marker.

**And the context answers for a group's text**, mirroring `innerHTML` / `outerHTML`:

```go
// InnerText returns the bytes between a group's opener and closer.
func (bc *BracketContext) InnerText(n Node) string
// OuterText returns the bytes from a group's opener through its closer.
func (bc *BracketContext) OuterText(n Node) string
// Unclosed returns the openers that pair with no closer: never closed.
func (bc *BracketContext) Unclosed() []*Opener
// Unpaired returns the closers that pair with no opener: a stray, or a rejected longer run.
func (bc *BracketContext) Unpaired() []*Closer
// Demoted returns the openers the parse demoted to text: the marker, the text run it
// was folded into, and its offset within that run, in document order.
func (bc *BracketContext) Demoted() []DemotedOpener

type DemotedOpener struct {
    Marker string // the bytes that opened, and are now text
    Run    *Text  // the text run they were folded into
    Offset int    // the marker's offset within Run
}
```

`n` names the group by being its opener or its closer. A group left open at end of
input runs to the end of the source. These exist because a reader that has found a
comment group wants its interior as one string, and slicing it from the node
locations by hand is the kind of thing a library owes rather than each consumer.

**`Unclosed()` returns the openers that pair with no closer**, and **`Unpaired()` the
closers that pair with no opener**, both in document order, derived from the pairing like
everything else the context answers. An opener is never closed when its group ran to end
of input, when a rejected longer run ended it, or when a closer of an enclosing group
ended it; a closer pairs with nothing when the
any-close fallback emitted it stray, or when a group rejected it. A fence or span that runs
to the end of a file takes every later heading and list item with it, and a reader above
the base can list nothing as unread, because nothing entry-like survived to be unread. This
is where that loss is visible, one layer down, for a group that does not demote; **for one
that does, `Demoted()` is the record** — recorded at the rewind, since the opener node no
longer exists — and the readers carry all three lists up. A demoted opener's line is the
line of its run's start plus the marker's offset within the run.

**`Doc()` returns the document the context is bound to**, nil before the parse's `Done`. A
reader that has an opener and wants the nodes it encloses needs the array, and the
context is what it was handed.

**Accessors that return a slice return the context's own.** `Separators` and
`DeclarationNames` hand back the stored slice, and a consumer does not write through
it. This is documented rather than guarded: every consumer of `sdom` builds a
document, reads or mutates it, and discards it within one operation, so there is no
lifetime in which aliasing becomes a hazard, and a copy per call would buy nothing.

**The index is checkable rather than merely believed.** Every link is derivable
from the flat array alone, so a consumer walking it with its own stack, and the queue
heredocs add (below), reaches the same answers — the index is a convenience over structure the array already carries,
never a fact only the index holds. That is also why the parse records nothing: one
derivation, on demand, and nothing to fall out of step with.

**Every way the parse ends a group is derivable from the nodes' text**, or the derivation
and the parse disagree on everything that follows. A closer pairs with the opener on top when
it is that group's closer. A closer that group rejected as a longer run (`RejectLongerCloses`)
ends the group without pairing: it is a whole match of the group's pattern, longer than the
opener's text, and the derivation pops the opener there, unclosed, as the parse did. When the
group on top is in code mode, a closer that does neither but pairs with an opener further down
pops every opener above that one, unclosed, and pairs with it, the nearest if several would,
never searching below a parse-restricted group.
A closer that does none of these is stray and ends nothing.

**A body is derivable from the array the same way, with a queue.** A body's opener is a
newline or empty, and names neither its form nor its delimiter, so the derivation keeps the
queue the parse kept: an announcement joins it, an opener met while it is not empty is the
oldest announcement's body, and inside a body only a closer agreeing with that announcement,
under the form its text matches, is a marker. A consumer walking the array reaches the same
links by keeping the same queue.

