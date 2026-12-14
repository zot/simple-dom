// CRC: crc-BracketContext.md | R82, R83, R84, R85, R86, R417, R418
package sdom

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func shippedLangs() map[string]*BracketLang {
	return map[string]*BracketLang{
		"go": &LangGo, "shell": &LangShell, "pascal": &LangPascal, "js": &LangJavaScript,
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.2 | R82, R83
func TestPairingIsRecordedBothWays(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"{"}, Close: "}"},
		{Open: []string{"["}, Close: "]"},
	}}
	d, ctx := parse("a {b [c] d} e", 0, lang)
	var opens, closes []Node
	for _, n := range d.Nodes() {
		switch n.(type) {
		case *Opener:
			opens = append(opens, n)
		case *Closer:
			closes = append(closes, n)
		}
	}
	if len(opens) != 2 || len(closes) != 2 {
		t.Fatalf("expected two pairs, got %d openers and %d closers", len(opens), len(closes))
	}
	// {…} is outermost, so it pairs with the LAST closer; [ ] with the first.
	if ctx.Closer(opens[0]) != closes[1] || ctx.Opener(closes[1]) != opens[0] {
		t.Errorf("the outer pair does not agree in both directions")
	}
	if ctx.Closer(opens[1]) != closes[0] || ctx.Opener(closes[0]) != opens[1] {
		t.Errorf("the inner pair does not agree in both directions")
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.3 | R84
func TestEveryNodeKnowsItsEnclosingOpener(t *testing.T) {
	d, ctx := parse("a {b {c} d} e", 0, codeLang())
	ns := d.Nodes()
	outer, inner := ns[1], ns[3] // the two openers
	want := map[int]Node{
		0: nil, 1: nil, 2: outer, 3: outer, 4: inner, 6: outer, 8: nil,
	}
	// Report WHICH node, not merely whether one exists: two different openers are
	// both non-nil, and a message that prints "got true, want true" on a failure
	// is worse than no message.
	name := func(n Node) string {
		if n == nil {
			return "none"
		}
		for j, c := range ns {
			if c == n {
				s, _ := c.Render()
				return fmt.Sprintf("node %d (%q)", j, s)
			}
		}
		return "a node from another document"
	}
	for i, w := range want {
		if got := ctx.Enclosing(ns[i]); got != w {
			s, _ := ns[i].Render()
			t.Errorf("node %d (%q): enclosed by %s, want %s", i, s, name(got), name(w))
		}
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2, seq-pair.md#2.3a | R418
//
// independentLinks derives every bracket link from the flat array ALONE — a stack
// of open openers, a queue of announcements, the source, and the table. No parse, no
// context, no index.
//
// This is the second derivation R418 promises a consumer can perform, and it lives
// HERE rather than in the library on purpose: an index checked by code that shares
// its author, its file and its helpers is checked by something liable to share its
// misconceptions too. What the library owes is that the answer is reproducible from
// the array; proving it is a consumer's job, and a test is a consumer.
func independentLinks(d *Doc, lang *BracketLang) (closerOf map[Node]*Closer, openerOf map[Node]*Opener, enclosing map[Node]Node, seps map[Node][]Node, bodyOf map[Node]*Opener) {
	closerOf, openerOf, enclosing = map[Node]*Closer{}, map[Node]*Opener{}, map[Node]Node{}
	seps, bodyOf = map[Node][]Node{}, map[Node]*Opener{}
	var stack []*Opener
	var queue []*Announcement
	announced := map[*Opener]*Announcement{} // a body's opener, to its announcement
	top := func() *Opener {
		if len(stack) == 0 {
			return nil
		}
		return stack[len(stack)-1]
	}
	// closes resolves the group from the OPENER'S OWN BYTES, never from anything
	// recorded. Without it a stray closer — which the any-close fallback emits
	// unpaired — would be paired here and the two answers would differ on every
	// unbalanced file.
	// groups are every group that can have read the opener's bytes, in table order, up to
	// the first that does not demote — the parser tried them in that order and a group
	// that does not demote ends the search (R466, R471). Compiled here, from the table.
	pats := map[string]*regexp.Regexp{}
	groups := func(ot string) []*BracketGroup {
		var gs []*BracketGroup
		for i := range lang.Brackets {
			g := &lang.Brackets[i]
			opens := slices.Contains(g.Open, ot)
			if !opens && g.OpenRegex != "" {
				re, ok := pats[g.OpenRegex]
				if !ok {
					re = regexp.MustCompile(`^(?:` + g.OpenRegex + `)$`)
					pats[g.OpenRegex] = re
				}
				opens = re.MatchString(ot)
			}
			if opens {
				gs = append(gs, g)
				if !g.DemoteUnclosed {
					break
				}
			}
		}
		return gs
	}
	closes := func(opener, closer Node) bool {
		ot, err := opener.Render()
		if err != nil {
			return false
		}
		ct, err := closer.Render()
		if err != nil {
			return false
		}
		for _, g := range groups(ot) {
			// R463: a group still in its head, its required separator not yet met, has
			// no live closer.
			if g.RequiredSeparator != "" && !slices.ContainsFunc(seps[opener], func(s Node) bool {
				t, err := s.Render()
				return err == nil && t == g.RequiredSeparator
			}) {
				continue
			}
			if g.CloseRegex != "" && agreeing(g, ot, ct) || g.CloseRegex == "" && (ct == g.Close || g.CloseIsOpen && ct == ot) {
				return true
			}
		}
		return false
	}
	// rejected is R355's case: a longer run the opener's group rejected ended that group
	// in the parse, so it leaves the stack here too, pairing with nothing. Compiled here,
	// from the table, rather than through anything the library compiled.
	rejected := func(opener, closer Node) bool {
		ot, err := opener.Render()
		if err != nil {
			return false
		}
		g := lang.GroupFor(ot)
		if g == nil || !g.RejectLongerCloses || g.OpenRegex == "" {
			return false
		}
		ct, err := closer.Render()
		return err == nil && len(ct) > len(ot) && regexp.MustCompile(`^(?:`+g.OpenRegex+`)$`).MatchString(ct)
	}
	for _, n := range d.Nodes() {
		// Inside a body only its agreeing closing line is a marker.
		if a := announced[top()]; a != nil {
			if c, ok := n.(*Closer); ok && closesBody(lang, a, c) {
				closerOf[top()], openerOf[c] = c, top()
				stack = stack[:len(stack)-1]
			} else {
				enclosing[n] = top()
			}
			continue
		}
		switch m := n.(type) {
		case *Announcement:
			if e := top(); e != nil {
				enclosing[n] = e
			}
			queue = append(queue, m)
		case *Closer:
			// A closer records NO enclosing opener — it is paired with its own
			// instead. A stray one, which the any-close fallback emits unpaired,
			// records nothing at all and does not pop.
			if o := top(); o != nil && closes(o, m) {
				stack = stack[:len(stack)-1]
				closerOf[o], openerOf[m] = m, o
			} else if o != nil && rejected(o, m) {
				stack = stack[:len(stack)-1]
			} else {
				// R357: under a code-mode top, the nearest opener further down that
				// this closes takes it, and the openers above it end unpaired. The
				// search never passes below a parse-restricted group.
				for j := len(stack) - 1; j >= 0; j-- {
					if j < len(stack)-1 && closes(stack[j], m) {
						closerOf[stack[j]], openerOf[m] = m, stack[j]
						stack = stack[:j]
						break
					}
					if ot, _ := stack[j].Render(); lang.GroupFor(ot).AllowedInner != nil {
						break
					}
				}
			}
		case *Opener:
			if e := top(); e != nil {
				enclosing[n] = e
			}
			stack = append(stack, m)
			// A body's opener is the newline that ended its line, or empty after a
			// closer that took it, and while bodies wait it is the oldest one's.
			if s, _ := m.Render(); len(queue) > 0 && (s == "\n" || s == "") {
				bodyOf[queue[0]], announced[m] = m, queue[0]
				queue = queue[1:]
			}
		case *Separator:
			if e := top(); e != nil {
				enclosing[n] = e
				seps[e] = append(seps[e], n)
			}
		default:
			if e := top(); e != nil {
				enclosing[n] = e
			}
		}
	}
	return
}

// closesBody is R409 for the independent walk: c is a whole match of the closing line
// of the first form whose announcement matches a's text whole, and agrees with it.
// Compiled here from the table, never through the library.
func closesBody(lang *BracketLang, a *Announcement, c *Closer) bool {
	at, _ := a.Render()
	ct, _ := c.Render()
	for _, h := range lang.Heredocs {
		ore := regexp.MustCompile(`^(?:` + h.OpenRegex + `)$`)
		om := ore.FindStringSubmatch(at)
		if om == nil {
			continue
		}
		cre := regexp.MustCompile(`^(?:` + h.CloseRegex + `)$`)
		cm := cre.FindStringSubmatch(ct)
		if cm == nil {
			return false
		}
		for k, name := range cre.SubexpNames() {
			if name != "" && cm[k] != om[ore.SubexpIndex(name)] {
				return false
			}
		}
		return true
	}
	return false
}

// agreeing is R360 for the independent walk: the closer's text is a whole match of
// CloseRegex, and every group it names equals the same group in the opener's text, a
// whole match of OpenRegex. Compiled here from the table, never through the library.
func agreeing(g *BracketGroup, ot, ct string) bool {
	cre := regexp.MustCompile(`^(?:` + g.CloseRegex + `)$`)
	cm := cre.FindStringSubmatch(ct)
	if cm == nil {
		return false
	}
	var ore *regexp.Regexp
	var om []string
	if g.OpenRegex != "" {
		ore = regexp.MustCompile(`^(?:` + g.OpenRegex + `)$`)
		om = ore.FindStringSubmatch(ot)
	}
	for k, name := range cre.SubexpNames() {
		if name != "" && (om == nil || cm[k] != om[ore.SubexpIndex(name)]) {
			return false
		}
	}
	return true
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2 | R87
//
// The check that makes the index a fact rather than an assertion. The context
// derives its links from the finished array; this derives them again, from the same
// array, with code the library does not share. Over the whole corpus under every
// shipped language — including the many combinations where the language is wrong
// for the file, which is exactly where a parser misbehaves.
//
// It reads the index through the PUBLIC accessors, because what R87 promises is
// what a consumer can see.
func TestIndexAgreesWithTheIndependentDerivation(t *testing.T) {
	langs := shippedLangs()
	// No shipped code table rejects a run, so one that does rides along: without it this
	// check never meets R355, and it did not, until a probe found the two derivations
	// sharing the omission.
	langs["rejecting"] = rejectingCodeLang()
	// Nor does any shipped table close on a pattern, so one that does rides along too.
	langs["pattern-closing"] = patternClosingLang()
	// LangShell reads heredocs, and the heredoc sources join the corpus — Go's shifts and
	// the carves' examples announce bodies too.
	sources := corpus(t)
	for i, src := range heredocSources {
		sources[fmt.Sprintf("heredoc source %d", i)] = src
	}
	for path, src := range sources {
		for name, lang := range langs {
			d, ctx := parse(src, 0, lang)
			closerOf, openerOf, enclosing, seps, bodyOf := independentLinks(d, lang)

			for _, n := range d.Nodes() {
				if got, want := ctx.Enclosing(n), enclosing[n]; got != want {
					t.Fatalf("%s under %s: the two derivations disagree on an enclosing opener", path, name)
				}
				switch n.(type) {
				case *Opener:
					if got, want := ctx.Closer(n), closerOf[n]; got != want {
						t.Fatalf("%s under %s: the two derivations disagree on a closer", path, name)
					}
					if got, want := ctx.Separators(n), seps[n]; !slices.Equal(got, want) {
						t.Fatalf("%s under %s: the two derivations disagree on separators", path, name)
					}
				case *Closer:
					if got, want := ctx.Opener(n), openerOf[n]; got != want {
						t.Fatalf("%s under %s: the two derivations disagree on an opener", path, name)
					}
				case *Announcement:
					b := bodyOf[n]
					if got := ctx.Body(n.(*Announcement)); got != b {
						t.Fatalf("%s under %s: the two derivations disagree on a body", path, name)
					}
					if b != nil && ctx.Announcement(b) != n {
						t.Fatalf("%s under %s: a body does not know its announcement", path, name)
					}
				}
			}
		}
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2 | R87
//
// The same guarantee, checked by a genuinely DIFFERENT algorithm rather than a
// second stack walk: for each node, rescan from the start of the document counting
// depth, and take the innermost opener still unclosed when the node is reached.
//
// It is O(n) per node, so it runs on a fixture rather than the corpus — and that is
// the trade worth making. The corpus check above shares an idea with the library
// even though it shares no code; this one shares neither, so it is the one that
// would catch a mistake common to both.
func TestTheIndexAgreesWithARescanPerNode(t *testing.T) {
	d, ctx := parse("a {b [c] d} e (f) g", 0, codeLang())
	ns := d.Nodes()
	for i, n := range ns {
		if _, isCloser := n.(*Closer); isCloser {
			// A closer is paired with its opener rather than enclosed by one.
			if got := ctx.Enclosing(n); got != nil {
				t.Fatalf("node %d: a closer must record no enclosing opener", i)
			}
			continue
		}
		var stack []Node
		for _, m := range ns[:i] {
			switch m.(type) {
			case *Opener:
				stack = append(stack, m)
			case *Closer:
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			}
		}
		var want Node
		if len(stack) > 0 {
			want = stack[len(stack)-1]
		}
		if got := ctx.Enclosing(n); got != want {
			s, _ := n.Render()
			t.Fatalf("node %d (%q): index says %v, a rescan says %v", i, s, got, want)
		}
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.5 | R86
func TestStaleStampRebuildsAndFreshDoesNot(t *testing.T) {
	d, ctx := parse("a {b} c", 0, codeLang())
	opener := d.Nodes()[1]

	if ctx.Enclosing(d.Nodes()[2]) != opener {
		t.Fatalf("precondition: the text inside the group is enclosed by its opener")
	}
	before := ctx.stamp

	if err := d.Mutate(func() error { return d.Remove(d.Nodes()[0]) }); err != nil {
		t.Fatal(err)
	}
	if d.Generation() == before {
		t.Fatalf("precondition: a membership change bumps the generation")
	}
	if ctx.Enclosing(d.Nodes()[1]) != opener {
		t.Fatalf("after a rebuild the links must still be right")
	}
	if ctx.stamp != d.Generation() {
		t.Fatalf("the context must re-stamp with the generation it read")
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.5.1 | R86
// The context wrote no guard; it inherits one by reading the generation.
func TestContextInheritsTheMutationGuard(t *testing.T) {
	d, ctx := parse("a {b} c", 0, codeLang())
	n := d.Nodes()[2]
	err := d.Mutate(func() error {
		ctx.Enclosing(n) // reads the generation, which refuses inside the window
		return nil
	})
	if err == nil {
		t.Fatalf("a freshness check inside a mutation window must refuse")
	}
	if !strings.Contains(err.Error(), "not available inside a mutation window") {
		t.Fatalf("expected the typed sentinel as an error, got %v", err)
	}
}

// CRC: crc-BracketContext.md | R85
// The reason Doc does not own this.
func TestDocumentWithNoBracketsCarriesNoLinks(t *testing.T) {
	d, ctx := parse("# A markdown heading\n\nSome prose.\n", 0, &BracketLang{})
	if len(d.Nodes()) != 1 {
		t.Fatalf("an empty table should produce one Text node, got %d", len(d.Nodes()))
	}
	if len(ctx.info) != 0 {
		t.Fatalf("a document with no brackets must carry no links")
	}
}

// CRC: crc-BracketContext.md | R80
// The context carries the language it parsed with, and hands it back.
func TestContextCarriesItsLanguage(t *testing.T) {
	lang := codeLang()
	_, ctx := parse("a {b} c", 0, lang)
	if ctx.Language() != lang {
		t.Fatalf("the context must report the table it parsed with")
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.4 | R152, R153
//
// An opener knows its separators, in document order, and each names it back. This
// forces a REBUILD before asking, because the hazard is not that the parse gets it
// wrong — it is that the parse is the only thing that records it, which nothing
// notices until a structural edit makes the stamp stale.
func TestAnOpenerKnowsItsSeparators(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		opener    string
		want      []string
	}{
		{"a for loop", "for x in a b; do echo $x; done\n", "for", []string{"in", "do"}},
		{"an if chain", "if p; then q; elif r; then s; else t; fi\n", "if",
			[]string{"then", "elif", "then", "else"}},
		{"a group with none", "{ echo hi; }\n", "{", nil},
	} {
		d, ctx := parse(tc.src, 0, &LangShell)
		// Force the independent walk to be what answers.
		_ = d.Mutate(func() error { return nil })
		ctx.rebuild()

		var opener Node
		for _, n := range d.Nodes() {
			if o, ok := n.(*Opener); ok {
				if r, _ := o.Render(); r == tc.opener {
					opener = o
					break
				}
			}
		}
		if opener == nil {
			t.Fatalf("%s: no %q opener in the parse", tc.name, tc.opener)
		}
		var got []string
		for _, sep := range ctx.Separators(opener) {
			r, _ := sep.Render()
			got = append(got, r)
			if ctx.Opener(sep) != opener {
				t.Errorf("%s: separator %q does not name its opener back", tc.name, r)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: separators %v, want %v", tc.name, got, tc.want)
		}
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.5 | R86, R152
//
// Separators refreshes like every other accessor. Found by injection rather than by
// design: TestAnOpenerKnowsItsSeparators calls rebuild itself, so removing the
// refresh from Separators left the whole suite green.
//
// A missing refresh only gives a WRONG answer once the document genuinely differs,
// which is why this removes a separator rather than making some unrelated edit: the
// parse's record still lists it, and only the rebuild the accessor is supposed to
// trigger can notice it is gone.
func TestSeparatorsRefreshesLikeEveryOtherAccessor(t *testing.T) {
	d, ctx := parse("for x in a b; do echo $x; done\n", 0, &LangShell)
	var opener, sep Node
	for _, n := range d.Nodes() {
		if o, ok := n.(*Opener); ok && opener == nil {
			opener = o
		}
		if s, ok := n.(*Separator); ok && sep == nil {
			sep = s
		}
	}
	if opener == nil || sep == nil {
		t.Fatal("expected an opener and a separator in this parse")
	}
	if got := len(ctx.Separators(opener)); got != 2 {
		t.Fatalf("before the edit: %d separators, want 2", got)
	}

	if err := d.Mutate(func() error { return d.Remove(sep) }); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	// No explicit rebuild: the accessor's own refresh is what must notice.
	if got := len(ctx.Separators(opener)); got != 1 {
		t.Errorf("after removing one separator: %d, want 1 — the accessor answered "+
			"from an index the document has moved past", got)
	}
}

// CRC: crc-BracketContext.md | R193
//
// The accessors are TYPED: a consumer never asserts a kind the context already
// knew. The stray `}` is the case the typed nil has to get right.
func TestOpenerAndCloserAreTyped(t *testing.T) {
	d, ctx := parse("a(b)c}", 0, &LangGo)
	var open *Opener
	var stray *Closer
	for _, n := range d.Nodes() {
		switch m := n.(type) {
		case *Opener:
			open = m
		case *Closer:
			stray = m // the last closer seen is the stray `}`
		}
	}
	close := ctx.Closer(open)
	if close == nil || ctx.Opener(close) != open {
		t.Fatalf("the ( ) pair does not agree through the typed accessors")
	}
	if s, _ := close.Render(); s != ")" {
		t.Errorf("closer renders %q, want %q", s, ")")
	}
	if ctx.Opener(stray) != nil {
		t.Errorf("a stray closer has an opener")
	}
}

// CRC: crc-BracketContext.md | R194, R195
//
// innerHTML / outerHTML for a group, named from either end, with the open-at-EOF
// rule. The comment group's closer IS end of input under LangGo, so both texts run
// to the end.
func TestInnerAndOuterText(t *testing.T) {
	d, ctx := parse("x = (a, [b]) // tail", 0, &LangGo)
	var paren, comment *Opener
	for _, n := range d.Nodes() {
		if o, ok := n.(*Opener); ok {
			switch s, _ := o.Render(); s {
			case "(":
				paren = o
			case "//":
				comment = o
			}
		}
	}
	cases := []struct{ name, got, want string }{
		{"inner from opener", ctx.InnerText(paren), "a, [b]"},
		{"inner from closer", ctx.InnerText(ctx.Closer(paren)), "a, [b]"},
		{"outer", ctx.OuterText(paren), "(a, [b])"},
		{"comment inner runs to EOF", ctx.InnerText(comment), " tail"},
		{"comment outer runs to EOF", ctx.OuterText(comment), "// tail"},
		{"not a marker", ctx.InnerText(d.Nodes()[0]), ""},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, c.got, c.want)
		}
	}
	d, ctx = parse("f(a", 0, &LangGo)
	open := d.Nodes()[1].(*Opener)
	if got := ctx.InnerText(open); got != "a" {
		t.Errorf("open group inner: got %q, want %q", got, "a")
	}
	if got := ctx.OuterText(open); got != "(a" {
		t.Errorf("open group outer: got %q, want %q", got, "(a")
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#1.5 | R86, R193
//
// Found by injecting past the alarm list after Item 6.1: removing refresh from the
// typed Opener left both packages green. The edit has to REMOVE a marker — an
// unrelated change leaves the old pairing correct, and a missing refresh would answer
// right for the wrong reason.
func TestOpenerAndCloserRefreshLikeEveryOtherAccessor(t *testing.T) {
	d, ctx := parse("a(b)(c)", 0, &LangGo)
	var opens []*Opener
	var closes []*Closer
	for _, n := range d.Nodes() {
		switch m := n.(type) {
		case *Opener:
			opens = append(opens, m)
		case *Closer:
			closes = append(closes, m)
		}
	}
	if len(opens) != 2 || len(closes) != 2 {
		t.Fatalf("expected two pairs, got %d openers and %d closers", len(opens), len(closes))
	}
	if ctx.Closer(opens[1]) != closes[1] || ctx.Opener(closes[0]) != opens[0] {
		t.Fatal("before the edits: the pairs do not agree")
	}
	if err := d.Mutate(func() error { return d.Remove(closes[1]) }); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	// No explicit rebuild: the accessor's own refresh is what must notice.
	if got := ctx.Closer(opens[1]); got != nil {
		t.Errorf("after removing its closer, Closer(open) = %v, want nil — the accessor "+
			"answered from an index the document has moved past", got)
	}
	if err := d.Mutate(func() error { return d.Remove(opens[0]) }); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if got := ctx.Opener(closes[0]); got != nil {
		t.Errorf("after removing its opener, Opener(close) = %v, want nil — the accessor "+
			"answered from an index the document has moved past", got)
	}
}

// CRC: crc-BracketContext.md | R299
func TestUnclosedNamesTheGroupsThatRanToEndOfInput(t *testing.T) {
	render := func(openers []*Opener) string {
		var b strings.Builder
		for _, o := range openers {
			s, _ := o.Render()
			b.WriteString(s)
		}
		return b.String()
	}
	_, ctx := parse("a(b) `raw", 0, &LangGo)
	if got := render(ctx.Unclosed()); got != "`" {
		t.Errorf("unclosed %q, want the backtick alone", got)
	}
	_, ctx = parse("x{y", 0, &LangGo)
	if got := render(ctx.Unclosed()); got != "{" {
		t.Errorf("unclosed %q, want the brace alone", got)
	}
	_, ctx = parse("(a) [b]", 0, &LangGo)
	if got := ctx.Unclosed(); got != nil {
		t.Errorf("balanced document lists %d unclosed", len(got))
	}
}

// patternClosingLang is a code table whose strings close on patterns that must agree
// with their openers (R358): C++ raw strings and Lua long brackets, beside the three
// code brackets.
func patternClosingLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `R"(?P<delim>[^()\\ ]{0,16})\(`, CloseRegex: `\)(?P<delim>[^()\\ ]{0,16})"`, AllowedInner: []string{}},
		{OpenRegex: `\[(?P<eq>=*)\[`, CloseRegex: `\](?P<eq>=*)\]`, AllowedInner: []string{}},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"{"}, Close: "}"},
		{Open: []string{"["}, Close: "]"},
	}}
}

// rejectingCodeLang is a code table with a run group that rejects longer closes, which
// no shipped code table has: backtick runs beside the three code brackets.
func rejectingCodeLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: "`+", CloseIsOpen: true, RejectLongerCloses: true, AllowedInner: []string{}},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"{"}, Close: "}"},
		{Open: []string{"["}, Close: "]"},
	}}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3.1 | R355
// A run the span rejected ends the span in the parse, so the index ends it there too:
// what follows pairs with the enclosing group, not with a span the parse had closed.
func TestARejectedRunEndsItsGroupInTheIndex(t *testing.T) {
	d, ctx := parse("( ``a```b ) c", 0, rejectingCodeLang())
	ns := d.Nodes()
	render := func(n Node) string {
		if n == nil {
			return "<nil>"
		}
		s, _ := n.Render()
		return s
	}
	got := "<nil>" // a nil *Closer is a non-nil Node, so test it before render sees it
	if c := ctx.Closer(ns[0]); c != nil {
		got = render(c)
	}
	if got != ")" {
		t.Errorf("the paren's closer is %s, want )", got)
	}
	var rest Node // the text after the rejected run, inside the paren again
	for _, n := range ns {
		if render(n) == "b " {
			rest = n
		}
	}
	if got := render(ctx.Enclosing(rest)); got != "(" {
		t.Errorf("the text after the rejected run is enclosed by %s, want (", got)
	}
	var unclosed, unpaired []string
	for _, o := range ctx.Unclosed() {
		unclosed = append(unclosed, render(o))
	}
	for _, c := range ctx.Unpaired() {
		unpaired = append(unpaired, render(c))
	}
	if !slices.Equal(unclosed, []string{"``"}) || !slices.Equal(unpaired, []string{"```"}) {
		t.Errorf("unclosed %q, unpaired %q; want the span alone, and the rejected run alone", unclosed, unpaired)
	}
}

// pairing summarizes a parse as one line: each opener in document order with the closer
// it pairs with, or "-" when unclosed; then the unpaired closers; then the demoted markers.
func pairing(d *Doc, ctx *BracketContext) string {
	var b strings.Builder
	for _, n := range d.Nodes() {
		if o, ok := n.(*Opener); ok {
			s, _ := o.Render()
			c := "-"
			if cl := ctx.Closer(o); cl != nil {
				c, _ = cl.Render()
			}
			fmt.Fprintf(&b, "%s%s ", s, c)
		}
	}
	b.WriteString("|")
	for _, c := range ctx.Unpaired() {
		s, _ := c.Render()
		b.WriteString(" " + s)
	}
	b.WriteString(" |")
	for _, dm := range ctx.Demoted() {
		b.WriteString(" " + dm.Marker)
	}
	return b.String()
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.6 | R356, R357
// A closer of an enclosing group closes it from inside a child, ending the groups in
// between: unclosed, or demoted when they demote; the nearest enclosing group wins; a
// parse-restricted group in between stops the search; a group already closed encloses
// nothing; and Lua's `end` reaches its `if` through an unclosed parenthesis.
func TestAnEnclosingCloserEndsTheGroupsBetween(t *testing.T) {
	code := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">", DemoteUnclosed: true},
		{Open: []string{`"`}, Close: `"`, AllowedInner: []string{"{"}},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"{"}, Close: "}"},
		{Open: []string{"["}, Close: "]"},
	}}
	cases := []struct {
		name, src, want string
		lang            *BracketLang
	}{
		{"one group between", "( { )", "() {- | |", code},
		{"the nearest wins", "( [ ( { ) ]", "(- [] () {- | |", code},
		{"a demoting group between is demoted", "( < ) >", "() | > | <", code},
		{"a restricted group stops the search", `( "{ ) } " )`, `() "" {} | ) |`, code},
		{"a stray with nothing enclosing is stray", "{ } )", "{} | ) |", code},
		{"a closed group no longer encloses", "{ } < } >", "{} <> | } |", code},
		{"Lua's end through a parenthesis", "if x then ( end", "ifend (- | |", &LangLua},
	}
	langs := shippedLangs()
	langs["typescript"], langs["lua"], langs["python"] = &LangTypeScript, &LangLua, &LangPython.BracketLang
	langs["tsx"] = &LangTSX
	for name, lang := range langs {
		p, b := lang.GroupFor("("), lang.GroupFor("{")
		if p == nil || b == nil || p.Restricted() || b.Restricted() {
			continue
		}
		cases = append(cases, struct {
			name, src, want string
			lang            *BracketLang
		}{name + ": one group between", "( { )", "() {- | |", lang})
	}
	for _, c := range cases {
		d, ctx := parse(c.src, 0, c.lang)
		if got := pairing(d, ctx); got != c.want {
			t.Errorf("%s: %q pairs as %q, want %q", c.name, c.src, got, c.want)
		}
		if r, _ := d.Render(); r != c.src {
			t.Errorf("%s: render %q, want the source", c.name, r)
		}
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.4.2 | R358, R360
// A closer that must agree with its opener on named groups: C++ raw strings, Lua long
// brackets and Rust raw strings, where a closer of another delimiter, level or hash
// count is content; and a code-mode template block, where a disagreeing closer can
// still close an enclosing block (R356). Each document round-trips.
func TestAPatternCloserAgreesWithItsOpener(t *testing.T) {
	cpp := &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `(?:u8|u|U|L)?R"(?P<delim>[^()\\ ]{0,16})\(`, CloseRegex: `\)(?P<delim>[^()\\ ]{0,16})"`, AllowedInner: []string{}},
		{Open: []string{`"`}, Close: `"`, Escape: `\`, AllowedInner: []string{}},
		{Open: []string{"("}, Close: ")"},
	}}
	lua := &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `--\[(?P<eq>=*)\[`, CloseRegex: `\](?P<eq>=*)\]`, AllowedInner: []string{}},
		{Open: []string{"--"}, Close: "\n", AllowedInner: []string{}},
		{OpenRegex: `\[(?P<eq>=*)\[`, CloseRegex: `\](?P<eq>=*)\]`, AllowedInner: []string{}},
		{Open: []string{"["}, Close: "]"},
	}}
	rust := &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `r(?P<h>#*)"`, CloseRegex: `"(?P<h>#*)`, AllowedInner: []string{}},
	}}
	tmpl := &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `\{% block (?P<name>\w+) %\}`, CloseRegex: `\{% endblock (?P<name>\w+) %\}`},
	}}
	cases := []struct {
		name, src, want string
		lang            *BracketLang
	}{
		{"C++, empty delimiter", `s = R"( a )";`, `R"()" | |`, cpp},
		{"C++, a closer of another delimiter is content", `R"x( a )" b )x"`, `R"x()x" | |`, cpp},
		{"C++, u8 prefix", `u8R"d( ) )d"`, `u8R"d()d" | |`, cpp},
		{"C++, u, U and L prefixes", `uR"(a)" UR"(b)" LR"(c)"`, `uR"()" UR"()" LR"()" | |`, cpp},
		{"C++, parentheses inside are text", `( R"x( ) )x" )`, `() R"x()x" | |`, cpp},
		{"C++, never closed", `R"x( a )y"`, `R"x(- | |`, cpp},
		{"Lua, level 0", "[[ a ]] b", "[[]] | |", lua},
		{"Lua, level 1 holds a level-0 closer", "[=[ a ]] b ]=] c", "[=[]=] | |", lua},
		{"Lua, level 2 holds a level-1 closer", "[==[ ]=] ]==]", "[==[]==] | |", lua},
		{"Lua, a real closer overlapping a disagreeing one", "[==[ a ]=]==] b", "[==[]==] | |", lua},
		{"Lua, a level-1 comment", "--[=[ x ]] y ]=]", "--[=[]=] | |", lua},
		{"Lua, an index bracket", "t[1]", "[] | |", lua},
		{"Rust, one hash", `r#"a "b" c"#`, `r#""# | |`, rust},
		{"Rust, two hashes hold a one-hash closer", `r##"a "# b"##`, `r##""## | |`, rust},
		{"template, a block closes on its own name", "{% block a %} x {% endblock a %}", "{% block a %}{% endblock a %} | |", tmpl},
		{"template, an enclosing block's closer ends the inner one", "{% block a %}{% block b %}{% endblock a %}", "{% block a %}{% endblock a %} {% block b %}- | |", tmpl},
		{"template, a closer of no open block is text", "{% block a %}{% endblock z %}", "{% block a %}- | |", tmpl},
	}
	for _, c := range cases {
		d, ctx := parse(c.src, 0, c.lang)
		if got := pairing(d, ctx); got != c.want {
			t.Errorf("%s: %q pairs as %q, want %q", c.name, c.src, got, c.want)
		}
		if r, _ := d.Render(); r != c.src {
			t.Errorf("%s: render %q, want the source", c.name, r)
		}
		// The corpus holds no nested blocks, so the independent walk is held to these too.
		closerOf, _, _, _, _ := independentLinks(d, c.lang)
		for _, n := range d.Nodes() {
			if o, ok := n.(*Opener); ok && ctx.Closer(o) != closerOf[o] {
				t.Errorf("%s: the independent walk pairs an opener differently", c.name)
			}
		}
	}
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3 | R360
// A parse only ever emits a pattern closer that agrees, so what R360 guards is an edit:
// a closer replaced with one of another delimiter must not pair with the opener.
func TestAnEditedPatternCloserPairsOnlyIfItAgrees(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `R"(?P<delim>[^()\\ ]{0,16})\(`, CloseRegex: `\)(?P<delim>[^()\\ ]{0,16})"`, AllowedInner: []string{}},
	}}
	d, ctx := parse(`R"x( a )x"`, 0, lang)
	open, _ := d.Nodes()[0].(*Opener)
	closer := ctx.Closer(open)
	if closer == nil {
		t.Fatal("the raw string does not pair before the edit")
	}
	for _, text := range []string{`)y"`, `)x"`} {
		next := NewCloser(text, closer.Location())
		if err := d.Mutate(func() error { return d.Replace(closer, next) }); err != nil {
			t.Fatalf("Mutate: %v", err)
		}
		closer = next
		paired := ctx.Closer(open) == next
		if want := text == `)x"`; paired != want {
			t.Errorf("after replacing the closer with %s: paired %v, want %v", text, paired, want)
		}
	}
}

