package sdom

// CRC: crc-BracketLang.md | R121, R70, R472-R475
//
// The shipped tables have TWO jobs. They cover the mechanism — between them every
// field of BracketGroup is live, so no mode is dead code and the recognition count
// has languages that recognize something — and they serve the languages mini-spec
// reads: Go, TypeScript, JavaScript, Lua and Shell, with Python following the
// indent parser. LangPascal earns its place under the first job alone. A consumer
// needing a language outside the set still constructs its own BracketLang.
//
// Within a language, groups are listed so that a multi-character marker precedes
// any group whose marker is a prefix of it — "/*" before a bare "/", "(*" before
// "(" — because the first match wins.
//
// R472-R475: every literal group says what it is — a string "string", JavaScript's
// regex and its class "regex", beside "comment" and "heredoc" — and an interpolation
// group says nothing, its interior being code. The labels are for a layer above, which
// classifies a text by its innermost enclosing group; nothing here reads them. A regex's
// class opens on the code bracket's bytes, so the group is read through the context's
// GroupOf, which resolves an opener with what encloses it, and not through GroupFor.

// CRC: crc-BracketLang.md | R59, R62, R121
// LangGo exercises code brackets, both comment forms, a string with an escape,
// and a raw string without one.
var LangGo = BracketLang{Comment: CommentStyle{"// ", "\n", "comment"}, Brackets: []BracketGroup{
	{Open: []string{"//"}, Close: "\n", AllowedInner: []string{}, Kind: "comment"},
	{Open: []string{"/*"}, Close: "*/", AllowedInner: []string{}, Kind: "comment"},
	{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"'"}, Close: "'", Escape: `\`, AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"`"}, Close: "`", AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"{"}, Close: "}"},
	{Open: []string{"("}, Close: ")"},
	{Open: []string{"["}, Close: "]"},
}}

// CRC: crc-BracketLang.md | R121, R72, R363, R423-427, R478, R479
// LangShell exercises word brackets with separators, which nothing else does, and a
// comment that opens only at the start of a word: a # inside one, as in $# or ${#x}, is
// text.
//
// R423-427: it reads heredocs, the only table that does. A delimiter is a word, bare or
// quoted; the closing line is that word alone, after tabs under <<-. A < before the
// announcement is refused, so the here-string <<< announces nothing. Bodies are raw,
// quoted or not, and $((1<<2)) announces a body named 2 that is given back. <<- is listed
// first, though nothing rests on it: a - cannot begin a delimiter.
//
// R478: a command substitution inside double quotes is code. The " group has $( as its
// one hatch, the template literal's shape, and the $( group opens nowhere else: outside
// a string $( is still a $ in text and the ( bracket.
//
// R479: a backquoted command and ${...} inside double quotes stay string text. A
// backquote group with " as its only parent would leave its closer recognized everywhere,
// a stray closer at every backquote outside a string (gap O38).
var LangShell = BracketLang{Comment: CommentStyle{"# ", "\n", "comment"}, Brackets: []BracketGroup{
	{Open: []string{"#"}, Close: "\n", AllowedInner: []string{}, BeforeOpen: `[\s;&|()<>]`, Kind: "comment"},
	{Open: []string{"$("}, Close: ")", AllowedParent: []string{`"`}},
	{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{"$("}, Kind: "string"},
	{Open: []string{"'"}, Close: "'", AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"if"}, Separators: []string{"then", "elif", "else"}, Close: "fi"},
	{Open: []string{"while", "until"}, Separators: []string{"do"}, Close: "done"},
	{Open: []string{"for"}, Separators: []string{"in", "do"}, Close: "done"},
	{Open: []string{"case"}, Separators: []string{"in"}, Close: "esac"},
	{Open: []string{"{"}, Close: "}"},
	{Open: []string{"("}, Close: ")"},
}, Heredocs: []Heredoc{
	{OpenRegex: `<<-[ \t]*['"\\]?(?P<d>\w+)['"]?`, CloseRegex: `\t*(?P<d>\w+)`, BeforeOpen: `[^<]`, Kind: "heredoc"},
	{OpenRegex: `<<[ \t]*['"\\]?(?P<d>\w+)['"]?`, CloseRegex: `(?P<d>\w+)`, BeforeOpen: `[^<]`, Kind: "heredoc"},
}}

