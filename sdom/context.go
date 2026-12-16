package sdom

import (
	"errors"
	"slices"
	"strings"
)

// CRC: crc-BracketContext.md | Seq: seq-pair.md | R12, R80, R81, R85
//
// BracketContext is the schema's parse context: a CONCRETE type, not an
// interface (R12). An interface here would exist only to let one signature serve
// heterogeneous node kinds, which nothing requires — each schema's context is
// shaped for its own needs, and generic core code that needs only the document
// takes *Doc. It carries the language through the parse and OUTLIVES it to
// own the bracket pairing links.
//
// Doc does not own these links. Not every document has brackets, and a markdown
// DOM would carry two dead maps forever — so the layer that needs the state owns
// it, and a document with no brackets carries none.
type BracketContext struct {
	lang *BracketLang
	// the table's compiled patterns, for resolving a pattern marker; never nil,
	// because the only context is the one a parser makes after compiling them
	pats *patterns
	doc  *Doc

	origin *Origin // minted once per parse, carried by every node it produces

	// R154: ONE index rather than four. How the links are stored is not part of the
	// contract — what this owes is the answers — which is what made consolidating
	// them a free change.
	info map[Node]BracketInfo

	built bool // has rebuild ever run? see refresh

	// R349: every demotion the parse recorded, in document order. Recorded at the
	// rewind rather than derived, because the opener node no longer exists; anchored
	// to the run rather than a byte offset so a mutation elsewhere does not move it.
	demoted []DemotedOpener

	declStamp uint64
	declSet   bool

	stamp uint64
}

// CRC: crc-BracketContext.md | R152, R154
//
// BracketInfo is everything this context knows about one node. Which fields are
// set depends on what the node is: an opener has a closer, its separators and its
// enclosing opener; a closer has an opener; a separator has both; anything else has
// only an enclosing opener; and a declaration keyword has the names it declares.
//
// It is a FLAT VALUE STRUCT, and that won on allocations rather than on size. A
// boxed hierarchy — an interface with a small struct for plain nodes and a wide one
// for bracket participants — is the smaller index, because a plain node then carries
// 16 bytes instead of 96. But an interface value cannot hold a struct inline, so
// every entry becomes its own heap object. Measured over 15,747 nodes: 111
// allocations against 15,858, on an index that rebuild recreates at EVERY structural
// change. The flat struct also allocates less than the three maps it replaced.
type BracketInfo struct {
	opener     *Opener
	closer     *Closer
	enclosing  Node
	separators []Node

	// R417: a heredoc's two ends — set on an announcement and on its body's opener.
	// Not containment: the bytes between them belong to neither.
	body         *Opener
	announcement *Announcement

	// R476: the group that read an opener, derived by the walk from the table and
	// what encloses the opener. Nil for a heredoc body's opener, which no group reads.
	group *BracketGroup

	// R126, R127, R197: the names a declaration keyword declares — one for a plain
	// declaration, several for a group. FILLED IN by a schema, because filling it in
	// means knowing what announces a declaration, and wiped by any rebuild, because
	// this is the one part the context cannot re-derive. Typed, so no consumer
	// asserts a kind the context already knew.
	declaration []*DeclarationName
}

func newBracketContext(lang *BracketLang, pats *patterns) *BracketContext {
	return &BracketContext{lang: lang, pats: pats, origin: &Origin{}, info: map[Node]BracketInfo{}}
}

// with reads, modifies and writes one node's entry. Map values are structs, so this
// is the only way to touch a field.
func (bc *BracketContext) with(n Node, f func(*BracketInfo)) {
	i := bc.info[n]
	f(&i)
	bc.info[n] = i
}

// pair records a closed group, from either derivation.
func (bc *BracketContext) pair(opener *Opener, closer *Closer) {
	bc.with(opener, func(i *BracketInfo) { i.closer = closer })
	bc.with(closer, func(i *BracketInfo) { i.opener = opener })
}