// ownerEmitter stands for a parser above the bracket parser: where it meets `@` it
// emits the owned group itself — opener, text, closer — and otherwise delegates.
type ownerEmitter struct{ *BracketParser }

func (e ownerEmitter) Parse(st *ParserState) {
	src, pos := st.Src(), st.Pos()
	end := strings.IndexByte(src[pos:], ';')
	if src[pos] != '@' || end < 0 {
		e.BracketParser.Parse(st)
		return
	}
	end += pos
	st.Emit(NewOpener("@", st.At(pos, 1)))
	st.Emit(NewText(src[pos+1:end], st.At(pos+1, end-pos-1)))
	st.Emit(NewCloser(";", st.At(end, 1)))
}

// CRC: crc-BracketContext.md | R392
func TestAGroupAnotherParserEmitsStillPairs(t *testing.T) {
	src := "a @ b ; ( c )"
	e := ownerEmitter{NewBracketParser(ownedLang())}
	d := Parse(src, 0, e)
	ctx := e.Context()
	var at, paren *Opener
	var semi *Closer
	var body Node
	for i, n := range d.Nodes() {
		switch s, _ := n.Render(); {
		case s == "@":
			at, body = n.(*Opener), d.Nodes()[i+1]
		case s == ";":
			semi, _ = n.(*Closer)
		case s == "(":
			paren = n.(*Opener)
		}
	}
	if at == nil || semi == nil || paren == nil {
		t.Fatalf("stream %s", stream(d))
	}
	if ctx.Closer(at) != semi || ctx.Opener(semi) != at {
		t.Errorf("the owned group does not pair")
	}
	if ctx.Enclosing(body) != Node(at) {
		t.Errorf("the owned group's text is not enclosed by its opener")
	}
	if got := ctx.InnerText(at); got != " b " {
		t.Errorf("inner %q, want %q", got, " b ")
	}
	if ctx.Closer(paren) == nil {
		t.Errorf("the parens do not pair")
	}
	if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("unclosed %d, unpaired %d", len(ctx.Unclosed()), len(ctx.Unpaired()))
	}
}

