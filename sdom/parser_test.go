// CRC: crc-BracketParser.md | R57, R294, R71, R72, R73, R74, R75, R76, R77, R407-415
package sdom

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

// parse drives a BracketParser over src and hands back the document with the
// context it filled — the pair every test here wants, which the API deliberately
// splits so that no caller type-asserts a context back out of a return value.
func parse(src string, base int, lang *BracketLang) (*Doc, *BracketContext) {
	bp := NewBracketParser(lang)
	return Parse(src, base, bp), bp.Context()
}

// stream renders a document's node array compactly for assertions: O/C/S for the
// marker kinds, T for text, each followed by its quoted bytes.
func stream(d *Doc) string { return nodeStream(d.Nodes()) }

// nodeStream is the same rendering for any node list, including the child lists
// that never become a document of their own.
func nodeStream(nodes []Node) string {
	var b strings.Builder
	for i, n := range nodes {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch n.(type) {
		case *Opener:
			b.WriteByte('O')
		case *Closer:
			b.WriteByte('C')
		case *Separator:
			b.WriteByte('S')
		case *Announcement:
			b.WriteByte('A')
		default:
			b.WriteByte('T')
		}
		s, _ := n.Render()
		fmt.Fprintf(&b, "%q", s)
	}
	return b.String()
}

func codeLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"{"}, Close: "}"},
	}}
}

// assertStream parses src with lang and checks the whole node stream against
// want, returning the document for any further assertions.
func assertStream(t *testing.T, lang *BracketLang, src, want string) *Doc {
	t.Helper()
	d, _ := parse(src, 0, lang)
	if got := stream(d); got != want {
		t.Errorf("%q:\n  got  %s\n  want %s", src, got, want)
	}
	return d
}

// checkCovers asserts the two properties a lossless parse always has: the
// document renders back to src byte for byte, and its nodes tile src in order
// with no gap and no overlap. what names the case in a failure.
func checkCovers(t *testing.T, d *Doc, src, what string) {
	t.Helper()
	if got, err := d.Render(); err != nil || got != src {
		t.Fatalf("%s: round-trip failed (err %v)", what, err)
	}
	next := 0
	for i, n := range d.Nodes() {
		l := n.Location()
		if l.Offset() != next {
			t.Fatalf("%s: node %d at %d, the previous node ended at %d", what, i, l.Offset(), next)
		}
		next = l.Offset() + l.Length()
	}
	if next != len(src) {
		t.Fatalf("%s: tiling ends at %d, the source is %d bytes", what, next, len(src))
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.5 | R77
// The nesting lives on the call stack and is absent from the data.
func TestOpenerContentsAndCloserAreSiblings(t *testing.T) {
	d := assertStream(t, codeLang(), "a {b {c} d} e",
		`T"a " O"{" T"b " O"{" T"c" C"}" T" d" C"}" T" e"`)
	for i, n := range d.Nodes() {
		if len(n.Kids()) != 0 {
			t.Fatalf("node %d has %d children; the array is flat", i, len(n.Kids()))
		}
	}
}

// CRC: crc-BracketGroup.md | R71
// The rule that separates a word bracket from a substring.
func TestWordMarkersRespectBoundaries(t *testing.T) {
	words := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"do"}, Close: "fi"},
		{Open: []string{"begin"}, Close: "end"},
	}}
	assertStream(t, words, "download do file fi begin_ end",
		`T"download " O"do" T" file " C"fi" T" begin_ " C"end"`)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.3.3 | R72
func TestSeparatorsOnlyInsideTheirGroup(t *testing.T) {
	d, _ := parse("else if x then y else z fi", 0, &LangShell)
	got := stream(d)
	if strings.Count(got, `S"else"`) != 1 {
		t.Fatalf("expected exactly one separator else; got\n  %s", got)
	}
	if !strings.HasPrefix(got, `T"else "`) {
		t.Fatalf("the leading bare else must be text; got\n  %s", got)
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.1 | R73
// The any-close fallback keeps an unbalanced file parsable.
func TestStrayCloserLandsAsABracket(t *testing.T) {
	assertStream(t, codeLang(), "a } b", `T"a " C"}" T" b"`)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.2 | R74
// The guarantee that makes unknown input safe.
func TestTheParseNeverStalls(t *testing.T) {
	src := "$ \x00 \xff\xfe unknown ~`!@#%^&*"
	d, _ := parse(src, 0, codeLang())
	if got, err := d.Render(); err != nil || got != src {
		t.Fatalf("unrecognized input must still round-trip (err %v)", err)
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4 | R75
// An unbalanced file drops no bytes.
func TestUnclosedGroupClosesAtEndOfInput(t *testing.T) {
	for _, src := range []string{"func f() {", `s := "unterminated`, "// trailing", "`raw"} {
		d, _ := parse(src, 0, &LangGo)
		checkCovers(t, d, src, fmt.Sprintf("%q", src))
	}
}

// CRC: crc-BracketParser.md | R76
// A text run is everything between two markers, whitespace included.
func TestWhitespaceFoldsIntoText(t *testing.T) {
	assertStream(t, codeLang(), "{ a  b\n  c }", `O"{" T" a  b\n  c " C"}"`)
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#2.2 | R294
// The property that makes strings and comments the same case.
func TestNothingInsideARestrictedGroupIsRecognized(t *testing.T) {
	cases := []struct{ src, want string }{
		{`"a { b // c"`, `O"\"" T"a { b // c" C"\""`},
		{"// a \"b\" { c\n", `O"//" T" a \"b\" { c" C"\n"`},
		{`/* a "b" // c */`, `O"/*" T" a \"b\" // c " C"*/"`},
	}
	for _, c := range cases {
		assertStream(t, &LangGo, c.src, c.want)
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#2.2.2 | R61
// An escaped closer must not close — and disabling the escape must change that,
// or the escape is doing nothing.
func TestEscapeConsumesItselfAndTheNextByte(t *testing.T) {
	const src = `"a\"b"`
	// The two tables differ in the escape and in nothing else.
	stringLang := func(escape string) *BracketLang {
		return &BracketLang{Brackets: []BracketGroup{
			{Open: []string{`"`}, Close: `"`, Escape: escape, AllowedInner: []string{}},
		}}
	}
	withEsc := assertStream(t, stringLang(`\`), src, `O"\"" T"a\\\"b" C"\""`)
	withoutEsc, _ := parse(src, 0, stringLang(""))
	if stream(withEsc) == stream(withoutEsc) {
		t.Fatalf("disabling the escape changed nothing, so the escape does nothing")
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#2.2.3 | R64
// The escape hatch that makes interpolation work.
func TestAllowedInnerReachesBackIntoCodeMode(t *testing.T) {
	assertStream(t, &LangJavaScript, "`text ${a + b} more`",
		"O\"`\" T\"text \" O\"${\" T\"a + b\" C\"}\" T\" more\" C\"`\"")
}

// CRC: crc-BracketGroup.md | R66
// The dual, and the reason it is not optional.
func TestAllowedParentSuppressesOutsideItsContext(t *testing.T) {
	top, _ := parse("${x}", 0, &LangJavaScript)
	if got, want := stream(top), `T"$" O"{" T"x" C"}"`; got != want {
		t.Fatalf("at top level ${ must be a $ then a {:\n  got  %s\n  want %s", got, want)
	}
	inner, _ := parse("`${x}`", 0, &LangJavaScript)
	if !strings.Contains(stream(inner), `O"${"`) {
		t.Fatalf("inside a template ${ must open an interpolation; got\n  %s", stream(inner))
	}
}

// CRC: crc-BracketParser.md | R57
//
// The failure nothing else can see: a sub-schema that quietly stops recognizing
// something falls back to opaque text, which loses no bytes and breaks no
// round-trip. Only counting what you expected to find sees it.
//
// Counted PER MARKER, not per kind. A tally of "five openers" is blind to one
// marker being replaced by another — measured 2026-08-30, when reordering
// LangPascal stopped "(*" being recognized and the kind counts did not move,
// because a bare "(" took its place.
func TestRecognitionCountPerLanguage(t *testing.T) {
	cases := []struct {
		name string
		lang *BracketLang
		src  string
		want map[string]int // "O(*" -> 1, keyed by kind letter and marker text
	}{
		{"go", &LangGo, "func f(a int) {\n\t// c\n\ts := \"x\"\n\treturn `r`\n}\n",
			map[string]int{"O(": 1, "C)": 1, "O{": 1, "C}": 1, "O//": 1, "C\n": 1,
				`O"`: 1, `C"`: 1, "O`": 1, "C`": 1}},
		{"shell", &LangShell, "if a; then b; else c; fi\nwhile x; do download; done\n",
			map[string]int{"Oif": 1, "Sthen": 1, "Selse": 1, "Cfi": 1,
				"Owhile": 1, "Sdo": 1, "Cdone": 1}},
		{"pascal", &LangPascal, "begin { c } writeln('s'); (* o *) end",
			map[string]int{"Obegin": 1, "Cend": 1, "O{": 1, "C}": 1,
				"O'": 1, "C'": 1, "O(": 1, "C)": 1, "O(*": 1, "C*)": 1}},
		{"js", &LangJavaScript, "let x = `a ${b + `c ${d}`} e`; // ${no}\n",
			map[string]int{"O`": 2, "C`": 2, "O${": 2, "C}": 2, "O//": 1, "C\n": 1}},
	}
	for _, c := range cases {
		d, _ := parse(c.src, 0, c.lang)
		got := map[string]int{}
		for _, n := range d.Nodes() {
			var kind string
			switch n.(type) {
			case *Opener:
				kind = "O"
			case *Closer:
				kind = "C"
			case *Separator:
				kind = "S"
			default:
				continue
			}
			text, _ := n.Render()
			got[kind+text]++
		}
		for marker, want := range c.want {
			if got[marker] != want {
				t.Errorf("%s: recognized %d of %q, expected %d\n  %s",
					c.name, got[marker], marker, want, stream(d))
			}
		}
	}
}

// CRC: crc-BracketParser.md | R57, R77
// Parsing models far more than Text did, and still loses nothing.
func TestByteRoundTripPerLanguageOverTheCorpus(t *testing.T) {
	langs := shippedLangs()
	for path, src := range corpus(t) {
		for name, lang := range langs {
			d, _ := parse(src, 0, lang)
			checkCovers(t, d, src, fmt.Sprintf("%s under %s", path, name))
		}
	}
}

// runLang is one pattern group: a run of backticks closing on a run of its own length;
// runs of other lengths inside are content.
func runLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: "`+", CloseIsOpen: true, AllowedInner: []string{}},
	}}
}

// rejectLang is runLang with longer runs rejected: a run longer than the opener is an
// unbalanced closer that ends the span, not content.
func rejectLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: "`+", CloseIsOpen: true, RejectLongerCloses: true, AllowedInner: []string{}},
	}}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.4 | R309, R310
func TestRejectLongerClosesEndsTheGroupOnALongerRun(t *testing.T) {
	// Shorter runs inside are content either way; a longer one is a closer that pairs
	// with nothing, and what follows opens afresh.
	assertStream(t, rejectLang(), "```` ` `` ````", "O\"````\" T\" ` `` \" C\"````\"")
	assertStream(t, rejectLang(), "``a```b`` c", "O\"``\" T\"a\" C\"```\" T\"b\" O\"``\" T\" c\"")
	_, ctx := parse("``a```b`` c", 0, rejectLang())
	if u := ctx.Unpaired(); len(u) != 1 {
		t.Errorf("%d unpaired closers, want the three-run alone", len(u))
	} else if s, _ := u[0].Render(); s != "```" {
		t.Errorf("unpaired %q, want the three-run", s)
	}
	// The rejected span's opener has no closer either — never closed — so two openers
	// are listed: the one the three-run ended, and the trailing one.
	if u := ctx.Unclosed(); len(u) != 2 {
		t.Errorf("%d unclosed openers, want the rejected span's and the trailing one", len(u))
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.4 | R291, R292, R309
func TestARunClosesOnlyWithARunOfItsOwnLength(t *testing.T) {
	assertStream(t, runLang(), "``a ` b`` x", "O\"``\" T\"a ` b\" C\"``\" T\" x\"")
	assertStream(t, runLang(), "```` ``` ````", "O\"````\" T\" ``` \" C\"````\"")
	assertStream(t, runLang(), "``a```b`` c", "O\"``\" T\"a```b\" C\"``\" T\" c\"")
	assertStream(t, runLang(), "a ``b``", "T\"a \" O\"``\" T\"b\" C\"``\"")
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.4 | R291
func TestTheCloserIsTheOpenersOwnBytes(t *testing.T) {
	quotes := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{`"`, "'"}, CloseIsOpen: true, AllowedInner: []string{}},
	}}
	assertStream(t, quotes, `"a'b" 'c"d'`, `O"\"" T"a'b" C"\"" T" " O"'" T"c\"d" C"'"`)
}

// CRC: crc-BracketGroup.md | R292, R309
func TestAPatternOpenerHonoursWordBoundariesAndItsEdges(t *testing.T) {
	xs := &BracketLang{Brackets: []BracketGroup{{OpenRegex: "x+", CloseIsOpen: true}}}
	assertStream(t, xs, "xx a xx xxa axx", `O"xx" T" a " C"xx" T" xxa axx"`)
	// Flanking as a table entry: a run of asterisks opens only before non-whitespace and
	// closes only after it, and the group names itself so emphasis nests.
	em := &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: `\*+`, CloseIsOpen: true, AfterOpen: `\S`, BeforeClose: `\S`, AllowedInner: []string{`\*+`}},
	}}
	assertStream(t, em, "**a **b** c** 2 * 3", `O"**" T"a " O"**" T"b" C"**" T" c" C"**" T" 2 * 3"`)
	assertStream(t, em, "**a *b* c**", `O"**" T"a " O"*" T"b" C"*" T" c" C"**"`)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#2.2.3 | R294, R295