// enclose records that n sits inside open. A separator also learns its opener,
// and the opener learns the separator — the direction R152 adds.
//
// A separator therefore stores the same node in BOTH enclosing and opener, and that
// redundancy is deliberate: it is what lets Opener() and Enclosing() answer for a
// separator without either growing a case for it. Collapsing the two fields looks
// like an easy 16 bytes and would break Opener(separator) silently, since nothing
// else asks that question yet.
func (bc *BracketContext) enclose(n Node, open *Opener) {
	if _, isSep := n.(*Separator); !isSep {
		bc.with(n, func(i *BracketInfo) { i.enclosing = open })
		return
	}
	bc.with(n, func(i *BracketInfo) {
		i.enclosing = open
		i.opener = open
	})
	bc.with(open, func(i *BracketInfo) { i.separators = append(i.separators, n) })
}

// CRC: crc-BracketContext.md | R80
// Language returns the table this context parsed with.
func (bc *BracketContext) Language() *BracketLang { return bc.lang }

// CRC: crc-BracketContext.md | R222
// Doc returns the document this context is bound to, or nil before the parse's Done.
func (bc *BracketContext) Doc() *Doc { return bc.doc }

// CRC: crc-BracketContext.md | R91
//
// Origin returns the token identifying this parse, which every node the parse
// produced carries. It is minted before any node exists, which is why a location
// holds the context's token rather than a document reference. Its Name is the
// caller's to set.
func (bc *BracketContext) Origin() *Origin { return bc.origin }

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.2 | R82, R83, R193
// Closer returns the closer paired with an opener, or nil when the group was
// left open at end of input.
func (bc *BracketContext) Closer(opener Node) *Closer {
	bc.refresh()
	return bc.info[opener].closer
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.2 | R83, R193
// Opener returns the opener paired with a closer, or nil for an unmatched one.
func (bc *BracketContext) Opener(closer Node) *Opener {
	bc.refresh()
	return bc.info[closer].opener
}

// CRC: crc-BracketContext.md | R194
//
// InnerText returns the bytes between a group's opener and its closer — innerHTML.
// n names the group by being either marker; anything else yields "". A group left
// open at end of input runs to the end of the document.
func (bc *BracketContext) InnerText(n Node) string {
	open, cl := bc.group(n)
	if open == nil {
		return ""
	}
	return bc.text(bc.doc.IndexOf(open)+1, bc.end(cl))
}

// CRC: crc-BracketContext.md | R195
//
// OuterText returns the bytes from a group's opener through its closer — outerHTML.
// Same naming and end-of-input rules as InnerText.
func (bc *BracketContext) OuterText(n Node) string {
	open, cl := bc.group(n)
	if open == nil {
		return ""
	}
	to := bc.end(cl)
	if cl != nil {
		to++ // through the closer; an open group already runs to the end
	}
	return bc.text(bc.doc.IndexOf(open), to)
}

// group resolves n to its opener and closer; the closer is nil for an open group.
func (bc *BracketContext) group(n Node) (*Opener, *Closer) {
	switch m := n.(type) {
	case *Opener:
		return m, bc.Closer(m)
	case *Closer:
		return bc.Opener(m), m
	}
	return nil, nil
}

// end is the index of the closer, or the document's length for an open group.
func (bc *BracketContext) end(cl *Closer) int {
	if cl == nil {
		return len(bc.doc.Nodes())
	}
	return bc.doc.IndexOf(cl)
}

// text renders the nodes in [from, to). A node that cannot render contributes
// nothing; the only such node is one in a poisoned document, which is already lost.
func (bc *BracketContext) text(from, to int) string {
	var b strings.Builder
	for _, n := range bc.doc.Nodes()[from:to] {
		s, _ := n.Render()
		b.WriteString(s)
	}
	return b.String()
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.4 | R152, R196
//
// Separators returns the separators belonging to opener's group, in document order.
// It is the context's own slice (R196).
//
// This is the direction the contract was missing. A separator could always be traced
// back through its enclosing opener; nothing could ask an opener which separators
// were its own without scanning forward for them. Consumer count did not decide it:
// a library answers the questions its own structure makes meaningful.
func (bc *BracketContext) Separators(opener Node) []Node {
	bc.refresh()
	return bc.info[opener].separators
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3a.2 | R417
// Body returns the opener of the body a announced, or nil when none opened — its line
// was the last, or the body gave itself back and a is no longer an announcement.
func (bc *BracketContext) Body(a *Announcement) *Opener {
	bc.refresh()
	return bc.info[a].body
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3a.2 | R417
// Announcement returns the announcement whose body body opens, or nil when body is any
// other group's opener.
func (bc *BracketContext) Announcement(body *Opener) *Announcement {
	bc.refresh()
	return bc.info[body].announcement
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.3 | R84
// Enclosing returns the innermost opener containing n, or nil at top level.
func (bc *BracketContext) Enclosing(n Node) Node {
	bc.refresh()
	return bc.info[n].enclosing
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3b | R476, R477
//
// GroupOf returns the group that read n: an opener's own, and for a closer or a
// separator its opener's; nil for any other node and for a heredoc body's opener. It
// answers what BracketLang.GroupFor cannot, since that is given only the bytes: where
// two groups open on the same bytes — JavaScript's `[` is a code bracket, and a regex's
// character class inside a regex — this is the one the table admits where the opener
// stands. A layer above classifying a text asks GroupOf(Enclosing(text)).
func (bc *BracketContext) GroupOf(n Node) *BracketGroup {
	bc.refresh()
	i := bc.info[n]
	if _, ok := n.(*Opener); !ok && i.opener != nil {
		return bc.info[i.opener].group
	}
	return i.group
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3b | R476, R477
//
// reads derives the group that read opener m, which enclosing encloses (nil at top
// level), by the parse's own rule (R66, R461, R464): the candidates are the enclosing
// body's hatches where it is restricted in its present phase, and otherwise every group
// whose AllowedParent admits the enclosing group, in table order. Of those that open on
// m's bytes, the group is the first whose closer c is; with no closer yet, the first
// that does not demote, since a demoting group never closed left no opener behind. It
// falls back to the first that opens.
func (bc *BracketContext) reads(m, enclosing *Opener, c *Closer) *BracketGroup {
	var eg *BracketGroup
	if enclosing != nil {
		eg = bc.info[enclosing].group
	}
	var first, found *BracketGroup
	try := func(i int) bool {
		g := &bc.lang.Brackets[i]
		if !bc.opensOn(i, m.text) {
			return false
		}
		if first == nil {
			first = g
		}
		if c == nil {
			if !g.DemoteUnclosed {
				found = g
			}
		} else if bc.closesAs(g, m.text, c.text) && (g.RequiredSeparator == "" || bc.separated(g, m)) {
			found = g
		}
		return found != nil
	}
	var hatches []int
	var restricted bool
	if eg != nil {
		slot := bc.slot(eg)
		if eg.RequiredSeparator != "" && bc.separated(eg, enclosing) {
			hatches, restricted = bc.pats.sepInner[slot], eg.SeparatedInner != nil
		} else {
			hatches, restricted = bc.pats.inner[slot], eg.Restricted()
		}
	}
	if restricted {
		for _, i := range hatches {
			if try(i) {
				return found
			}
		}
		return first
	}
	// An enclosing opener no group read admits every group: nothing is known of it.
	admitsAll := enclosing != nil && eg == nil
	for i := range bc.lang.Brackets {
		if admitsAll || bc.lang.Brackets[i].parentAllowed(eg) {
			if try(i) {
				return found
			}
		}
	}
	return first
}

// settle re-derives a paired opener's group now that its closer is known: of two
// candidates opening on the same bytes, the closer says which one read it.
func (bc *BracketContext) settle(m *Opener, c *Closer) {
	enclosing, _ := bc.info[m].enclosing.(*Opener)
	if g := bc.reads(m, enclosing, c); g != nil {
		bc.with(m, func(i *BracketInfo) { i.group = g })
	}
}

// opensOn reports whether the i-th group opens on text: by a literal opener, or by a
// whole match of its pattern.
func (bc *BracketContext) opensOn(i int, text string) bool {
	if slices.Contains(bc.lang.Brackets[i].Open, text) {
		return true
	}
	re := bc.pats.open[i]
	if re == nil {
		return false
	}
	loc := re.FindStringIndex(text)
	return loc != nil && loc[1] == len(text)
}

// CRC: crc-BracketContext.md | R128
//
// ErrDeclarationsStale reports that the document changed structurally since a
// schema last filled these links in.
var ErrDeclarationsStale = errors.New(
	"sdom: declaration links are stale; re-run the schema's declaration pass")

// CRC: crc-BracketContext.md | Seq: seq-declare.md#2.5 | R126, R127, R128, R197
//
// SetDeclarations replaces the declaration links and stamps them against the
// document's current generation. A schema calls it after its pass, OUTSIDE the
// mutation window the pass ran in — reading the generation refuses inside one.
func (bc *BracketContext) SetDeclarations(links map[*DeclarationType][]*DeclarationName) {
	// Refresh FIRST, and this is not an optimisation. rebuild recreates the whole
	// index, and the declaration links now live in it — so a rebuild pending at
	// this moment would wipe what we are about to write, and then set stamp to the
	// generation declStamp already holds, making the loss invisible to the
	// staleness check. Every schema pass reaches here in exactly that state: it
	// mutates inside a window and records afterwards. Doing the pending rebuild
	// before the write is what keeps the two stamps honest.
	bc.refresh()
	// Replace, as the name says: a keyword absent from links keeps nothing.
	for n := range bc.info {
		if bc.info[n].declaration != nil {
			bc.with(n, func(i *BracketInfo) { i.declaration = nil })
		}
	}
	for kw, names := range links {
		bc.with(kw, func(i *BracketInfo) { i.declaration = names })
	}
	bc.declSet = true
	if bc.doc != nil {
		bc.declStamp = bc.doc.Generation()
	}
}

// CRC: crc-BracketContext.md | Seq: seq-declare.md#2.5 | R127, R128, R196, R198
//
// DeclarationNames returns the names a keyword declares — the document's OWN nodes,
// so a consumer can match one against a node it skimmed, and the context's own
// slice, which the consumer does not write through (R196: documented, not guarded;
// every consumer discards its document within one operation).
//
// This is the ONE index this context cannot rebuild. The pairing links are
// recoverable from the finished array by walking it; declarations are not, because
// sdom does not know what announces one in any language. So freshness is answered
// HERE, at the accessor, which is the one call every reader makes — and a stale
// accessor REFUSES.
//
// Returning the old map would answer from a document that has changed underneath
// it, and returning an empty one is worse: it reads identically to "this keyword
// declares nothing". That is the plausible wrong answer IndexOf already refuses on
// the same grounds, where -1 would be indistinguishable from end-of-document.
func (bc *BracketContext) DeclarationNames(kw *DeclarationType) ([]*DeclarationName, error) {
	if !bc.declSet {
		return nil, ErrDeclarationsStale
	}
	if bc.doc != nil && bc.doc.Generation() != bc.declStamp {
		return nil, ErrDeclarationsStale
	}
	return bc.info[kw].declaration, nil
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.5 | R86
//
// refresh rebuilds the links when this context's stamp has gone stale.
//
// Reading the generation is the one call every stamped index makes, which is what
// extends the mutation-window guard to THIS index without the context having
// written a guard of its own: inside a window the read refuses.
func (bc *BracketContext) refresh() {
	if bc.doc == nil {
		return
	}
	// R418: built, not just the stamp. The parse records no links, so a freshly
	// attached context is EMPTY — and its stamp would match the document's on the
	// first read, reporting a current index that knows nothing. The flag is what
	// makes "never built" different from "built and still fresh".
	if g := bc.doc.Generation(); !bc.built || g != bc.stamp {
		bc.rebuild()
		bc.stamp = g
		bc.built = true
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3a | R81, R82, R83, R84, R152, R153, R417, R418
//
// rebuild derives every link by walking the finished flat array with a stack, and a
// queue for heredocs. It is the ONLY derivation the library performs: the parse
// records no fact the array implies, because a second copy is a thing that can
// disagree.
//
// R418 is what makes that safe rather than merely cheap — a consumer can walk the
// same array and reach the same answers, so the index is checkable from outside
// rather than an assertion only this package can make.
//
// A body's opener is a newline, or empty, and names neither its form nor its
// delimiter, so groupOf cannot pair it. The walk replays the parse's queue instead:
// an announcement joins it, and an opener of that text met while it is not empty is
// the oldest one's body.
func (bc *BracketContext) rebuild() {
	bc.info = make(map[Node]BracketInfo, len(bc.info))
	var stack []*Opener
	var queue []*Announcement
	for _, n := range bc.doc.Nodes() {
		var open *Opener
		if len(stack) > 0 {
			open = stack[len(stack)-1]
		}
		if a := bc.info[open].announcement; a != nil {
			// R409: inside a body only its agreeing closing line is a marker.
			if c, ok := n.(*Closer); ok && bc.closesBody(a, c) {
				stack = stack[:len(stack)-1]
				bc.pair(open, c)
			} else {
				bc.enclose(n, open)
			}
			continue
		}
		switch m := n.(type) {
		case *Announcement:
			queue = append(queue, m)
			if open != nil {
				bc.enclose(n, open)
			}
		case *Closer:
			// Pair only when this closer belongs to the open group. The group is
			// resolved from the OPENER'S TEXT through the table, not from anything
			// the parse recorded — a node holds no group pointer, and this
			// derivation must stay independent of the one it checks. Without it a
			// stray closer, which the any-close fallback emits unpaired, would be
			// paired here and the two derivations would disagree on every
			// unbalanced file.
			if open != nil && bc.closes(open, m) {
				stack = stack[:len(stack)-1]
				bc.pair(open, m)
				bc.settle(open, m)
			} else if open != nil && bc.rejects(open, m) {
				// R355: the parse ended the group at a run it rejected, so the
				// opener leaves the stack here too, unpaired — or every later
				// closer is tested against a group the parse had already closed.
				stack = stack[:len(stack)-1]
			} else if j := bc.enclosingCloses(stack, m); j >= 0 {
				// R357: the parse ended every group above j at this closer (R356).
				bc.pair(stack[j], m)
				bc.settle(stack[j], m)
				stack = stack[:j]
			}
		case *Opener:
			if open != nil {
				bc.enclose(m, open)
			}
			stack = append(stack, m)
			if len(queue) > 0 && (m.text == "\n" || m.text == "") {
				a := queue[0]
				queue = queue[1:]
				bc.with(a, func(i *BracketInfo) { i.body = m })
				bc.with(m, func(i *BracketInfo) { i.announcement = a })
			} else if g := bc.reads(m, open, nil); g != nil {
				bc.with(m, func(i *BracketInfo) { i.group = g })
			}
		default:
			// A Separator lands here, and enclose gives it BOTH directions: it
			// learns its opener, and its opener learns it. Recovering separators
			// from this walk rather than trusting the parse is what keeps them
			// inside R87's cross-derivation instead of riding along beside it.
			if open != nil {
				bc.enclose(n, open)
			}
		}
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3a.3 | R409, R418
// closesBody reports whether c is the closing line of a's body: a whole match of the
// closing line of the first form whose announcement matches a's text whole, agreeing
// with it — resolved from the two texts, as closes resolves a group.
func (bc *BracketContext) closesBody(a *Announcement, c *Closer) bool {
	for i, re := range bc.pats.hdOpen {
		if loc := re.FindStringIndex(a.text); loc == nil || loc[1] != len(a.text) {
			continue
		}
		line := bc.pats.hdLine[i]
		loc := line.FindStringIndex(c.text)
		return loc != nil && loc[1] == len(c.text) && agreeRe(re, line, a.text, c.text)
	}
	return false
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3 | R360, R463, R471
// closes reports whether closer ends the group that opener started, resolving the
// group from the opener's own bytes. Where several groups open on those bytes — the
// candidates the parse tried in turn (R466) — the closer ends the opener when it is
// the closer of any of them, since only the one that ended emitted a closer. A group
// still in its head, its required separator not yet among the opener's separators, has
// no live closer (R463), so the stray the parse emitted there pairs with nothing.
func (bc *BracketContext) closes(opener, closer Node) bool {
	ot, err := opener.Render()
	if err != nil {
		return false // a node that cannot render cannot be matched against a table
	}
	ct, err := closer.Render()
	if err != nil {
		return false
	}
	for _, g := range bc.groupsOf(ot) {
		if bc.closesAs(g, ot, ct) && (g.RequiredSeparator == "" || bc.separated(g, opener)) {
			return true
		}
	}
	return false
}

// closesAs reports whether ct closes an instance of g opened by ot.
func (bc *BracketContext) closesAs(g *BracketGroup, ot, ct string) bool {
	if g.CloseIsOpen {
		return ct == ot // R291
	}
	if g.CloseRegex != "" { // R360: a whole match, agreeing with the opener's groups
		i := bc.slot(g)
		loc := bc.pats.close[i].FindStringIndex(ct)
		return loc != nil && loc[1] == len(ct) && bc.pats.agree(i, ot, ct)
	}
	return ct == g.Close
}

// slot is a group's index in the table, and so in the parallel pattern slices.
func (bc *BracketContext) slot(g *BracketGroup) int {
	for i := range bc.lang.Brackets {
		if &bc.lang.Brackets[i] == g {
			return i
		}
	}
	return -1
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3.2 | R357
// enclosingCloses reports the index of the nearest opener below the top of stack that
// closer closes, or -1, searching as the parse did (R356): only when the top group is
// in code mode, and never below a parse-restricted group.
func (bc *BracketContext) enclosingCloses(stack []*Opener, closer Node) int {
	for j := len(stack) - 1; j >= 0; j-- {
		ot, err := stack[j].Render()
		if err != nil {
			return -1
		}
		g := bc.groupOf(ot)
		if g == nil {
			return -1
		}
		if j < len(stack)-1 && bc.closes(stack[j], closer) {
			return j
		}
		if bc.restricted(g, stack[j]) {
			return -1
		}
	}
	return -1
}

// CRC: crc-BracketContext.md | R464
// restricted reports whether opener's body, of group g, is parse-restricted where the
// walk stands: SeparatedInner's mode once its required separator is among its
// separators, AllowedInner's before.
func (bc *BracketContext) restricted(g *BracketGroup, opener Node) bool {
	if g.RequiredSeparator != "" && bc.separated(g, opener) {
		return g.SeparatedInner != nil
	}
	return g.Restricted()
}

// CRC: crc-BracketContext.md | R463, R464
// separated reports whether g's required separator is among opener's separators where
// the walk stands: before it the group is in its head, whose closer is not live.
func (bc *BracketContext) separated(g *BracketGroup, opener Node) bool {
	for _, sep := range bc.info[opener].separators {
		if t, err := sep.Render(); err == nil && t == g.RequiredSeparator {
			return true
		}
	}
	return false
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3.1 | R355
// rejects reports whether closer is a run opener's group rejected as longer than the
// opener (R309): the group sets RejectLongerCloses, and the closer is a whole match of
// its pattern longer than the opener's own bytes. Resolved from the text alone, as
// closes is.
func (bc *BracketContext) rejects(opener, closer Node) bool {
	ot, err := opener.Render()
	if err != nil {
		return false
	}
	ct, err := closer.Render()
	if err != nil || len(ct) <= len(ot) {
		return false
	}
	for _, g := range bc.groupsOf(ot) {
		if re := bc.pats.open[bc.slot(g)]; g.RejectLongerCloses && re != nil {
			if loc := re.FindStringIndex(ct); loc != nil && loc[1] == len(ct) {
				return true
			}
		}
	}
	return false
}

// CRC: crc-BracketContext.md | R471
// groupsOf resolves an opener's bytes to the groups that can have read it, in table
// order: each that opens on them, by a literal opener or by a whole match of a pattern,
// up to the first that does not demote, which ends the search (R466).
func (bc *BracketContext) groupsOf(text string) []*BracketGroup {
	var gs []*BracketGroup
	for i := range bc.lang.Brackets {
		g := &bc.lang.Brackets[i]
		if bc.opensOn(i, text) {
			gs = append(gs, g)
			if !g.DemoteUnclosed {
				break
			}
		}
	}
	return gs
}

// CRC: crc-BracketContext.md | R295
// groupOf resolves an opener's bytes to its group: a literal opener by lookup, a
// pattern group's marker by matching the whole text against its compiled pattern.
func (bc *BracketContext) groupOf(text string) *BracketGroup {
	if g := bc.lang.groupFor(text); g != nil {
		return g
	}
	for i, re := range bc.pats.open {
		if re == nil {
			continue
		}
		if loc := re.FindStringIndex(text); loc != nil && loc[1] == len(text) {
			return &bc.lang.Brackets[i]
		}
	}
	return nil
}

// CRC: crc-BracketContext.md | R299
// Unclosed returns the openers whose group ran to end of input rather than to a
// closer, in document order — derived from the pairing like every other answer here.
// A fence that runs to end of file takes every later heading with it, and this is where
// that is visible.
func (bc *BracketContext) Unclosed() []*Opener {
	bc.refresh()
	var out []*Opener
	for _, n := range bc.doc.Nodes() {
		if o, ok := n.(*Opener); ok && bc.info[o].closer == nil {
			out = append(out, o)
		}
	}
	return out
}

// CRC: crc-BracketContext.md | R310
// Unpaired returns the closers that pair with no opener, in document order: a stray
// closer the any-close fallback emitted, or a run a group rejected as longer than its
// opener. The mirror of Unclosed, and reported the same way.
func (bc *BracketContext) Unpaired() []*Closer {
	bc.refresh()
	var out []*Closer
	for _, n := range bc.doc.Nodes() {
		if c, ok := n.(*Closer); ok && bc.info[c].opener == nil {
			out = append(out, c)
		}
	}
	return out
}

// CRC: crc-BracketContext.md | R349
//
// DemotedOpener is one opener the parse demoted to text: the bytes that opened, the
// text run they were folded into, and their offset within that run. The line is the
// run's start plus the offset, asked of the document when wanted.
type DemotedOpener struct {
	Marker string
	Run    *Text
	Offset int
}

// CRC: crc-BracketContext.md | R349, R411
// Demoted returns the openers the parse demoted to text, and the announcements failed
// bodies gave back, in document order — the
// context's own slice, like the other accessors.
func (bc *BracketContext) Demoted() []DemotedOpener { return bc.demoted }

// attach binds the context to the document it was parsed from and stamps it
// with the generation the parse's own links describe, so the first read of a
// freshly parsed document rebuilds nothing.
func (bc *BracketContext) attach(d *Doc) { bc.doc = d }
