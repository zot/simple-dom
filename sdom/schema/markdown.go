package schema

import (
	"regexp"
	"strings"

	"github.com/zot/simple-dom/sdom"
)

// codeRun and emphasis are pattern groups' patterns, and so their NAMES: a pattern
// group is named by its OpenRegex, which is how the escape hatches in the table below
// reach them (R295). tildeFence is named by nothing, but stands beside them.
const (
	codeRun    = "`+"
	tildeFence = `~{3,}`
	emphasis   = `\*+`
)

// The two markers a line head holds, as patterns: headingRe and listRe read them where
// the wrapper stands, and blockHead is the bound the inline groups end at (R483), so the
// heads that are read and the heads that bound cannot drift apart.
const (
	headingMark = `#{1,6} `
	listMark    = `- `
	blockHead   = `[ \t]*(?:` + listMark + `|` + headingMark + `)`
)

// markdownOwner is the Owner of the groups MarkdownParser emits itself (R390).
const markdownOwner = "markdown"

// CRC: crc-MarkdownParser.md | R226, R402, R404, R483, R484, R485
//
// LangMarkdown is the markdown BASE: the subset mini-spec's own documents use, and
// only the structure a reader binds. The trajectory file schemas embed it; nothing
// parses a file with it alone. Depth is a list item's indentation, so it is an
// IndentLang.
//
// The fence and the code span are ONE group: a pattern opener of one or more
// backticks, closing on the pattern's match here EQUAL to its own text — CommonMark's
// rule that a run of N is closed only by a run of exactly N, for any N, in one entry,
// since a greedy run match settles both edges by itself. A longer run inside is a
// rejected closer rather than content, so a reader can name it. Two literal groups,
// for three backticks and one, read a two-run as an empty span and flipped every later
// backtick in the file from open to close (measured 2026-09-05: 41 of 58 done entries
// lost with nothing unread). Links are NOT groups — `[` opens no group — because a
// line-head marker may share no first byte with an opener (R405), and neither fence's
// pattern matches at any of them. One code kind, so a consumer that skips code skips one
// label.
//
// A tilde fence is a group of its own (R404): tildes make no span, so a run mid-line is
// prose about fences, and LineHead keeps both its markers at a line head. Otherwise it is
// the backtick group's shape. It is matched BEFORE strike, whose `~~` opened on a fence's
// first two tildes: a `~~~` fence hid its body by that accident and lost it at the first
// blank line inside, and a `~~~~` fence hid nothing (measured 2026-12-04).
//
// Emphasis and strike are RESTRICTED with escape hatches — the template-literal shape
// — and not code-mode groups, because a symmetric marker in code mode reopens rather
// than closes: the parser tries openers before the enclosing closer there, and a
// second `**` would nest forever and swallow the file. A restricted group checks its
// closer first and its hatches next, so a run of another length nests instead. Emphasis
// is a run of asterisks opening only before non-whitespace and closing only after it,
// and it names ITSELF and code spans, so a bold title with bold inside reads whole;
// strike admits emphasis and code spans, which is what `~~**Item 1 — …**~~` and
// `**LANDED (`abc`)**` need and nothing more.
var LangMarkdown = sdom.IndentLang{
	BracketLang: sdom.BracketLang{Brackets: []sdom.BracketGroup{
		// R403: all four demote an opener never closed and end at a blank line; the two
		// fence groups exempt an opener at a line head, a fence, which holds blank lines
		// and is demoted at end of input or ended by a longer run.
		// R483: the three inline groups also end at a list item or a heading, CommonMark's
		// rule that inline content never crosses a block boundary; a fence holds both (R482),
		// and the tilde group is only ever a fence. A wrapped line begins with neither
		// marker and bounds nothing (R484).
		{OpenRegex: codeRun, CloseIsOpen: true, RejectLongerCloses: true, DemoteUnclosed: true, BlankLineBound: true, BoundBefore: blockHead, LineHeadUnbound: true, AllowedInner: []string{}, Kind: "code"},
		{OpenRegex: tildeFence, CloseIsOpen: true, RejectLongerCloses: true, DemoteUnclosed: true, BlankLineBound: true, LineHeadUnbound: true, LineHead: true, AllowedInner: []string{}, Kind: "code"},
		{OpenRegex: emphasis, CloseIsOpen: true, AfterOpen: `\S`, BeforeClose: `\S`, DemoteUnclosed: true, BlankLineBound: true, BoundBefore: blockHead, AllowedInner: []string{emphasis, codeRun}},
		{Open: []string{"~~"}, Close: "~~", DemoteUnclosed: true, BlankLineBound: true, BoundBefore: blockHead, AllowedInner: []string{emphasis, codeRun}},
		// R402: the indented code region. MarkdownParser emits it whole, so the bracket
		// parser never matches it (R391) and the context still pairs it (R392). Its closer
		// is the region's last newline, or zero-width at end of input, a pattern safe only
		// because it is never matched.
		{OpenRegex: ` {4}|\t`, CloseRegex: `\n?`, AllowedInner: []string{}, Kind: "code", Owner: markdownOwner},
	}},
	Tab: 4,
}

