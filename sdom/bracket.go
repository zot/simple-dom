package sdom

import (
	"fmt"
	"regexp"
	"slices"
	"unicode/utf8"
)

// CRC: crc-BracketLang.md | R58, R59, R60, R62, R68, R70
//
// BracketLang is a language's whole bracket table, and nothing else. Supporting a
// new language means adding an entry, not writing code.
//
// There is no comment configuration. A line comment is a group closing on a
// newline; a block comment is a group closing on its terminator. Both are
// parse-restricted, which is what makes a comment non-nesting with a literal
// interior — a string is the same shape with different markers.
//
// There are no indent parameters and no flag enabling indentation. A language
// needing indent scope is described by a type that EMBEDS BracketLang, and the
// type is the flag, so a brace language carries no indent parameters at all
// rather than meaningless zeroed ones.
//
// Tables are Go values and no loader ships for a file format. The deciding reason
// is that nil and an empty slice are semantically distinct in both mode fields
// below — code mode versus pure raw mode — and that distinction is precisely what
// a document format loses, since an absent key and an empty list are the same
// thing to most readers of most formats.
type BracketLang struct {
	Brackets []BracketGroup

	// R406: the heredoc forms — a body announced on a line and following it. Not
	// groups: none of a form's fields mean anything to a group, nor a group's to it.
	Heredocs []Heredoc

	// R207: how this language WRITES a comment. Distinct from recognition: the
	// group's opener is "//" but a written comment wants "// ", and the closer is a
	// structural "\n". Kind is what the written comment must parse back as, and
	// equals the recognizing group's Kind — guarded by a test per shipped language,
	// never by a runtime check. An empty Prefix means nothing can be constructed.
	Comment CommentStyle
}

// CRC: crc-BracketLang.md | R207, R209
//
// CommentStyle is the construction template for a comment. sdom compares Kind and
// never reads it: the value is the language's, the way IndentLang.Transparent is.
type CommentStyle struct {
	Prefix, Suffix, Kind string
}

// CRC: crc-BracketLang.md | R406
//
// Heredoc is one heredoc form: an announcement, and the line that closes its body.
// OpenRegex is the announcement, anchored where the parse stands; CloseRegex is the
// closing line, matched whole from the head of a body line, and the capture groups it
// names must equal the same groups in the announcement — how the delimiter agrees
// across the two ends. BeforeOpen is against the one rune before an announcement, as a
// group's is. Kind is an uninterpreted label for a layer above, never read here.
type Heredoc struct {
	OpenRegex  string
	CloseRegex string
	BeforeOpen string
	Kind       string
}

