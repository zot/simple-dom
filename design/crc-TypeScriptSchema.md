# TypeScriptSchema
**Requirements:** R129, R370, R376, R377, R378, R379, R381, R382, R383, R384, R385, R386, R435, R436, R437, R470

How TypeScript and JavaScript announce a declaration. The keyword-in-text shape Go has, with
modifiers in front of the keyword, and the first bundled schema to look inside a group: the
methods of a top-level class are at bracket depth 1.

## Knows
- `LangTypeScript`, which is `LangJavaScript` without JSX, and reads regex literals (R459); `TSXDecls` runs the same pass over `LangTSX` (R470)
- its keywords: `function`, `class`, `interface`, `type`, `enum`, `const enum`, `namespace`,
  `const`, `let`, `var`; its top-level modifiers `export`, `default`, `async`, `declare`,
  `abstract`
- its member modifiers: `public`, `private`, `protected`, `static`, `readonly`, `abstract`,
  `override`, `async`, `declare`, `accessor`, `get`, `set`, and a generator's `*`
- its separators: `\n` and `;` in text, and a `}` closer before a statement

## Does
- finds every hit in one scan (`tsHits`), top-level declarations and methods together, in
  offset order, then carves them right to left in one window (R370)
- matches a keyword at a statement start, after any modifiers, over top-level text (R376, R378)
- walks forward to the name across whitespace, newlines and comments, stepping over a
  generator's `*`; `type`, `interface` and `namespace` take a name only on their own line
  (R377). An opener met first, a destructuring pattern or an anonymous `(`, means no name
  (R379, R386)
- reads a `const`, `let` or `var` on past its first name for the rest of its list
  (`tsListAfter`): every group skipped whole, a comma outside them introducing a binding when
  the name after it is followed by `=`, `:`, `,`, `;`, `!` or its line's end, the list ending at
  `;` or at a line's end unless the next line opens with `,`. Every name is linked to the one
  keyword, in source order (R386)
- for each class, finds its body — the `{` after the name and heritage clause that does not
  open a type literal — and the methods directly in it: a name ending a text node at a member
  start, with only modifiers before it, whose next node past comments is `(` (R381)
- carves a method's `DeclarationType` zero-length at its name, Shell's shape (R382)
- answers `ClassOf`: from a method's name, the first name before its enclosing body, which
  is the class's — a name this pass carves inside a group is always a method of a top-level
  class, so no keyword check is made: one was written, and no output could reach it (R383)
- runs as `JavaScript` too (R385)

- `TypeScriptDecls` and `JavaScriptDecls`: `Mark` is the pass; their ends hold the source's
  top-level keywords and their line starts, the limit no statement runs past. A `const`,
  `let`, `var` or `type` ends at its `;`, at its `,` in a list, or at the newline ending a
  complete statement — code has followed the name, the last code character does not
  continue, the next code line does not begin with one that does — with trailing comment
  lines trimmed (R435, R436). A function, class, interface, namespace, any enum, and a
  method (an empty keyword) end at the floor (R437)
## Constraints
- **The keyword alone is the `DeclarationType`.** Modifiers stay text: they are on the
  keyword's line, which is where a consumer's extent starts, and a `DeclarationType` reading
  `export default async function` would be four words naming one
- **A method is told by what follows its name, not by a keyword.** No word announces one, so
  the `(` after the name is the evidence, and the prefix back to the member start must be
  modifiers only — which is what keeps `items = foo(` and `handle = () =>` out (R384)
- **The spelling `Class.method` is the consumer's.** A `DeclarationName` is a slice of source,
  so the schema cannot name a method `Widget.draw`; `ClassOf` gives the consumer the half it
  cannot carve
- **A type literal in a heritage clause is not the body.** `class A extends B<{ x: 1 }> {` has
  two braces at depth 0; a `{` whose preceding non-space byte is `<`, `,`, `:`, `&`, `|` or `=`
  opens a type and is stepped over
- **Each signature is a declaration** (R386): the schema reports what is declared, and a
  consumer wanting one answer for an overloaded name decides, or counts
- **A list's later name is judged by what follows it** (R386). `<` is not a group, so a type's
  arguments sit in text beside the list's commas: `Record<Mode, string>` and `f<A, B>(x)` are
  told apart from `a = 1, b = 2` because `string` and `B` are followed by `>`. ark's census
  holds 63 column-0 bindings with commas in groups and type arguments and no real list, so its
  independent count is the check that no type argument is taken for a binding

## Collaborators
- DeclSchema: the role this instantiates, and the skip and statement-start helpers it shares
- BracketLang: `LangTypeScript`, whose regex literal keeps `/\(/` from opening a paren
- BracketContext: the declaration links this fills, and `Enclosing`, which finds a method's body
- Declaration: the two node kinds it produces

## Sequences
- seq-declare.md
- seq-index.md
