package schema

import (
	"regexp"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-LuaSchema.md | Seq: seq-declare.md#1.3 | R131, R135
//
// luaDeclRe announces a Lua declaration two ways in ONE alternation: the keyword
// `local`, and a keyword-less global assignment. The branch that did not
// participate yields the zero location, which is how the schema tells which fired
// with no extra machinery — absence is the zero value, and this is the case the
// stencil builder's Group was built for.
//
// The name class admits `.` and `:` because `M.f = 2` and `M:m` are how a Lua
// module defines its members; \w+ would miss every one of them.
//
// Whitespace around `=` is PERMITTED here and forbidden in shell. The two look
// alike and are not: in shell, `NAME = value` is a command invocation.
var luaDeclRe = regexp.MustCompile(
	`(?:^|[\n;])[ \t]*(?:(?P<kw>local)\b|(?P<name>[\pL_][\pL\pN_.:]*)[ \t]*=)`)

// LuaLang is the Lua schema — the case that breaks anything written against Go,
// because `function` is a BRACKET OPENER rather than text and the name it
// introduces sits inside the group it opened.
var LuaLang = Lang{Bracket: &sdom.LangLua}

const luaSeps = "\n;"

// CRC: crc-LuaSchema.md | Seq: seq-declare.md#1.4 | R132
//
// luaNameAfter walks forward to a name. Unlike Go's walk it does NOT treat an
// opener as a receiver group to jump: Lua has no receivers, and the one opener it
// meets is `function` itself, which is part of the announcement rather than
// something between the announcement and the name. So it steps over that and takes
// the next text with content — which lies INSIDE the group the keyword opened,
// and needs no special case because the array is flat.
func luaNameAfter(d *sdom.Doc, ctx *sdom.BracketContext, from sdom.Node, after int) (sdom.Node, int, int) {
	if t, ok := from.(*sdom.Text); ok {
		if body, _ := t.Render(); after < len(body) {
			if m := luaIdentRe.FindStringIndex(body[after:]); m != nil {
				return from, after + m[0], after + m[1]
			}
		}
	}
	n := LuaLang.skipForward(d, ctx, d.Next(from))
	if o, ok := n.(*sdom.Opener); ok {
		if s, _ := o.Render(); s == "function" {
			n = LuaLang.skipForward(d, ctx, d.Next(o))
		}
	}
	t, ok := n.(*sdom.Text)
	if !ok {
		return nil, 0, 0
	}
	body, _ := t.Render()
	m := luaIdentRe.FindStringIndex(body)
	if m == nil {
		return nil, 0, 0
	}
	return n, m[0], m[1]
}

// luaIdentRe admits the dotted and colon forms a module uses.
var luaIdentRe = regexp.MustCompile(`[\pL_][\pL\pN_.:]*`)

// CRC: crc-LuaSchema.md | Seq: seq-declare.md#2 | R122, R131, R135, R370
//
// Lua runs the Lua declaration pass. It recognizes three shapes: `local`, a bare
// `function` opener at a statement start, and a keyword-less assignment.
//
// Every hit is found first and all are carved in one window, right to left, as Go's
// pass explains: a window per declaration took ark's 2,634-line `app.lua` to 1.5s
// against an 18ms parse.
func Lua(d *sdom.Doc, ctx *sdom.BracketContext) error {
	hits := luaHits(d, ctx)
	links := map[*sdom.DeclarationType][]*sdom.DeclarationName{}
	split := splits{}
	err := d.Mutate(func() error {
		for i := len(hits) - 1; i >= 0; i-- {
			hit := hits[i]
			var kw *sdom.DeclarationType
			var rest sdom.Node
			var err error
			if hit.kwIsNode {
				// R388 — `function` is an opener paired with its `end`, so it is never
				// re-typed: that orphaned the `end` and left the function no group. A
				// zero-length keyword goes in front of it instead, at its location. Nothing
				// is split, so it leaves no remainder for an earlier hit to resolve.
				kw = sdom.NewDeclarationType("", hit.kwNode.Location())
				err = d.Insert(hit.kwNode, kw)
			} else {
				kw, rest, err = carveFrom(d, split, hit.kwNode, hit.kwStart, hit.kwEnd, sdom.NewDeclarationType)
			}
			if err != nil {
				return err
			}
			target, ns, ne := hit.nameNode, hit.nameStart, hit.nameEnd
			if target == hit.kwNode && !hit.kwIsNode {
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

type luaHit struct {
	kwNode             sdom.Node
	kwIsNode           bool // the announcement IS a node, not a substring
	kwStart, kwEnd     int
	nameNode           sdom.Node
	nameStart, nameEnd int
}

// CRC: crc-LuaSchema.md | Seq: seq-declare.md#1.3 | R131, R370
//
// luaHits finds every declaration in one scan, before anything is carved. It tests
// node KINDS as well as matching text, because Lua's `function` is an opener and no
// text pattern can ever see it — which is the whole reason recognition is per-schema.
func luaHits(d *sdom.Doc, ctx *sdom.BracketContext) []*luaHit {
	kwi, ni := luaDeclRe.SubexpIndex("kw"), luaDeclRe.SubexpIndex("name")
	var hits []*luaHit
	// claimed holds the offset of every name an earlier hit took. `local function f` is
	// one declaration: `local` reaches f across the `function` opener, and the opener,
	// met next, must not take f again. The pass that carved before rescanning got this
	// for free, f being a DeclarationName by then and no longer text.
	claimed := map[int]bool{}
	add := func(h *luaHit) {
		at := h.nameNode.Location().Offset() + h.nameStart
		if !claimed[at] {
			claimed[at] = true
			hits = append(hits, h)
		}
	}
	for _, n := range d.Nodes() {
		if ctx.Enclosing(n) != nil {
			continue
		}
		if o, ok := n.(*sdom.Opener); ok {
			s, _ := o.Render()
			if s != "function" {
				continue
			}
			nn, ns, ne := luaNameAfter(d, ctx, o, 0)
			if nn == nil {
				continue
			}
			add(&luaHit{kwNode: o, kwIsNode: true,
				nameNode: nn, nameStart: ns, nameEnd: ne})
			continue
		}
		t, ok := n.(*sdom.Text)
		if !ok {
			continue
		}
		body, _ := t.Render()
		for _, m := range luaDeclRe.FindAllStringSubmatchIndex(body, -1) {
			ks, ke := m[2*kwi], m[2*kwi+1]
			isKw := ks >= 0
			if !isKw {
				ks, ke = m[2*ni], m[2*ni+1]
			}
			if usedCaret(body, m[0], luaSeps) &&
				!LuaLang.precededBySeparator(d, ctx, n, luaSeps) {
				continue
			}
			if !isKw {
				// The keyword-less branch: the match already IS the name, and the
				// declaration has no keyword node of its own.
				add(&luaHit{kwNode: n, kwStart: ks, kwEnd: ks,
					nameNode: n, nameStart: ks, nameEnd: ke})
				continue
			}
			nn, ns, ne := luaNameAfter(d, ctx, n, ke)
			if nn == nil {
				continue
			}
			add(&luaHit{kwNode: n, kwStart: ks, kwEnd: ke,
				nameNode: nn, nameStart: ns, nameEnd: ne})
		}
	}
	return hits
}

// CRC: crc-LuaSchema.md, crc-DeclSchema.md | Seq: seq-index.md#3.3 | R433, R447, R453
// LuaDecls is Lua's declaration reading: Lua's table, this pass, and a body opened before the
// name.
var LuaDecls sdom.DeclLang = luaDecls{&sdom.LangLua}

type luaDecls struct{ *sdom.BracketLang }

func (luaDecls) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error { return Lua(d, ctx) }

func (luaDecls) Ends(d *sdom.Doc, ctx *sdom.BracketContext, _ string) sdom.DeclEnds {
	return luaEnds{d: d, ctx: ctx}
}

// luaEnds reports no owner and ends a declaration through its body.
type luaEnds struct {
	sdom.FloorEnds
	d   *sdom.Doc
	ctx *sdom.BracketContext
}

// CRC: crc-LuaSchema.md | Seq: seq-index.md#3.3 | R433
//
// End extends a declaration whose body opens between its keyword and its name — `local
// function g` — through that body: the group enclosing the name, when it was opened at or after
// the keyword. A group opened before the keyword is the declaration's surroundings.
func (e luaEnds) End(kw, name int, grouped bool, end int) int {
	op := e.ctx.Enclosing(e.d.Nodes()[name])
	if op == nil || e.d.IndexOf(op) < kw {
		return end
	}
	if cl := e.ctx.Closer(op); cl != nil {
		end = max(end, e.d.Line(cl.Location().Offset()))
	}
	return end
}
