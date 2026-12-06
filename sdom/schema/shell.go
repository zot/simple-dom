package schema

import (
	"cmp"
	"regexp"
	"slices"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-ShellSchema.md | Seq: seq-declare.md#1 | R136
//
// shellAssignRe announces a shell assignment. There is NO whitespace allowed
// around `=`, and that is not a stylistic choice: `NAME = value` is a command
// invocation, so a lenient `NAME[ \t]*=` would report a command as a declaration.
//
// Lua's rule is the lenient one. The two patterns differ by two characters and by
// what they mean, which is why the difference is written down rather than left to
// whoever copies one into the other.
var shellAssignRe = regexp.MustCompile(`(?:^|[\n;])[ \t]*(?P<name>[\pL_][\pL\pN_]*)=`)

// shellTailRe finds the identifier at the very end of a text node, which is where
// a function's name sits before its `()`.
var shellTailRe = regexp.MustCompile(`[\pL_][\pL\pN_]*$`)

// CRC: crc-ShellSchema.md | R389
//
// shellKeywordFuncRe finds bash's keyword form at the end of a text node: `function` and a
// name at a statement start, then only whitespace before the `{` that opens the body.
var shellKeywordFuncRe = regexp.MustCompile(`(?:^|[\n;])[ \t]*function[ \t]+(?P<name>[\pL_][\pL\pN_]*)\s*$`)

// ShellLang is the Shell schema: no keyword for either shape it recognizes.
var ShellLang = Lang{Bracket: &sdom.LangShell}

const shellSeps = "\n;"

// CRC: crc-ShellSchema.md | Seq: seq-declare.md#2 | R122, R136, R370
//
// Shell runs the shell declaration pass. Both shapes it recognizes are
// keyword-less, so every declaration's DeclarationType is zero-length — a marker
// for where a keyword would have been, and the key its names hang from.
//
// Note that shell's word brackets put much of a file below top level: `if`,
// `while`, `for` and `case` open groups, so assignments inside them are not sought
// by a top-level scan.
//
// Every hit is found first and all are carved in one window, right to left, as Go's
// pass explains: a window per declaration took `/usr/bin/libtool` to 1s against a
// 66ms parse.
func Shell(d *sdom.Doc, ctx *sdom.BracketContext) error {
	hits := shellHits(d, ctx)
	links := map[*sdom.DeclarationType][]*sdom.DeclarationName{}
	split := splits{}
	err := d.Mutate(func() error {
		for i := len(hits) - 1; i >= 0; i-- {
			hit := hits[i]
			kw, rest, err := carveFrom(d, split, hit.node, hit.start, hit.start, sdom.NewDeclarationType)
			if err != nil {
				return err
			}
			// rest is new to this carve, so no earlier hit can name it: plain carve.
			nm, _, err := carve(d, rest, 0, hit.end-hit.start, sdom.NewDeclarationName)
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

type shellHit struct {
	abs        int
	node       sdom.Node
	start, end int
}

// CRC: crc-ShellSchema.md | Seq: seq-declare.md#1 | R131, R136, R370
//
// shellHits finds every declaration of either shape in one scan, in OFFSET order. A
// node's function name ends it, and is met before the assignments earlier in the same
// node, so the hits are sorted: right-to-left carving relies on it.
//
// The function form is recognized from NODES rather than from a pattern: the parse
// has already turned `foo() {` into a text node, an opener, a closer and another
// opener, and that sequence is what this looks for. No string match over the text
// would see it, because the parens are not in the text any more.
func shellHits(d *sdom.Doc, ctx *sdom.BracketContext) []*shellHit {
	ni := shellAssignRe.SubexpIndex("name")
	var hits []*shellHit
	for _, n := range d.Nodes() {
		t, ok := n.(*sdom.Text)
		if !ok || ctx.Enclosing(n) != nil {
			continue
		}
		body, _ := t.Render()

		if m := shellTailRe.FindStringIndex(body); m != nil && shellIsFunc(d, ctx, n) {
			hits = append(hits, &shellHit{abs: n.Location().Offset() + m[0], node: n, start: m[0], end: m[1]})
		}
		// R389 — `function NAME {`, bash's keyword form, has no parens to find.
		if m := shellKeywordFuncRe.FindStringSubmatchIndex(body); m != nil && shellOpensBrace(d, n) &&
			(!usedCaret(body, m[0], shellSeps) || ShellLang.precededBySeparator(d, ctx, n, shellSeps)) {
			hits = append(hits, &shellHit{abs: n.Location().Offset() + m[2], node: n, start: m[2], end: m[3]})
		}
		for _, m := range shellAssignRe.FindAllStringSubmatchIndex(body, -1) {
			ns, ne := m[2*ni], m[2*ni+1]
			if usedCaret(body, m[0], shellSeps) &&
				!ShellLang.precededBySeparator(d, ctx, n, shellSeps) {
				continue
			}
			hits = append(hits, &shellHit{abs: n.Location().Offset() + ns, node: n, start: ns, end: ne})
		}
	}
	slices.SortFunc(hits, func(a, b *shellHit) int { return cmp.Compare(a.abs, b.abs) })
	return hits
}

// R389
// shellOpensBrace reports whether the node after n is a `{` opener: a keyword-form
// function's body.
func shellOpensBrace(d *sdom.Doc, n sdom.Node) bool {
	o, ok := d.Next(n).(*sdom.Opener)
	if !ok {
		return false
	}
	s, _ := o.Render()
	return s == "{"
}

// shellIsFunc reports whether n is followed by an empty paren group, which is what
// makes the identifier ending it a function name rather than a bare word.
func shellIsFunc(d *sdom.Doc, ctx *sdom.BracketContext, n sdom.Node) bool {
	o, ok := d.Next(n).(*sdom.Opener)
	if !ok {
		return false
	}
	if s, _ := o.Render(); s != "(" {
		return false
	}
	c, ok := d.Next(o).(*sdom.Closer)
	return ok && ctx.Opener(c) == o
}

// CRC: crc-ShellSchema.md, crc-DeclSchema.md | Seq: seq-index.md#1.2.2 | R447, R453
// ShellDecls is Shell's declaration reading: its table and this pass, ending at the floor.
var ShellDecls sdom.DeclLang = shellDecls{&sdom.LangShell}

type shellDecls struct{ *sdom.BracketLang }

func (shellDecls) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error { return Shell(d, ctx) }
