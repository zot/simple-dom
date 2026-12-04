# Carve: heredocs

`LangShell` has no heredocs, so a heredoc body is parsed as code. A body is prose more
often than not, and prose has apostrophes: `Don't run this` opens a single-quoted string
that runs to the next `'` in the file, swallowing the code between. The bytes still
round-trip and the array still tiles, so no structural check notices. Recognition is what
fails, and it fails quietly: declarations after the heredoc are lost, and so are the
`# CRC:` comments mini-spec reads and edits in shell scripts, while a `#` line inside a body
is read as a real comment. Heredocs are everywhere in shell, so this is the common case, not
a corner.

A heredoc is a construct with several parts, as `if … then … else … fi` is, but its parts
pair differently. Brackets pair by stack: a `fi` closes the innermost `if`. Heredoc bodies
pair by queue: the first newline that ends the command line opens the body of the *oldest*
pending announcement, and the code between an announcement and its body belongs to no
heredoc. That code can open groups that close after the heredoc does:

```sh
cat <<EOF | while read l; do
body
EOF
	echo "$l"
done
```

Here the announcement comes first and `while` opens after it on the same line; the body
closes at `EOF`, inside the `while`; and `done` closes the `while` after that.

and one line can announce several bodies, which follow in announcement order:

```sh
cat <<a | cat <<b
one
a
two
b
```

(bash prints `two`, zsh prints `one two` under MULTIOS; the bytes divide into the same two
bodies either way, so the parse is the same.)

**Provenance.** A conversation on 2026-12-03 that began with the README diagram and turned
to whether sdom is strong enough for heredocs now.

**Measured against the code, 2026-12-03.** A scratch copy of `LangShell` with two groups
added, parsed with `schema.Shell` and round-tripped:

```go
{OpenRegex: `<<-[ \t]*['"\\]?(?P<d>\w+)['"]?`, CloseRegex: `\n\t*(?P<d>\w+)(?m:$)`,
 BeforeOpen: `[^<]`, AllowedInner: []string{}, DemoteUnclosed: true, Kind: "heredoc"},
{OpenRegex: `<<[ \t]*['"\\]?(?P<d>\w+)['"]?`, CloseRegex: `\n(?P<d>\w+)(?m:$)`,
 BeforeOpen: `[^<]`, AllowedInner: []string{}, DemoteUnclosed: true, Kind: "heredoc"},
