package schema

import (
	"regexp"
	"strings"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-GoSchema.md | Seq: seq-declare.md#1 | R137
//
// goDeclRe announces a Go declaration. The separator is CONSUMED by a
// non-capturing group and the tail is \b, and both are forced rather than chosen:
// Go's regexp supports neither lookbehind nor lookahead, so (?<=[\n;]\s*) and
// (?=\s) do not compile. \b is the better rule anyway — it rejects "constant"
// while admitting a keyword followed by punctuation.
var goDeclRe = regexp.MustCompile(`(?:^|[\n;])[ \t]*(?P<kw>func|var|type|const)\b`)

// goListRe captures a whole name list at the start of a line inside a group, for
// splitting afterwards. It is one group on purpose: a REPEATED capture reports only
// its last iteration, so "B, C, D" would yield B and D and lose C.
var goListRe = regexp.MustCompile(`(?:^|[\n;])[ \t]*(?P<names>[\pL_][\pL\pN_]*(?:[ \t]*,[ \t]*[\pL_][\pL\pN_]*)*)[ \t]*(?:=|[\pL_])`)

// GoLang is the Go schema. TypeScript and JavaScript follow the same shape; every
// Go declaration keyword is ordinary text, which is what makes it the easy case
// and what makes a schema written only against it fail to generalize.
var GoLang = Lang{Bracket: &sdom.LangGo}

const goSeps = "\n;"

type goHit struct {
	kwNode             sdom.Node
	kwStart, kwEnd     int
	nameNode           sdom.Node // nil when the declaration is a group
	nameStart, nameEnd int
	group              []goGroupText // the text directly inside a grouped declaration's parens
}

// goGroupText is one text node directly inside a grouped declaration's parens, and whether a
// name list may begin at its start: in the first, or after a separator, but not where the text
// resumes mid-line after a nested group (R387).
type goGroupText struct {
	node     sdom.Node
	lineHead bool
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#1 | R151, R369
//
// goSameLine reports whether a name reaches its opening paren without crossing a
// newline. That is exactly what semicolon insertion makes required, and it lets
// this schema reject what Go rejects.
//
// Measured against the compiler: "func foo (x int) {" and "func bar /* c */ (x
// int) {" are both LEGAL, so the name need not abut the paren. "func baz\n(x int)"
// is not, and neither is a comment carrying a newline between them — Go treats a
// general comment containing one as a newline.
//
// So the test is over the SOURCE SPAN rather than over nodes: comment bytes are in
// it by construction, which is what makes the multi-line-comment case fall out
// instead of needing its own rule.
func goSameLine(d *sdom.Doc, ctx *sdom.BracketContext, nameNode sdom.Node, nameEnd int) bool {
	o, ok := GoLang.skipForward(d, ctx, d.Next(nameNode)).(*sdom.Opener)
	if !ok {
		// No paren came after the name, and that answer does not depend on
		// whether something else follows the name inside its own node.
		return false
	}
	from := nameNode.Location().Offset() + nameEnd
	// R369 — a generic func's type parameters sit between the name and the paren. The rule
	// holds on both sides of them, since a semicolon is inserted after a `]` at a line's end as
	// after the name; inside the brackets, newlines are legal and nothing is examined.
	if s, _ := o.Render(); s == "[" {
		c := ctx.Closer(o)
		if c == nil || !sameLine(d.Source(), from, o.Location().Offset()) {
			return false
		}
		cs, _ := c.Render()
		from = c.Location().Offset() + len(cs)
		if o, ok = GoLang.skipForward(d, ctx, d.Next(c)).(*sdom.Opener); !ok {
			return false
		}
	}
	if s, _ := o.Render(); s != "(" {
		return false
	}
	return sameLine(d.Source(), from, o.Location().Offset())
}

// sameLine reports whether src[start:end] crosses no newline; a span out of order or out of
// bounds is not on one line.
func sameLine(src string, start, end int) bool {
	if start < 0 || end > len(src) || start > end {
		return false
	}
	return !strings.ContainsRune(src[start:end], '\n')
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#1 | R131, R134, R138, R141, R367
//
// goHits finds every declaration in one scan, before anything is carved.
//
// R133: recognition runs over TOP-LEVEL text nodes only, so commented-out code
// cannot match — a comment is a bracket group and its interior is not top level,
// which costs nothing to get.
//
// R142: no indent node is produced anywhere here. Bracket depth already pinpoints
// a declaration, so indentation is irrelevant to recognition; a tool emitting a
// matching indent reads it from the preceding text.
//
// Every hit is read from the unsplit document, which is what the pass that carved each
// before finding the next also read: a match at a carve's remainder fails the
// statement-start test there exactly as it fails it inside the whole node.
func goHits(d *sdom.Doc, ctx *sdom.BracketContext) []*goHit {
	kwi := goDeclRe.SubexpIndex("kw")
	var hits []*goHit
	for _, n := range d.Nodes() {
		t, ok := n.(*sdom.Text)
		if !ok || ctx.Enclosing(n) != nil {
			continue
		}
		body, _ := t.Render()
		for _, m := range goDeclRe.FindAllStringSubmatchIndex(body, -1) {
			ks, ke := m[2*kwi], m[2*kwi+1]
			if usedCaret(body, m[0], goSeps) &&
				!GoLang.precededBySeparator(d, ctx, n, goSeps) {
				continue
			}
			keyword := body[ks:ke]
			hit := &goHit{kwNode: n, kwStart: ks, kwEnd: ke}
			if keyword != "func" {
				if g := goGroupBody(d, ctx, n, ke); len(g) > 0 {
					hit.group = g
					hits = append(hits, hit)
					continue
				}
			}
			nn, ns, ne := goNameAfter(d, ctx, n, ke)
			if nn == nil {
				continue
			}
			if keyword == "func" && !goSameLine(d, ctx, nn, ne) {
				continue
			}
			hit.nameNode, hit.nameStart, hit.nameEnd = nn, ns, ne
			hits = append(hits, hit)
		}
	}
	return hits
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#2.4 | R387
//
// goGroupBody returns the text nodes directly inside a grouped declaration's parens, or none
// when the keyword introduces no group. A member's value may hold a group of its own — a call's
// parens, a string's quotes, a struct's braces — which splits that text, so every such node is
// read, not the first alone. They are collected here because navigation refuses inside the
// mutation window that carves them.
func goGroupBody(d *sdom.Doc, ctx *sdom.BracketContext, kwNode sdom.Node, after int) []goGroupText {
	if body, _ := kwNode.Render(); after < len(body) && strings.TrimSpace(body[after:]) != "" {
		return nil // something other than a group follows the keyword
	}
	o, ok := GoLang.skipForward(d, ctx, d.Next(kwNode)).(*sdom.Opener)
	if !ok {
		return nil
	}
	if s, _ := o.Render(); s != "(" {
		return nil
	}
	closer := ctx.Closer(o)
	var texts []goGroupText
	for n := d.Next(o); n != nil && n != closer; n = d.Next(n) {
		if _, ok := n.(*sdom.Text); !ok || ctx.Enclosing(n) != o {
			continue
		}
		lineHead := d.Prev(n) == o || GoLang.precededBySeparator(d, ctx, n, goSeps)
		texts = append(texts, goGroupText{node: n, lineHead: lineHead})
	}
	return texts
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#2 | R122, R124, R125, R126, R127, R128, R140, R148, R367, R368
//
// Go runs the Go declaration pass over an already-parsed document.
//
// Every hit is found first, then all are carved in ONE mutation window. A window ends in
// a rebuild of the whole document, so a window per declaration was quadratic in what the
// pass found — 1.5s on a 6,000-line file against a 38ms parse, measured by mini-spec on
// 2026-10-30 — and so was rescanning from the top for each next hit.
//
// Targets must be resolved before the window, since navigation refuses inside one, and a
// carve splits a node a later carve still names. So the hits are carved RIGHT TO LEFT:
// Split's left remainder begins where the original began, and every hit's nodes lie at or
// after its keyword, so each carve leaves every earlier hit's bytes in a left remainder, and
// a hit naming a split node is resolved to that remainder at the same offsets.
//
// The links are stamped AFTER the window closes, since reading the generation refuses
// inside one.
func Go(d *sdom.Doc, ctx *sdom.BracketContext) error {
	hits := goHits(d, ctx)
	links := map[*sdom.DeclarationType][]*sdom.DeclarationName{}
	split := splits{}
	err := d.Mutate(func() error {
		for i := len(hits) - 1; i >= 0; i-- {
			hit := hits[i]
			kw, rest, err := carveFrom(d, split, hit.kwNode, hit.kwStart, hit.kwEnd, sdom.NewDeclarationType)
			if err != nil {
				return err
			}
			if hit.group != nil {
				names, err := goCarveGroup(d, split, hit.group)
				if err != nil {
					return err
				}
				links[kw] = names
				continue
			}
			target, ns, ne := hit.nameNode, hit.nameStart, hit.nameEnd
			if hit.nameNode == hit.kwNode {
				// The name shared the keyword's node, so it now lives in what
				// remained to the right of it.
				target, ns, ne = rest, ns-hit.kwEnd, ne-hit.kwEnd
			}
			nm, _, err := carveFrom(d, split, target, ns, ne, sdom.NewDeclarationName)
			if err != nil {
				return err
			}
			links[kw] = []*sdom.DeclarationName{nm}
		}
		return nil
	})
	if err != nil {
		return err
	}
	ctx.SetDeclarations(links)
	return nil
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#2.4 | R387, R140
//
// goCarveGroup carves every name out of a grouped declaration's interior text
// nodes, threading the remainder so each carve starts from what the last one
// left. A name list is captured WHOLE and split here, because a repeated capture
// group reports only its last iteration.
func goCarveGroup(d *sdom.Doc, sp splits, group []goGroupText) ([]*sdom.DeclarationName, error) {
	li := goListRe.SubexpIndex("names")
	var names []*sdom.DeclarationName
	for _, g := range group {
		node, base := sp.resolve(g.node), 0
		body, _ := node.Render()
		for _, m := range goListRe.FindAllStringSubmatchIndex(body, -1) {
			if !g.lineHead && usedCaret(body, m[0], goSeps) {
				continue // R387 — text resuming mid-line after a nested group begins no list
			}
			listStart, listEnd := m[2*li], m[2*li+1]
			list := body[listStart:listEnd]
			for _, im := range identRe.FindAllStringIndex(list, -1) {
				s, e := listStart+im[0], listStart+im[1]
				if node == nil || s < base {
					continue
				}
				nm, rest, err := carve(d, node, s-base, e-base, sdom.NewDeclarationName)
				if err != nil {
					return nil, err
				}
				names = append(names, nm)
				node, base = rest, e
			}
		}
	}
	return names, nil
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#1.4 | R132, R147, R149
//
// goNameAfter walks forward from a keyword to the name it announces, and the skip
// runs before EVERY decision rather than once at the start.
//
// rest is what remains of the keyword's own node after it, which is where a plain
// Go declaration's name lives. An opener met after skipping is a receiver group and
// is jumped to its closer. Skipped whitespace may contain a separator and the walk
// crosses it, because a declaration may span lines.
//
// It returns the node holding the name and the identifier's bounds within it.
func goNameAfter(d *sdom.Doc, ctx *sdom.BracketContext,
	kwNode sdom.Node, after int) (sdom.Node, int, int) {

	if t, ok := kwNode.(*sdom.Text); ok {
		if body, _ := t.Render(); after < len(body) {
			if m := identRe.FindStringIndex(body[after:]); m != nil &&
				strings.TrimSpace(body[after:after+m[0]]) == "" {
				return kwNode, after + m[0], after + m[1]
			}
		}
	}
	n := GoLang.skipForward(d, ctx, d.Next(kwNode))
	if o, ok := n.(*sdom.Opener); ok && !GoLang.isComment(o) {
		c := ctx.Closer(o)
		if c == nil {
			return nil, 0, 0
		}
		n = GoLang.skipForward(d, ctx, d.Next(c))
	}
	t, ok := n.(*sdom.Text)
	if !ok {
		return nil, 0, 0
	}
	body, _ := t.Render()
	m := identRe.FindStringIndex(body)
	if m == nil {
		return nil, 0, 0
	}
	return n, m[0], m[1]
}

// CRC: crc-GoSchema.md, crc-DeclSchema.md | Seq: seq-index.md#3.5 | R442, R447, R453
// GoDecls is Go's declaration reading: Go's table, this pass, and a func's owner.
var GoDecls sdom.DeclLang = goDecls{&sdom.LangGo}

type goDecls struct{ *sdom.BracketLang }

func (goDecls) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error { return Go(d, ctx) }

func (goDecls) Ends(d *sdom.Doc, ctx *sdom.BracketContext, _ string) sdom.DeclEnds {
	return goEnds{d: d, ctx: ctx}
}

// goEnds ends at the floor and names a func's owner.
type goEnds struct {
	sdom.FloorEnds
	d   *sdom.Doc
	ctx *sdom.BracketContext
}

// CRC: crc-GoSchema.md | Seq: seq-index.md#3.5 | R442
//
// Owner is the type named by the receiver group between a func's keyword and its name, or ""
// when there is none: `(d *Doc)` and `(Doc)` both answer `Doc`, and a type parameter list is
// dropped. Only a func is asked — a grouped const or var would re-render its whole group per
// member and name its last word as a receiver.
func (e goEnds) Owner(kw, name int) string {
	nodes := e.d.Nodes()
	if renderText(nodes[kw]) != "func" {
		return ""
	}
	for _, n := range nodes[kw+1 : name] {
		op, ok := n.(*sdom.Opener)
		if !ok || renderText(op) != "(" {
			continue
		}
		inner := e.ctx.InnerText(op)
		if at := strings.IndexByte(inner, '['); at >= 0 {
			inner = inner[:at]
		}
		fields := strings.Fields(inner)
		if len(fields) == 0 {
			return ""
		}
		return strings.TrimPrefix(fields[len(fields)-1], "*")
	}
	return ""
}
