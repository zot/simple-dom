package sdom

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// CRC: crc-BracketParser.md | Seq: seq-parse.md, seq-collaborate.md | R57, R72, R73, R74, R75, R76, R77, R165, R166, R416, R422
//
// BracketParser is the table-driven parser, as a Parser.
//
// The language, the context and the stack are ITS OWN rather than the walk's: the
// walk holds no language, and each parser owns the context it fills. The source and
// the position belong to ParserState, which it is handed.
//
// The nesting lives on the CALL STACK — parseBody recurses — and is simply absent
// from the data afterwards, which is what makes the emitted array flat without
// anything having to flatten it.
//
// R418, R422: it records NO links while it parses. Every bracket link is derivable from
// the finished array, so the context derives them once, on demand, and the parse stays
// a parse. Recording them here would be a second copy of a fact the array already
// carries — and a second copy is a thing that can disagree. The stack, the heredoc
// queue and the two memories of failure only steer the parse, and nothing reads them after.
type BracketParser struct {
	lang *BracketLang
	pats *patterns
	ctx  *BracketContext

	// R356: the groups open around the parse, innermost last, pushed and popped by
	// open. Scratch rather than a record — empty whenever a parse is not inside one.
	stack []frame

	// R408, R422: the announced bodies, oldest first; queue[qhead:] are waiting. A
	// head and not a shrinking slice, so a demotion can put back a body it opened.
	queue []waiting
	qhead int

	// R412: each failed body's form and delimiter, with the position its scan started.
	failed map[string]int

	// R455: the restricted openers whose bodies ran to their own bound without ending,
	// for this parse only; Done drops it. forget turns it off, for the tests that
	// compare a parse with it against one without.
	unclosed map[unclosedKey]bool
	forget   bool
}

// unclosedKey names a restricted opener that demoted: its group, its position, and the
// bound its body ran to.
type unclosedKey struct {
	g     *BracketGroup
	pos   int
	bound boundKind
}

// frame is one open group, the text that opened it, which a CloseIsOpen closer must
// equal, and where its opener stands: the node count and the byte, which a demotion
// rewinds to. The count lives here rather than in open's locals because a heredoc body
// that gives itself back retexts an announcement standing before this opener, and that
// shifts the opener down the array (giveBack).
type frame struct {
	g      *BracketGroup
	opened string
	count  int
	pos    int

	// R463: the group's required separator has been met, so its closer is live and its
	// hatches are SeparatedInner's.
	sep bool
}

// CRC: crc-BracketParser.md | R463
// closerLive reports whether the frame's closer can end it here: always, unless its
// group requires a separator not yet met.
func (f frame) closerLive() bool { return f.g.RequiredSeparator == "" || f.sep }

// CRC: crc-BracketParser.md | R356, R464
// restricted reports whether the frame's body is parse-restricted in its present
// phase: AllowedInner's mode before a separator, SeparatedInner's after it.
func (f frame) restricted() bool {
	if f.sep {
		return f.g.SeparatedInner != nil
	}
	return f.g.Restricted()
}

// CRC: crc-BracketParser.md | R296
// NewBracketParser returns a parser for lang, with the context it will fill. It
// compiles the table's patterns once, and a table that cannot be constructed panics
// here naming the group. A table that is caller input is checked with Check first.
func NewBracketParser(lang *BracketLang) *BracketParser {
	pats, err := lang.check()
	if err != nil {
		panic(err)
	}
	return &BracketParser{lang: lang, pats: pats, ctx: newBracketContext(lang, pats)}
}

// Context returns the pairing links this parser recorded. Concrete, so no caller
// asserts anything.
func (bp *BracketParser) Context() *BracketContext { return bp.ctx }

// CRC: crc-BracketParser.md | Seq: seq-collaborate.md#2 | R165
//
// Parse recognizes one thing at the head of the input. On an opener it TAKES THE
// LOOP, recursing until the matching closer — which is what makes a restricted
// group's exclusivity structural rather than a flag, and what leaves a parser
// registered only in the outermost loop with no position offered inside a group.
func (bp *BracketParser) Parse(st *ParserState) {
	bp.bind(st)
	if bp.heredoc(st) {
		return
	}
	at := site{code: true}
	if k, g, m := bp.candidate(st, at, -1); g != nil {
		bp.open(st, at, k, g, m)
		bp.bodyAfterCloser(st)
		return
	}
	if m := bp.matchAnyClose(st); m != "" {
		st.Emit(NewCloser(m, st.At(st.Pos(), len(m))))
		bp.bodyAfterCloser(st)
	}
}