// CRC: crc-MarkdownParser.md | R230, R234, R235
//
// Heading, ListItem and Checkbox are line-head markers, like Indent: each holds only
// the bytes it matched. Extents are a consumer's derivation from the array.
type Heading struct{ sdom.Text }

// ListItem holds the `- ` that opens an item.
type ListItem struct{ sdom.Text }

// Checkbox holds `[ ]` or `[x]`, recognized only immediately after a ListItem.
type Checkbox struct{ sdom.Text }

// CRC: crc-MarkdownParser.md | R230
// Checked derives from the bytes: the interior is `x`. Nothing is stored.
func (c *Checkbox) Checked() bool {
	s, _ := c.Render()
	return s == "[x]"
}

// CRC: crc-MarkdownParser.md | R230
// SetChecked writes the interior through; setting what is already there changes nothing.
func (c *Checkbox) SetChecked(on bool) {
	if c.Checked() == on {
		return
	}
	if on {
		c.SetText("[x]")
	} else {
		c.SetText("[ ]")
	}
}

// CRC: crc-MarkdownParser.md | R230
// Level is derived from the bytes: the count of `#`.
func (h *Heading) Level() int {
	s, _ := h.Render()
	return strings.IndexByte(s, ' ')
}

// CRC: crc-Node.md | R10, R13, R235
func (h *Heading) Equals(o sdom.Node) bool {
	x, ok := o.(*Heading)
	return ok && h.Text.Equals(&x.Text)
}

// CRC: crc-Node.md | R10, R13, R235
func (l *ListItem) Equals(o sdom.Node) bool {
	x, ok := o.(*ListItem)
	return ok && l.Text.Equals(&x.Text)
}

// CRC: crc-Node.md | R10, R13, R235
func (c *Checkbox) Equals(o sdom.Node) bool {
	x, ok := o.(*Checkbox)
	return ok && c.Text.Equals(&x.Text)
}

var (
	headingRe  = regexp.MustCompile(`^` + headingMark)
	listRe     = regexp.MustCompile(`^` + listMark)
	checkboxRe = regexp.MustCompile(`^\[[ x]\]`)
)

// CRC: crc-MarkdownParser.md | R394
//
// MarkdownParser is one pass over markdown: it holds an IndentParser the way that one
// holds a BracketParser, delegates first, and emits a line-head marker where the
// delegate emitted nothing. No post-pass and no Replace.
type MarkdownParser struct {
	indent *sdom.IndentParser
	region *sdom.BracketGroup // the indented code group, found in the table by its Owner
}

// CRC: crc-MarkdownParser.md | R394, R402
func NewMarkdownParser() *MarkdownParser {
	p := &MarkdownParser{indent: sdom.NewIndentParser(&LangMarkdown)}
	for i := range LangMarkdown.Brackets {
		if LangMarkdown.Brackets[i].Owner == markdownOwner {
			p.region = &LangMarkdown.Brackets[i]
		}
	}
	return p
}

