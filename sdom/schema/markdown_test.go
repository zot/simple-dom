package schema

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zot/simple-dom/sdom"
)

func parseMarkdown(src string) (*sdom.Doc, *MarkdownParser) {
	p := NewMarkdownParser()
	return sdom.Parse(src, 0, p), p
}

func sample(t *testing.T) string {
	t.Helper()
	return fixture(t, "trajectory-sample.md")
}

// fixture reads a testdata file, which every fixture test starts by doing.
func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type counts struct {
	headings, items, boxes, bolds int
	levels                        []int
}

func count(d *sdom.Doc) (c counts) {
	for _, n := range d.Nodes() {
		switch m := n.(type) {
		case *Heading:
			c.headings++
			c.levels = append(c.levels, m.Level())
		case *ListItem:
			c.items++
		case *Checkbox:
			c.boxes++
		case *sdom.Opener:
			if s, _ := m.Render(); s == "**" {
				c.bolds++
			}
		}
	}
	return
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.3 | R226, R402, R394, R395, R230
func TestTheFixtureRoundTripsAndIsRecognized(t *testing.T) {
	src := sample(t)
	d, _ := parseMarkdown(src)
	if r, _ := d.Render(); r != src {
		t.Fatalf("render differs from source")
	}
	c := count(d)
	// Hand count: # Carve, ## Status, ### Notes, ## 8. → four headings, levels 1 2 3 2.
	if c.headings != 4 || !slices.Equal(c.levels, []int{1, 2, 3, 2}) {
		t.Errorf("headings %d levels %v, want 4 and [1 2 3 2]", c.headings, c.levels)
	}
	// Hand count: five list items in the status block (Item 1, Item 2, 2.1, 2.2, Item 4);
	// four checkboxes (Item 2 has none); the fence's `- [ ]` is not counted.
	if c.items != 5 || c.boxes != 4 {
		t.Errorf("items %d boxes %d, want 5 and 4", c.items, c.boxes)
	}
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.3.2 | R230
func TestACheckboxOnlyAfterAListItem(t *testing.T) {
	d, _ := parseMarkdown("- [x] done\n- [ ] open\nsee [x] in prose\n[x] not an item\n")
	if c := count(d); c.boxes != 2 || c.items != 2 {
		t.Errorf("boxes %d items %d, want 2 and 2", c.boxes, c.items)
	}
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.4 | R232
func TestCodeHidesStructure(t *testing.T) {
	src := "```\n- [ ] inside\n## not a heading\n**not bold**\n```\nand `a **code** span`\n"
	d, p := parseMarkdown(src)
	c := count(d)
	if c.items+c.boxes+c.headings+c.bolds != 0 {
		t.Errorf("structure recognized inside code: %+v", c)
	}
	ctx := p.Indent().Brackets().Context()
	for _, n := range d.Nodes() {
		o, ok := n.(*sdom.Opener)
		if !ok {
			continue
		}
		inner := ctx.InnerText(o)
		if !strings.Contains(inner, "\n") && !strings.Contains(inner, "**") {
			continue
		}
		// the interior must be ONE text node
		i := d.IndexOf(o)
		first, second := d.Nodes()[i+1], d.Nodes()[i+2]
		if _, isText := first.(*sdom.Text); !isText || second != sdom.Node(ctx.Closer(o)) {
			t.Errorf("a code interior is not a single text node")
		}
	}
}

// CRC: crc-MarkdownParser.md | R405
func TestNoLineHeadMarkerSharesAFirstByteWithAnOpener(t *testing.T) {
	for _, g := range LangMarkdown.Brackets {
		for _, o := range g.Open {
			if strings.ContainsAny(o[:1], "#-[") {
				t.Errorf("opener %q shares a first byte with a line-head marker", o)
			}
		}
		if g.OpenRegex == "" {
			continue
		}
		re := regexp.MustCompile("^(?:" + g.OpenRegex + ")")
		for _, head := range []string{"# ", "- ", "[ ]"} {
			if re.MatchString(head) {
				t.Errorf("pattern %q matches at line-head marker %q", g.OpenRegex, head)
			}
		}
	}
}

// CRC: crc-MarkdownParser.md | R402
//
// The fixture is the shape that lost 41 of 58 done entries: a two-run span holding one
// backtick, a four-run fence around a three-run fence, a three-run inside a two-run,
// and a span closing on the file's last byte. Every list item after them must survive.
func TestBacktickRuns(t *testing.T) {
	src := fixture(t, "backtick-runs.md")
	d, p := parseMarkdown(src)
	if r, _ := d.Render(); r != src {
		t.Fatalf("render differs from source")
	}
	if c := count(d); c.items != 4 {
		t.Errorf("items %d, want 4", c.items)
	}
	ctx := p.Indent().Brackets().Context()
	spans := 0
	for _, n := range d.Nodes() {
		open, ok := n.(*sdom.Opener)
		if !ok {
			continue
		}
		marker, _ := open.Render()
		if !strings.HasPrefix(marker, "`") {
			continue
		}
		spans++
		closer := ctx.Closer(open)
		if closer == nil {
			t.Errorf("opener %q at %d has no closer", marker, open.Location().Offset())
			continue
		}
		if got, _ := closer.Render(); got != marker {
			t.Errorf("opener %q closed by %q", marker, got)
		}
	}
	// Hand count: the two-run, the four-run, the three-run, the one-run.
	if spans != 4 {
		t.Errorf("code openers %d, want 4", spans)
	}
}

// CRC: crc-MarkdownParser.md | R396
func TestNodeTypeAgreesWithParse(t *testing.T) {
	src := "## H\n- [x] a\ntext **b**\n"
	d, _ := parseMarkdown(src)
	// Replay the parse and ask NodeType wherever a line-head marker sits.
	want := map[int]string{}
	for _, n := range d.Nodes() {
		switch n.(type) {
		case *Heading:
			want[n.Location().Offset()] = "heading"
		case *ListItem:
			want[n.Location().Offset()] = "list"
		case *Checkbox:
			want[n.Location().Offset()] = "checkbox"
		}
	}
	if len(want) != 3 {
		t.Fatalf("expected three markers, got %v", want)
	}
	rec := &nodeTypeRecorder{inner: NewMarkdownParser(), got: map[int]string{}, ok: map[int]bool{}}
	sdom.Parse(src, 0, rec)
	for off, k := range want {
		if rec.got[off] != k {
			t.Errorf("NodeType at %d = %q, want %q", off, rec.got[off], k)
		}
	}
	text := len("## H\n- [x] ") // the `a`, which is plain text
	if k := rec.got[text]; rec.ok[text] && k != "" {
		t.Errorf("NodeType at plain text = %q, want no node", k)
	}
	// R396: where a region starts, NodeType answers its kind, and at the indentation of a
	// list continuation it does not.
	src = "Para.\n\n    code\n\n- item\n\n    more\n"
	rec = &nodeTypeRecorder{inner: NewMarkdownParser(), got: map[int]string{}, ok: map[int]bool{}}
	sdom.Parse(src, 0, rec)
	region, cont := len("Para.\n\n"), strings.LastIndex(src, "    more")
	if k := rec.got[region]; k != "code" {
		t.Errorf("NodeType at a region = %q, want code", k)
	}
	if k := rec.got[cont]; rec.ok[cont] && k == "code" {
		t.Errorf("NodeType at a list continuation = code")
	}
}

// nodeTypeRecorder asks the wrapped parser's NodeType at every offer before
// delegating Parse to it.
type nodeTypeRecorder struct {
	inner *MarkdownParser
	got   map[int]string
	ok    map[int]bool
}

func (r *nodeTypeRecorder) Parse(st *sdom.ParserState) {
	k, ok := r.inner.NodeType(st)
	r.got[st.Pos()], r.ok[st.Pos()] = k, ok
	r.inner.Parse(st)
}

func (r *nodeTypeRecorder) NodeType(st *sdom.ParserState) (string, bool) { return r.inner.NodeType(st) }

func (r *nodeTypeRecorder) Done(d *sdom.Doc) { r.inner.Done(d) }

// CRC: crc-MarkdownParser.md | R402
//
// Found by injecting past the alarm list: with bold admitting no code span, every
// count in the fixture test stayed the same. The hatches are the part line's shape —
// strike around bold, code spans inside a marker span — so each must pair.
func TestTheEscapeHatchesPair(t *testing.T) {
	src := "- [x] ~~**Item 1 — r.**~~ **LANDED (`4c6e974`, 2026-08-04 — `#3`.)**\n"
	d, p := parseMarkdown(src)
	ctx := p.Indent().Brackets().Context()
	paired := map[string]int{}
	for _, n := range d.Nodes() {
		if o, ok := n.(*sdom.Opener); ok && ctx.Closer(o) != nil {
			s, _ := o.Render()
			paired[s]++
		}
	}
	want := map[string]int{"~~": 1, "**": 2, "`": 2}
	for k, w := range want {
		if paired[k] != w {
			t.Errorf("%q: %d paired groups, want %d", k, paired[k], w)
		}
	}
}

// CRC: crc-MarkdownParser.md | R402
//
// Emphasis nests by flanking, so a bold heading with bold inside it reads whole; and a
// run longer than an open code span is rejected — a closer that closes nothing — rather
// than content, by decision, so the reader can name it.
func TestEmphasisNestsAndALongerRunIsRejected(t *testing.T) {
	d, p := parseMarkdown("## 5. **A **b** c**. s\n")
	ctx := p.Indent().Brackets().Context()
	var first *sdom.Opener
	for _, n := range d.Nodes() {
		if o, ok := n.(*sdom.Opener); ok {
			first = o
			break
		}
	}
	if first == nil {
		t.Fatal("no opener")
	}
	if got := ctx.InnerText(first); got != "A **b** c" {
		t.Errorf("outer bold reads %q, want the whole title", got)
	}
	_, p = parseMarkdown("a ``b```c`` d\n")
	ctx = p.Indent().Brackets().Context()
	if u := ctx.Unpaired(); len(u) != 1 {
		t.Errorf("%d unpaired closers, want the three-run", len(u))
	}
}

// CRC: crc-MarkdownParser.md | R355
// A span that meets a longer run inside emphasis ends there (R309), and the index ends it
// there too: the emphasis's closing asterisk pairs with its opener rather than being
// tested against a span the parse had already closed.
func TestARejectedRunInsideEmphasisLeavesTheEmphasisPaired(t *testing.T) {
	d, p := parseMarkdown("*a ``b``` c* d\n")
	ctx := p.Indent().Brackets().Context()
	var star *sdom.Opener
	for _, n := range d.Nodes() {
		if o, ok := n.(*sdom.Opener); ok {
			if s, _ := o.Render(); s == "*" {
				star = o
			}
		}
	}
	if star == nil {
		t.Fatal("no emphasis opener")
	}
	if c := ctx.Closer(star); c == nil {
		t.Errorf("the emphasis is unclosed; unpaired %d, unclosed %d", len(ctx.Unpaired()), len(ctx.Unclosed()))
	}
	if u := ctx.Unpaired(); len(u) != 1 {
		t.Errorf("%d unpaired closers, want the three-run alone", len(u))
	}
}

// CRC: crc-MarkdownParser.md | Seq: seq-parse.md#3.4.4 | R455
// Inside a list nothing bounds an emphasis group, so each lone `*` nests in the one
// before and fails. Each is decided once, so forty parse in milliseconds; reading every
// body again took 2.8 s at twenty items and doubles per item. The parse runs on a
// goroutine so that the slow path fails on the deadline rather than running for days.
func TestLoneAsterisksInAListAreDecidedOnce(t *testing.T) {
	const items = 40
	src := "# C\n\n" + strings.Repeat("- x: *T handle\n", items)
	type parsed struct {
		d *sdom.Doc
		p *MarkdownParser
	}
	done := make(chan parsed, 1)
	start := time.Now()
	go func() {
		d, p := parseMarkdown(src)
		done <- parsed{d, p}
	}()
	var r parsed
	select {
	case r = <-done:
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("%d lone asterisks in a list not parsed within 250 ms", items)
	}
	t.Logf("%d items parsed in %v", items, time.Since(start))
	if got, _ := r.d.Render(); got != src {
		t.Fatalf("render differs from source")
	}
	ctx := r.p.Indent().Brackets().Context()
	if c := count(r.d); c.items != items {
		t.Errorf("items %d, want %d", c.items, items)
	}
	if dm := ctx.Demoted(); len(dm) != items {
		t.Errorf("demoted %d, want every asterisk: %d", len(dm), items)
	}
	if u := ctx.Unclosed(); len(u) != 0 {
		t.Errorf("unclosed %d, want none", len(u))
	}
}

// CRC: crc-MarkdownParser.md | R403, R349
// The three groups demote, so the entries after an opener never closed survive, and
// every demotion is listed at its line.
func TestAnOpenerNeverClosedIsText(t *testing.T) {
	src := fixture(t, "unclosed-runs.md")
	d, p := parseMarkdown(src)
	if r, _ := d.Render(); r != src {
		t.Fatalf("render differs from source")
	}
	if c := count(d); c.headings != 5 || c.items != 5 {
		t.Errorf("headings %d items %d, want 5 and 5", c.headings, c.items)
	}
	ctx := p.Indent().Brackets().Context()
	// The one unclosed opener is the two-run the rejected three-run ended (R309); every
	// other group either closed or was demoted.
	if u := ctx.Unclosed(); len(u) != 1 {
		t.Errorf("unclosed %d, want the span the three-run ended", len(u))
	}
	if u := ctx.Unpaired(); len(u) != 1 {
		t.Errorf("unpaired %d, want the three-run alone", len(u))
	} else if s, _ := u[0].Render(); s != "```" {
		t.Errorf("unpaired %q, want the three-run", s)
	}
	// Hand count, in document order: the five-run in prose, the glob's asterisk, the two
	// runs the quoted pattern opens, the bold before the blank line, the trailing two-run.
	want := []struct {
		marker string
		line   int
	}{{"`````", 3}, {"*", 4}, {"**", 6}, {"*", 6}, {"**", 10}, {"``", 23}, {"`", 27}, {"`", 29}}
	dm := ctx.Demoted()
	if len(dm) != len(want) {
		t.Fatalf("demoted %d, want %d: %+v", len(dm), len(want), dm)
	}
	for i, w := range want {
		if line := d.Line(dm[i].Run.Location().Offset() + dm[i].Offset); dm[i].Marker != w.marker || line != w.line {
			t.Errorf("demoted[%d] %q at line %d, want %q at %d", i, dm[i].Marker, line, w.marker, w.line)
		}
	}
	// The fence holding a blank line pairs, and the span around the asterisk pairs.
	paired := 0
	for _, n := range d.Nodes() {
		if o, ok := n.(*sdom.Opener); ok {
			if s, _ := o.Render(); (s == "````" || s == "`") && ctx.Closer(o) != nil {
				paired++
			}
		}
	}
	if paired != 2 {
		t.Errorf("paired fence and span %d, want 2", paired)
	}
}

// CRC: crc-MarkdownParser.md | R346
// The indent parser and the wrapper need no rewind: neither was offered a position inside
// the group, so a heading and a dedented item after a demotion read at their depth.
func TestAHeadingInsideADemotedSpanReadsAtItsDepth(t *testing.T) {
	d, p := parseMarkdown("- a\n  - b `x\n- c\n## d\n")
	c := count(d)
	indents := 0
	for _, n := range d.Nodes() {
		if _, ok := n.(*sdom.Indent); ok {
			indents++
		}
	}
	// Three indents: the document's opening one, the step in, and the step back out.
	if c.items != 3 || c.headings != 1 || indents != 3 {
		t.Errorf("items %d headings %d indents %d, want 3, 1 and 3", c.items, c.headings, indents)
	}
	if dm := p.Indent().Brackets().Context().Demoted(); len(dm) != 1 {
		t.Errorf("demoted %d, want the lone backtick", len(dm))
	}
}

// regions returns the indented code regions' openers in document order, each checked
// to be followed by exactly one Text and its Closer — the whole of a region (R399).
func regions(t *testing.T, d *sdom.Doc, ctx *sdom.BracketContext) []*sdom.Opener {
	t.Helper()
	var g *sdom.BracketGroup
	for i := range LangMarkdown.Brackets {
		if LangMarkdown.Brackets[i].Owner == markdownOwner {
			g = &LangMarkdown.Brackets[i]
		}
	}
	if g == nil || g.Kind != "code" {
		t.Fatalf("no owned code group in LangMarkdown: %+v", g)
	}
	open := regexp.MustCompile(`^(?:` + g.OpenRegex + `)$`)
	nodes := d.Nodes()
	var out []*sdom.Opener
	for i, n := range nodes {
		o, ok := n.(*sdom.Opener)
		if s, _ := n.Render(); !ok || !open.MatchString(s) {
			continue
		}
		if i+2 >= len(nodes) {
			t.Errorf("region opener at %d is not followed by a text and a closer", i)
			continue
		}
		body, isText := nodes[i+1].(*sdom.Text)
		cl, isCloser := nodes[i+2].(*sdom.Closer)
		switch {
		case !isText || !isCloser:
			t.Errorf("region at %d is not opener, text, closer", i)
		case ctx.Closer(o) != cl || ctx.Opener(cl) != o:
			t.Errorf("region at %d does not pair", i)
		case ctx.Enclosing(body) != sdom.Node(o):
			t.Errorf("region body at %d is not enclosed by its opener", i)
		default:
			out = append(out, o)
		}
	}
	return out
}

// regionShape renders each region as opener|body|closer for a compact assertion.
func regionShape(d *sdom.Doc, openers []*sdom.Opener) []string {
	var out []string
	for _, o := range openers {
		i := d.IndexOf(o)
		var parts []string
		for _, n := range d.Nodes()[i : i+3] {
			s, _ := n.Render()
			parts = append(parts, s)
		}
		out = append(out, strings.Join(parts, "|"))
	}
	return out
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#2 | R402, R397, R398, R399
//
// Found by injecting past the alarm list: dropping the blank line before a region left
// the package green, since no source put an indented line straight under a paragraph
// line. That line continues the paragraph, so the case below must open nothing.
func TestAnIndentedCodeRegionIsOneGroup(t *testing.T) {
	cases := []struct {
		name, src string
		want      []string
	}{
		{"mixed", "Para one.\n\n    code `span` **bold** [link](x)\n\n    - [ ] not a box\n" +
			"Para with    four spaces and\ta tab.\n\n- item\n\n    continuation\n\n" +
			"  - nested\n\n      nested continuation\n\nPlain.\n\n\ttab region\n",
			[]string{"    |code `span` **bold** [link](x)\n\n    - [ ] not a box|\n", "\t|tab region|\n"}},
		{"byte 0", "    a\n    b\n", []string{"    |a\n    b|\n"}},
		{"no final newline", "Para.\n\n    end", []string{"    |end|"}},
		{"no blank line before", "Para.\n    still the paragraph\n", nil},
	}
	for _, c := range cases {
		d, p := parseMarkdown(c.src)
		if s, _ := d.Render(); s != c.src {
			t.Errorf("%s: render differs from the source", c.name)
		}
		got := regionShape(d, regions(t, d, p.Indent().Brackets().Context()))
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: regions\n  got  %q\n  want %q", c.name, got, c.want)
		}
	}
	d, _ := parseMarkdown(cases[0].src)
	if c := count(d); c.items != 2 || c.boxes != 0 || c.bolds != 0 {
		t.Errorf("structure recognized inside a region, or the items lost: %+v", c)
	}
	for _, cont := range []string{"continuation", "nested continuation"} {
		nodes := d.Nodes()
		found := false
		for i, n := range nodes {
			if s, _ := n.Render(); i > 0 && strings.HasPrefix(s, cont) {
				_, found = nodes[i-1].(*sdom.Indent)
				break
			}
		}
		if !found {
			t.Errorf("%q does not follow its Indent", cont)
		}
	}
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.3.1 | R395
func TestALineHeadStraightAfterARegion(t *testing.T) {
	cases := []struct{ src, want string }{
		{"Para.\n\n    code\n## Heading\n", "heading"},
		{"Para.\n\n    code\n- [ ] item\n", "list checkbox"},
		{"    code\n- item\n", "list"},
	}
	for _, c := range cases {
		d, _ := parseMarkdown(c.src)
		nodes := d.Nodes()
		var got []string
		for i, n := range nodes {
			if _, ok := n.(*sdom.Closer); !ok || i == 0 {
				continue
			}
			if s, _ := n.Render(); s != "\n" {
				continue
			}
			for _, m := range nodes[i+1:] {
				switch m.(type) {
				case *Heading:
					got = append(got, "heading")
					continue
				case *ListItem:
					got = append(got, "list")
					continue
				case *Checkbox:
					got = append(got, "checkbox")
					continue
				}
				break
			}
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%q: markers after the closer %q, want %q", c.src, got, c.want)
		}
	}
}

// CRC: crc-MarkdownParser.md | Seq: seq-markdown.md#1.1 | R394, R400
func TestAFenceLineInsideARegionOpensNothing(t *testing.T) {
	src := "Para.\n\n    ```sh\n    echo hi\nA [link](x) para.\n\n## Heading\n\n```\nreal\n```\nClosing.\n"
	d, p := parseMarkdown(src)
	ctx := p.Indent().Brackets().Context()
	if got := regionShape(d, regions(t, d, ctx)); !slices.Equal(got, []string{"    |```sh\n    echo hi|\n"}) {
		t.Errorf("region %q", got)
	}
	if c := count(d); c.headings != 1 {
		t.Errorf("the heading is lost: %+v", c)
	}
	var fences []*sdom.Opener
	for _, n := range d.Nodes() {
		if o, ok := n.(*sdom.Opener); ok {
			if s, _ := o.Render(); s == "```" {
				fences = append(fences, o)
			}
		}
	}
	if len(fences) != 1 || ctx.InnerText(fences[0]) != "\nreal\n" {
		t.Errorf("the real fence does not pair with itself: %d fences", len(fences))
	}
	for _, n := range d.Nodes() {
		if s, _ := n.Render(); strings.HasPrefix(s, "Closing") && ctx.Enclosing(n) != nil {
			t.Errorf("the closing paragraph is inside a group")
		}
	}
}

// fenceAt returns the first opener whose bytes are a fence run of the given rune, and
// checks the fence is whole: the opener, one raw Text, and the closer it pairs with.
func fenceAt(t *testing.T, name string, d *sdom.Doc, ctx *sdom.BracketContext, run byte) *sdom.Opener {
	t.Helper()
	nodes := d.Nodes()
	for i, n := range nodes {
		o, ok := n.(*sdom.Opener)
		if s, _ := n.Render(); !ok || len(s) < 3 || strings.Trim(s, string(run)) != "" {
			continue
		}
		if i+2 >= len(nodes) {
			t.Errorf("%s: the fence has no body and closer", name)
			return o
		}
		if _, raw := nodes[i+1].(*sdom.Text); !raw || ctx.Closer(o) != nodes[i+2] {
			t.Errorf("%s: the fence is not opener, one text, its closer: %v", name, nodes[i:i+3])
		}
		return o
	}
	t.Errorf("%s: no %c fence", name, run)
	return nil
}

// CRC: crc-MarkdownParser.md | R402, R403, R404
func TestATildeFenceHidesItsBody(t *testing.T) {
	whole := []struct {
		name, src string
		run       byte
	}{
		{"three", "P.\n\n~~~\n- [ ] in\n## not\n**b**\n~~~\nAfter.\n", '~'},
		{"four", "P.\n\n~~~~\n- [ ] in\n## not\n~~~~\nAfter.\n", '~'},
		{"blank inside", "P.\n\n~~~\na\n\n- [ ] in\n## not\n~~~\nAfter.\n", '~'},
		{"info string", "P.\n\n~~~sh\n## not\n~~~\n", '~'},
		{"mid-line run in body", "~~~\na ~~~ b\n## not\n~~~\n", '~'},
		{"backtick fence inside", "~~~\n```\n## not\n```\n~~~\n", '~'},
		{"inside a backtick fence", "```\n~~~\n## not\n~~~\n```\n", '`'},
	}
	for _, c := range whole {
		d, p := parseMarkdown(c.src)
		if s, _ := d.Render(); s != c.src {
			t.Errorf("%s: no round trip", c.name)
		}
		if got := count(d); got.headings+got.items+got.boxes+got.bolds != 0 {
			t.Errorf("%s: structure read inside the fence: %+v", c.name, got)
		}
		fenceAt(t, c.name, d, p.Indent().Brackets().Context(), c.run)
	}

	d, p := parseMarkdown("- item\n\n  ~~~\n  ## not\n  ~~~\n- next\n")
	if c := count(d); c.items != 2 || c.headings != 0 {
		t.Errorf("in a list: %+v, want the two items and no heading", c)
	}
	fenceAt(t, "in a list", d, p.Indent().Brackets().Context(), '~')

	d, p = parseMarkdown("~~~\n## not\n~~~~\n## Real\n")
	ctx := p.Indent().Brackets().Context()
	if o, ok := d.Nodes()[1].(*sdom.Opener); !ok {
		t.Errorf("longer closer: the fence did not open; node 1 is %T", d.Nodes()[1])
	} else if ctx.Closer(o) != nil {
		t.Errorf("longer closer: the fence pairs; a longer run should end it unclosed")
	}
	if c := count(d); c.headings != 1 {
		t.Errorf("longer closer: %d headings, want the one after the fence", c.headings)
	}

	d, p = parseMarkdown("P.\n\n~~~\n## not\n")
	if c, dem := count(d), p.Indent().Brackets().Context().Demoted(); c.headings != 1 || len(dem) != 1 {
		t.Errorf("unclosed: %d headings and %d demotions, want the fence demoted and its heading read", c.headings, len(dem))
	}

	for _, c := range []struct {
		name, src       string
		headings, bolds int
	}{
		{"mention", "Tags in fences (``` or ~~~) are mentions.\n\n## Real\n", 1, 0},
		{"strike", "~~**Item 1**~~ **DONE**\n\n## Real\n", 1, 2},
	} {
		d, _ := parseMarkdown(c.src)
		got := count(d)
		if got.headings != c.headings || got.bolds != c.bolds {
			t.Errorf("%s: %+v", c.name, got)
		}
		for _, n := range d.Nodes() {
			if s, _ := n.Render(); strings.HasPrefix(s, "~~~") {
				if _, ok := n.(*sdom.Opener); ok {
					t.Errorf("%s: a tilde run opened a fence", c.name)
				}
			}
		}
	}
}