func TestAllowedInnerNamesAGroup(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">", AllowedInner: []string{"`+"}},
		{OpenRegex: "`+", CloseIsOpen: true, AllowedInner: []string{}},
	}}
	assertStream(t, lang, "<``a`` `b`>", "O\"<\" O\"``\" T\"a\" C\"``\" T\" \" O\"`\" T\"b\" C\"`\" C\">\"")
}

// recovered runs f and hands back what it panicked with, or nil. A table that cannot
// be constructed panics, so the tests of that behaviour read the panic as a value
// instead of each wrapping a deferred recover of its own.
func recovered(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return
}

// CRC: crc-BracketLang.md | R296
func TestAContradictoryTablePanicsAtConstruction(t *testing.T) {
	cases := map[string]BracketGroup{
		"Open and OpenRegex":      {Open: []string{"a"}, OpenRegex: "a+", Close: "b"},
		"CloseIsOpen contradicts": {Open: []string{"a"}, Close: "b", CloseIsOpen: true},
		"OpenRegex":               {OpenRegex: "(", CloseIsOpen: true},
	}
	for want, g := range cases {
		r := recovered(func() { NewBracketParser(&BracketLang{Brackets: []BracketGroup{g}}) })
		if r == nil {
			t.Errorf("%s: constructed without panicking", want)
			continue
		}
		if msg := fmt.Sprint(r); !strings.Contains(msg, want) || !strings.Contains(msg, "group 0") {
			t.Errorf("%s: panic %q does not name the error and the group", want, msg)
		}
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.1 | R297
func TestTheAnyCloseFallbackIgnoresCloseIsOpenGroups(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"|"}, CloseIsOpen: true},
		{Open: []string{"{"}, Close: "}"},
	}}
	assertStream(t, lang, "a } |b", `T"a " C"}" T" " O"|" T"b"`)
}

// demoteLang is a table with one demoting code-mode group and one plain group, for
// the demotion tests: `<` … `>` demotes, `{` … `}` does not.
func demoteLang(bound bool) *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BlankLineBound: bound},
		{Open: []string{"{"}, Close: "}"},
	}}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4 | R346, R349
