# Sequence: one pass over markdown
**Requirements:** R230-232, R394, R395, R397-400

## 1. A position is offered

1. The walk offers a position to `MarkdownParser`
   1.1. Unless an indented code region starts here (diagram 2), it delegates to its
        `IndentParser`, which emits an `Indent` on a level change or hands the position
        to its `BracketParser`
   1.2. Something was emitted or the position moved: return — the walk re-offers or
        continues
   1.3. Nothing happened. Read `Last()`:
        1.3.1. an `Indent`, a `Text` ending in a newline, or a `Closer` ending in a
               newline — this is a **line head**:
               match `#{1,6} ` and emit a `Heading`, or `- ` and emit a `ListItem`
        1.3.2. a `ListItem` — match `[ ]` or `[x]` and emit a `Checkbox`
        1.3.3. anything else — return, and the walk takes the byte as text
   1.4. The check can run after delegation because `#`, `-` and `[` open no bracket
        group; inside a fence or code span this parser is never offered the position
        at all

## 2. An indented code region

2. `MarkdownParser` is offered a position, and the indent parser's root already exists
   2.1. The line before is blank, or this is the first line; the last non-blank line before
        is neither a `- ` item nor indented; this line is indented by four spaces or a tab
   2.2. Match the region: this line and every following one indented by four spaces or a
        tab, with blank lines taken only where another indented line follows
   2.3. Emit an `Opener` holding the first line's indentation, one `Text` holding the
        rest, and a `Closer` holding the last newline — zero-width when the document ends
        without one — and return; the walk continues after the region
   2.4. Any condition fails: fall through to diagram 1's delegation