// CRC: crc-BracketGroup.md | R61, R63, R64, R66, R67, R290, R291, R292, R309, R362, R461-R464
//
// BracketGroup is one set of matching markers: a code bracket, a string, or a
// comment. Separators are mid-group markers, such as "else" between "if" and
// "fi".
//
// Open lists literal openers; OpenRegex is a pattern opener instead, anchored where
// the parse stands, and the two are exclusive. Close is the ONE closer — a language
// whose brackets close on different words is several groups. CloseIsOpen makes the
// closer the text that opened this instance: for a pattern group that is the pattern's
// match here EQUAL to the opened text, so a greedy run match settles both edges of a run
// by itself. BeforeOpen, AfterOpen and BeforeClose are patterns with one role each — the
// first against the rune before an opener (the token before it, with BeforeOpenSkipsSpace),
// the second after an opener, the third against the rune before a closer, each satisfied at the edge of the input — which is how
// flanking becomes a table entry rather than a parser rule. RejectLongerCloses makes a
// pattern match longer than the opened text, inside a close-is-open group, an unbalanced
// closer that ends the group instead of content; shorter matches are content either way.
// Markers stay byte comparisons; only the patterns cost a regexp, compiled once when a
// parser is constructed.
//
// AllowedInner decides what is recognized inside the group: nil is code mode, where
// every group's openers are recognized; non-nil is parse-restricted, where only this
// group's Close, its Escape and the openers it lists are, and every other byte is
// literal — an empty (but non-nil) slice is pure raw mode. AllowedParent is the dual,
// and it is not optional: with a flat table, code mode recognizes every group's
// openers, so without it "${" fires at top level where it is really a "$" followed by
// a "{". nil is recognized in any context; non-nil, only while parsing inside one of
// the listed openers. A block comment nests only when its own opener appears in its
// AllowedInner. Nesting is not a field.
type BracketGroup struct {
	Open        []string
	OpenRegex   string
	Separators  []string
	Close       string
	CloseIsOpen bool

	// R358: a pattern closer, anchored where the parse stands and exclusive with Close
	// and CloseIsOpen. The capture groups it names must equal the same groups in the
	// text that opened this instance — how a raw string's delimiter or a long bracket's
	// level agrees across the two ends.
	CloseRegex string

	// R362: against the one rune before an opener, literal or pattern, wherever it is
	// matched — how an Emacs Lisp `?` opens only at the start of a token.
	BeforeOpen string

	// R458: BeforeOpen is tested against the last token before the opener, past any
	// whitespace, newlines included — a run of letters, digits, _ and $, or else one
	// rune — and must match it whole: how a JavaScript regex literal's slash is told from
	// division, and a JSX element's < from less-than, by the token before it, so return
	// counts and xreturn does not.
	BeforeOpenSkipsSpace bool

	AfterOpen   string
	BeforeClose string

	// R401: the opener and the closer match only at a line head — spaces or tabs alone
	// between the previous newline, or the start of input, and the marker — the test
	// LineHeadUnbound makes of an opener. A tilde fence: a run of tildes mid-line is prose
	// about fences, never one.
	LineHead bool

	Escape string

	// R309: inside a close-is-open pattern group, a match longer than the opened text
	// is rejected as content — an unbalanced closer that ends the group — rather than
	// literal, which is CommonMark's reading and the default.
	RejectLongerCloses bool

	// R346: an opener of this group whose closer is never found was text — the parse
	// rewinds to the byte after it and re-reads what it enclosed in the enclosing
	// mode. Without it the group closes at end of input (R75), which is what a code
	// bracket wants and a markdown asterisk does not.
	DemoteUnclosed bool

	// R347: the group also ends, unclosed and demoted, at a blank line — CommonMark's
	// inline rule, bounding the re-parse to a paragraph. Never for a fence, which
	// holds blank lines; needs DemoteUnclosed (R348).
	BlankLineBound bool

	// R353: an opener with only whitespace before it on its line — a fence — takes no
	// blank-line bound and demotes at end of input only; needs BlankLineBound.
	LineHeadUnbound bool

	// R480: a pattern; a blank-line-bound instance also ends, unclosed and demoted, at a
	// newline whose next line begins with a match — the block-boundary half of
	// CommonMark's inline rule, as BlankLineBound is the blank-line half. A fence, exempt
	// from the one by LineHeadUnbound, is exempt from the other (R482); needs
	// BlankLineBound (R481).
	BoundBefore string

	// R373: the group also ends, unclosed and demoted, at a newline — a regex literal,
	// which never crosses a line; needs DemoteUnclosed (R374).
	LineBound bool

	AllowedInner  []string
	AllowedParent []string

	// R461: a name the three lists and GroupFor can use beside the group's openers and
	// its pattern. Several groups may share one, and it names them all, in table order —
	// two element groups on one opener, or a group whose pattern is too long to repeat.
	Name string

	// R462: the pattern the group's content is read in, one anchored match at a time;
	// content is every byte the body takes as text. Where no closer, escape, separator,
	// inner opener or match stands, the group fails there. Before a required separator
	// only, when the group has one. Needs DemoteUnclosed (R465).
	AllowedContent string

	// R463: a marker the group must meet once, before its closer — a markup element's >,
	// between its head and its children. Before it the closer is not recognized, after
	// it the separator is not; it emits a separator node. A group that reaches its bound
	// or the end of input without meeting it fails. Needs DemoteUnclosed (R465).
	RequiredSeparator string

	// R464: AllowedInner after the required separator, with the same meaning: nil is
	// code mode, non-nil is parse-restricted with the groups it names as hatches.
	SeparatedInner []string

	// R168: an uninterpreted label for a layer above; NEVER read here. Indent scope
	// needs to know which groups are transparent to the level, and no property of a
	// group's shape answers that — a comment and a string are the same shape with
	// different markers. Storing and ignoring it is not a mode: the parsing rules
	// are identical whatever it says, and a language that labels nothing parses the
	// same. Nothing in this package may branch on it, or "there is no comment
	// configuration" stops being true.
	Kind string

	// R390: the parser that emits this group's nodes — empty for the bracket parser,
	// "indent" for the indent parser, any other value for an extension parser above
	// both — and every layer below the owner ignores the group. Only whether it is empty
	// is read here (R391); the value is for the owner, which finds its groups by it.
	Owner string
}