// An opener never closed is demoted to text, the markers it enclosed are read, and the
// demotion is recorded; a group without the flag stays unclosed.
func TestAnOpenerNeverClosedIsDemotedToText(t *testing.T) {
	d, ctx := parse("a <b {c} d", 0, demoteLang(false))
	if got := stream(d); got != `T"a <b " O"{" T"c" C"}" T" d"` {
		t.Errorf("stream %s", got)
	}
	if len(ctx.Unclosed()) != 0 {
		t.Errorf("unclosed %d, want none", len(ctx.Unclosed()))
	}
	dm := ctx.Demoted()
	if len(dm) != 1 || dm[0].Marker != "<" || dm[0].Offset != 2 {
		t.Fatalf("demoted %+v, want `<` at offset 2", dm)
	}
	if s, _ := dm[0].Run.Render(); s != "a <b " {
		t.Errorf("run %q, want the run the marker was folded into", s)
	}
	d, ctx = parse("a {b <c> d", 0, demoteLang(false))
	if got := stream(d); got != `T"a " O"{" T"b " O"<" T"c" C">" T" d"` {
		t.Errorf("stream %s", got)
	}
	if u := ctx.Unclosed(); len(u) != 1 || len(ctx.Demoted()) != 0 {
		t.Errorf("want `{` unclosed and nothing demoted: %d unclosed, %d demoted", len(u), len(ctx.Demoted()))
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.3 | R346
// The rewind returns to the enclosing loop, so the enclosing group's closer inside the
// demoted one is found.
func TestADemotedGroupIsReReadInTheEnclosingMode(t *testing.T) {
	d, ctx := parse("{a <b} c", 0, demoteLang(false))
	if got := stream(d); got != `O"{" T"a <b" C"}" T" c"` {
		t.Errorf("stream %s", got)
	}
	if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("want everything paired: %d unclosed, %d unpaired", len(ctx.Unclosed()), len(ctx.Unpaired()))
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#3.4.1 | R347
// A BlankLineBound group ends unclosed at a blank line; without the flag it runs on.
func TestABlankLineBoundsADemotingGroup(t *testing.T) {
	src := "a <b\n\nc> d"
	d, ctx := parse(src, 0, demoteLang(true))
	if got := stream(d); got != `T"a <b\n\nc" C">" T" d"` {
		t.Errorf("bounded stream %s", got)
	}
	if len(ctx.Demoted()) != 1 || len(ctx.Unpaired()) != 1 {
		t.Errorf("want `<` demoted and `>` stray: %d demoted, %d unpaired", len(ctx.Demoted()), len(ctx.Unpaired()))
	}
	// A bare newline is not a bound: the group pairs across it.
	if _, ctx = parse("a <b\nc> d", 0, demoteLang(true)); len(ctx.Demoted()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("bare newline: %d demoted, %d unpaired, want a pair", len(ctx.Demoted()), len(ctx.Unpaired()))
	}
	d, ctx = parse(src, 0, demoteLang(false))
	if got := stream(d); got != `T"a " O"<" T"b\n\nc" C">" T" d"` {
		t.Errorf("unbounded stream %s", got)
	}
	if len(ctx.Demoted()) != 0 {
		t.Errorf("unbounded: %d demoted, want none", len(ctx.Demoted()))
	}
	// R353: with the line-head exemption the mid-line opener is a span and demotes; the
	// indented line-head one is a fence and pairs across the blank line.
	fence := demoteLang(true)
	fence.Brackets[0].LineHeadUnbound = true
	if _, ctx = parse(src, 0, fence); len(ctx.Demoted()) != 1 {
		t.Errorf("exempt, mid-line: %d demoted, want the span", len(ctx.Demoted()))
	}
	d, ctx = parse("  <b\n\nc> d", 0, fence)
	if got := stream(d); got != `T"  " O"<" T"b\n\nc" C">" T" d"` || len(ctx.Demoted()) != 0 {
		t.Errorf("exempt, line head: stream %s, %d demoted, want a fence", got, len(ctx.Demoted()))
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#3.4.1 | R480, R482
// A BoundBefore group ends unclosed at a newline whose next line begins with a match, in
// code mode and restricted alike; a line that only holds a match further on bounds nothing,
// and neither does any line without the field. A fence takes no such bound.
func TestALineBeginningWithTheBoundPatternBoundsADemotingGroup(t *testing.T) {
	for _, restricted := range []bool{false, true} {
		lang := func(before string) *BracketLang {
			l := demoteLang(true)
			l.Brackets[0].BoundBefore = before
			if restricted {
				l.Brackets[0].AllowedInner = []string{}
			}
			return l
		}
		for _, src := range []string{"a <b\n- c> d", "a <b\n\t - c> d"} {
			d, ctx := parse(src, 0, lang(`[ \t]*- `))
			// The stray closer lands as a bracket in code mode; a restricted group's closer
			// is no bracket outside it, so there the line is text whole.
			want := fmt.Sprintf("T%q C\">\" T\" d\"", strings.TrimSuffix(src, "> d"))
			if restricted {
				want = fmt.Sprintf("T%q", src)
			}
			if got := stream(d); got != want {
				t.Errorf("restricted %v, %q: stream %s, want %s", restricted, src, got, want)
			}
			if dm := ctx.Demoted(); len(dm) != 1 || dm[0].Marker != "<" || dm[0].Offset != 2 {
				t.Errorf("restricted %v, %q: demoted %+v, want `<` at offset 2", restricted, src, dm)
			}
			// The same source without the field pairs across the line.
			if _, ctx = parse(src, 0, lang("")); len(ctx.Demoted()) != 0 || len(ctx.Unpaired()) != 0 {
				t.Errorf("restricted %v, %q, no field: %d demoted, %d unpaired, want a pair", restricted, src, len(ctx.Demoted()), len(ctx.Unpaired()))
			}
		}
		// The pattern is anchored at the line's first byte: a match further along the next
		// line, or on the opener's own line, is not a bound.
		for _, src := range []string{"a <b\nc - d> e", "a <b\n-c> d", "- a <b - c> d"} {
			if _, ctx := parse(src, 0, lang(`[ \t]*- `)); len(ctx.Demoted()) != 0 || len(ctx.Unpaired()) != 0 {
				t.Errorf("restricted %v, %q: %d demoted, %d unpaired, want a pair", restricted, src, len(ctx.Demoted()), len(ctx.Unpaired()))
			}
		}
		// R482: an opener at a line head is a fence and holds the line; mid-line it is a span.
		fence := lang(`[ \t]*- `)
		fence.Brackets[0].LineHeadUnbound = true
		if _, ctx := parse("  <b\n- c> d", 0, fence); len(ctx.Demoted()) != 0 || len(ctx.Unpaired()) != 0 {
			t.Errorf("restricted %v, fence: %d demoted, %d unpaired, want a pair", restricted, len(ctx.Demoted()), len(ctx.Unpaired()))
		}
		if _, ctx := parse("a <b\n- c> d", 0, fence); len(ctx.Demoted()) != 1 {
			t.Errorf("restricted %v, exempt but mid-line: %d demoted, want the span", restricted, len(ctx.Demoted()))
		}
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#3.4.1 | R480
// A group bounded inside a group that the same line bounds: both demote, each recorded
// once, and the line they stopped at is read by the enclosing loop.
func TestALineBoundsEveryOpenGroupThatNamesIt(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BlankLineBound: true, BoundBefore: "- "},
		{Open: []string{"["}, Close: "]", DemoteUnclosed: true, BlankLineBound: true, BoundBefore: "- "},
		{Open: []string{"{"}, Close: "}"},
	}}
	d, ctx := parse("a <b [c\n- {d}] e> f", 0, lang)
	if got := stream(d); got != `T"a <b [c\n- " O"{" T"d" C"}" C"]" T" e" C">" T" f"` {
		t.Errorf("stream %s", got)
	}
	dm := ctx.Demoted()
	if len(dm) != 2 || dm[0].Marker != "<" || dm[1].Marker != "[" {
		t.Errorf("demoted %+v, want `<` then `[`", dm)
	}
}

// CRC: crc-BracketContext.md | Seq: seq-parse.md#3.4.2 | R349
// A demotion inside a group later demoted itself is recorded once, by the outer re-parse.
func TestADemotionInsideADemotedGroupIsRecordedOnce(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">", DemoteUnclosed: true, AllowedInner: []string{"<"}},
	}}
	d, ctx := parse("a <b <c d", 0, lang)
	if got := stream(d); got != `T"a <b <c d"` {
		t.Errorf("stream %s", got)
	}
	dm := ctx.Demoted()
	if len(dm) != 2 || dm[0].Offset != 2 || dm[1].Offset != 5 || dm[0].Run != dm[1].Run {
		t.Errorf("demoted %+v, want two records at offsets 2 and 5 in one run", dm)
	}
}

// CRC: crc-ParserState.md | R350
// After a rewind to a Text the re-read bytes extend it; after a rewind to a marker they
// start a new run.
func TestTheRewindKeepsTheLiveRunTrue(t *testing.T) {
	d, _ := parse("ab <cd", 0, demoteLang(false))
	if got := stream(d); got != `T"ab <cd"` {
		t.Errorf("stream %s, want one run", got)
	}
	d, _ = parse("{}<cd", 0, demoteLang(false))
	if got := stream(d); got != `O"{" C"}" T"<cd"` {
		t.Errorf("stream %s, want a fresh run after the marker", got)
	}
}

// CRC: crc-BracketLang.md | R354, R359
func TestCheckReturnsWhatConstructionPanicsWith(t *testing.T) {
	bad := map[string]BracketGroup{
		"Open and OpenRegex":             {Open: []string{"a"}, OpenRegex: "a+", Close: "b"},
		"CloseIsOpen contradicts":        {Open: []string{"a"}, Close: "b", CloseIsOpen: true},
		"OpenRegex":                      {OpenRegex: "(", CloseIsOpen: true},
		"BlankLineBound":                 {Open: []string{"<"}, Close: ">", BlankLineBound: true},
		"LineHeadUnbound":                {Open: []string{"<"}, Close: ">", DemoteUnclosed: true, LineHeadUnbound: true},
		"BoundBefore needs":              {Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BoundBefore: "- "},
		"BoundBefore compiles":           {Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BlankLineBound: true, BoundBefore: "("},
		"CloseRegex with Close":          {Open: []string{"a"}, Close: "b", CloseRegex: "c"},
		"CloseRegex with CloseIsOpen":    {Open: []string{"a"}, CloseIsOpen: true, CloseRegex: "c"},
		"CloseRegex compiles":            {Open: []string{"a"}, CloseRegex: "("},
		"CloseRegex names differ":        {OpenRegex: `a(?P<x>b)`, CloseRegex: `c(?P<y>d)`},
		"CloseRegex names, Open literal": {Open: []string{"a"}, CloseRegex: `(?P<x>b)`},
		"CloseRegex names one fewer":     {OpenRegex: `a(?P<x>b)(?P<y>c)`, CloseRegex: `d(?P<x>e)`},
	}
	for name, g := range bad {
		lang := &BracketLang{Brackets: []BracketGroup{g}}
		err := lang.Check()
		r := recovered(func() { NewBracketParser(lang) })
		if err == nil || r == nil || err.Error() != fmt.Sprint(r) {
			t.Errorf("%s: Check %v, panic %v, want the same error from both", name, err, r)
		}
	}
	langs := shippedLangs()
	langs["typescript"], langs["lua"], langs["tsx"] = &LangTypeScript, &LangLua, &LangTSX
	for name, lang := range langs {
		if err := lang.Check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A plain pattern closer under a literal opener, and two patterns naming the same
	// groups, are sound.
	for _, g := range []BracketGroup{
		{Open: []string{"a"}, CloseRegex: "b+"},
		{OpenRegex: `a(?P<x>b)(?P<y>c)`, CloseRegex: `d(?P<y>c)(?P<x>b)`},
	} {
		if err := (&BracketLang{Brackets: []BracketGroup{g}}).Check(); err != nil {
			t.Errorf("a sound pattern closer: %v", err)
		}
	}
	if err := LangPython.Check(); err != nil {
		t.Errorf("python, through the embedding: %v", err)
	}
	indent := IndentLang{BracketLang: BracketLang{Brackets: []BracketGroup{bad["OpenRegex"]}}}
	if err := indent.Check(); err == nil {
		t.Error("an IndentLang with a bad group checks clean")
	}
}

// elispChars is mini-spec's Emacs Lisp character literal, whose ? opens only at the start
// of a token, with a paren group and a restricted vector that allows it inside, naming it
// by its opener or its pattern (R295).
func elispChars(char BracketGroup) *BracketLang {
	name := char.OpenRegex
	if name == "" {
		name = char.Open[0]
	}
	char.AllowedInner = []string{}
	char.CloseRegex = `\\(?:[CMSHsA]-|\^)*(?:\\.|.)|[^\\]`
	char.BeforeOpen = `[\s()\[\]'`+"`"+`,#]`
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"["}, Close: "]", AllowedInner: []string{name}},
		char,
	}}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.1, seq-parse.md#2.2.3 | R362