// CRC: crc-BracketParser.md | R160, R414
// NodeType reports the kind of the node Parse would emit here, without emitting it: a
// body's opener carries its form's Kind, and an announcement, like a closer, none.
func (bp *BracketParser) NodeType(st *ParserState) (string, bool) {
	bp.bind(st)
	if bp.waits() && st.Src()[st.Pos()] == '\n' {
		return bp.lang.Heredocs[bp.queue[bp.qhead].form].Kind, true
	}
	if _, m := bp.matchAnnouncement(st.Src(), st.Pos()); m != "" {
		return "", true
	}
	if _, g, _ := bp.candidate(st, site{code: true}, -1); g != nil {
		return g.Kind, true
	}
	if m := bp.matchAnyClose(st); m != "" {
		return "", true
	}
	return "", false
}

// CRC: crc-BracketParser.md | Seq: seq-stamp.md | R157, R455
// Done binds the context to the finished document and stamps it, so the first read
// of a freshly parsed document rebuilds nothing. It drops the memory of demoted
// openers, whose positions describe this source and no other.
func (bp *BracketParser) Done(d *Doc) {
	bp.ctx.attach(d)
	bp.unclosed = nil
}

// bind points the context at this pass's origin. Assigning the same pointer on
// every call is free and idempotent; a parser instance belongs to one parse, as the
// unexported walk it replaced always did.
func (bp *BracketParser) bind(st *ParserState) { bp.ctx.origin = st.origin }

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1, seq-parse.md#1.3.4 | R64, R294, R346, R462, R463, R464
// parseBody parses until g's closer is found, or to end of input. opened is the text
// that opened g, carried down so a CloseIsOpen group closes on exactly those bytes. It
// reports whether the group ENDED — by its closer or a rejected run — rather than
// running out of input, meeting its bound, or failing.
//
// A group with a required separator is read in two phases: its head, where the closer
// is not live and the separator ends the phase, then its children, in SeparatedInner's
// mode with the closer live. AllowedContent governs the head, or the whole body of a
// group without a separator.
func (bp *BracketParser) parseBody(st *ParserState, g *BracketGroup, opened string, bound boundKind) bool {
	i := bp.index(g)
	before := bp.pats.boundBefore[i]
	if g.RequiredSeparator == "" {
		ph := phase{bp.pats.inner[i], g.Restricted(), bp.pats.content[i], "", before}
		return bp.parsePhase(st, g, opened, bound, ph) == ended
	}
	head := phase{bp.pats.inner[i], g.Restricted(), bp.pats.content[i], g.RequiredSeparator, before}
	if bp.parsePhase(st, g, opened, bound, head) != separated {
		return false
	}
	bp.stack[len(bp.stack)-1].sep = true
	children := phase{bp.pats.sepInner[i], g.SeparatedInner != nil, nil, "", before}
	return bp.parsePhase(st, g, opened, bound, children) == ended
}

// phase is how a stretch of a body is read: the hatches and whether they restrict it,
// the pattern its content must match (nil for any), the separator that ends it (empty
// for a stretch that ends on the closer), and the group's BoundBefore (nil for none).
type phase struct {
	inner      []int
	restricted bool
	content    *regexp.Regexp
	sep        string
	before     *regexp.Regexp
}

// outcome is how a phase of a body stopped.
type outcome uint8

const (
	unended   outcome = iota // end of input, its bound, an enclosing closer, or refused content
	ended                    // its closer, or a rejected run
	separated                // its required separator
)

// parsePhase reads one phase in its mode.
func (bp *BracketParser) parsePhase(st *ParserState, g *BracketGroup, opened string, bound boundKind, ph phase) outcome {
	if ph.restricted {
		return bp.parseRestricted(st, g, opened, bound, ph)
	}
	return bp.parseCode(st, g, opened, bound, ph)
}

