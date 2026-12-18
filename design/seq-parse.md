# Sequences: the scan
**Requirements:** R57, R64, R72-75, R77, R291, R294, R309, R346, R347, R349, R353, R356, R358, R362, R401, R407-413, R420, R455, R458, R463, R464, R466, R467, R480, R482

Four diagrams: a code-mode group, with its head when it needs a separator, a scan-restricted one, the rules that keep the scan
from stalling or losing bytes, and a heredoc, whose body follows its line.

## 1. A code-mode group

1. The parser meets an opener
   1.1. The marker matches under the group's `BeforeOpen` — against the token before it, with
        `BeforeOpenSkipsSpace` — `AfterOpen` and `LineHead`, and the group's `AllowedParent`
        permits the context currently open; several groups may open on the same bytes, and
        the first in table order is tried first (3.4.2)
   1.2. An `Opener` node is constructed and **appended to the document's array**
   1.3. The group's loop runs, receiving the group as the enclosing context — the loop
        *is* the context; the parser's stack of open (group, opened text) frames is
        consulted only for step 1.6
        1.3.1. Whatever the loop recognizes is appended as a **sibling**, never as
               a child
        1.3.2. A nested opener recurses; the nesting lives on the call stack
        1.3.3. A separator of this group is appended and the loop continues
        1.3.4. A group with a `RequiredSeparator` begins in its head: its closer is not live,
               only its `AllowedInner` hatches open, and every other run must match
               `AllowedContent`, else the group fails as at end of input (3.4.1). The separator
               is appended once, and the loop reads the rest in `SeparatedInner`'s mode, where
               the separator is content and the closer is live
   1.4. This group's closer matches — the literal `Close`, or with `CloseIsOpen` the
        very bytes that opened it, for a pattern group the pattern's match equal to them,
        or a `CloseRegex` match whose named groups equal the opened text's, under the
        group's `BeforeClose` and `LineHead`; a `Closer` is appended and the loop returns
        1.4.1. A run of the pattern that is not the opener's text: content, whole — or,
               longer and rejected, an unbalanced `Closer` that ends the group
        1.4.2. A `CloseRegex` match whose named groups disagree: content, one byte at a
               time, so a real closer overlapping it is still found
   1.5. Nothing of the nesting survives in the array — opener, contents and closer
        are siblings, and the pairing is a derived index
   1.6. Not this group's closer and not a separator, but the closer of a group further
        down the stack, the nearest first: the loop returns unclosed without consuming
        1.6.1. `open` ends the group as at end of input — demoted if `DemoteUnclosed`,
               otherwise left unclosed — and pops its frame
        1.6.2. The enclosing loop meets the same position: its own closer closes it, or
               it returns in turn, until the group that closer belongs to is reached

## 2. A scan-restricted group

2. The parser meets a string, or a comment
   2.1. Its opener is appended exactly as in diagram 1
   2.2. Inside, only three things are recognized
        2.2.1. This group's own closer, which ends it — literal, the opener's text, or a
               `CloseRegex` match agreeing with it (1.4.2 for one that disagrees)
        2.2.2. Its `Escape`, which consumes itself and the following byte as
               literal
        2.2.3. An opener of a group named in `AllowedInner` — by a literal opener or by
               its pattern, under that group's `BeforeOpen`, `AfterOpen` and `LineHead` — which
               recurses into whatever mode that group declares
   2.3. Every other byte accumulates as literal `Text` — comments inside strings
        are not comments, and brackets inside comments are not brackets
   2.4. A comment is this case with a newline or a terminator for its closer,
        which is what makes it non-nesting without a rule saying so

## 3. The scan cannot stall, and cannot lose bytes

3. Nothing recognized matches here
   3.1. The any-close fallback is tried, once no enclosing group closes here (1.6): any
        code-mode group's literal closer is recognized, so a stray `}` lands as a `Closer`
        rather than derailing the scan
   3.2. Otherwise a text run begins, and **advances at least one byte** before
        testing again — which holds structurally, since this branch is only
        reached once no marker matched at this position
   3.3. The run ends where a marker would start, or at end of input
   3.4. At end of input every group still open closes where it stands — unless it demotes
        3.4.1. A `DemoteUnclosed` group reaching end of input, or a `BlankLineBound` one
               reaching a blank line, or a newline whose next line begins with a match of
               its `BoundBefore` — unless `LineHeadUnbound` and the opener stood at a
               line head — returns to `open` *unclosed*
        3.4.2. `open` rewinds the state to the node count and position before its opener,
               and tries there the next group that opens on the same bytes, in table order;
               the first to close wins, and a group that does not demote ends the search
        3.4.2a. When no candidate closes, the opener's bytes are taken as text and the first
               candidate's demotion is recorded on the context — dropping any demotion
               recorded inside the group
        3.4.3. `open` returns to the enclosing loop, which re-reads the bytes in its own
               mode: markers the group had enclosed are recognized, and a later opener of
               the same group opens afresh
        3.4.4. A candidate whose body is restricted throughout — a parse-restricted group,
               and with a `RequiredSeparator` a restricted `SeparatedInner` too — that failed
               at its own bound, with no heredoc body waiting at its opener, is remembered by
               group, position and bound; a re-read meeting that opener with the same bound,
               no body waiting, passes over that candidate as at step 3.4.2, without emitting
               the opener or reading its body
   3.5. The array tiles the source: every byte belongs to exactly one node

## 4. A heredoc

4. The parser meets `cat <<a | (cat <<b) # note`, in code mode at any depth
   4.1. Before any group's opener, the heredoc forms are tried in table order: `<<a`
        matches a form's `OpenRegex` under its `BeforeOpen`, and is emitted as an
        `Announcement` that encloses nothing and joins the queue
   4.2. `(` opens and closes as in diagram 1; `<<b` inside it joins the same queue,
        which belongs to the parse, not to the `(`
   4.3. The comment's closer is the newline ending the line, emitted while bodies wait
        4.3.1. With no comment, the newline is met in code mode and is the body's opener
        4.3.2. After a closer that ends in a newline, the body opens at once with an
               empty opener
   4.4. The oldest announcement, `<<a`, leaves the queue; its body is raw
        4.4.1. At the head of each body line, the first included, a whole match of the
               form's `CloseRegex` that ends its line or the input and agrees with the
               announcement's named groups is the `Closer`
        4.4.2. Every other byte is the body's text
   4.5. The newline ending the closer's line opens the next body, `<<b`'s, the same way
   4.6. A body reaching end of input without its closer gives itself back
        4.6.1. Its form and delimiter are remembered with the scan's start; a later body
               of the same form whose announcement agrees, opening further on, fails here
               without scanning
        4.6.2. `ParserState.Rewind` drops the body's opener and text, back to the newline
        4.6.3. `ParserState.Retext` turns the announcement into text where it stands,
               joined with the runs on either side; nothing after it is re-read
        4.6.4. The demotion is recorded as the announcement's, and the newline is offered
               again: it opens the next waiting body, or is text
   4.7. A group demoted around an announcement restores the queue's head and tail with
        its rewind, so the re-read queues the announcement afresh
   4.8. An announcement on a last line with no newline opens no body and stays one