// CRC: crc-BracketGroup.md | R64, R67
// Restricted reports parse-restricted mode. nil means code mode; non-nil, even
// empty, means restricted — which is why this is a nil test and not a length one.
func (g *BracketGroup) Restricted() bool { return g.AllowedInner != nil }

// CRC: crc-BracketLang.md | R146, R295
// GroupFor resolves a marker's text back to the group that owns it, exported so a
// layer outside this package can read a group's Kind from a marker node it holds. A
// literal opener is found by lookup; a pattern group's marker is found by matching the
// text against the pattern in full, compiled here on demand — this is the consumer
// path, and the parser and context hold their patterns compiled once instead.
//
// It is given only the bytes, so where two groups open on the same bytes it answers the
// first by this lookup and cannot tell them apart: LangJavaScript's "[" is the code
// bracket here even for a regex's character class. BracketContext.GroupOf resolves a
// marker node with what encloses it, and is the one to ask for a node from a parse.
func (l *BracketLang) GroupFor(text string) *BracketGroup {
	if i := l.indexFor(text); i >= 0 {
		return &l.Brackets[i]
	}
	for i := range l.Brackets {
		g := &l.Brackets[i]
		if g.OpenRegex == "" {
			continue
		}
		if ok, _ := regexp.MatchString(`^(?:`+g.OpenRegex+`)$`, text); ok {
			return g
		}
	}
	return nil
}

// CRC: crc-BracketLang.md | R58, R295
// groupFor resolves a NAME back to the group it names, which is how AllowedInner and
// AllowedParent reach a group: a string one of its Open lists, or its OpenRegex.
func (l *BracketLang) groupFor(name string) *BracketGroup {
	if i := l.indexFor(name); i >= 0 {
		return &l.Brackets[i]
	}
	return nil
}

// CRC: crc-BracketLang.md | R295
// indexFor is groupFor by index, for the callers that hold a group's compiled patterns
// in a slice parallel to the table; -1 when nothing is named.
func (l *BracketLang) indexFor(name string) int {
	for i := range l.Brackets {
		if l.Brackets[i].named(name) {
			return i
		}
	}
	return -1
}

// CRC: crc-BracketGroup.md | R295
// CRC: crc-BracketGroup.md | R295, R461
// named reports whether name is one of this group's literal openers, its pattern, or
// its Name.
func (g *BracketGroup) named(name string) bool {
	return slices.Contains(g.Open, name) || (g.OpenRegex != "" && g.OpenRegex == name) ||
		(g.Name != "" && g.Name == name)
}

// CRC: crc-BracketLang.md | R461
// resolve turns a list of names into the groups they name, in the list's order and,
// for a name several groups share, in table order: the candidates a restricted body
// tries. ok is false when a name names no group.
func (l *BracketLang) resolve(names []string) (idx []int, ok bool) {
	ok = true
	for _, name := range names {
		found := false
		for i := range l.Brackets {
			if l.Brackets[i].named(name) {
				idx = append(idx, i)
				found = true
			}
		}
		ok = ok && found
	}
	return idx, ok
}

// label names a group in a construction error: its first opener, its pattern, or
// its index.
func (l *BracketLang) label(i int) string {
	g := &l.Brackets[i]
	switch {
	case g.Name != "":
		return fmt.Sprintf("group %d (%s)", i, g.Name)
	case len(g.Open) > 0:
		return fmt.Sprintf("group %d (%q)", i, g.Open[0])
	case g.OpenRegex != "":
		return fmt.Sprintf("group %d (/%s/)", i, g.OpenRegex)
	}
	return fmt.Sprintf("group %d", i)
}

// CRC: crc-BracketLang.md | R296
//
// patterns holds a table's compiled patterns, one slot per group and nil where a group
// has none, plus each pattern opener's literal prefix as a cheap gate before the regexp
// runs. A parser and its context each hold one.
type patterns struct {
	open, beforeOpen, after, before, close []*regexp.Regexp
	prefix, closePrefix                    []string

	// R461, R462, R464: each group's hatches before and after its separator, resolved
	// from the names once, and its AllowedContent, anchored.
	inner, sepInner [][]int
	content         []*regexp.Regexp
	boundBefore     []*regexp.Regexp // R480: anchored, nil for a group with none

	// R406: one slot per heredoc form. hdLine is the closing line's pattern, anchored
	// at the line's head and leftmost-longest, since a body's closer is a whole line.
	hdOpen, hdLine, hdBefore []*regexp.Regexp
	hdPrefix                 []string
}

