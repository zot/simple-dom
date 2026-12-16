# BracketLang
**Requirements:** R58-60, R62, R68, R70, R121, R169-173, R207-209, R295, R296, R354, R359, R361-363, R374, R406, R415, R423-427, R445, R446, R454, R459-461, R465, R468, R469, R472-475, R478, R479

A language's whole bracket table, and nothing else. Supporting a new language is
adding an entry, not writing code.

## Knows
- its `BracketGroup`s
- its **heredoc forms**, `Heredocs`, each an announcement pattern (`OpenRegex`), the
  closing line's pattern (`CloseRegex`, from the line's head), a `BeforeOpen`, and a
  `Kind` it never reads. A form is not a group: none of its fields mean anything to a
  group, nor a group's to it
- its `Comment` style — `Prefix`, `Suffix`, `Kind` — which is how a comment is
  **written**, not how one is recognized

## Does
- resolves a name back to the group that owns it — a string one of its `Open` lists,
  or its `OpenRegex` — which is how `AllowedInner`, `AllowedParent` and `GroupFor`
  reach a group; matching then uses that group's own opener, never the name as a
  prefix
- is checked when a parser is constructed: a pattern that does not compile, an
  `OpenRegex` beside a non-empty `Open`, `CloseIsOpen` beside a `Close`, a `CloseRegex`
  beside a `Close` or `CloseIsOpen`, or a `CloseRegex` naming a different set of groups
  from the opener's panics naming the group, and a test over every shipped table keeps that panic from a
  consumer; a heredoc form with an empty or uncompilable pattern, or a `CloseRegex` naming
  different groups from its `OpenRegex`, panics naming the form
- answers `Check`, the same construction check returned as an error rather than
  panicked, for a table that is caller input — a consumer's configuration — whose
  errors belong to the caller; an `IndentLang` answers it through the embedding
- offers its groups in order, which is the precedence the BracketParser parses by

- **as a `DeclLang`, the base every language's declaration reading defaults to** (R445):
  `Sources` gives the source whole, `Parse` parses it with this table, `Mark` marks nothing,
  `Ends` ends every declaration at the floor and reports no owner. A table with no
  declaration sites is the base alone, and its index is empty (R446)
## Constraints
- **No comment configuration exists for *recognition*.** A line comment is a group
  closing on a newline; a block comment is a group closing on its terminator. Both
  are parse-restricted, which is what makes a comment non-nesting with a literal
  interior. Strings are the same shape with different markers. *(Narrowed
  2026-09-02, Item 6.2: `CommentStyle` is configuration for **construction** — the
  `// ` a writer wants where the group's opener is `//`. Its `Kind` must equal the
  recognizing group's, guarded by a test per shipped language, never a runtime check;
  a language with several comment forms designates one.)*
- **Every literal group in a shipped table is labelled** (R472-475): strings `"string"`
  — quotes, raw strings, Go's rune, Lua's long bracket, Python's plain and f-string
  groups, the template literal, quoted JSX attribute values — and JavaScript's regex
  literal and its class `"regex"`; comments `"comment"`, heredoc forms `"heredoc"`. An
  interpolation group carries none, its interior being code, so a layer above
  classifies a text by its **innermost** enclosing group's `Kind`. Every restricted
  group in these tables carries a label except `LangHTML`'s `<style`. The labels are
  table data: no code here reads them. The regex class opens on `[`, the code bracket's
  bytes, which `GroupFor` cannot tell apart; a layer above reads the label through
  `BracketContext.GroupOf`, which resolves an opener with what encloses it (R476)
- **No indent parameters and no flag.** A language needing indent scope is a type
  that **embeds** `BracketLang` and adds what it needs, and *the type is the
  flag* — so a brace language carries no indent parameters rather than
  meaningless zeroed ones
