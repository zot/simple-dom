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
- The parser protocol ([specs/parser-protocol.md](../specs/parser-protocol.md)) rules out a separate heredoc parser
  wrapping the bracket parser: a parser registered in the outer loop is never offered a
  position inside a group, and most heredocs sit inside a function body's `{ }`. Whether a
  newline ends the command line also depends on the mode (code, string, comment), which only
  the bracket parser knows.

## Status

- [ ] **Item 1 — heredocs in the bracket parser.** **OPEN (not queued.)**
- [ ] **Item 2 — `LangShell` reads heredocs.** **OPEN (not queued.)**

## Decisions

**DECIDED (Bill, 2026-12-03): exact heredoc handling is required.** A table entry that
leaves the code after `<<EOF` in the body is not enough: the construct is special-case but
pervasive.

**DECIDED (Bill, 2026-12-03): the parse is the shell's bytes, not its semantics.** bash and
zsh run `cat <<a | cat <<b` differently and parse it to the same simple DOM.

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

Every span stays nested, so `rebuild`'s stack walk holds; the queue-ordered pairing lives in
the one link that does not nest. **The queue belongs to the parse, not to a group:** in
`cat <<a | (cat <<b)` the `(` closes before the line ends and `b`'s body still follows `a`'s.

With an empty body the newline is the opener, so the closer can no longer start with `\n`.
It becomes `\t*(?P<d>\w+)(?m:$)` with `BeforeClose: \n`.

Perl, Ruby (`<<~EOS`) and PHP (`<<<EOT`) have the same construct, and Ruby's
`foo(<<A, <<B)` is the crossing case. Only `LangShell` needs it now, so this item builds the
capability and no other language's table.

@undecided: the name and home of the table entry — its own type, such as
`BracketLang.Heredocs []HeredocGroup`, or fields on `BracketGroup`. Proposed: its own type,
since none of its fields (announcement, body closer, tab stripping, trigger) mean anything
to the other groups, nor theirs to it. Settled by Bill's call.

@undecided: the node kind of an announcement — a new marker type beside `Opener`, `Closer`
and `Separator`, or one of those. Proposed: a new type, because an announcement is not an
opener and the stack walk must not push it. Settled by Bill's call.

@undecided: the queue and "a parser records nothing while it parses"
([specs/parser-protocol.md](../specs/parser-protocol.md)). The queue is new parse state, transient like the recursion
stack, but it can disagree with the array: a demotion that rewinds past an announcement
leaves it in the queue. Proposed: a stated exception, with each entry stamped with the node
count when it was queued and `Rewind` truncating the queue with the array. Settled by Bill's
call on exception versus narrowing the rule.

@undecided: the comment on the announcement line. In `cat <<EOF # note` the shell comment's
closer is the `\n` that should open the body, and one node cannot be both a closer and an
opener. Options: a closer that matches the trigger also opens the body (which then has a
zero-length opener, or none), or the shell comment stops before its newline (touching
`CommentStyle`, R207). Settled by Bill's call, after measuring which reads more simply in
`rebuild`.

@undecided: demoting through a deferral. In `$((1<<2))` the body never closes, so the
announcement must become text too, which means rewinding past the rest of its line rather
than to the byte after the body's opener. Each failed demotion costs a scan to the end of the
file. Options: the new rewind, or a tighter `BeforeOpen` that keeps arithmetic out (and loses
`cat<<EOF` written without a space). Settled by measuring both against a shell corpus.

<a id="2"></a>

## Item 2

**Item 2** — `LangShell`'s heredoc entries on Item 1's capability: `<<` and `<<-` (tabs
stripped from the closer line), and the quoted delimiters `'EOF'`, `"EOF"` and `\EOF`. The
here-string `<<<` is not a heredoc. Bodies are raw, quoted or not: sdom does not expand `$x`
in an unquoted body, because no tool here operates on it.

Tests: the four-function script and both examples above, with every declaration found and
every pair correct; `$((1<<2))` and `<<<"x"` opening nothing; a `# CRC:` line inside a body
not read as a comment, and one after a body with an apostrophe read as one. Then a real shell
corpus, round-tripped and compared against today's declaration count.