// CRC: crc-BracketLang.md | R121
// LangPascal exercises the other word-bracket shape, and a language whose "{" is
// a comment rather than a code bracket.
var LangPascal = BracketLang{Comment: CommentStyle{"(* ", " *)", "comment"}, Brackets: []BracketGroup{
	{Open: []string{"(*"}, Close: "*)", AllowedInner: []string{}, Kind: "comment"},
	{Open: []string{"{"}, Close: "}", AllowedInner: []string{}, Kind: "comment"},
	{Open: []string{"'"}, Close: "'", AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"begin"}, Close: "end"},
	{Open: []string{"("}, Close: ")"},
	{Open: []string{"["}, Close: "]"},
}}

// CRC: crc-BracketLang.md | R64, R66, R121, R459, R460, R468
// LangJavaScript is the only table exercising AllowedInner and AllowedParent
// together: a template literal is parse-restricted with one escape hatch, and the
// interpolation that hatch opens is recognized nowhere else.
//
// R459: it reads a regex literal as a raw group, so `/^rgba?\(/` opens no paren and
// `/https:\/\//` no comment. Whether `/` opens one is the token before it, read past
// whitespace: a slash where an operand starts — after jsOperandStart's punctuation or
// keywords — opens a regex, and after an identifier, a number, `)`, `]` or `}` it
// divides. The group comes after both comment groups, which win on `//` and `/*` by
// coming first, and it is line bound: a slash misread as a regex demotes at its line's
// end. A character class inside it is a raw group of its own, named by its pattern
// since `[` already names the code bracket.
//
// R460: its quoted strings are line bound and demote, so a stray apostrophe gives back
// the rest of its line, not the rest of the file.
//
// R468: it reads JSX, through the groups jsx builds.
var LangJavaScript = BracketLang{Comment: CommentStyle{"// ", "\n", "comment"}, Brackets: jsGroups(true)}

// CRC: crc-BracketLang.md | R469
// LangTypeScript is JavaScript's table without JSX: in a .ts file `<T>x` is a cast,
// which an element's head would misread.
var LangTypeScript = BracketLang{Comment: CommentStyle{"// ", "\n", "comment"}, Brackets: jsGroups(false)}

// CRC: crc-BracketLang.md | R469
// LangTSX is the table for .tsx files, which is LangJavaScript's: types add no brackets,
// and .tsx forbids the cast. A table of its own rather than a copy, so its groups are
// its own.
var LangTSX = BracketLang{Comment: CommentStyle{"// ", "\n", "comment"}, Brackets: jsGroups(true)}