func TestBeforeOpenFlanksAnOpenerWhereverItIsMatched(t *testing.T) {
	for name, char := range map[string]BracketGroup{
		"Open":      {Open: []string{"?"}},
		"OpenRegex": {OpenRegex: `\?`},
	} {
		lang := elispChars(char)
		d, bc := parse(`(eq c ?\))`, 0, lang)
		if got, want := stream(d), `O"(" T"eq c " O"?" C"\\)" C")"`; got != want {
			t.Errorf("%s: stream %s, want %s", name, got, want)
		}
		if n := d.Nodes(); bc.Closer(n[0]) != n[4] || bc.Closer(n[2]) != n[3] {
			t.Errorf("%s: the outer parens do not pair around the char literal", name)
		}
		for src, want := range map[string]string{
			`(f-exists? x)`: `O"(" T"f-exists? x" C")"`,
			`?a`:            `O"?" C"a"`,
			`[a? ?]]`:       `O"[" T"a? " O"?" C"]" C"]"`,
		} {
			d, _ := parse(src, 0, lang)
			if got := stream(d); got != want {
				t.Errorf("%s: %s: stream %s, want %s", name, src, got, want)
			}
		}
	}
}

// CRC: crc-BracketLang.md | R296, R362
func TestABeforeOpenThatDoesNotCompileIsAConstructionError(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{{Open: []string{"?"}, Close: "?", BeforeOpen: "("}}}
	err := lang.Check()
	r := recovered(func() { NewBracketParser(lang) })
	if err == nil || !strings.Contains(err.Error(), "BeforeOpen") || fmt.Sprint(r) != err.Error() {
		t.Errorf("Check %v, panic %v, want the same error naming BeforeOpen", err, r)
	}
}

// CRC: crc-BracketGroup.md | R481
func TestBoundBeforeWithoutBlankLineBoundOrNotCompilingPanics(t *testing.T) {
	cases := map[string]BracketGroup{
		"BoundBefore needs BlankLineBound": {Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BoundBefore: "- "},
		"BoundBefore:":                     {Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BlankLineBound: true, BoundBefore: "("},
	}
	for want, g := range cases {
		r := recovered(func() { NewBracketParser(&BracketLang{Brackets: []BracketGroup{g}}) })
		if r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want one naming %s", r, want)
		}
	}
	ok := BracketGroup{Open: []string{"<"}, Close: ">", DemoteUnclosed: true, BlankLineBound: true, BoundBefore: "- "}
	if r := recovered(func() { NewBracketParser(&BracketLang{Brackets: []BracketGroup{ok}}) }); r != nil {
		t.Errorf("a well-formed BoundBefore panicked: %v", r)
	}
}

// CRC: crc-BracketGroup.md | R348
func TestBlankLineBoundWithoutDemoteUnclosedPanics(t *testing.T) {
	cases := map[string]BracketGroup{
		"BlankLineBound":  {Open: []string{"<"}, Close: ">", BlankLineBound: true},
		"LineHeadUnbound": {Open: []string{"<"}, Close: ">", DemoteUnclosed: true, LineHeadUnbound: true},
	}
	for want, g := range cases {
		r := recovered(func() { NewBracketParser(&BracketLang{Brackets: []BracketGroup{g}}) })
		if r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want one naming %s", r, want)
		}
	}
}

// slashLang is a paren group and a raw slash group flanked by the token before it, read
// past whitespace — a regex literal in miniature.
func slashLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"/"}, Close: "/", AllowedInner: []string{}, BeforeOpen: `[=(]`,
			BeforeOpenSkipsSpace: true, DemoteUnclosed: true, LineBound: true},
		{Open: []string{"("}, Close: ")"},
	}}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.1 | R458
// BeforeOpenSkipsSpace reads the last non-whitespace rune, across a newline, and the start
// of input satisfies it; after an operand the slash divides.
func TestBeforeOpenSkipsSpaceReadsPastWhitespace(t *testing.T) {
	for src, want := range map[string]bool{
		"x = /a/":     true,
		"x =\n  /a/":  true,
		"f( /a/ )":    true,
		"/a/":         true,
		"a / b / c":   false,
		"(a) / b / c": false,
	} {
		d, _ := parse(src, 0, slashLang())
		got := strings.Contains(stream(d), `O"/" T"a" C"/"`)
		if got != want {
			t.Errorf("%q: slash group %v, want %v — %s", src, got, want, stream(d))
		}
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#3.4.1 | R373
// A LineBound group ends unclosed at a newline and is demoted, giving its line back.
func TestALineBoundEndsAGroupAtANewline(t *testing.T) {
	lang := func(line bool) *BracketLang {
		return &BracketLang{Brackets: []BracketGroup{
			{Open: []string{"<"}, Close: ">", DemoteUnclosed: true, LineBound: line},
			{Open: []string{"("}, Close: ")"},
		}}
	}
	src := "a < b\n(c) > d"
	d, ctx := parse(src, 0, lang(true))
	if got := stream(d); got != `T"a < b\n" O"(" T"c" C")" T" " C">" T" d"` || len(ctx.Demoted()) != 1 {
		t.Errorf("bounded: stream %s, %d demoted, want `<` demoted, `(c)` paired and `>` stray", got, len(ctx.Demoted()))
	}
	d, _ = parse(src, 0, lang(false))
	if got := stream(d); got != `T"a " O"<" T" b\n" O"(" T"c" C")" T" " C">" T" d"` {
		t.Errorf("unbounded: stream %s, want `<` closing on the next line", got)
	}
	for _, line := range []bool{true, false} {
		if d, _ := parse("a <b> c", 0, lang(line)); stream(d) != `T"a " O"<" T"b" C">" T" c"` {
			t.Errorf("one line, LineBound %v: %s", line, stream(d))
		}
	}
}

// CRC: crc-BracketLang.md | R374
func TestLineBoundAndSkipsSpaceNeedTheirPartners(t *testing.T) {
	for want, g := range map[string]BracketGroup{
		"LineBound":            {Open: []string{"<"}, Close: ">", LineBound: true},
		"BeforeOpenSkipsSpace": {Open: []string{"<"}, Close: ">", BeforeOpenSkipsSpace: true},
	} {
		lang := &BracketLang{Brackets: []BracketGroup{g}}
		err := lang.Check()
		r := recovered(func() { NewBracketParser(lang) })
		if err == nil || r == nil || err.Error() != fmt.Sprint(r) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: Check %v, panic %v, want the same error naming it", want, err, r)
		}
	}
}

// ownedLang is a code table with one group of its own, `(` … `)`, and one owned by a
// parser above it, `@` … `;` (R390).
func ownedLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"@"}, Close: ";", Owner: "x"},
	}}
}

// nodeTypeAsker asks the bracket parser's NodeType at every offer before parsing, and
// records each kind it reports.
type nodeTypeAsker struct {
	*BracketParser
	got map[int]string
}

func (a *nodeTypeAsker) Parse(st *ParserState) {
	if k, ok := a.BracketParser.NodeType(st); ok {
		a.got[st.Pos()] = k
	}
	a.BracketParser.Parse(st)
}

// CRC: crc-BracketParser.md | R391
func TestAnOwnedGroupIsNeverMatched(t *testing.T) {
	for _, src := range []string{"a @ b ; c", "@b;", "( @ )"} {
		a := &nodeTypeAsker{NewBracketParser(ownedLang()), map[int]string{}}
		d := Parse(src, 0, a)
		ctx := a.Context()
		checkCovers(t, d, src, src)
		for _, n := range d.Nodes() {
			s, _ := n.Render()
			switch n.(type) {
			case *Opener, *Closer:
				if s == "@" || s == ";" {
					t.Errorf("%q: the owned %q was matched", src, s)
				}
				if o, ok := n.(*Opener); ok && ctx.Closer(o) == nil {
					t.Errorf("%q: %q does not pair", src, s)
				}
			}
		}
		for i, c := range src {
			if _, asked := a.got[i]; asked && (c == '@' || c == ';') {
				t.Errorf("%q: NodeType reports %q at the owned %q", src, a.got[i], c)
			}
		}
	}
}

// lineHeadLang is a code table with a paren group and a raw fence of three or more `%`
// that stands only at a line head (R401) — the tilde fence's shape, on a byte no shipped
// table uses.
func lineHeadLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"("}, Close: ")"},
		{OpenRegex: `%{3,}`, CloseIsOpen: true, RejectLongerCloses: true, LineHead: true, AllowedInner: []string{}},
	}}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.1 | R401