- **Tables are Go values, not a file format**, and no loader ships. The deciding
  reason is that nil versus empty is semantically distinct and is precisely what
  a document format loses, an absent key and an empty list being the same thing
  to most readers of most formats. A consumer that loads tables from its own format
  (mini-spec's TOML, whose decoder keeps nil and empty apart) owns that loader and
  validates each table with `Check`

## Ships
`LangGo`, `LangShell`, `LangPascal`, `LangJavaScript`, `LangTypeScript`, `LangTSX`,
`LangLua` — chosen for **two jobs**. They still cover the mechanism, so that no
field of `BracketGroup` is dead code and the recognition count has languages that
recognize something; and they now serve **the languages mini-spec reads**, with
Python following the indent parser. `LangPascal` earns its place under the first
job alone.

- **`LangJavaScript` reads a regex literal** as a raw, line-bound group whose `/` opens only
  where an operand starts — the start of input, or a token, read past whitespace with
  `BeforeOpenSkipsSpace`, that is one of `( , = : [ ! & | ? { ; >` or an expression keyword
  such as `return`, `typeof` or `case`; a character class inside it is a raw group named by
  its pattern `\[`, so a slash in `[/]` is content. It is listed after both comment groups,
  which win on `//` and `/*` by coming first (R459)
- **Its `'` and `"` strings are line bound and demote** (R460): a stray quote gives back the
  rest of its line, not the rest of the file
- **It reads JSX** (R468) with four groups built by one function from three patterns — a tag
  opener, its `</tag>` closer agreeing on the captured tag, and `/>`. The paired and the
  self-closing form share a name: the two top-level ones are `ELEMENT` and take the operand
  token rule, the two child ones are `CHILD-ELEMENT`, without it and with `AllowedParent`
  naming both, so they open only among an element's children, where `SeparatedInner` names
  them. The paired form comes first: it refuses `/` in a head and needs the `>` separator, so
  a self-closing element fails it at its `/` and falls to the closed form, which refuses `>`.
  Attribute values are `ATTRIBUTE` — `name="…"` and `name='…'` raw, `name={…}` code — with
  `AllowedParent` naming both element names, so `x = "a"` in code opens no attribute; a
  spread `{…props}` is the code bracket
- **`LangTypeScript` is the table without the JSX groups, and `LangTSX` is `LangJavaScript`**
  (R469): a `.ts` file's `<T>x` is a cast, which a head would misread
  - *The pairing derivation resolves a class opener's `[` to the code bracket*, literal
    openers being looked up before patterns. That cannot change a pairing: both close on `]`,
    and restriction matters there only for a stray closer, which a raw class cannot hold
- **`LangShell`'s `#` opens only at the start of a word** — after whitespace, one of
  `;&|()<>`, or the start of input — through `BeforeOpen`, so `$#` and `${#x}` are text
- **`LangShell` reads a command substitution inside double quotes as code** (R478): its
  `"` group lists `$(` as its one hatch, and the `$(` group, closing on `)` with no
  `Kind`, has `"` as its only parent, so outside a string `$(` is still a `$` in text and
  the `(` bracket. A backquoted command and `${…}` there stay string text (R479; the
  backquote is gap `O38`): a backquote group recognized only in a string would make every
  backquote outside one a stray closer, and one recognized everywhere cannot close, the
  opener winning on the same bytes in code mode
- **`LangShell` reads heredocs** through two forms, each `Kind: "heredoc"`: `<<-` with a
  closing line of any tabs and the delimiter, then `<<` with the delimiter alone. The
  announcement takes optional spaces or tabs and a word delimiter, bare or quoted `'EOF'`,
  `"EOF"` or `\EOF`, and both forms' `BeforeOpen` refuses a `<`, so `<<<"x"` announces
  nothing and its string stays a string. Bodies are raw; `$((1<<2))` announces a body named
  `2`, given back unless a later line is `2` alone, which closes it — a corner stated,
  not guarded, since no byte is lost
  - *The order of the two forms is stated, not load-bearing:* `-` is neither a word
    character nor a quote, so `<<-EOF` cannot match the `<<` form wherever it is listed
  - *These forms are the only heredoc table that ships*, so they are what makes every field
    of `Heredoc` live, `Kind` included, and the field test reads them beside the groups
- **`LangPython` is shipped, and is the first `IndentLang`.** It is also the only
  table modelling string **prefixes**, and only the `f` forms get groups: they
  interpolate, so they are restricted with `{` as the one escape hatch. `r`, `b`
  and `u` need none — the prefix letter falls through as text and the quote that
  follows opens the ordinary group
- **Raw does not mean unescaped.** A backslash escapes the closing quote even in a
  raw string, so every Python string group carries the same `Escape` and raw needs
  no group of its own
- **The `f` groups come first, longest quote form first**, so `f"""` is matched
  before `f"`. A plain `"""` never competes: at the `f` it cannot match at all
- **Interpolation needs no group.** `AllowedInner` names Python's own code brace,
  so the inside of `{…}` is full code mode and a dict display parses like any other

- **`LangHTML`** (R454): a page's comments, `<style>` and `<script>` as groups, the table an
  HTML page's inline scripts are found with. It moved here from mini-spec's `minispecsdom`,
  whose traceability reader uses it from here

## Collaborators
- BracketGroup: its entries
- BracketContext: carries the language through the parse

## Sequences
- seq-parse.md
- seq-index.md