// CRC: crc-BracketParser.md | R462, R463
// separate emits the required separator when it stands here, and reports whether it did.
func separate(st *ParserState, sep string) bool {
	if !matchAt(st.Src(), st.Pos(), sep) {
		return false
	}
	st.Emit(NewSeparator(sep, st.At(st.Pos(), len(sep))))
	return true
}

// CRC: crc-BracketParser.md | R462
// content takes the bytes at pos as text: one byte when content is free, else one
// non-empty match of the pattern. It reports false, taking nothing, when the pattern
// refuses them — and the group fails there.
func content(st *ParserState, re *regexp.Regexp) bool {
	if re == nil {
		st.Advance(1)
		return true
	}
	loc := re.FindStringIndex(st.Src()[st.Pos():])
	if loc == nil || loc[1] == 0 {
		return false
	}
	st.Advance(loc[1])
	return true
}

// boundKind is where an instance of a group ends unclosed, short of end of input.
type boundKind uint8

const (
	unbounded boundKind = iota
	atBlankLine
	atNewline
)

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.1 | R347, R353, R373
// bounded decides once, at the opener, where this instance of g ends unclosed: at a
// newline for a LineBound group; at a blank line for a BlankLineBound group, unless
// LineHeadUnbound and the opener has only spaces or tabs before it on its line — a fence.
func bounded(src string, pos int, g *BracketGroup) boundKind {
	if g.LineBound {
		return atNewline
	}
	if !g.BlankLineBound {
		return unbounded
	}
	if !g.LineHeadUnbound {
		return atBlankLine
	}
	if !atLineHead(src, pos) {
		return atBlankLine
	}
	return unbounded
}

