// CRC: crc-TypeScriptSchema.md | Seq: seq-index.md#3.4 | R435, R436, R437
package schema

import (
	"sort"
	"strings"
	"unicode"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-TypeScriptSchema.md, crc-DeclSchema.md | Seq: seq-index.md#3.4 | R447, R453, R470
// TypeScriptDecls is TypeScript's declaration reading; TSXDecls is the same pass over
// LangTSX, which reads JSX; JavaScriptDecls is JavaScript's, which differs only in its pass.
var (
	TypeScriptDecls sdom.DeclLang = tsDecls{&sdom.LangTypeScript}
	TSXDecls        sdom.DeclLang = tsDecls{&sdom.LangTSX}
	JavaScriptDecls sdom.DeclLang = jsDecls{tsDecls{&sdom.LangJavaScript}}
)

type tsDecls struct{ *sdom.BracketLang }

func (tsDecls) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error { return TypeScript(d, ctx) }

func (tsDecls) Ends(d *sdom.Doc, ctx *sdom.BracketContext, src string) sdom.DeclEnds {
	return newTSEnds(d, ctx, src)
}

type jsDecls struct{ tsDecls }

func (jsDecls) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error { return JavaScript(d, ctx) }

// CRC: crc-TypeScriptSchema.md | Seq: seq-index.md#3.4 | R435, R436, R437
//
// tsEnds finds where a TypeScript statement declaration ends, which its bracket groups alone do
// not say: it runs on past its last group to its `;` or to the newline that ends it. The rule is
// respec's (its chunks.go, R101), measured there and in mini-spec against two TypeScript trees;
// tops holds each top-level declaration's node and line start, the limit no walk runs past.
type tsEnds struct {
	sdom.FloorEnds
	d     *sdom.Doc
	ctx   *sdom.BracketContext
	nodes []sdom.Node
	src   string
	tops  []tsTop
}

// tsTop is one top-level declaration keyword: its node index and the offset its line starts at.
type tsTop struct{ node, from int }

// newTSEnds records the top-level keywords; a method's keyword is empty and is not one.
func newTSEnds(d *sdom.Doc, ctx *sdom.BracketContext, src string) *tsEnds {
	w := &tsEnds{d: d, ctx: ctx, nodes: d.Nodes(), src: src}
	for i, n := range w.nodes {
		if kw, ok := n.(*sdom.DeclarationType); ok && renderText(kw) != "" {
			w.tops = append(w.tops, tsTop{i, strings.LastIndexByte(src[:w.off(kw)], '\n') + 1})
		}
	}
	return w
}

// tsBodyKeywords end at the close of their body, which the floor already finds; so does an enum
// of any kind, and a method, whose keyword is empty (R437).
var tsBodyKeywords = map[string]bool{"": true, "function": true, "class": true, "interface": true, "enum": true, "namespace": true}

// End is the floor for a body keyword, and the statement's own end for a const, let, var or
// type (R435, R436).
func (w *tsEnds) End(kw, name int, grouped bool, floor int) int {
	keyword := renderText(w.nodes[kw])
	if tsBodyKeywords[keyword] || strings.HasSuffix(keyword, "enum") {
		return floor
	}
	return w.statementEnd(kw, name, grouped)
}

// off is the byte offset node n starts at.
func (w *tsEnds) off(n sdom.Node) int { return n.Location().Offset() }

// skip is the index after the group node i opens, or i+1 for any other node.
func (w *tsEnds) skip(i int) int {
	if op, ok := w.nodes[i].(*sdom.Opener); ok {
		if cl := w.ctx.Closer(op); cl != nil {
			return w.d.IndexOf(cl) + 1
		}
	}
	return i + 1
}

// end is the offset just past node i, or past its whole group when it opens one.
func (w *tsEnds) end(i int) int {
	n := w.nodes[w.skip(i)-1]
	return w.off(n) + len(renderText(n))
}

// isComment reports whether an opener begins a comment.
func (w *tsEnds) isComment(op sdom.Node) bool {
	g := w.ctx.Language().GroupFor(renderText(op))
	return g != nil && g.Kind == "comment"
}

// continuesAfter are the last code characters that carry a statement onto the next line;
// continuesBefore are the first characters of a line that continue the one above. `>` counts
// after a line only as the end of `=>`, which a type's `Foo<Bar>` is not; before one it closes a
// type's `<…>`, which the bracket table does not group.
const (
	continuesAfter  = "=,([{+-*/%&|^!?:<."
	continuesBefore = ".?:+-*/&|=,)]}>"
)

// statementEnd is the last line of the const, let, var or type whose keyword is node kw and name
// node name: through its `;`, or the newline that ends a complete statement — code has followed
// the name, the last code character does not continue, and the next code line does not start
// with one that does. A binding of a `const a = …, b = …` list ends at its `,`; no statement
// reaches the next top-level declaration.
func (w *tsEnds) statementEnd(kw, name int, list bool) int {
	limit := len(w.src)
	if at := sort.Search(len(w.tops), func(k int) bool { return w.tops[k].node > kw }); at < len(w.tops) {
		limit = w.tops[at].from
	}
	return w.d.Line(max(w.statementTo(name, limit, list)-1, 0))
}

// statementTo is the offset just past the statement's end, for statementEnd.
func (w *tsEnds) statementTo(name, limit int, list bool) int {
	var last byte // last code character, 0 when none yet; '=' after `=>`
	for i := name + 1; i < len(w.nodes) && w.off(w.nodes[i]) < limit; i = w.skip(i) {
		switch n := w.nodes[i].(type) {
		case *sdom.Opener:
			if w.isComment(n) {
				if renderText(n) == "//" && last != 0 && w.endsAt(last, i+1, 0) { // its closer is the newline
					return w.end(i) - 1
				}
				continue
			}
			last = w.src[w.end(i)-1]
		case *sdom.Closer:
			return w.off(n) // the enclosing group closed
		default:
			t := renderText(n)
			for k := 0; k < len(t); k++ {
				switch ch := t[k]; {
				case ch == ';' || (ch == ',' && list):
					return w.off(n) + k + 1
				case ch == '\n':
					if last != 0 && w.endsAt(last, i, k+1) {
						return w.off(n) + k
					}
				case ch == ' ' || ch == '\t' || ch == '\r':
				case ch == '>' && last == '=': // `=>` continues
				default:
					last = ch
				}
			}
		}
	}
	return trimEnd(w.src, limit)
}

// endsAt reports whether a statement ends at a newline: last does not continue, and the next code
// character, from node i at byte k, does not either.
func (w *tsEnds) endsAt(last byte, i, k int) bool {
	if strings.IndexByte(continuesAfter, last) >= 0 {
		return false
	}
	for ; i < len(w.nodes); i, k = w.skip(i), 0 {
		switch n := w.nodes[i].(type) {
		case *sdom.Opener:
			if w.isComment(n) {
				continue
			}
			return strings.IndexByte(continuesBefore, renderText(n)[0]) < 0
		case *sdom.Closer:
			return true
		default:
			t := renderText(n)
			for ; k < len(t); k++ {
				if ch := t[k]; !unicode.IsSpace(rune(ch)) {
					return strings.IndexByte(continuesBefore, ch) < 0
				}
			}
		}
	}
	return true
}

// trimEnd backs off from limit over trailing whitespace and the comment lines before the next
// declaration, which belong to no declaration (R438).
func trimEnd(text string, limit int) int {
	for {
		t := strings.TrimRight(text[:limit], " \t\r\n")
		ls := strings.LastIndexByte(t, '\n') + 1
		line := strings.TrimSpace(t[ls:])
		if len(t) < limit && ls > 0 && (strings.HasPrefix(line, "//") || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "/*")) {
			limit = ls
			continue
		}
		return len(t)
	}
}

// renderText is a node's text; a leaf's render does not fail.
func renderText(n sdom.Node) string {
	s, _ := n.Render()
	return s
}