// CRC: crc-MarkdownParser.md | R394
// Indent returns the delegate, whose contexts a consumer reads.
func (p *MarkdownParser) Indent() *sdom.IndentParser { return p.indent }

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1 | R394, R395, R230, R405, R232, R400
//
// Parse takes an indented code region where one starts, before the delegate, which would
// read its indentation as list depth (R400). Otherwise it delegates, and checks for a
// line-head marker only when the delegate did nothing. Checking AFTER delegating is sound
// because `#`, `-` and `[` open no group (R405); and inside a fence or code span this
// parser is never offered a position at all, since the bracket parser takes the loop
// (R232).
func (p *MarkdownParser) Parse(st *sdom.ParserState) {
	if m := p.regionAt(st); m != "" {
		emitRegion(st, m)
		return
	}
	pos, n := st.Pos(), st.NodeCount()
	p.indent.Parse(st)
	if st.Pos() != pos || st.NodeCount() != n {
		return
	}
	m, kind := p.head(st)
	if m == "" {
		return
	}
	text := *sdom.NewText(m, st.At(st.Pos(), len(m)))
	switch kind {
	case "heading":
		st.Emit(&Heading{text})
	case "list":
		st.Emit(&ListItem{text})
	case "checkbox":
		st.Emit(&Checkbox{text})
	}
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.3 | R395, R230
//
// head reports the line-head marker at the position, if any: the bytes it matched and
// the kind NodeType answers with. Line-headness is read from Last() — which is what
// the live text run exists for.
func (p *MarkdownParser) head(st *sdom.ParserState) (marker, kind string) {
	rest := st.Src()[st.Pos():]
	if _, afterItem := st.Last().(*ListItem); afterItem {
		if m := checkboxRe.FindString(rest); m != "" {
			return m, "checkbox"
		}
		return "", ""
	}
	if !lineHead(st.Last()) {
		return "", ""
	}
	if m := headingRe.FindString(rest); m != "" {
		return m, "heading"
	}
	if m := listRe.FindString(rest); m != "" {
		return m, "list"
	}
	return "", ""
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.3.1 | R395
//
// lineHead reports whether the node just emitted leaves the position at the head of a
// line: an Indent; a Text ending in a newline followed only by spaces or tabs — an
// indented line at an UNCHANGED level keeps its leading spaces in the run; or a Closer
// ending in a newline, which is how an indented code region ends.
func lineHead(last sdom.Node) bool {
	switch last := last.(type) {
	case *sdom.Indent:
		return true
	case *sdom.Text:
		s, _ := last.Render()
		return strings.HasSuffix(strings.TrimRight(s, " \t"), "\n")
	case *sdom.Closer:
		s, _ := last.Render()
		return strings.HasSuffix(s, "\n")
	}
	return false
}

// regionRe matches an indented code region from its first line: lines indented by four
// spaces or a tab, each holding something besides whitespace, with blank lines between
// them only where another indented line follows. A line's newline is optional only at
// end of input.
var regionRe = regexp.MustCompile(`^(?: {4}|\t)[ \t]*\S[^\n]*(?:\n|$)(?:(?:[ \t]*\n)*(?: {4}|\t)[ \t]*\S[^\n]*(?:\n|$))*`)

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#2.1 | R397
//
// regionStarts reports whether pos may start an indented code region: it begins a line,
// the line before is blank or there is none, and the last non-blank line before is
// neither a `- ` item nor indented. That last test is read from the text because the
// indent parser's level is 0 inside a top-level list as well as outside one.
func regionStarts(src string, pos int) bool {
	if pos >= len(src) || (src[pos] != ' ' && src[pos] != '\t') {
		return false
	}
	if pos == 0 {
		return true
	}
	if src[pos-1] != '\n' {
		return false
	}
	// Walk back a line at a time, over the blank line before and any blank lines before
	// it, so the cost is the blank run rather than the document.
	end := pos - 1
	start := strings.LastIndexByte(src[:end], '\n') + 1
	if strings.TrimSpace(src[start:end]) != "" {
		return false
	}
	for start > 0 {
		end = start - 1
		start = strings.LastIndexByte(src[:end], '\n') + 1
		if l := src[start:end]; strings.TrimSpace(l) != "" {
			return l[0] != ' ' && l[0] != '\t' && !strings.HasPrefix(l, "- ")
		}
	}
	return true
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#2.2 | R397, R398, R400
//
// regionAt reports the indented code region starting here, or "". It waits for the
// indent parser's root, which seeds that parser's levels, so a region at the start of
// the document is taken at the second offer of byte 0.
func (p *MarkdownParser) regionAt(st *sdom.ParserState) string {
	if p.region == nil || st.NodeCount() == 0 || !regionStarts(st.Src(), st.Pos()) {
		return ""
	}
	return regionRe.FindString(st.Src()[st.Pos():])
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#2.3 | R399
//
// emitRegion emits region m whole: an Opener holding its first line's indentation, one
// Text holding the rest, and a Closer holding its last newline, zero-width when the
// document ends without one. No parser is offered a position inside it.
func emitRegion(st *sdom.ParserState, m string) {
	pos := st.Pos()
	ind := 4
	if m[0] == '\t' {
		ind = 1
	}
	closer := ""
	if strings.HasSuffix(m, "\n") {
		closer = "\n"
	}
	body := m[ind : len(m)-len(closer)]
	st.Emit(sdom.NewOpener(m[:ind], st.At(pos, ind)))
	st.Emit(sdom.NewText(body, st.At(pos+ind, len(body))))
	st.Emit(sdom.NewCloser(closer, st.At(pos+len(m)-len(closer), len(closer))))
}

// CRC: crc-MarkdownParser.md | R396
// NodeType answers the region's kind where one starts, answers for the three line-head
// kinds, and otherwise delegates.
func (p *MarkdownParser) NodeType(st *sdom.ParserState) (string, bool) {
	if p.regionAt(st) != "" {
		return p.region.Kind, true
	}
	if k, ok := p.indent.NodeType(st); ok {
		return k, true
	}
	m, kind := p.head(st)
	return kind, m != ""
}

// CRC: crc-MarkdownParser.md | R396
func (p *MarkdownParser) Done(d *sdom.Doc) { p.indent.Done(d) }