// CRC: crc-BracketParser.md | R353, R401
// atLineHead reports whether only spaces or tabs lie between the previous newline, or
// the start of input, and pos — where a fence stands. Bounded by the line before pos.
func atLineHead(src string, pos int) bool {
	return strings.TrimLeft(src[strings.LastIndexByte(src[:pos], '\n')+1:pos], " \t") == ""
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.1 | R347, R373, R480, R482
// atBound reports whether a bounded group ends unclosed here: at a newline for a
// line-bound group; for a blank-line-bound one at a blank line — a newline followed by a
// line of only spaces or tabs — or at a newline whose next line begins with a match of
// before, the group's BoundBefore. A fence is unbounded and meets neither.
func atBound(st *ParserState, bound boundKind, before *regexp.Regexp) bool {
	src, pos := st.Src(), st.Pos()
	switch bound {
	case atNewline:
		return pos < len(src) && src[pos] == '\n'
	case atBlankLine:
		return blankLineAt(src, pos) || lineBeginsAt(src, pos, before)
	}
	return false
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.1 | R480
// lineBeginsAt reports whether pos is at a newline whose next line begins with a match
// of before; never, for a group with no BoundBefore.
func lineBeginsAt(src string, pos int, before *regexp.Regexp) bool {
	return before != nil && pos < len(src) && src[pos] == '\n' && before.MatchString(src[pos+1:])
}

// blankLineAt reports whether pos is at a newline followed by a blank line.
func blankLineAt(src string, pos int) bool {
	if pos >= len(src) || src[pos] != '\n' {
		return false
	}
	i := pos + 1
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return i >= len(src) || src[i] == '\n'
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.3 | R72, R73, R74, R75
//
// parseCode parses in code mode: openers of any group allowed here, then the open
// group's closers, then its separators, then the any-close fallback, then text.
func (bp *BracketParser) parseCode(st *ParserState, enclosing *BracketGroup, opened string, bound boundKind, ph phase) outcome {
	at := site{enclosing: enclosing, code: true}
	for st.Pos() < len(st.Src()) && !atBound(st, bound, ph.before) {
		// R291: a group closed by its own text checks its closer before any opener,
		// or the marker would reopen rather than close; and a run of its pattern
		// that is not the opener's text is content, whole, or a rejected closer (R309).
		if enclosing != nil && enclosing.CloseIsOpen && ph.sep == "" {
			if bp.closeGroup(st, enclosing, opened) {
				return ended
			}
			handled, closed := bp.otherRun(st, enclosing, opened)
			if closed {
				return ended
			}
			if handled {
				continue
			}
		}
		// R407, R408: heredocs come before any group's opener, at any depth.
		if bp.heredoc(st) {
			continue
		}
		if k, g, m := bp.candidate(st, at, -1); g != nil {
			bp.open(st, at, k, g, m)
			bp.bodyAfterCloser(st)
			continue
		}
		if enclosing != nil {
			if ph.sep != "" {
				if separate(st, ph.sep) {
					return separated
				}
			} else if bp.closeGroup(st, enclosing, opened) {
				return ended
			}
			if m := matchAny(st.Src(), st.Pos(), enclosing.Separators); m != "" {
				st.Emit(NewSeparator(m, st.At(st.Pos(), len(m))))
				continue
			}
			// R356: an enclosing group's closer ends this one, unclosed, without
			// consuming — the frame it belongs to meets the same position next.
			if bp.enclosingCloses(st) {
				return unended
			}
		}
		// The any-close fallback: a stray closer lands as a bracket rather than
		// derailing the parse.
		if m := bp.matchAnyClose(st); m != "" {
			st.Emit(NewCloser(m, st.At(st.Pos(), len(m))))
			bp.bodyAfterCloser(st)
			continue
		}
		// Nothing matched here, so this byte is text. Advancing is what guarantees the
		// parse always consumes at least one byte — or the group fails here (R462).
		if !content(st, ph.content) {
			return unended
		}
	}
	// A group left open at end of input closes there (R75) unless it demotes, which
	// is open's decision; the live run already holds every byte, so nothing drops.
	return unended
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#2 | R294
//
// parseRestricted parses inside a string or a comment: only this group's closer, its
// Escape, and the openers of the groups AllowedInner names are recognized. Every
// other byte is literal — comments inside strings are not comments, and brackets
// inside comments are not brackets.
func (bp *BracketParser) parseRestricted(st *ParserState, g *BracketGroup, opened string, bound boundKind, ph phase) outcome {
	at := site{inner: ph.inner}
	for st.Pos() < len(st.Src()) && !atBound(st, bound, ph.before) {
		if ph.sep != "" {
			if separate(st, ph.sep) {
				return separated
			}
		} else if bp.closeGroup(st, g, opened) {
			return ended
		}
		if g.Escape != "" && strings.HasPrefix(st.Src()[st.Pos():], g.Escape) {
			st.Advance(len(g.Escape))
			if st.Pos() < len(st.Src()) {
				st.Advance(1) // the escaped byte is literal, whatever it is
			}
			continue
		}
		// The hatches before the run rule, so an inner run of another length can open
		// a nested group — emphasis inside emphasis — rather than be taken as content.
		if k, inner, m := bp.candidate(st, at, -1); inner != nil {
			bp.open(st, at, k, inner, m)
			continue
		}
		if ph.sep == "" {
			handled, closed := bp.otherRun(st, g, opened)
			if closed {
				return ended
			}
			if handled {
				continue
			}
		}
		if !content(st, ph.content) {
			return unended
		}
	}
	return unended
}

// CRC: crc-BracketParser.md | Seq: seq-pair.md#1.1, seq-parse.md#3.4.2, seq-parse.md#3.4.2a, seq-parse.md#3.4.4, seq-parse.md#4.7 | R81, R346, R349, R407, R455, R466
//
// open tries the candidates at an opener in turn (R466), starting with g, which matched
// as the k-th candidate at this site, and stops at the first that ends or does not
// demote. When every candidate fails the opener was text: the marker the FIRST candidate
// matched is taken as text where it stands, its demotion recorded, and the enclosing loop
// re-reads everything the groups had enclosed in its own mode — so a table whose
// candidates all fail parses as though only the first had been tried. The indent parser
// and the markdown wrapper were never offered a position inside a group, so nothing
// above this parser has state to rewind.
func (bp *BracketParser) open(st *ParserState, at site, k int, g *BracketGroup, marker string) {
	pos, recorded := st.Pos(), len(bp.ctx.demoted)
	head, tail := bp.qhead, len(bp.queue)
	first := marker
	for g != nil {
		if bp.try(st, g, marker, recorded, head, tail) {
			return
		}
		k, g, marker = bp.candidate(st, at, k)
	}
	st.Advance(len(first))
	run := st.Last().(*Text)
	demotion := DemotedOpener{Marker: first, Run: run, Offset: pos - run.Location().Offset()}
	bp.ctx.demoted = append(bp.ctx.demoted, demotion)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.2, seq-parse.md#3.4.4 | R346, R407, R455, R467
//
// try emits an opener for g and parses its body, and reports whether that settled the
// opener: the group ended, or failed without demoting and so closes at end of input.
// When it failed and demotes, the state is put back as it stood before the opener — the
// nodes, the position, the heredoc queue's tail, so an announcement the re-read meets
// queues afresh, and its head, so a body the group opened is waiting again — and the
// demotions recorded inside the group are dropped, since a re-read records them again;
// all but an announcement before the opener, given back from inside it, which nothing
// re-reads.
//
// R455, R467: a candidate's failure is remembered, a choice point, when the source alone
// decided it: a restricted body is ended only by its closer or a rejected run, refused
// only by its own content pattern, and a closer search from a group inside it stops at
// it, so no frame below it is consulted — and with no heredoc body waiting nothing else
// steers it. Met again, the candidate is skipped without emitting its opener or reading
// its body, so the re-reads cost the span once per demotion rather than once per
// nesting. A code-mode body is not remembered: a frame below it can cut a child short
// (R356) and change what its body reads.
func (bp *BracketParser) try(st *ParserState, g *BracketGroup, marker string, recorded, head, tail int) bool {
	pos := st.Pos()
	bound := bounded(st.Src(), pos, g)
	key := unclosedKey{g, pos, bound}
	recall := !bp.forget && remembered(g) && head == tail
	if recall && bp.unclosed[key] {
		return false
	}
	bp.stack = append(bp.stack, frame{g: g, opened: marker, count: st.NodeCount(), pos: pos})
	st.Emit(NewOpener(marker, st.At(pos, len(marker))))
	ended := bp.parseBody(st, g, marker, bound)
	count := bp.stack[len(bp.stack)-1].count
	bp.stack = bp.stack[:len(bp.stack)-1]
	if ended || !g.DemoteUnclosed {
		return true
	}
	if recall {
		if bp.unclosed == nil {
			bp.unclosed = map[unclosedKey]bool{}
		}
		bp.unclosed[key] = true
	}
	st.Rewind(count, pos)
	bp.queue, bp.qhead = bp.queue[:tail], head
	kept := bp.ctx.demoted[:recorded]
	for _, d := range bp.ctx.demoted[recorded:] {
		if d.Run.loc.Offset()+d.Offset < pos {
			kept = append(kept, d)
		}
	}
	bp.ctx.demoted = kept
	return false
}

// CRC: crc-BracketParser.md | R455, R467
// remembered reports whether a failure of g is the source's alone: its body is
// restricted in every phase it reads.
func remembered(g *BracketGroup) bool {
	return g.Restricted() && (g.RequiredSeparator == "" || g.SeparatedInner != nil)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.4 | R82, R83, R291
//
// closeGroup ends the open group when its closer is at pos, and reports whether it
// did. Code mode and restricted mode differ in what they recognize but end a group
// identically, so both call this. opened is the text that opened the group, which is
// the closer itself when CloseIsOpen.
func (bp *BracketParser) closeGroup(st *ParserState, g *BracketGroup, opened string) bool {
	m := bp.matchCloser(st.Src(), st.Pos(), bp.index(g), opened)
	if m == "" {
		return false
	}
	st.Emit(NewCloser(m, st.At(st.Pos(), len(m))))
	return true
}

// index is a group's slot in the table, and so in the parallel pattern slices.
func (bp *BracketParser) index(g *BracketGroup) int {
	for i := range bp.lang.Brackets {
		if &bp.lang.Brackets[i] == g {
			return i
		}
	}
	return -1
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.1, seq-parse.md#2.2.3 | R292, R309, R362, R391, R401, R458
//
// matchGroupOpen reports the opener of group i at pos, or "": a pattern match or a
// literal opener, honouring the group's BeforeOpen and AfterOpen. Code mode and a
// restricted group's hatches both find openers here, so both honour them. With
// BeforeOpenSkipsSpace, BeforeOpen reads the last token before the whitespace run that
// ends at pos: the backward step is bounded by that run and the word.
func (bp *BracketParser) matchGroupOpen(src string, pos, i int) string {
	// R391: an owned group's opener is another parser's to emit. Code mode, a restricted
	// group's hatches and NodeType all find openers here, so this one check covers them.
	if bp.lang.Brackets[i].Owner != "" {
		return ""
	}
	// The opener first: it is the cheap test, and the one that fails at nearly every byte.
	var m string
	if bp.pats.open[i] != nil {
		m = bp.matchPattern(src, pos, i)
	} else {
		m = matchAny(src, pos, bp.lang.Brackets[i].Open)
	}
	if m == "" || !afterOK(src, pos+len(m), bp.pats.after[i]) {
		return ""
	}
	// R401: a LineHead group opens only at a line head.
	if bp.lang.Brackets[i].LineHead && !atLineHead(src, pos) {
		return ""
	}
	if bp.lang.Brackets[i].BeforeOpenSkipsSpace {
		if !tokenBeforeOK(src, pos, bp.pats.beforeOpen[i]) {
			return ""
		}
	} else if !beforeOK(src, pos, bp.pats.beforeOpen[i]) {
		return ""
	}
	return m
}

// CRC: crc-BracketParser.md | R292
//
// matchPattern reports what group i's OpenRegex matches at pos, or "", without the
// lookahead. It is gated by the pattern's literal prefix so the regexp runs only where
// it could match, and the bytes it matched honour the word-boundary rule like a
// literal marker.
func (bp *BracketParser) matchPattern(src string, pos, i int) string {
	return matchRegexp(src, pos, bp.pats.open[i], bp.pats.prefix[i])
}

// matchRegexp reports what re matches at pos, or "": gated by its literal prefix, never
// empty, and honouring the word-boundary rule like a literal marker. An opener pattern
// and a closer pattern are matched the same way.
func matchRegexp(src string, pos int, re *regexp.Regexp, prefix string) string {
	rest := src[pos:]
	if !strings.HasPrefix(rest, prefix) {
		return ""
	}
	loc := re.FindStringIndex(rest)
	if loc == nil || loc[1] == 0 || !boundaryOK(src, pos, pos+loc[1]) {
		return ""
	}
	return rest[:loc[1]]
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.4 | R309, R401
//
// otherRun handles a match of a close-is-open group's pattern that is not the text
// that opened it. A shorter run is content, taken whole so the parse never stands one
// byte into a run and reads its tail as a marker. A longer run is content too, unless
// the group rejects longer closes: then it is an unbalanced closer — emitted, paired
// with nothing — and the group ends there. handled says the position moved; closed
// says the group ended.
func (bp *BracketParser) otherRun(st *ParserState, g *BracketGroup, opened string) (handled, closed bool) {
	if !g.CloseIsOpen {
		return false, false
	}
	i := bp.index(g)
	if bp.pats.open[i] == nil {
		return false, false
	}
	m := bp.matchPattern(st.Src(), st.Pos(), i)
	if m == "" || m == opened {
		return false, false
	}
	// R401: a rejected closer is a closer, so a LineHead group's stands at a line head;
	// a longer run elsewhere is content.
	if g.RejectLongerCloses && len(m) > len(opened) && (!g.LineHead || atLineHead(st.Src(), st.Pos())) {
		st.Emit(NewCloser(m, st.At(st.Pos(), len(m))))
		return true, true
	}
	st.Advance(len(m))
	return true, false
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.4 | R291, R309, R358, R401
// matchCloser reports group i's closer at pos, or "": its literal Close, or with
// CloseIsOpen the very bytes that opened it — for a pattern group, the pattern's match
// here equal to them — or its CloseRegex match whose named groups agree with them, under
// the group's BeforeClose. opened is unread for a group that
// is not CloseIsOpen, which is what lets the any-close fallback ask this question with
// no group open.
func (bp *BracketParser) matchCloser(src string, pos, i int, opened string) string {
	// R401: a LineHead group closes only at a line head.
	if bp.lang.Brackets[i].LineHead && !atLineHead(src, pos) {
		return ""
	}
	if re := bp.pats.close[i]; re != nil {
		// R358: a pattern closer, and only where its named groups agree with the opened
		// text. One that disagrees is not a closer here, so the loop takes one byte as
		// content and an overlapping real closer is still found.
		m := matchRegexp(src, pos, re, bp.pats.closePrefix[i])
		if m == "" || !bp.pats.agree(i, opened, m) || !beforeOK(src, pos, bp.pats.before[i]) {
			return ""
		}
		return m
	}
	g := &bp.lang.Brackets[i]
	want := g.Close
	if g.CloseIsOpen {
		want = opened
		// A pattern group closes on the whole run here: matching the opened bytes is
		// not enough, or a longer run would close on its prefix.
		if bp.pats.open[i] != nil && bp.matchPattern(src, pos, i) != opened {
			return ""
		}
	}
	if !matchAt(src, pos, want) || !beforeOK(src, pos, bp.pats.before[i]) {
		return ""
	}
	return want
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.6 | R356, R463
// enclosingCloses reports whether a group open below the current one closes here, the
// nearest first. The search stops at a parse-restricted group: its own closer can end
// it, but it reads any other closer as text, so nothing below it can be reached. A
// frame whose required separator is still to come has no live closer, and is read in
// its head's mode.
func (bp *BracketParser) enclosingCloses(st *ParserState) bool {
	for j := len(bp.stack) - 2; j >= 0; j-- {
		f := bp.stack[j]
		if f.closerLive() && bp.matchCloser(st.Src(), st.Pos(), bp.index(f.g), f.opened) != "" {
			return true
		}
		if f.restricted() {
			return false
		}
	}
	return false
}

// site is where an opener can be met, and so what its candidates are: in code mode
// every group in table order whose AllowedParent permits enclosing, nil at top level;
// in a restricted body the hatches, in order.
type site struct {
	enclosing *BracketGroup
	inner     []int
	code      bool
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#2.2.3 | R66, R294, R295, R461, R466
// candidate finds the first candidate after the k-th at this site whose opener matches
// here — k is -1 for the first — and reports its ordinal, its group and the marker it
// matched, or a nil group.
func (bp *BracketParser) candidate(st *ParserState, at site, k int) (int, *BracketGroup, string) {
	src, pos := st.Src(), st.Pos()
	if at.code {
		for i := k + 1; i < len(bp.lang.Brackets); i++ {
			g := &bp.lang.Brackets[i]
			if !g.parentAllowed(at.enclosing) {
				continue
			}
			if m := bp.matchGroupOpen(src, pos, i); m != "" {
				return i, g, m
			}
		}
		return -1, nil, ""
	}
	for j := k + 1; j < len(at.inner); j++ {
		if m := bp.matchGroupOpen(src, pos, at.inner[j]); m != "" {
			return j, &bp.lang.Brackets[at.inner[j]], m
		}
	}
	return -1, nil, ""
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.1 | R73, R297, R391
// matchAnyClose recognizes any code-mode group's literal closer, so depth stays
// consistent even when the document is unbalanced. A close-is-open marker outside
// its group is an opener and has already matched as one, and a pattern closer has no
// opened text for its groups to agree with, so neither is a stray.
func (bp *BracketParser) matchAnyClose(st *ParserState) string {
	for i := range bp.lang.Brackets {
		g := &bp.lang.Brackets[i]
		// R391: nor is an owned group's closer ever a stray.
		if g.Restricted() || g.CloseIsOpen || g.CloseRegex != "" || g.Owner != "" {
			continue
		}
		if m := bp.matchCloser(st.Src(), st.Pos(), i, ""); m != "" {
			return m
		}
	}
	return ""
}

// tokenBeforeOK reports whether the last token before pos, past whitespace, matches
// before whole: a run of word runes, or else one rune. Satisfied at the start of input.
func tokenBeforeOK(src string, pos int, before *regexp.Regexp) bool {
	end := len(strings.TrimRightFunc(src[:pos], unicode.IsSpace))
	if end == 0 {
		return true
	}
	start := end
	for start > 0 {
		r, w := utf8.DecodeLastRuneInString(src[:start])
		if !(r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)) {
			break
		}
		start -= w
	}
	if start == end {
		_, w := utf8.DecodeLastRuneInString(src[:end])
		start = end - w
	}
	return before.MatchString(src[start:end])
}
