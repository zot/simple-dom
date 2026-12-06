# HTMLDecls
**Requirements:** R439, R440, R441

A page's declarations are its inline scripts'. HTML is TypeScript's reading with one
override, embedding rather than a flag.

## Knows
- TypeScript's reading, embedded

## Does
- `Sources`: the page once per inline `<script>` block, read with `sdom.LangHTML`, each copy
  with every byte outside that block's body blanked and newlines kept
- everything else is TypeScript's: parse, mark, ends

## Constraints
- **One source per block, not one for the page.** Blocks parsed as one script let an unclosed
  brace in one swallow the next (R440)
- **A `<script` that is not a top-level opener is not a block** — inside a comment or a
  stylesheet it is text in someone else's group (R441)
- **Blanking keeps every newline**, so a block parses where it stands and its line numbers
  are the page's (R439)

## Collaborators
- TypeScriptSchema: the reading it embeds
- BracketLang: `LangHTML`, the table blocks are found with
- BracketContext: `Closer` for each `<script` opener

## Sequences
- seq-index.md