// heredocSources are the sources of the heredoc parser tests, for the agreement check.
var heredocSources = []string{
	"cat <<EOF | while read l; do\nbody don't\nEOF\n\techo \"$l\"\ndone\n",
	"cat <<a | cat <<b\none\na\ntwo\nb\n",
	"cat <<a | (cat <<b)\none\na\ntwo\nb\n",
	"f() {\n\tcat <<-'END'\n\tit's raw\n\tEND\n}\n",
	"cat <<EOF\nEOF\n",
	"cat <<EOF \"a\nb\"\nbody\nEOF\n",
	"cat <<EOF\nEOF x\nEOF\n",
	"cat <<EOF # note\nbody don't\nEOF\nm() { :; }\n",
	"if [ $((1<<2)) ]; then\n  f() { :; }\nfi\nk() { :; }\n",
	"cat <<EOF",
}

// CRC: crc-BracketContext.md | Seq: seq-pair.md#2.3a.2 | R417
//
// An announcement and its body know each other, both ways, nil where there is no link;
// and both accessors refresh as every accessor does. Body is asked FIRST, on a freshly
// attached context, so only its own refresh can build the index it answers from.
func TestAnAnnouncementAndItsBodyKnowEachOther(t *testing.T) {
	d, ctx := parse("cat <<a | (cat <<b)\none\na\ntwo\nb\n", 0, &LangShell)
	as := announcements(d)
	if len(as) != 2 {
		t.Fatalf("%d announcements, want 2", len(as))
	}
	ba, bb := ctx.Body(as[0]), ctx.Body(as[1])
	if ba == nil || bb == nil || ba == bb {
		t.Fatalf("bodies %v, %v: want two distinct openers", ba, bb)
	}
	if d.IndexOf(ba) > d.IndexOf(bb) {
		t.Errorf("a's body comes after b's")
	}
	if ctx.Announcement(ba) != as[0] || ctx.Announcement(bb) != as[1] {
		t.Errorf("a body does not know its own announcement")
	}
	for _, n := range d.Nodes() {
		if o, ok := n.(*Opener); ok && o.text == "(" && ctx.Announcement(o) != nil {
			t.Errorf("the ( opener has an announcement")
		}
	}
	if err := d.Mutate(func() error { return d.Remove(as[1]) }); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	// No explicit rebuild: the accessor's own refresh is what must notice.
	if got := ctx.Announcement(bb); got != nil {
		t.Errorf("after removing <<b, its body's announcement is %v, want nil — the accessor "+
			"answered from an index the document has moved past", got)
	}
}