func TestLineHeadKeepsAnOpenerAtALineHead(t *testing.T) {
	cases := []struct {
		src, want string
		mid       int // offset of a mid-line run, or -1
	}{
		{"%%%\nx\n%%%\n", `O"%%%" T"\nx\n" C"%%%" T"\n"`, -1},
		{"a\n  %%%\n( x\n  %%%\n", `T"a\n  " O"%%%" T"\n( x\n  " C"%%%" T"\n"`, -1},
		{"a\n\t%%%\n( x\n\t%%%\n", `T"a\n\t" O"%%%" T"\n( x\n\t" C"%%%" T"\n"`, -1},
		{"a %%% (b)\n", `T"a %%% " O"(" T"b" C")" T"\n"`, 2},
	}
	for _, c := range cases {
		a := &nodeTypeAsker{NewBracketParser(lineHeadLang()), map[int]string{}}
		d := Parse(c.src, 0, a)
		checkCovers(t, d, c.src, c.src)
		if got := stream(d); got != c.want {
			t.Errorf("%q:\n  got  %s\n  want %s", c.src, got, c.want)
		}
		if c.mid >= 0 {
			for i := c.mid; i < c.mid+3; i++ {
				if k, asked := a.got[i]; asked {
					t.Errorf("%q: NodeType reports %q at the mid-line run", c.src, k)
				}
			}
		}
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.4 | R401
func TestLineHeadKeepsACloserAtALineHead(t *testing.T) {
	assertStream(t, lineHeadLang(), "%%%\na %%% b\n%%%\n", `O"%%%" T"\na %%% b\n" C"%%%" T"\n"`)
	assertStream(t, lineHeadLang(), "%%%\nx\n    %%%\n", `O"%%%" T"\nx\n    " C"%%%" T"\n"`)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#1.4.1 | R309, R401
func TestUnderLineHeadALongerRunMidLineIsContent(t *testing.T) {
	assertStream(t, lineHeadLang(), "%%%\na %%%% b\n%%%\n", `O"%%%" T"\na %%%% b\n" C"%%%" T"\n"`)
	d, ctx := parse("%%%\n%%%%\nx\n", 0, lineHeadLang())
	if got, want := stream(d), `O"%%%" T"\n" C"%%%%" T"\nx\n"`; got != want {
		t.Errorf("longer run at a line head:\n  got  %s\n  want %s", got, want)
	}
	if o := d.Nodes()[0].(*Opener); ctx.Closer(o) != nil {
		t.Errorf("the longer run pairs with the opener; it should end the group unpaired")
	}
}

// --- heredocs ---------------------------------------------------------------

// assertHeredoc parses src with lang, checks the round trip and the tiling, and the
// whole node stream against want.
func assertHeredoc(t *testing.T, lang *BracketLang, src, want string) (*Doc, *BracketContext) {
	t.Helper()
	d, ctx := parse(src, 0, lang)
	checkCovers(t, d, src, fmt.Sprintf("%q", src))
	if got := stream(d); got != want {
		t.Errorf("%q:\n  got  %s\n  want %s", src, got, want)
	}
	return d, ctx
}

// announcements returns a document's announcements in order.
func announcements(d *Doc) []*Announcement {
	var out []*Announcement
	for _, n := range d.Nodes() {
		if a, ok := n.(*Announcement); ok {
			out = append(out, a)
		}
	}
	return out
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.4, seq-parse.md#4.5 | R407, R408, R409
// An announcement queues, a newline at any depth opens the oldest body, and its closing
// line agrees with it.
func TestAHeredocBodyFollowsItsLineOldestFirst(t *testing.T) {
	cases := []struct{ src, want string }{
		{"cat <<EOF | while read l; do\nbody don't\nEOF\n\techo \"$l\"\ndone\n",
			`T"cat " A"<<EOF" T" | " O"while" T" read l; " S"do" O"\n" T"body don't\n" C"EOF" T"\n\techo " O"\"" T"$l" C"\"" T"\n" C"done" T"\n"`},
		{"cat <<a | cat <<b\none\na\ntwo\nb\n",
			`T"cat " A"<<a" T" | cat " A"<<b" O"\n" T"one\n" C"a" O"\n" T"two\n" C"b" T"\n"`},
		{"cat <<a | (cat <<b)\none\na\ntwo\nb\n",
			`T"cat " A"<<a" T" | " O"(" T"cat " A"<<b" C")" O"\n" T"one\n" C"a" O"\n" T"two\n" C"b" T"\n"`},
		{"f() {\n\tcat <<-'END'\n\tit's raw\n\tEND\n}\n",
			`T"f" O"(" C")" T" " O"{" T"\n\tcat " A"<<-'END'" O"\n" T"\tit's raw\n" C"\tEND" T"\n" C"}" T"\n"`},
		{"cat <<EOF\nEOF\n", `T"cat " A"<<EOF" O"\n" C"EOF" T"\n"`},
	}
	for _, c := range cases {
		d, ctx := assertHeredoc(t, &LangShell, c.src, c.want)
		if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 || len(ctx.Demoted()) != 0 {
			t.Errorf("%q: %d unclosed, %d unpaired, %d demoted, want none", c.src,
				len(ctx.Unclosed()), len(ctx.Unpaired()), len(ctx.Demoted()))
		}
		// Each body is its own announcement's, in announcement order.
		last := -1
		for _, a := range announcements(d) {
			b := ctx.Body(a)
			if b == nil {
				t.Fatalf("%q: %s has no body", c.src, a.text)
			}
			at := d.IndexOf(b)
			if at <= last {
				t.Errorf("%q: %s's body is not after the one before it", c.src, a.text)
			}
			last = at
			delim := strings.Trim(strings.TrimLeft(a.text, "<-"), `'"\`)
			if cl := ctx.Closer(b); cl == nil || strings.TrimLeft(cl.text, "\t") != delim {
				t.Errorf("%q: %s's body closes on %v", c.src, a.text, cl)
			}
		}
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4 | R408
// A newline inside a string on the announcement line opens nothing, and an announcement
// inside a string or a comment is text.
func TestNothingQueuesOrOpensInsideARestrictedGroup(t *testing.T) {
	assertHeredoc(t, &LangShell, "cat <<EOF \"a\nb\"\nbody\nEOF\n",
		`T"cat " A"<<EOF" T" " O"\"" T"a\nb" C"\"" O"\n" T"body\n" C"EOF" T"\n"`)
	assertHeredoc(t, &LangShell, "echo \"<<EOF\"\nx='q'\n",
		`T"echo " O"\"" T"<<EOF" C"\"" T"\nx=" O"'" T"q" C"'" T"\n"`)
	assertHeredoc(t, &LangShell, "# <<EOF\nx='q'\n",
		`O"#" T" <<EOF" C"\n" T"x=" O"'" T"q" C"'" T"\n"`)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.4.1 | R409
// A body's closer is a whole line agreeing with its announcement: a longer word, a
// delimiter after other text, a different word, a tab the form does not strip and a
// delimiter with more after it on its line are all body text.
func TestAClosingLineAgreesAndEndsItsLine(t *testing.T) {
	for _, body := range []string{"EOFX\n", "X EOF\n", "\tEOF\n", "EOF x\n"} {
		src := "cat <<EOF\n" + body + "EOF\n"
		assertHeredoc(t, &LangShell, src,
			fmt.Sprintf(`T"cat " A"<<EOF" O"\n" T%q C"EOF" T"\n"`, body))
	}
	assertHeredoc(t, &LangShell, "cat <<A\nB\nA\n", `T"cat " A"<<A" O"\n" T"B\n" C"A" T"\n"`)
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.3.2 | R410
// A comment on the announcement line takes the newline, and the body opens right after
// it with an empty opener.
func TestACommentOnTheAnnouncementLineOpensTheBodyEmpty(t *testing.T) {
	src := "cat <<EOF # note\nbody don't\nEOF\nm() { :; }\n"
	d, ctx := assertHeredoc(t, &LangShell, src,
		`T"cat " A"<<EOF" T" " O"#" T" note" C"\n" O"" T"body don't\n" C"EOF" T"\nm" O"(" C")" T" " O"{" T" :; " C"}" T"\n"`)
	for i, n := range d.Nodes() {
		l := n.Location()
		if s, _ := n.Render(); !l.Faithful() || src[l.Offset():l.Offset()+l.Length()] != s {
			t.Errorf("node %d %q is not faithful", i, s)
		}
	}
	if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("%d unclosed, %d unpaired, want none", len(ctx.Unclosed()), len(ctx.Unpaired()))
	}
}

// CRC: crc-BracketParser.md | CRC: crc-ParserState.md | Seq: seq-parse.md#4.6 | R411, R420
// A body never closed rewinds, its announcement becomes text where it stands, and
// nothing after the announcement is re-read: `then` stays a separator inside `if`.
func TestABodyNeverClosedGivesItsAnnouncementBack(t *testing.T) {
	_, ctx := assertHeredoc(t, &LangShell, "x=$((1<<2))\ny='q'\n",
		`T"x=$" O"(" O"(" T"1<<2" C")" C")" T"\ny=" O"'" T"q" C"'" T"\n"`)
	checkGivenBack(t, ctx)
	_, ctx = assertHeredoc(t, &LangShell, "if [ $((1<<2)) ]; then\n  f() { :; }\nfi\nk() { :; }\n",
		`O"if" T" [ $" O"(" O"(" T"1<<2" C")" C")" T" ]; " S"then" T"\n  f" O"(" C")" T" " O"{" T" :; " C"}" T"\n" C"fi" T"\nk" O"(" C")" T" " O"{" T" :; " C"}" T"\n"`)
	checkGivenBack(t, ctx)
}

func checkGivenBack(t *testing.T, ctx *BracketContext) {
	t.Helper()
	dm := ctx.Demoted()
	if len(dm) != 1 || dm[0].Marker != "<<2" || dm[0].Offset != 1 {
		t.Fatalf("demoted %+v, want `<<2` at offset 1", dm)
	}
	if s, _ := dm[0].Run.Render(); s != "1<<2" {
		t.Errorf("run %q, want `1<<2`", s)
	}
	if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("%d unclosed, %d unpaired, want none", len(ctx.Unclosed()), len(ctx.Unpaired()))
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.6.1 | R412
// A failed scan is remembered, so a file of arithmetic shifts parses in linear time.
// Linear doubles the time with the input; the quadratic scan quadruples it.
func TestFailedBodiesCostLinearTime(t *testing.T) {
	fastest := func(lines int) time.Duration {
		src := strings.Repeat("x=$((y<<2))\n", lines)
		best := time.Duration(1 << 62)
		for range 3 {
			start := time.Now()
			parse(src, 0, &LangShell)
			best = min(best, time.Since(start))
		}
		return best
	}
	small, large := fastest(2000), fastest(4000)
	if ratio := float64(large) / float64(small); ratio >= 3 {
		t.Errorf("4,000 lines took %.1f times 2,000 (%v, %v); linear is about two", ratio, large, small)
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.7 | R407, R346
// A group demoted around an announcement puts the queue back with its rewind, so the
// re-read queues the announcement afresh and its body pairs with it.
func TestADemotionReReadsItsAnnouncementsAfresh(t *testing.T) {
	l := LangShell
	l.Brackets = append([]BracketGroup{{Open: []string{"/"}, Close: "/", DemoteUnclosed: true, LineBound: true}}, l.Brackets...)
	d, ctx := assertHeredoc(t, &l, "/ cat <<a\nbody\na\nz\n",
		`T"/ cat " A"<<a" O"\n" T"body\n" C"a" T"\nz\n"`)
	if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("%d unclosed, %d unpaired, want none", len(ctx.Unclosed()), len(ctx.Unpaired()))
	}
	if a := announcements(d); len(a) != 1 || ctx.Body(a[0]) == nil {
		t.Errorf("the re-read announcement has no body")
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.6 | R346, R349, R411
// A body that gives itself back from inside a demoting group opened after its
// announcement shifts that group's opener down the array; the group's own demotion must
// rewind to where the opener now is, not where it was, must not open the given-back body
// again, and must keep the announcement's record, in document order.
func TestAGiveBackInsideADemotingGroupKeepsItsRewindTrue(t *testing.T) {
	l := LangShell
	l.Brackets = append([]BracketGroup{{Open: []string{"["}, Close: "]", DemoteUnclosed: true}}, l.Brackets...)
	_, ctx := assertHeredoc(t, &l, "cat <<Z [\nbody\nmore\n", `T"cat <<Z [\nbody\nmore\n"`)
	dm := ctx.Demoted()
	if len(dm) != 2 || dm[0].Marker != "<<Z" || dm[0].Offset != 4 || dm[1].Marker != "[" || dm[1].Offset != 8 {
		t.Fatalf("demoted %+v, want `<<Z` at 4 then `[` at 8", dm)
	}
	for _, r := range dm {
		if s, _ := r.Run.Render(); s != "cat <<Z [\nbody\nmore\n" {
			t.Errorf("%s anchored to %q, want the whole run", r.Marker, s)
		}
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#4.8 | R413
// An announcement with no newline after it opens no body and stays an announcement.
func TestAnAnnouncementOnALastLineStaysOne(t *testing.T) {
	d, ctx := assertHeredoc(t, &LangShell, "cat <<EOF", `T"cat " A"<<EOF"`)
	as := announcements(d)
	if len(as) != 1 {
		t.Fatalf("%d announcements, want 1", len(as))
	}
	if b := ctx.Body(as[0]); b != nil || len(ctx.Demoted()) != 0 {
		t.Errorf("body %v, %d demoted; want neither", b, len(ctx.Demoted()))
	}
}

// kindAt records what NodeType reports at one position, then parses on.
type kindAt struct {
	inner *BracketParser
	at    int
	kind  string
	ok    bool
}

func (k *kindAt) Parse(st *ParserState) {
	if st.Pos() == k.at {
		k.kind, k.ok = k.inner.NodeType(st)
	}
	k.inner.Parse(st)
}
func (k *kindAt) NodeType(st *ParserState) (string, bool) { return k.inner.NodeType(st) }
func (k *kindAt) Done(d *Doc)                             { k.inner.Done(d) }

// CRC: crc-BracketParser.md | R414
// NodeType reports an announcement as a marker with no kind, and a body's opener with
// its form's Kind.
func TestNodeTypeReportsAnnouncementsAndBodies(t *testing.T) {
	src := "cat <<EOF\nx\nEOF\n"
	for _, c := range []struct {
		at   int
		kind string
	}{{4, ""}, {9, "heredoc"}} {
		k := &kindAt{inner: NewBracketParser(&LangShell), at: c.at}
		Parse(src, 0, k)
		if k.kind != c.kind || !k.ok {
			t.Errorf("at %d: (%q, %v), want (%q, true)", c.at, k.kind, k.ok, c.kind)
		}
	}
}

// CRC: crc-BracketLang.md | R415
// A heredoc form with an empty or uncompilable pattern, or with disagreeing named
// groups, is a construction error naming the form.
func TestHeredocFormsAreCheckedAtConstruction(t *testing.T) {
	for _, h := range []Heredoc{
		{CloseRegex: `(?P<d>\w+)`},
		{OpenRegex: `<<(?P<d>\w+)`},
		{OpenRegex: `<<(`, CloseRegex: `x`},
		{OpenRegex: `<<(?P<d>\w+)`, CloseRegex: `(?P<e>\w+)`},
	} {
		l := &BracketLang{Heredocs: []Heredoc{h}}
		err := l.Check()
		if err == nil || !strings.Contains(err.Error(), "heredoc 0") {
			t.Errorf("%+v: Check() = %v, want an error naming the form", h, err)
			continue
		}
		if r := recovered(func() { NewBracketParser(l) }); r == nil || fmt.Sprint(r) != err.Error() {
			t.Errorf("%+v: NewBracketParser panicked with %v, want %v", h, r, err)
		}
	}
	if err := LangShell.Check(); err != nil {
		t.Errorf("LangShell: %v", err)
	}
}

// mirrorMarkdown mirrors the four demoting groups of schema.LangMarkdown, which this
// package cannot import, with a `_` emphasis group beside the `*` one naming the same
// hatches, so the memory of demotions meets two restricted groups nesting in each other.
func mirrorMarkdown() *BracketLang {
	inner := []string{`\*+`, `_+`, "`+"}
	return &BracketLang{Brackets: []BracketGroup{
		{OpenRegex: "`+", CloseIsOpen: true, RejectLongerCloses: true, DemoteUnclosed: true, BlankLineBound: true, LineHeadUnbound: true, AllowedInner: []string{}},
		{OpenRegex: `~{3,}`, CloseIsOpen: true, RejectLongerCloses: true, DemoteUnclosed: true, BlankLineBound: true, LineHeadUnbound: true, LineHead: true, AllowedInner: []string{}},
		{OpenRegex: `\*+`, CloseIsOpen: true, AfterOpen: `\S`, BeforeClose: `\S`, DemoteUnclosed: true, BlankLineBound: true, AllowedInner: inner},
		{OpenRegex: `_+`, CloseIsOpen: true, AfterOpen: `\S`, BeforeClose: `\S`, DemoteUnclosed: true, BlankLineBound: true, AllowedInner: inner},
		{Open: []string{"~~"}, Close: "~~", DemoteUnclosed: true, BlankLineBound: true, AllowedInner: inner},
	}}
}

// cutLang is a code-mode table whose outcome depends on the stack: under `{` a lone
// `"` is not a string to `[`, so the `}` cuts `[` short (R356) and the `(` body reads
// the rest in its own mode, where strings hide its closer; with `{` demoted, `[` reads
// on, its `'` string hides the second `"`, and `(` closes.
func cutLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"{"}, Close: "}", DemoteUnclosed: true},
		{Open: []string{"("}, Close: ")", DemoteUnclosed: true},
		{Open: []string{"["}, Close: "]", DemoteUnclosed: true, AllowedParent: []string{"("}},
		{Open: []string{`"`}, Close: `"`, AllowedInner: []string{}, AllowedParent: []string{"{", "("}},
		{Open: []string{"'"}, Close: "'", AllowedInner: []string{}, AllowedParent: []string{"["}},
	}}
}

// demotionParse parses src under lang, with the memory of demotions or without it, and
// renders all a consumer can read: the stream, each node's type and place, each
// demotion's marker, offset and run — by its index in the array — and the counts of
// unclosed openers and unpaired closers. Both parses must tile the source.
func demotionParse(t *testing.T, lang *BracketLang, src string, forget bool) string {
	t.Helper()
	bp := NewBracketParser(lang)
	bp.forget = forget
	d := Parse(src, 0, bp)
	checkCovers(t, d, src, fmt.Sprintf("%q (forget %v)", src, forget))
	var b strings.Builder
	b.WriteString(stream(d))
	index := map[Node]int{}
	for i, n := range d.Nodes() {
		index[n] = i
		fmt.Fprintf(&b, " %T@%d+%d", n, n.Location().Offset(), n.Location().Length())
	}
	ctx := bp.Context()
	for _, x := range ctx.Demoted() {
		fmt.Fprintf(&b, " D%q@%d+%d", x.Marker, index[x.Run], x.Offset)
	}
	fmt.Fprintf(&b, " unclosed %d unpaired %d", len(ctx.Unclosed()), len(ctx.Unpaired()))
	return b.String()
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.4 | R455
// A remembered demotion is exactly the demotion reading the body gives: the parse with
// the memory and the parse without it agree on everything a consumer can read, over
// nested and mixed markers, groups that close, random strings of markers, and a
// code-mode table whose outcome depends on the stack, which must not be remembered.
func TestARememberedDemotionParsesAsReadingTheBodyDoes(t *testing.T) {
	md := mirrorMarkdown()
	cases := []struct {
		lang *BracketLang
		src  string
	}{
		{md, "# C\n\n" + strings.Repeat("- x: *T handle\n", 12)},
		{md, "*a **b *c d\n- **e *f\n"},
		{md, "**a *b* c *d\n"},
		{md, "*a **b** c* *d *e\n"},
		{md, "*a `*` b *c\n"},
		{md, "`a *b` *c *d `e\n"},
		{md, "~~a *b ~~c *d\n"},
		{md, "_(a *(b _(c *d\n"},
		{md, "- *a\n- **b\n- *c*\n- `d\n- e` *f\n"},
		{md, "*a *b\n\n*c *d\n\n*e*\n"},
		{md, "x *y* z *w *v\n"},
		{md, "```\n*a\n\n*b\n"},
		{md, "*a ```\n*b\n```\n*c *d\n"},
		{&LangJavaScript, "a = /x\nb = (/y [ /z\nc = /w/ + /v\n"},
		{cutLang(), `{([ " } " ' " ' ] ) "`},
	}
	for _, c := range cases {
		if with, without := demotionParse(t, c.lang, c.src, false), demotionParse(t, c.lang, c.src, true); with != without {
			t.Errorf("%q:\n  with the memory    %s\n  without the memory %s", c.src, with, without)
		}
	}
	r := rand.New(rand.NewPCG(455, 1))
	const alphabet = "**__``~~ x\n-("
	for range 3000 {
		b := make([]byte, r.IntN(25))
		for i := range b {
			b[i] = alphabet[r.IntN(len(alphabet))]
		}
		src := string(b)
		if with, without := demotionParse(t, md, src, false), demotionParse(t, md, src, true); with != without {
			t.Fatalf("%q:\n  with the memory    %s\n  without the memory %s", src, with, without)
		}
	}
}

// CRC: crc-BracketParser.md | R455
// The memory belongs to one parse: a parser used again does not demote an opener by
// what it learned about another source.
func TestTheMemoryDoesNotOutliveItsParse(t *testing.T) {
	bp := NewBracketParser(mirrorMarkdown())
	Parse("x *a\n", 0, bp)
	if got := stream(Parse("x *a*\n", 0, bp)); got != `T"x " O"*" T"a" C"*" T"\n"` {
		t.Errorf("second parse %s, want the emphasis paired", got)
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.4 | R455
// An opener met while a heredoc body waits is not remembered: a code-mode group inside
// a restricted one opens the waiting body at a newline, so what the restricted body reads
// depends on the queue. Found by a random search over this table.
func TestAnOpenerMetWhileABodyWaitsIsNotRemembered(t *testing.T) {
	l := LangShell
	l.Brackets = append([]BracketGroup{
		{OpenRegex: `\*+`, CloseIsOpen: true, DemoteUnclosed: true, AllowedInner: []string{`\*+`, "("}},
	}, l.Brackets...)
	src := "*x<<a**xa\na\n(a\n"
	if with, without := demotionParse(t, &l, src, false), demotionParse(t, &l, src, true); with != without {
		t.Errorf("%q:\n  with the memory    %s\n  without the memory %s", src, with, without)
	}
}

// tagLang is JSX in miniature: two groups named TAG on one opener — one needing the `>`
// separator and closing on `</>`, one closing on `/>` — whose heads read words, spaces
// and `"` values, and whose children are TAG and `(` only; `[` is code-mode elsewhere.
func tagLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Name: "TAG", Open: []string{"<"}, Close: "</>", RequiredSeparator: ">", AllowedInner: []string{"VAL"},
			AllowedContent: `\s+|[\w=]+`, SeparatedInner: []string{"TAG", "("}, DemoteUnclosed: true},
		{Name: "TAG", Open: []string{"<"}, Close: "/>", AllowedInner: []string{"VAL"}, AllowedContent: `\s+|[\w=]+`,
			DemoteUnclosed: true},
		{Name: "VAL", Open: []string{`"`}, Close: `"`, AllowedInner: []string{}, AllowedParent: []string{"TAG"}},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"["}, Close: "]"},
	}}
}

// sepLang is a `[` group that needs a `|` before its `]`, code mode on both sides of it,
// and a `{` that demotes when it does not close — the inner group whose early end shows.
func sepLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"["}, Close: "]", RequiredSeparator: "|", DemoteUnclosed: true},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"{"}, Close: "}", DemoteUnclosed: true},
	}}
}