```

- On a script of four functions, today's `LangShell` found two declarations: the apostrophe
  in a heredoc body hid the other two. With the groups, all four, every pair correct, and the
  round trip exact. That covered `<<EOF`, `<<-'END'` with a tab-indented closer, `$((1<<2))`
  and `<<<"x"`.
- `CloseRegex`'s named-group agreement (R358) ties the delimiter across the two ends; word
  boundaries and `(?m:$)` make the closer the whole line; `BeforeOpen: [^<]` keeps the
  here-string out; `DemoteUnclosed` (R346) turns `$((1<<2))`, otherwise a heredoc named `2`
  that swallows the rest of the file, back into code.
- **What a group cannot do** is start its body anywhere but right after its opener. In the
  `while` example above, `| while read l; do` landed in the raw body and `done` was left an
  unpaired closer. In the `<<a <<b` example, `<<b` landed in `a`'s body and `b`'s body was
  read as code.
- `BracketContext.rebuild` derives every link with one stack walk over the array
  (`sdom/context.go`), so it assumes pairs nest. A single group whose body is deferred would
  cross the `while` above and be mis-paired.
- The parser protocol ([specs/parser-protocol.md](../../specs/parser-protocol.md)) rules out a separate heredoc parser
  wrapping the bracket parser: a parser registered in the outer loop is never offered a
  position inside a group, and most heredocs sit inside a function body's `{ }`. Whether a
  newline ends the command line also depends on the mode (code, string, comment), which only
  the bracket parser knows.

**Spiked against the code, 2026-12-04.** Item 1's shape, built in a throwaway worktree at
`b2a1118`: an `Announcement` marker, a `Heredocs` table beside `Brackets`, a queue on
`BracketParser`, the body opened by `parseCode` and `Parse` before any opener, and `rebuild`
pairing bodies. The same two forms as the measurement above, with each body's closer matched
only at the head of a body line and ending it.

- Eleven sources, the two examples above among them, each round-tripped exactly, tiled, and
  every node faithful. In the `while` example the body is enclosed by the `while` and `done`
  pairs; in `cat <<a | (cat <<b)` the `(` closes before the line ends and the bodies follow
  in announcement order; a newline inside a string on the announcement line opens nothing;
  `<<<"x"` opens nothing; a `# CRC:` line inside a body is body text and one after it a
  comment.
- The four-function script, through `schema.Shell`: today's `LangShell` finds `one` and
  `four` and no comment; with heredocs it finds all four names and the `# CRC:` comment.
- Every `.sh` file under `~/work` (593 files, 2.3 MB): 300 bodies, every file round-trips,
  1.4 times today's parse time in total and 3.3 times at worst for one file.
- **`rebuild` keeps a queue of its own.** A body's opener is `\n`, or nothing (below), and
  neither names a group nor holds a delimiter to agree with, so `groupOf` and `closes` cannot
  pair it. `rebuild` replays the queue from the array: an announcement joins it, a `\n` or
  empty opener met while it is not empty is the oldest one's body, and inside a body only a
  closer agreeing with that announcement is a marker. Every link is still derived from the
  array, so R87 holds — and its independent derivation in `sdom/context_test.go` needs the
  queue too. Without it, it fails on this repository's corpus under the heredoc table: Go
  shifts and this carve's own examples announce. Taught the queue, it agrees, and it rang
  when `rebuild` was made to take the newest announcement instead of the oldest.
- **Demotion turns the announcement into text where it stands.** An announcement encloses
  nothing, so the code after it parses the same either way; only the failed body rewinds.
  Rewinding to the announcement instead cannot work: in `if [ $((1<<2)) ]; then` the
  announcement sits inside `((`, whose parse has returned before the body opens inside
  `if`, and re-reading from it in another frame takes `then` as text. Joining the marker
  with the text either side, so R76 holds, is a new `ParserState` verb beside `Rewind`.
- **A failed scan is remembered.** Each one costs a scan to end of input, so a file of
  `$((y<<2))` lines is quadratic: 4,000 lines took 3.35 s against 32 ms. But a failed scan
  proves no closing line for that form and delimiter from its start to end of input, so a
  later body of the same form and delimiter, starting further on, fails without scanning:
  the same file took 63 ms. The record is a fact about the source, not the parse, so no
  rewind touches it. Real scripts rarely meet it: 4 arithmetic shifts in the 593 files.
- **A comment on the announcement line** closes on the newline that would open the body. A
  closer ending in a newline, with a body pending, opens it with an empty opener, which
  round-trips, tiles and is faithful. No script of the 593 has this shape, so it rests on
  the spike's own case.

## Status

- [x] ~~**Item 1 — heredocs in the bracket parser.**~~ **LANDED (2026-12-04 — `#49`.)**
- [x] ~~**Item 2 — `LangShell` reads heredocs.**~~ **LANDED (2026-12-04 — `#50`.)**

## Decisions

**DECIDED (Bill, 2026-12-03): exact heredoc handling is required.** A table entry that
leaves the code after `<<EOF` in the body is not enough: the construct is special-case but
pervasive.

**DECIDED (Bill, 2026-12-03): the parse is the shell's bytes, not its semantics.** bash and
zsh run `cat <<a | cat <<b` differently and parse it to the same simple DOM.

**DECIDED (Bill, 2026-12-04): a heredoc form is a type of its own.** `BracketLang` gains a
list of heredoc forms beside `Brackets`, rather than fields on `BracketGroup`: none of a
form's fields (announcement, body closer, tab stripping, trigger) mean anything to the other
groups, nor theirs to it. It also leaves `BracketGroup` unchanged, so mini-spec's `GroupDef`,
which mirrors it, keeps compiling.

**DECIDED (Bill, 2026-12-04): an announcement is a new marker type** beside `Opener`,
`Closer` and `Separator`. It is not an opener, and the stack walk must not push it.

**DECIDED (Bill, 2026-12-04): the queue narrows the rule's wording, rather than being an
exception to it.** "A parser records nothing while it parses"
([specs/parser-protocol.md](../../specs/parser-protocol.md)) is about what the context answers
from. The queue is transient parse state, like the recursion stack: nothing reads it once the
parse ends, and `rebuild` derives its own from the array. It can disagree with the array only
inside a demotion, so `open` saves the queue's head and tail beside `len(demoted)` and
restores both when the group demotes — the head too, because the demoted span may have taken
a body off the front.

**DECIDED (Bill, 2026-12-04): a comment on the announcement line opens the body with an empty
opener.** In `cat <<EOF # note` the comment's closer is the newline that would open the body.
A closer ending in a newline, with a body pending, opens the oldest one with an empty opener,
which `rebuild` reads as one more opener met while the queue is not empty. The shell comment
keeps its newline, and `CommentStyle` (R207) is untouched.

**DECIDED (Bill, 2026-12-04): a failed body rewinds, and its announcement becomes text where
it stands.** The body rewinds as any demotion does; the announcement is joined with the text
on either side, so R76 holds, through a new `ParserState` verb beside `Rewind`. A failed scan
is remembered by form and delimiter, so a later body that could only fail the same way fails
without scanning, which keeps a file of arithmetic shifts linear. Rewinding to the
announcement is ruled out, since it re-reads in another frame, and a tighter `BeforeOpen` is
not needed.

<a id="1"></a>

## Item 1

**Item 1** — the capability, in `sdom`, independent of any language. The proposed shape
splits a heredoc into two units that each nest, plus one link that does not:

- **The announcement**, `<<EOF`: a marker node that holds the delimiter and encloses
  nothing. It joins a queue of pending bodies.
- **The deferred body**: a real group. Its opener is the newline that ends the command line,
  matched in code mode at whatever depth the parse is at there, so a newline inside a string
  on that line does not open it. It is raw until a closer whose captures agree with its
  announcement's. When it closes, the next newline opens the next pending body.
- **The link** from announcement to body, owned by `BracketContext` beside `Separators`.
  Unlike a separator link it is not containment, and the spec says so: a consumer must not
  read an announcement as enclosing anything.

Every span stays nested, so `rebuild` still pairs with one stack walk, but the walk also
replays the queue: a body's opener names neither its form nor its delimiter, so the body is
the oldest queued announcement's, and its closer agrees with that announcement. R87's
independent derivation replays it the same way. **The queue belongs to the parse, not to a
group:** in `cat <<a | (cat <<b)` the `(` closes before the line ends and `b`'s body still
follows `a`'s.

With an empty body the newline is the opener, so the closer can no longer start with `\n`.
It is matched only at the head of a body line, the one right after the opener included, and
must end that line or the input: `\t*(?P<d>\w+)` for `<<-`.

Perl, Ruby (`<<~EOS`) and PHP (`<<<EOT`) have the same construct, and Ruby's
`foo(<<A, <<B)` is the crossing case. Only `LangShell` needs it now, so this item builds the
capability and no other language's table.

Every open question is decided above: the table entry's home, the announcement's node kind,
the queue under the parser protocol, the comment on the announcement line, and demotion
through a deferral.

<a id="2"></a>

## Item 2

**Item 2** — `LangShell`'s heredoc entries on Item 1's capability: `<<` and `<<-` (tabs
stripped from the closer line), and the quoted delimiters `'EOF'`, `"EOF"` and `\EOF`. The
here-string `<<<` is not a heredoc. Bodies are raw, quoted or not: sdom does not expand `$x`
in an unquoted body, because no tool here operates on it.

Tests: the four-function script and both examples above, with every declaration found and
every pair correct; `$((1<<2))` and `<<<"x"` opening nothing; `if [ $((1<<2)) ]; then`
keeping `then` a separator and `fi` paired; a comment on the announcement line; a `# CRC:`
line inside a body not read as a comment, and one after a body with an apostrophe read as
one; a file of thousands of shift lines parsing in linear time. Then a real shell corpus,
round-tripped and compared against today's declaration count.

**Measured against the corpus, 2026-12-04, at #50.** Every `.sh` file under `~/work` (593
files, 2.3 MB), parsed under `LangShell` and under a copy with no heredoc forms, then through
`schema.Shell`:

- Every file round-trips under both. 300 announcements, each with its body; none given back.
- 1.11 times the parse time in total, 2.12 times at worst for one file.
- Declarations went from 3317 to 3341, changing in nine files. Two gained real assignments
  that an apostrophe in a body had hidden (10 and 35 more). Six lost names that sit inside
  bodies: Go's `init` and `main` in generated source, a udev rule's `SUBSYSTEM`, systemd's
  `LimitMEMLOCK`, Python's `p` and `s`, PlantUML messages, a git hook's `WEBUI_CHANGES`.
- The ninth, libtool's `ltmain.sh`, lost nine assignments that are not in bodies. Its 28
  announcements are all read and every body closes on its own line, while the two inside
  `eval '…'` strings correctly announce nothing. What moved is pairing that was already broken:
  a `case` arm's bare `)` is a stray closer under `LangShell`, so the file has 430 unpaired
  closers without the forms and 433 with them. Unclosed openers fell from 105 to 38, and with the C code in its bodies
  no longer counted, the same errors land those assignments inside a function where they
  had landed at top level.