// jsGroups is JavaScript's table, with JSX elements or without.
func jsGroups(withJSX bool) []BracketGroup {
	gs := []BracketGroup{
		{Open: []string{"//"}, Close: "\n", AllowedInner: []string{}, Kind: "comment"},
		{Open: []string{"/*"}, Close: "*/", AllowedInner: []string{}, Kind: "comment"},
		{Open: []string{"/"}, Close: "/", Escape: `\`, AllowedInner: []string{jsRegexClass},
			BeforeOpen: jsOperandStart, BeforeOpenSkipsSpace: true, DemoteUnclosed: true, LineBound: true, Kind: "regex"},
		{OpenRegex: jsRegexClass, Close: "]", Escape: `\`, AllowedInner: []string{}, AllowedParent: []string{"/"}, Kind: "regex"},
		{Open: []string{"${"}, Close: "}", AllowedParent: []string{"`"}},
		{Open: []string{"`"}, Close: "`", Escape: `\`, AllowedInner: []string{"${"}, Kind: "string"},
		{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}, DemoteUnclosed: true, LineBound: true, Kind: "string"},
		{Open: []string{"'"}, Close: "'", Escape: `\`, AllowedInner: []string{}, DemoteUnclosed: true, LineBound: true, Kind: "string"},
		{Open: []string{"{"}, Close: "}"},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"["}, Close: "]"},
	}
	if withJSX {
		gs = append(gs, jsx()...)
	}
	return gs
}

// CRC: crc-BracketLang.md | R468
//
// jsx is the JSX groups, built from three patterns: a tag opener, its </tag> closer
// agreeing on the captured tag, and />. An element is two candidates on one opener, the
// paired form first: it refuses `/` in its head and needs the > separator, so a
// self-closing element fails it at its / and falls to the closed form, which refuses >.
// Both are named ELEMENT and open only where an operand starts. The child forms are the
// same without that rule, named CHILD-ELEMENT, and open only among an element's children,
// where SeparatedInner names them; a { there is the code bracket. Attribute values are
// ATTRIBUTE, recognized only in a head — name="…" and name='…' raw, name={…} code — and a
// spread {…props} is the code bracket.
func jsx() []BracketGroup {
	element := func(name string, top bool) []BracketGroup {
		paired := BracketGroup{Name: name, OpenRegex: jsxTag, AfterOpen: jsxAfterTag,
			CloseRegex: jsxEnd, RequiredSeparator: ">", AllowedInner: jsxHead,
			AllowedContent: jsxHeadContent, SeparatedInner: jsxChildren, DemoteUnclosed: true, Kind: "jsx"}
		closed := BracketGroup{Name: name, OpenRegex: jsxTag, AfterOpen: jsxAfterTag,
			Close: "/>", AllowedInner: jsxHead, AllowedContent: jsxHeadContent, DemoteUnclosed: true, Kind: "jsx"}
		for _, g := range []*BracketGroup{&paired, &closed} {
			if top {
				g.BeforeOpen, g.BeforeOpenSkipsSpace = jsOperandStart, true
			} else {
				g.AllowedParent = jsxElements
			}
		}
		return []BracketGroup{paired, closed}
	}
	gs := append(element("ELEMENT", true), element("CHILD-ELEMENT", false)...)
	return append(gs,
		BracketGroup{Name: "ATTRIBUTE", OpenRegex: jsxAttr + `"`, Close: `"`, AllowedInner: []string{}, AllowedParent: jsxElements, Kind: "string"},
		BracketGroup{Name: "ATTRIBUTE", OpenRegex: jsxAttr + `'`, Close: `'`, AllowedInner: []string{}, AllowedParent: jsxElements, Kind: "string"},
		BracketGroup{Name: "ATTRIBUTE", OpenRegex: jsxAttr + `\{`, Close: "}", AllowedParent: jsxElements})
}

const (
	// jsxTag opens an element: a tag, captured for its closer to agree with, or none
	// for a fragment's <>. jsxAfterTag holds after it, so `<` before anything else is
	// no element.
	jsxTag      = `<(?P<tag>[A-Za-z_$][\w$.:-]*)?`
	jsxAfterTag = `[\s/>]`
	jsxEnd      = `</(?P<tag>[\w$.:-]*)\s*>`

	// jsxHeadContent is what an element's head holds between its attribute values:
	// whitespace and bare attribute names. It refuses / and >, which end the two forms.
	jsxHeadContent = `\s+|[-\w:.]+`

	// jsxAttr is an attribute's name and its =, before the value's opening quote or brace.
	jsxAttr = `[-\w:.]+\s*=\s*`
)

var (
	jsxElements = []string{"ELEMENT", "CHILD-ELEMENT"}
	jsxHead     = []string{"ATTRIBUTE", "{"}
	jsxChildren = []string{"{", "CHILD-ELEMENT"}
)

// The tokens after which an operand starts: a slash there opens a regex literal and a
// `<` a JSX element. Matched against the whole last token, a word or one rune (R458).
const jsOperandStart = `[(,=:\[!&|?{;>]|return|typeof|instanceof|in|of|new|delete|void|throw|case|do|else|yield|await`

// jsRegexClass names a regex literal's character class, inside which `/` is content.
const jsRegexClass = `\[`

// CRC: crc-BracketLang.md | Seq: seq-index.md#2 | R454
//
// LangHTML reads a page, and the script and style inside it — the table a page's inline scripts
// are found with. Outside a script nothing JavaScript is live, so the apostrophe in "don't"
// opens no string and the `//` in a URL opens no comment. A stylesheet is restricted to its
// comments and strings: CSS braces would share a name with JavaScript's `{`, and JavaScript's
// `//` would then come alive in `url(//cdn/…)`.
var LangHTML = BracketLang{Comment: CommentStyle{"<!-- ", " -->", "comment"}, Brackets: []BracketGroup{
	{Open: []string{"<!--"}, Close: "-->", AllowedInner: []string{}, Kind: "comment"},
	{Open: []string{"<script"}, Close: "</script>"},
	{Open: []string{"<style"}, Close: "</style>", AllowedInner: []string{"/*", `"`, "'"}},
	{Open: []string{"//"}, Close: "\n", AllowedInner: []string{}, Kind: "comment", AllowedParent: htmlJS},
	{Open: []string{"/*"}, Close: "*/", AllowedInner: []string{}, Kind: "comment", AllowedParent: htmlJSOrStyle},
	{Open: []string{"${"}, Close: "}", AllowedParent: []string{"`"}},
	{Open: []string{"`"}, Close: "`", Escape: `\`, AllowedInner: []string{"${"}, AllowedParent: htmlJS, Kind: "string"},
	{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}, AllowedParent: htmlJSOrStyle, Kind: "string"},
	{Open: []string{"'"}, Close: "'", Escape: `\`, AllowedInner: []string{}, AllowedParent: htmlJSOrStyle, Kind: "string"},
	{Open: []string{"{"}, Close: "}", AllowedParent: htmlJS},
	{Open: []string{"("}, Close: ")", AllowedParent: htmlJS},
	{Open: []string{"["}, Close: "]", AllowedParent: htmlJS},
}}

// htmlJS are the groups JavaScript is live inside, in a page; htmlJSOrStyle adds the
// stylesheet, for the block comment and quoted strings CSS shares with it.
var (
	htmlJS        = []string{"<script", "{", "(", "[", "${"}
	htmlJSOrStyle = []string{"<script", "{", "(", "[", "${", "<style"}
)

// CRC: crc-BracketLang.md | R121, R71
//
// LangLua is the table with no prior art — microfts2 configures eight languages
// and Lua is not among them. It is also the one whose declaration keyword is a
// BRACKET: `function` opens a group closing with `end`, so no text pattern can see
// it, which is what the schema layer has to cope with.
//
// `do` is a SEPARATOR of the loop group, never an opener. That is what Separators
// are for, and it is how microfts2 shapes shell's `while`/`for`..`do`..`done`.
// Lua's standalone `do ... end` block is therefore not modelled: with `do` a
// separator, an inner `do ... end` would read as separator-then-close and end the
// enclosing group early, and making it an opener breaks the loops instead.
//
// Long strings and block comments come at every level (R361): `[==[` closes only on
// `]==]`, the named group `eq` carrying the level from opener to closer (R358).
//
// Order matters twice here: the block comment precedes `--` and the long string
// precedes `[`, because the first match wins; and `elseif` precedes `else` among the
// separators, since `else` is a prefix of it.
var LangLua = BracketLang{Comment: CommentStyle{"-- ", "\n", "comment"}, Brackets: []BracketGroup{
	{OpenRegex: `--\[(?P<eq>=*)\[`, CloseRegex: `\](?P<eq>=*)\]`, AllowedInner: []string{}, Kind: "comment"},
	{Open: []string{"--"}, Close: "\n", AllowedInner: []string{}, Kind: "comment"},
	{OpenRegex: `\[(?P<eq>=*)\[`, CloseRegex: `\](?P<eq>=*)\]`, AllowedInner: []string{}, Kind: "string"},
	{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"'"}, Close: "'", Escape: `\`, AllowedInner: []string{}, Kind: "string"},
	{Open: []string{"function", "for", "while"}, Separators: []string{"do"}, Close: "end"},
	{Open: []string{"if"}, Separators: []string{"elseif", "else", "then"}, Close: "end"},
	{Open: []string{"repeat"}, Close: "until"},
	{Open: []string{"("}, Close: ")"},
	{Open: []string{"{"}, Close: "}"},
	{Open: []string{"["}, Close: "]"},
}}

// CRC: crc-IndentLang.md | R169, R170, R171, R172, R173
//
// LangPython is the first IndentLang, and the only table modelling string PREFIXES.
//
// Only the f forms get groups, because only they change how the text parses: an
// f-string interpolates, so it is restricted with "{" as its one escape hatch —
// naming Python's OWN code brace, so the inside of {…} is full code mode and a dict
// display parses like any other. r, b and u need nothing: the prefix letter falls
// through as text and the quote that follows opens the ordinary group.
//
// Raw does not mean unescaped. `r"\""` compiles and `r"\"` does not, so a backslash
// escapes the closing quote even in a raw string — a lexical rule rather than a
// semantic one — and every string group carries the same Escape.
//
// All ten f spellings are listed rather than the six strictly necessary: rf" would
// parse without one, since r falls through and f" matches at the next byte, but the
// prefix would then straddle two nodes and a literal is one thing.
//
// Order: f groups first, longest quote form first, so f""" is matched before f".
// A plain """ never competes — at the f it cannot match at all.
var LangPython = IndentLang{
	BracketLang: BracketLang{Comment: CommentStyle{"# ", "\n", "comment"}, Brackets: []BracketGroup{
		{Open: []string{"#"}, Close: "\n", AllowedInner: []string{}, Kind: "comment"},

		{Open: []string{`f"""`, `F"""`, `fr"""`, `fR"""`, `Fr"""`, `FR"""`, `rf"""`, `rF"""`, `Rf"""`, `RF"""`},
			Close: `"""`, Escape: `\`, AllowedInner: []string{"{"}, Kind: "string"},
		{Open: []string{"f'''", "F'''", "fr'''", "fR'''", "Fr'''", "FR'''", "rf'''", "rF'''", "Rf'''", "RF'''"},
			Close: "'''", Escape: `\`, AllowedInner: []string{"{"}, Kind: "string"},
		{Open: []string{`f"`, `F"`, `fr"`, `fR"`, `Fr"`, `FR"`, `rf"`, `rF"`, `Rf"`, `RF"`},
			Close: `"`, Escape: `\`, AllowedInner: []string{"{"}, Kind: "string"},
		{Open: []string{"f'", "F'", "fr'", "fR'", "Fr'", "FR'", "rf'", "rF'", "Rf'", "RF'"},
			Close: "'", Escape: `\`, AllowedInner: []string{"{"}, Kind: "string"},

		{Open: []string{`"""`}, Close: `"""`, Escape: `\`, AllowedInner: []string{}, Kind: "string"},
		{Open: []string{"'''"}, Close: "'''", Escape: `\`, AllowedInner: []string{}, Kind: "string"},
		{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}, Kind: "string"},
		{Open: []string{"'"}, Close: "'", Escape: `\`, AllowedInner: []string{}, Kind: "string"},

		{Open: []string{"("}, Close: ")"},
		{Open: []string{"["}, Close: "]"},
		{Open: []string{"{"}, Close: "}"},
	}},

	// CPython expands a tab to the next multiple of eight.
	Tab: 8,

	// The Kind this table marks its comments with. sdom compares this against a
	// group's label and never learns what the word means.
	Transparent: "comment",

	Continuation: `\`,
}