// firstLang has two candidates at a `<<`: a `<<` group whose content is only `x`, and
// a raw `<` group.
func firstLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<<"}, Close: ">>", AllowedInner: []string{}, AllowedContent: `x+`, DemoteUnclosed: true},
		{Open: []string{"<"}, Close: ">", AllowedInner: []string{}, DemoteUnclosed: true},
	}}
}

type parseCase struct {
	lang *BracketLang
	src  string
	want string
}

// checkParses parses each case and compares its stream, its demotions as `D"m"+off` in
// order, and its unclosed and unpaired counts against want.
func checkParses(t *testing.T, cases []parseCase) {
	t.Helper()
	for _, c := range cases {
		d, ctx := parse(c.src, 0, c.lang)
		var b strings.Builder
		b.WriteString(stream(d))
		for _, x := range ctx.Demoted() {
			fmt.Fprintf(&b, " D%q+%d", x.Marker, x.Offset)
		}
		fmt.Fprintf(&b, " | unclosed %d unpaired %d", len(ctx.Unclosed()), len(ctx.Unpaired()))
		if got := b.String(); got != c.want {
			t.Errorf("%q:\n  got  %s\n  want %s", c.src, got, c.want)
		}
	}
}

// CRC: crc-BracketGroup.md | Seq: seq-parse.md#1.1 | R458
// With BeforeOpenSkipsSpace, BeforeOpen matches the last token whole: a word is read as
// a word, not as its last rune, and a word that only contains the pattern does not match.
func TestBeforeOpenSkipsSpaceReadsTheLastToken(t *testing.T) {
	lang := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"/"}, Close: "/", AllowedInner: []string{}, BeforeOpen: `[=(]|return`,
			BeforeOpenSkipsSpace: true, DemoteUnclosed: true, LineBound: true},
	}}
	for src, want := range map[string]bool{
		"return /a/":      true,
		"return\n\n  /a/": true,
		"x.return /a/":    true,
		"xreturn /a/":     false,
		"returnx /a/":     false,
		"return$ /a/":     false,
		"n /a/":           false,
	} {
		d, _ := parse(src, 0, lang)
		if got := strings.Contains(stream(d), `O"/" T"a" C"/"`); got != want {
			t.Errorf("%q: slash group %v, want %v — %s", src, got, want, stream(d))
		}
	}
}

