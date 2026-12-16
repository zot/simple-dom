# Sequence: the pairing links
**Requirements:** R81, R82, R83, R84, R85, R86, R355, R357, R360, R417, R418

How the bracket structure is recovered from a flat array, and how the answer is
checked rather than believed.

## 1. Recording, and answering

1. The context builds and serves the links
   1.1. The parse appends an `Opener` and parses its group, and records no link: every
        link is a fact the array implies (R422). `Done` binds the context to the
        document, unbuilt
   1.2. On the first read, the context walks the array (diagram 2's walk, its own
        copy) and records each pair **both ways** — opener to closer, closer to opener
   1.3. The same walk gives every node inside a group that opener as its **enclosing
        opener**; an opener records the one enclosing *it*
   1.4. The same walk gives each separator its opener, and the opener its
        **separators**, in document order
   1.5. A consumer asks for a node's enclosing opener
        1.5.1. The context reads the document's generation — and **inside a
               mutation window that read refuses**, which reaches this index
               without the context having written a guard
        1.5.2. Stamps equal: the links stand and are used
        1.5.3. Stamps differ, or the context was never built: it rebuilds from the document's nodes and
               re-stamps with the generation it just read
   1.6. `Doc` learns nothing of any of this — no registration, no callback. A
        document with no brackets carries no links rather than two dead maps

## 2. The independent answer

2. The same question, asked from outside
   2.1. A consumer walks the flat array from the start, keeping its own stack of
        open openers — the source and the table are all it needs
   2.2. At each node the innermost opener still unclosed is that node's enclosing
        opener; a closer pops instead, and records none
   2.3. Whether a closer *belongs* to the opener on top is decided from the
        **opener's own bytes** through the table. Without that a stray closer,
        which the any-close fallback emits unpaired, is paired here and the two
        answers differ on every unbalanced file. A `CloseRegex` closer belongs only when
        its named groups agree with the opener's, both texts matched again
        2.3.1. A closer that does not belong, but is a longer run the opener's
               `RejectLongerCloses` group rejected — a whole match of its pattern,
               longer than the opener's text — pops the opener unpaired, because the
               parse ended the group there. Without it the ended opener stays on the
               stack and every later closer is tested against the wrong group
        2.3.2. A closer that neither belongs to the opener on top nor was rejected by
               it, when that opener's group is in code mode, pairs with the nearest
               opener further down that it closes; every opener above that one leaves
               the stack unpaired, as the parse ended them there (R356)
   2.3a. A heredoc's links take a queue beside the stack
        2.3a.1. An `Announcement` joins the queue, and records its enclosing opener as any
                node does
        2.3a.2. An opener met while the queue is not empty — a newline, or empty — is the
                oldest announcement's body: it leaves the queue, and the two are linked
                both ways
        2.3a.3. Inside a body only a closer agreeing with that announcement, under the
                form whose `OpenRegex` matches its text whole, is a marker; it pops the body
   2.3b. Each opener's group is derived as it is met, from what encloses it (R476, R477)
        2.3b.1. The candidates are the enclosing body's hatches where that body is
                restricted in its present phase, and otherwise every group whose
                `AllowedParent` admits the enclosing group, in table order
        2.3b.2. Of those opening on the opener's bytes, the first that does not demote is
                recorded, or the first at all
        2.3b.3. When the opener is paired, the group is settled again: the first candidate
                whose closer this is
   2.4. No index is consulted anywhere in this, which is what makes the answer
        independent of the one it checks
   2.5. It must agree with what the context reports. **That is the point** — an
        index nothing outside can contradict is an assertion rather than a fact,
        and tools that query documents by walking links need the stronger thing
