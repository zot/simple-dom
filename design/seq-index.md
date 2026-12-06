# Sequence: indexing a source's declarations
**Requirements:** R428, R430, R431, R432, R433, R434, R435, R436, R437, R438, R439, R440, R441, R442, R449, R451

Three diagrams: the index over one source, how a page becomes its sources, and the end rules
a language supplies.

## 1. The index

1. A consumer calls `IndexDeclarations(l, src)`
   1.1. `l.Sources(src)` gives what to index: the base gives `src` alone; a page gives one
        source per inline script block (2)
   1.2. For each source, in order:
        1.2.1. `l.Parse(source)` gives the document and its bracket context — the base with
               its bracket table, an indent language with its indentation
        1.2.2. `l.Mark(d, ctx)` runs the language's declaration pass; the base marks nothing.
               An error ends the call with that error
        1.2.3. `l.Ends(d, ctx, source)` builds the source's ends once, holding whatever the
               language's rule needs for the whole source
        1.2.4. For each `DeclarationType` in node order, `ctx.DeclarationNames(kw)` gives its
               names; `ErrDeclarationsStale` ends the call with that error
        1.2.5. For each name:
               1.2.5.1. start: the keyword's line, or the name's own when the keyword
                        declares several
               1.2.5.2. floor (3.1)
               1.2.5.3. end: `max(floor, ends.End(kw, name, grouped, floor))`
               1.2.5.4. owner: `ends.Owner(kw, name)`
               1.2.5.5. append the `Decl`
   1.3. Return every `Decl`, sources in order and each source in node order

## 2. A page's sources

2. `HTMLDecls.Sources(page)` parses the page with `sdom.LangHTML`
   2.1. A `<script` opener inside a comment or a stylesheet's group is not a top-level opener
        and is not a block
   2.2. For each `<script` opener with a closer, the body runs from after the tag's `>` to the
        closer
   2.3. Each block's source is the page with every byte outside its body a space and every
        newline kept, so it parses where it stands and its lines are the page's
   2.4. Each source is then indexed as TypeScript (1.2), separately, so an unclosed brace in
        one block stays in that block

## 3. End rules

3. A language's ends answer each declaration's end and owner
   3.1. The floor (`sdom`): walk forward from the name; a node beginning past the current end
        stops the walk; each opener's closer may push the end to its line
   3.2. The indent frame (`IndentLang.Ends`): from the keyword, through the last line with code
        on it before the first line start at or left of the declaration's own column, the
        column counted with the table's `Tab`; a group of the table's `Transparent` kind is
        skipped whole, so a comment is never the last code
   3.3. Lua (`LuaDecls`): when the group enclosing the name was opened at or after the
        keyword, through that group's closer
   3.4. TypeScript and JavaScript (`TypeScriptDecls`, `JavaScriptDecls`): for a `const`,
        `let`, `var` or `type`, through its `;`, its list `,`, or the newline ending a
        complete statement, never past the next top-level keyword's line, trailing comment
        lines trimmed; every other keyword ends at the floor
   3.5. Go's owner (`GoDecls`): for a `func`, the type named by the receiver group between
        the keyword and the name, its type parameters dropped and its star stripped