// CRC: crc-BracketGroup.md | R461
// A name several groups carry admits them all, in table order, wherever a list names it,
// and GroupFor answers the first that carries it.
func TestANameIsSharedAndGroupForAnswersTheFirst(t *testing.T) {
	l := tagLang()
	if g := l.GroupFor("TAG"); g != &l.Brackets[0] {
		t.Errorf("GroupFor(TAG) = %v, want the first TAG group", g)
	}
	if g := l.GroupFor("VAL"); g != &l.Brackets[2] {
		t.Errorf("GroupFor(VAL) = %v, want the value group", g)
	}
	checkParses(t, []parseCase{
		{l, `<a><b/>z</>`, `O"<" T"a" S">" O"<" T"b" C"/>" T"z" C"</>" | unclosed 0 unpaired 0`},
		{l, `<a><b>c</>z</>`, `O"<" T"a" S">" O"<" T"b" S">" T"c" C"</>" T"z" C"</>" | unclosed 0 unpaired 0`},
	})
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.4 | R462
// A run the content pattern refuses fails the group there; after a required separator the
// pattern no longer applies.
func TestAllowedContentRefusesARun(t *testing.T) {
	checkParses(t, []parseCase{
		{firstLang(), `<<xx>>`, `O"<<" T"xx" C">>" | unclosed 0 unpaired 0`},
		{firstLang(), `<<y`, `T"<<y" D"<<"+0 | unclosed 0 unpaired 0`},
		{tagLang(), `<a b="1">x/y!</>`, `O"<" T"a b=" O"\"" T"1" C"\"" S">" T"x/y!" C"</>" | unclosed 0 unpaired 0`},
	})
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.4 | R463
// Before the separator the group's closer is not its closer, after it the separator is not
// a separator, and a group that never meets it fails.
func TestARequiredSeparatorComesOnceBeforeTheCloser(t *testing.T) {
	checkParses(t, []parseCase{
		{sepLang(), `[a|b|c]`, `O"[" T"a" S"|" T"b|c" C"]" | unclosed 0 unpaired 0`},
		{sepLang(), `[a]b|c]`, `O"[" T"a" C"]" T"b" S"|" T"c" C"]" | unclosed 0 unpaired 1`},
		{sepLang(), `[a] (b)`, `T"[a" C"]" T" " O"(" T"b" C")" D"["+0 | unclosed 0 unpaired 1`},
		{sepLang(), `[a|(b)]`, `O"[" T"a" S"|" O"(" T"b" C")" C"]" | unclosed 0 unpaired 0`},
		{sepLang(), `[a{b]c}|d]`, `O"[" T"a" O"{" T"b" C"]" T"c" C"}" S"|" T"d" C"]" | unclosed 0 unpaired 1`},
		{sepLang(), `[a(b]c)|d]`, `O"[" T"a" O"(" T"b" C"]" T"c" C")" S"|" T"d" C"]" | unclosed 0 unpaired 1`},
	})
	// The counts cannot tell which `]` closed the group, so ask the context: the head's
	// stray closer pairs with nothing, and the group ends on the last.
	d, ctx := parse(`[a]b|c]`, 0, sepLang())
	ns := d.Nodes()
	if got := ctx.Closer(ns[0]); got != ns[len(ns)-1] {
		t.Errorf("[a]b|c]: the group pairs with %v, want the last closer", got)
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.2 | R356, R357, R464
// After its separator a group is read in SeparatedInner's mode, and the closer search
// from a group inside it reads it in that mode too: headLang's `[` has a raw head and
// code children, so a `{` among the children sees the `(` below it. The parser cuts the
// `{` and then the `[` short at the `(`'s closer, and the `[` demotes. No parse leaves
// such a frame on the stack, so the context's half shows only on an edited tree.
func TestASeparatedFrameIsSearchedInItsChildrensMode(t *testing.T) {
	checkParses(t, []parseCase{
		{headLang(), `(x[a|b{c)d}e])`, `O"(" T"x[a|b" O"{" T"c" C")" T"d" C"}" T"e]" C")" D"["+1 | unclosed 1 unpaired 2`},
	})
	d, ctx := parse(`(x[a|b{c}d])`, 0, headLang())
	ns := d.Nodes()
	var brace *Closer
	for _, n := range ns {
		if c, ok := n.(*Closer); ok && c.text == "}" {
			brace = c
		}
	}
	paren := NewCloser(")", brace.Location())
	if err := d.Mutate(func() error { return d.Replace(brace, paren) }); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if got := ctx.Closer(ns[0]); got != paren {
		t.Errorf("(x[a|b{c)d]): the outer group pairs with %v, want the edited closer", got)
	}
}

// headLang has a `[` group that needs `|` before its `]`, raw before the separator and
// code mode after it, and a `(` and a `{` that do not demote.
func headLang() *BracketLang {
	return &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"["}, Close: "]", RequiredSeparator: "|", AllowedInner: []string{}, DemoteUnclosed: true},
		{Open: []string{"("}, Close: ")"},
		{Open: []string{"{"}, Close: "}"},
	}}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.4 | R464
// After the separator the children are read in SeparatedInner's mode: its hatches open,
// nothing else does, and an enclosing closer does not end a restricted body.
func TestSeparatedInnerGovernsTheChildren(t *testing.T) {
	checkParses(t, []parseCase{
		{tagLang(), `<a>[x](y)</> [z]`, `O"<" T"a" S">" T"[x]" O"(" T"y" C")" C"</>" T" " O"[" T"z" C"]" | unclosed 0 unpaired 0`},
		{tagLang(), `(<a>x)y</>)`, `O"(" O"<" T"a" S">" T"x)y" C"</>" C")" | unclosed 0 unpaired 0`},
	})
}

// CRC: crc-BracketLang.md | R465
// AllowedContent or RequiredSeparator without DemoteUnclosed, and SeparatedInner without a
// separator or naming a group no group carries, are construction errors naming the field.
func TestTheHeadAndSeparatorFieldsAreCheckedAtConstruction(t *testing.T) {
	cases := map[string]BracketGroup{
		"AllowedContent":    {Open: []string{"<"}, Close: ">", AllowedContent: `\w+`},
		"RequiredSeparator": {Open: []string{"<"}, Close: ">", RequiredSeparator: "|"},
		"SeparatedInner":    {Open: []string{"<"}, Close: ">", SeparatedInner: []string{"<"}, DemoteUnclosed: true},
		"NOSUCH":            {Open: []string{"<"}, Close: ">", RequiredSeparator: "|", SeparatedInner: []string{"NOSUCH"}, DemoteUnclosed: true},
	}
	for want, g := range cases {
		lang := &BracketLang{Brackets: []BracketGroup{g}}
		err := lang.Check()
		r := recovered(func() { NewBracketParser(lang) })
		if err == nil || !strings.Contains(err.Error(), want) || fmt.Sprint(r) != err.Error() {
			t.Errorf("%s: Check %v, panic %v, want the same error naming %s", want, err, r, want)
		}
	}
	if err := tagLang().Check(); err != nil {
		t.Errorf("tagLang: %v", err)
	}
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#2.2.3 | R466
// A failed candidate gives its opener to the next one that matches there; when all fail
// the opener is text and the first candidate's demotion is the one recorded; a group that
// does not demote does not fail, and ends the search.
func TestAFailedGroupGivesItsOpenerToTheNext(t *testing.T) {
	stops := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">"},
		{Open: []string{"<"}, Close: "]"},
	}}
	checkParses(t, []parseCase{
		{tagLang(), `<a b/>`, `O"<" T"a b" C"/>" | unclosed 0 unpaired 0`},
		{firstLang(), `<<y>`, `O"<" T"<y" C">" | unclosed 0 unpaired 0`},
		{firstLang(), `<<y`, `T"<<y" D"<<"+0 | unclosed 0 unpaired 0`},
		{tagLang(), `<a <`, `T"<a <" D"<"+0 D"<"+3 | unclosed 0 unpaired 0`},
		{stops, `<a]`, `O"<" T"a" C"]" | unclosed 1 unpaired 1`},
	})
}