// CRC: crc-BracketGroup.md | R358
// agree reports whether every capture group group i's CloseRegex names holds the same
// text in closed as in opened, the opened text matched against OpenRegex again rather
// than remembered. Patterns that name no groups always agree.
func (p *patterns) agree(i int, opened, closed string) bool {
	return agreeRe(p.open[i], p.close[i], opened, closed)
}

// CRC: crc-BracketGroup.md | R358, R409
// agreeRe reports whether every capture group cre names holds the same text in closed
// as ore's match of opened does — a group's closer against its opener, or a body's
// closing line against its announcement.
func agreeRe(ore, cre *regexp.Regexp, opened, closed string) bool {
	cm := cre.FindStringSubmatch(closed)
	if cm == nil {
		return false
	}
	var om []string
	for k, name := range cre.SubexpNames() {
		if name == "" {
			continue
		}
		if om == nil {
			if om = ore.FindStringSubmatch(opened); om == nil {
				return false
			}
		}
		if cm[k] != om[ore.SubexpIndex(name)] {
			return false
		}
	}
	return true
}

// names is the set of capture-group names re declares, empty for a nil pattern.
func names(re *regexp.Regexp) []string {
	var out []string
	if re != nil {
		for _, n := range re.SubexpNames() {
			if n != "" && !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	slices.Sort(out)
	return out
}

// CRC: crc-BracketLang.md | R354
// Check reports the construction error NewBracketParser would panic with, naming the
// group, or nil. It is for a table that is caller input — read from a consumer's
// configuration — whose errors belong to the caller rather than to a panic. An
// IndentLang answers it through its embedded BracketLang, adding no checks of its own.
func (l *BracketLang) Check() error {
	_, err := l.check()
	return err
}

// CRC: crc-BracketLang.md | R296, R362, R374, R415, R465
//
// check compiles the table's patterns and reports the construction errors: a pattern
// that does not compile, an OpenRegex beside a non-empty Open, CloseIsOpen beside a
// non-empty Close, a CloseRegex beside a Close or CloseIsOpen, or a CloseRegex naming
// other groups than the opener's. NewBracketParser panics on the error; a test over
// every shipped table keeps that panic from a consumer.
func (l *BracketLang) check() (*patterns, error) {
	n := len(l.Brackets)
	p := &patterns{
		open:        make([]*regexp.Regexp, n),
		beforeOpen:  make([]*regexp.Regexp, n),
		after:       make([]*regexp.Regexp, n),
		before:      make([]*regexp.Regexp, n),
		close:       make([]*regexp.Regexp, n),
		prefix:      make([]string, n),
		closePrefix: make([]string, n),
		inner:       make([][]int, n),
		sepInner:    make([][]int, n),
		content:     make([]*regexp.Regexp, n),
		boundBefore: make([]*regexp.Regexp, n),
	}
	for i := range l.Brackets {
		g := &l.Brackets[i]
		if g.OpenRegex != "" && len(g.Open) > 0 {
			return nil, fmt.Errorf("sdom: %s: Open and OpenRegex are exclusive", l.label(i))
		}
		if g.CloseIsOpen && g.Close != "" {
			return nil, fmt.Errorf("sdom: %s: CloseIsOpen contradicts Close %q", l.label(i), g.Close)
		}
		if g.BlankLineBound && !g.DemoteUnclosed { // R348
			return nil, fmt.Errorf("sdom: %s: BlankLineBound needs DemoteUnclosed", l.label(i))
		}
		if g.LineHeadUnbound && !g.BlankLineBound { // R348
			return nil, fmt.Errorf("sdom: %s: LineHeadUnbound needs BlankLineBound", l.label(i))
		}
		if g.BoundBefore != "" { // R481
			if !g.BlankLineBound {
				return nil, fmt.Errorf("sdom: %s: BoundBefore needs BlankLineBound", l.label(i))
			}
			re, err := l.anchored(i, "BoundBefore", g.BoundBefore)
			if err != nil {
				return nil, err
			}
			p.boundBefore[i] = re
		}
		if g.LineBound && !g.DemoteUnclosed { // R374
			return nil, fmt.Errorf("sdom: %s: LineBound needs DemoteUnclosed", l.label(i))
		}
		if g.BeforeOpenSkipsSpace && g.BeforeOpen == "" { // R374
			return nil, fmt.Errorf("sdom: %s: BeforeOpenSkipsSpace needs BeforeOpen", l.label(i))
		}
		if g.AllowedContent != "" && !g.DemoteUnclosed { // R465
			return nil, fmt.Errorf("sdom: %s: AllowedContent needs DemoteUnclosed", l.label(i))
		}
		if g.RequiredSeparator != "" && !g.DemoteUnclosed { // R465
			return nil, fmt.Errorf("sdom: %s: RequiredSeparator needs DemoteUnclosed", l.label(i))
		}
		if g.SeparatedInner != nil && g.RequiredSeparator == "" { // R465
			return nil, fmt.Errorf("sdom: %s: SeparatedInner needs RequiredSeparator", l.label(i))
		}
		// R295: an unknown name in AllowedInner is passed over, as it always was; in
		// SeparatedInner it is an error (R465).
		p.inner[i], _ = l.resolve(g.AllowedInner)
		var ok bool
		if p.sepInner[i], ok = l.resolve(g.SeparatedInner); !ok {
			return nil, fmt.Errorf("sdom: %s: SeparatedInner %q names a group no group carries", l.label(i), g.SeparatedInner)
		}
		if g.AllowedContent != "" {
			re, err := l.anchored(i, "AllowedContent", g.AllowedContent)
			if err != nil {
				return nil, err
			}
			p.content[i] = re
		}
		if g.OpenRegex != "" {
			re, err := l.anchored(i, "OpenRegex", g.OpenRegex)
			if err != nil {
				return nil, err
			}
			p.open[i] = re
			// The anchored form reports no literal prefix, so the gate is read
			// off the bare pattern, which compiles because the anchored one did.
			bare, _ := regexp.Compile(g.OpenRegex)
			p.prefix[i], _ = bare.LiteralPrefix()
		}
		if g.CloseRegex != "" { // R359
			if g.Close != "" || g.CloseIsOpen {
				return nil, fmt.Errorf("sdom: %s: CloseRegex is exclusive with Close and CloseIsOpen", l.label(i))
			}
			re, err := l.anchored(i, "CloseRegex", g.CloseRegex)
			if err != nil {
				return nil, err
			}
			if on, cn := names(p.open[i]), names(re); !slices.Equal(on, cn) {
				return nil, fmt.Errorf("sdom: %s: CloseRegex names groups %v, the opener %v", l.label(i), cn, on)
			}
			p.close[i] = re
			bare, _ := regexp.Compile(g.CloseRegex)
			p.closePrefix[i], _ = bare.LiteralPrefix()
		}
		if g.BeforeOpen != "" { // R362
			pat := g.BeforeOpen
			if g.BeforeOpenSkipsSpace {
				pat = `^(?:` + pat + `)`
			}
			re, err := l.anchoredEnd(i, "BeforeOpen", pat)
			if err != nil {
				return nil, err
			}
			p.beforeOpen[i] = re
		}
		if g.AfterOpen != "" {
			re, err := l.anchored(i, "AfterOpen", g.AfterOpen)
			if err != nil {
				return nil, err
			}
			p.after[i] = re
		}
		if g.BeforeClose != "" {
			re, err := l.anchoredEnd(i, "BeforeClose", g.BeforeClose)
			if err != nil {
				return nil, err
			}
			p.before[i] = re
		}
	}
	for i := range l.Heredocs {
		if err := l.checkHeredoc(i, p); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// CRC: crc-BracketLang.md | R415
// checkHeredoc compiles heredoc form i into p and reports its construction errors: an
// empty or uncompilable OpenRegex or CloseRegex, or a CloseRegex naming other groups
// than the announcement's — named for the form, as a group's errors are.
func (l *BracketLang) checkHeredoc(i int, p *patterns) error {
	h := &l.Heredocs[i]
	label := fmt.Sprintf("heredoc %d (/%s/)", i, h.OpenRegex)
	if h.OpenRegex == "" || h.CloseRegex == "" {
		return fmt.Errorf("sdom: %s: OpenRegex and CloseRegex are both required", label)
	}
	open, err := regexp.Compile(`^(?:` + h.OpenRegex + `)`)
	if err != nil {
		return fmt.Errorf("sdom: %s: OpenRegex: %w", label, err)
	}
	line, err := regexp.Compile(`^(?:` + h.CloseRegex + `)`)
	if err != nil {
		return fmt.Errorf("sdom: %s: CloseRegex: %w", label, err)
	}
	// Leftmost-longest, so a whole-line match is found whenever one exists, and the
	// line's end is tested where the line is read.
	line.Longest()
	if on, cn := names(open), names(line); !slices.Equal(on, cn) {
		return fmt.Errorf("sdom: %s: CloseRegex names groups %v, the announcement %v", label, cn, on)
	}
	var before *regexp.Regexp
	if h.BeforeOpen != "" {
		if before, err = regexp.Compile(`(?:` + h.BeforeOpen + `)$`); err != nil {
			return fmt.Errorf("sdom: %s: BeforeOpen: %w", label, err)
		}
	}
	bare, _ := regexp.Compile(h.OpenRegex)
	prefix, _ := bare.LiteralPrefix()
	p.hdOpen = append(p.hdOpen, open)
	p.hdLine = append(p.hdLine, line)
	p.hdBefore = append(p.hdBefore, before)
	p.hdPrefix = append(p.hdPrefix, prefix)
	return nil
}

// anchored compiles pat to match only where the parse stands — the form every table
// pattern takes — naming the group and the field it came from in the error.
func (l *BracketLang) anchored(i int, field, pat string) (*regexp.Regexp, error) {
	re, err := regexp.Compile(`^(?:` + pat + `)`)
	if err != nil {
		return nil, fmt.Errorf("sdom: %s: %s: %w", l.label(i), field, err)
	}
	return re, nil
}

// anchoredEnd compiles pat to match only at the END of the text handed to it — the form
// BeforeOpen and BeforeClose take, since they read the rune before a marker rather than
// the bytes after one — naming the group and the field it came from in the error.
func (l *BracketLang) anchoredEnd(i int, field, pat string) (*regexp.Regexp, error) {
	re, err := regexp.Compile(`(?:` + pat + `)$`)
	if err != nil {
		return nil, fmt.Errorf("sdom: %s: %s: %w", l.label(i), field, err)
	}
	return re, nil
}

// CRC: crc-BracketGroup.md | R309
// afterOK reports whether a group's AfterOpen holds at end, the position just past an
// opener — trivially when the group has none, and at end of input.
func afterOK(src string, end int, after *regexp.Regexp) bool {
	return after == nil || end >= len(src) || after.MatchString(src[end:])
}

// CRC: crc-BracketGroup.md | R309, R362
// beforeOK reports whether a group's BeforeOpen or BeforeClose holds against the one rune
// before pos — trivially when the group has none, and at the start of input. One rune is
// all a flanking rule needs, so this is a bounded check rather than a regexp over the
// prefix.
func beforeOK(src string, pos int, before *regexp.Regexp) bool {
	if before == nil || pos == 0 {
		return true
	}
	_, w := utf8.DecodeLastRuneInString(src[:pos])
	return before.MatchString(src[pos-w : pos])
}

// CRC: crc-BracketGroup.md | R66
// parentAllowed reports whether g may be recognized while enclosing is open.
// enclosing is nil at top level.
func (g *BracketGroup) parentAllowed(enclosing *BracketGroup) bool {
	if g.AllowedParent == nil {
		return true
	}
	if enclosing == nil {
		return false
	}
	for _, want := range g.AllowedParent {
		if enclosing.named(want) {
			return true
		}
	}
	return false
}

// CRC: crc-BracketGroup.md | R71
//
// matchAt reports whether marker occurs at pos, honouring word boundaries so that
// "do" does not fire inside "download" nor "fi" inside "file".
//
// Each edge is tested only when that edge of the marker is itself a word
// character: "end" is checked on both sides, "{" on neither, and "${" only on its
// trailing edge.
func matchAt(src string, pos int, marker string) bool {
	end := pos + len(marker)
	if marker == "" || end > len(src) || src[pos:end] != marker {
		return false
	}
	return boundaryOK(src, pos, end)
}

// CRC: crc-BracketGroup.md | R71, R292
// boundaryOK is the word-boundary rule over the bytes src[pos:end], whether a literal
// marker or a pattern's match put them there.
func boundaryOK(src string, pos, end int) bool {
	if isWordChar(src[pos]) && pos > 0 && isWordChar(src[pos-1]) {
		return false
	}
	if isWordChar(src[end-1]) && end < len(src) && isWordChar(src[end]) {
		return false
	}
	return true
}

// matchAny returns the first of markers occurring at pos, or "" when none does.
// The empty string is a safe "no match" answer because matchAt never matches an
// empty marker.
func matchAny(src string, pos int, markers []string) string {
	for _, m := range markers {
		if matchAt(src, pos, m) {
			return m
		}
	}
	return ""
}

func isWordChar(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}
