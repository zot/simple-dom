package sdom

import (
	"slices"
	"strconv"
	"strings"
)

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4 | R407, R408, R422
//
// waiting is one announced body not yet opened: its form, its announcement, and the
// values the announcement's named groups hold, which its closing line must repeat —
// indexed as the form's closing-line pattern numbers its groups, "" where a group is
// unnamed. Parse state that steers and is read by nothing once the parse ends (R422);
// the context derives its own queue from the array. gone marks a body that gave itself
// back: a demotion around it can put it back in the queue, and it must not open again.
type waiting struct {
	form int
	ann  *Announcement
	want []string
	gone bool
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.1 | R407
// matchAnnouncement reports the heredoc form whose announcement is at pos, the forms in
// table order, and the bytes it matched; -1 and "" when none is. The form's BeforeOpen
// and the word-boundary rule hold as they do for a pattern opener.
func (bp *BracketParser) matchAnnouncement(src string, pos int) (int, string) {
	for i := range bp.lang.Heredocs {
		if !beforeOK(src, pos, bp.pats.hdBefore[i]) {
			continue
		}
		if m := matchRegexp(src, pos, bp.pats.hdOpen[i], bp.pats.hdPrefix[i]); m != "" {
			return i, m
		}
	}
	return -1, ""
}

// waits reports whether a body is waiting to open, passing over any at the head that
// already gave themselves back.
func (bp *BracketParser) waits() bool {
	for bp.qhead < len(bp.queue) && bp.queue[bp.qhead].gone {
		bp.qhead++
	}
	return bp.qhead < len(bp.queue)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.1, seq-parse.md#4.3.1 | R407, R408, R419
//
// heredoc is the step code mode takes before any group's opener, at any depth: at a
// newline with bodies waiting it opens the oldest; at an announcement it emits the
// marker and queues it. It reports whether it did either. Restricted mode never calls
// it, which is what keeps a newline inside a string from opening a body.
//
// R419: under an IndentParser a newline at bracket depth 0 is the indent parser's
// before it is offered here, so a body does not open there — stated, not guarded; no
// shipped language has both.
func (bp *BracketParser) heredoc(st *ParserState) bool {
	src, pos := st.Src(), st.Pos()
	if bp.waits() && src[pos] == '\n' {
		bp.openBody(st, "\n")
		return true
	}
	i, m := bp.matchAnnouncement(src, pos)
	if m == "" {
		return false
	}
	a := NewAnnouncement(m, st.At(pos, len(m)))
	st.Emit(a)
	open, line := bp.pats.hdOpen[i], bp.pats.hdLine[i]
	om := open.FindStringSubmatch(m)
	want := make([]string, len(line.SubexpNames()))
	for k, name := range line.SubexpNames() {
		if name != "" {
			want[k] = om[open.SubexpIndex(name)]
		}
	}
	bp.queue = append(bp.queue, waiting{form: i, ann: a, want: want})
	return true
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.3.2 | R410
//
// bodyAfterCloser opens the oldest waiting body with an EMPTY opener when the node just
// emitted is a closer whose text ends in a newline — a comment on the announcement
// line, whose closer is the newline that would have opened it. One node cannot be both,
// and the comment keeps its newline. A body that gives itself back leaves the closer
// last again, so the next waiting body is offered the same newline.
func (bp *BracketParser) bodyAfterCloser(st *ParserState) {
	for bp.waits() {
		c, ok := st.Last().(*Closer)
		if !ok || !strings.HasSuffix(c.text, "\n") {
			return
		}
		bp.openBody(st, "")
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.4, seq-parse.md#4.6 | R408, R409, R411, R412
//
// openBody opens the oldest waiting body with opener — the newline, or "" after a
// closer that took it — and reads it raw to its closing line. A body that reaches end
// of input without one gives itself back: it rewinds as a demoted group does, and its
// announcement becomes text where it stands. Nothing after the announcement is re-read:
// it encloses nothing, so the code after it parsed the same either way.
//
// R412: a failed scan proves that no line from its start to end of input closes this
// form with this delimiter, so the proof is kept, and a later body that could only
// fail the same way fails without scanning. It is a fact about the source, not the
// parse, so no rewind touches it.
func (bp *BracketParser) openBody(st *ParserState, opener string) {
	w := &bp.queue[bp.qhead]
	bp.qhead++
	count, pos := st.NodeCount(), st.Pos()
	key := failKey(w)
	if from, ok := bp.failed[key]; ok && pos >= from {
		bp.giveBack(st, w)
		return
	}
	st.Emit(NewOpener(opener, st.At(pos, len(opener))))
	src := st.Src()
	for at := st.Pos(); ; {
		if n := bp.bodyCloser(src, at, w); n > 0 {
			if at > st.Pos() {
				st.Advance(at - st.Pos())
			}
			st.Emit(NewCloser(src[at:at+n], st.At(at, n)))
			return
		}
		nl := strings.IndexByte(src[at:], '\n')
		if nl < 0 {
			break
		}
		at += nl + 1
	}
	st.Rewind(count, pos)
	if bp.failed == nil {
		bp.failed = map[string]int{}
	}
	bp.failed[key] = pos
	bp.giveBack(st, w)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.4.1 | R409
// bodyCloser reports the length of the closing line of w's body at at, the head of a
// body line, or 0: a whole match of the form's CloseRegex that ends its line or the
// input, and whose named groups hold what the announcement's did.
func (bp *BracketParser) bodyCloser(src string, at int, w *waiting) int {
	line := src[at:]
	if nl := strings.IndexByte(line, '\n'); nl >= 0 {
		line = line[:nl]
	}
	re := bp.pats.hdLine[w.form]
	m := re.FindStringSubmatchIndex(line)
	if m == nil || m[1] != len(line) || m[1] == 0 {
		return 0
	}
	for k, want := range w.want {
		if re.SubexpNames()[k] != "" && line[m[2*k]:m[2*k+1]] != want {
			return 0
		}
	}
	return m[1]
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.6.3, seq-parse.md#4.6.4 | R346, R349, R411
//
// giveBack turns w's announcement into text where it stands and records the demotion
// as the announcement's, in document order.
//
// The retext joins up to three nodes into one, and everything recorded by index or by
// run after the announcement must follow: a group opened after it, still open, will
// rewind to its own opener, now further down the array; and a demotion anchored to the
// run after it is anchored to the joined run instead. Both are found by position,
// which no retext moves.
func (bp *BracketParser) giveBack(st *ParserState, w *waiting) {
	w.gone = true
	at, n := w.ann.loc.Offset(), st.NodeCount()
	run := st.Retext(w.ann)
	for j := range bp.stack {
		if bp.stack[j].pos > at {
			bp.stack[j].count -= n - st.NodeCount()
		}
	}
	start, dm := run.loc.Offset(), bp.ctx.demoted
	end := start + run.loc.Length()
	k := len(dm)
	for k > 0 {
		abs := dm[k-1].Run.loc.Offset() + dm[k-1].Offset
		if abs <= at {
			break
		}
		k--
		if abs < end {
			dm[k].Run, dm[k].Offset = run, abs-start
		}
	}
	bp.ctx.demoted = slices.Insert(dm, k, DemotedOpener{Marker: w.ann.text, Run: run, Offset: at - start})
}

// failKey names what a failed scan proved: the form, and what the announcement's named
// groups held.
func failKey(w *waiting) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(w.form))
	for _, v := range w.want {
		b.WriteByte(0)
		b.WriteString(v)
	}
	return b.String()
}