// CRC: crc-BracketParser.md | Seq: seq-parse.md#3.4.4 | R467
// The memory is a choice point per candidate: with it a parse is the parse reading every
// body gives, and nested failing candidates are read once each, not once per enclosing
// failure — without it, twenty unclosed elements cost about a million re-reads.
func TestTheMemoryIsAChoicePointPerCandidate(t *testing.T) {
	r := rand.New(rand.NewPCG(467, 1))
	for _, c := range []struct {
		lang     *BracketLang
		alphabet string
	}{
		{tagLang(), `<<>>//a  "(][`},
		{sepLang(), `[[]]||a ()`},
		{firstLang(), `<<<>>xxy`},
	} {
		for range 3000 {
			b := make([]byte, r.IntN(25))
			for i := range b {
				b[i] = c.alphabet[r.IntN(len(c.alphabet))]
			}
			src := string(b)
			if with, without := demotionParse(t, c.lang, src, false), demotionParse(t, c.lang, src, true); with != without {
				t.Fatalf("%q:\n  with the memory    %s\n  without the memory %s", src, with, without)
			}
		}
	}
	start := time.Now()
	parse("x "+strings.Repeat("<a>", 20), 0, tagLang())
	if el := time.Since(start); el > 500*time.Millisecond {
		t.Errorf("twenty nested unclosed elements took %v, want each candidate read once", el)
	}
}

// CRC: crc-BracketContext.md | R471
// The pairing derived from the array takes a closer as its opener's when a group on the
// opener's bytes that could have read it would close on it — up to the first that does not
// demote — and reads a body after its separator in the mode SeparatedInner gives, so the
// form that ended pairs, an enclosing closer inside restricted children stays text, and a
// stray closer of a candidate never tried is not credited to the opener.
func TestTheContextPairsOverSharedOpeners(t *testing.T) {
	stops := &BracketLang{Brackets: []BracketGroup{
		{Open: []string{"<"}, Close: ">"},
		{Open: []string{"<"}, Close: "]"},
	}}
	for _, c := range []struct {
		lang               *BracketLang
		src                string
		unclosed, unpaired int
	}{
		{tagLang(), `<a b/>`, 0, 0},
		{tagLang(), `<a><b/>z</>`, 0, 0},
		{tagLang(), `(<a>x)y</>)`, 0, 0},
		{tagLang(), `<a>(<b/>)</>`, 0, 0},
		{stops, `<a]`, 1, 1},
	} {
		_, ctx := parse(c.src, 0, c.lang)
		if len(ctx.Unclosed()) != c.unclosed || len(ctx.Unpaired()) != c.unpaired {
			t.Errorf("%q: %d unclosed, %d unpaired, want %d and %d", c.src, len(ctx.Unclosed()), len(ctx.Unpaired()), c.unclosed, c.unpaired)
		}
	}
}
