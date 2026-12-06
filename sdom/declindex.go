// CRC: crc-DeclIndex.md | Seq: seq-index.md#1 | R428, R429, R452
package sdom

import "strings"

// CRC: crc-DeclIndex.md | Seq: seq-index.md#1.2 | R444, R448
//
// DeclLang is one language's declaration reading. A bracket table is one already — the base
// defaults are BracketLang's own methods — and a language with declarations embeds its table
// and overrides what it needs. The index calls every method through this interface: Go
// embedding is not virtual, so a default calling a sibling would get the base's, never the
// override.
type DeclLang interface {
	Sources(src string) []string
	Parse(src string) (*Doc, *BracketContext)
	Mark(d *Doc, ctx *BracketContext) error
	Ends(d *Doc, ctx *BracketContext, src string) DeclEnds
}

// CRC: crc-DeclIndex.md | Seq: seq-index.md#3 | R449
//
// DeclEnds ends the declarations of one parsed source. It is built once per source, so a
// rule needing the whole source (TypeScript's top-level keywords) keeps it here. kw and name
// are node indices; End may extend floor and the index never lets it shorten it.
type DeclEnds interface {
	Owner(kw, name int) string
	End(kw, name int, grouped bool, floor int) int
}

// CRC: crc-DeclIndex.md | R428, R442, R450
//
// Decl is one declaration: its name as declared, its keyword, the type it belongs to ("" for
// none), and its 1-based, inclusive lines.
type Decl struct {
	Name, Keyword, Owner string
	Start, End           int
}

// CRC: crc-DeclIndex.md | Seq: seq-index.md#1 | R428, R430, R432, R438, R440, R450, R451
//
// IndexDeclarations is every declaration in src, sources in order and each in node order. A
// parse or pass that refuses, or a stale context, is an error: an empty slice means the source
// declares nothing, which a consumer must be able to tell from could-not-read.
func IndexDeclarations(l DeclLang, src string) ([]Decl, error) {
	var ds []Decl
	for _, s := range l.Sources(src) {
		d, ctx := l.Parse(s)
		if err := l.Mark(d, ctx); err != nil {
			return nil, err
		}
		ends := l.Ends(d, ctx, s)
		for kw, n := range d.Nodes() {
			key, ok := n.(*DeclarationType)
			if !ok {
				continue
			}
			names, err := ctx.DeclarationNames(key)
			if err != nil {
				return nil, err
			}
			keyword := renderText(key)
			grouped := len(names) > 1
			for _, name := range names {
				at := d.IndexOf(name)
				// R430 — a grouped member starts at its own line; a plain one at its keyword's.
				from := key.Location().Offset()
				if grouped {
					from = name.Location().Offset()
				}
				fl := floor(d, ctx, at)
				ds = append(ds, Decl{
					Name:    renderText(name),
					Keyword: keyword,
					Owner:   ends.Owner(kw, at),
					Start:   d.Line(from),
					// R432 — a language extends the floor; it never shortens it.
					End: max(fl, ends.End(kw, at, grouped, fl)),
				})
			}
		}
	}
	return ds, nil
}

// CRC: crc-DeclIndex.md | Seq: seq-index.md#3.1 | R431, R438
//
// floor is the last line a bracket group opened within the extent closes on, walking forward
// from the name at node index name. A node beginning past the extent ends the walk, which is
// what keeps the successor's doc comment out.
func floor(d *Doc, ctx *BracketContext, name int) int {
	nodes := d.Nodes()
	end := d.Line(nodes[name].Location().Offset())
	for _, n := range nodes[name+1:] {
		if d.Line(n.Location().Offset()) > end {
			break
		}
		if op, ok := n.(*Opener); ok {
			if cl := ctx.Closer(op); cl != nil {
				end = max(end, d.Line(cl.Location().Offset()))
			}
		}
	}
	return end
}

// CRC: crc-DeclIndex.md | Seq: seq-index.md#3.1 | R445
//
// FloorEnds ends every declaration at its floor and gives none an owner: the base's ends, and
// the half a language embeds when it overrides only the other.
type FloorEnds struct{}

func (FloorEnds) Owner(kw, name int) string                     { return "" }
func (FloorEnds) End(kw, name int, grouped bool, floor int) int { return floor }

// CRC: crc-BracketLang.md | Seq: seq-index.md#1.1 | R445, R446
// Sources is the source whole: the base reads one.
func (l *BracketLang) Sources(src string) []string { return []string{src} }

// CRC: crc-BracketLang.md | Seq: seq-index.md#1.2.1 | R445
// Parse parses src with this table alone.
func (l *BracketLang) Parse(src string) (*Doc, *BracketContext) {
	bp := NewBracketParser(l)
	return Parse(src, 0, bp), bp.Context()
}

// CRC: crc-BracketLang.md | Seq: seq-index.md#1.2.2 | R445, R446
// Mark marks nothing: a table with no declaration sites has an empty index.
func (l *BracketLang) Mark(*Doc, *BracketContext) error { return nil }

// CRC: crc-BracketLang.md | Seq: seq-index.md#1.2.3 | R445
// Ends ends every declaration at its floor.
func (l *BracketLang) Ends(*Doc, *BracketContext, string) DeclEnds { return FloorEnds{} }

// CRC: crc-IndentLang.md | Seq: seq-index.md#1.2.1 | R445
// Parse parses src by indentation, with the brackets inside the lines as the context.
func (l *IndentLang) Parse(src string) (*Doc, *BracketContext) {
	ip := NewIndentParser(l)
	return Parse(src, 0, ip), ip.Brackets().Context()
}

// CRC: crc-IndentLang.md | Seq: seq-index.md#3.2 | R434, R445
// Ends ends each declaration at its indent frame.
func (l *IndentLang) Ends(d *Doc, ctx *BracketContext, _ string) DeclEnds {
	return frameEnds{l: l, d: d, ctx: ctx}
}

// frameEnds ends a declaration in an indent language at its frame, which is not a bracket
// group.
type frameEnds struct {
	FloorEnds
	l   *IndentLang
	d   *Doc
	ctx *BracketContext
}

// CRC: crc-IndentLang.md | Seq: seq-index.md#3.2 | R434, R438
//
// End runs to the first line start at or left of the declaration's own column and ends on the
// last line with code on it, so a trailing comment or blank line is not in the range. A group
// of the table's Transparent kind is skipped whole: this package compares two configured
// strings and never learns what a comment is. Bracket depth is no concern — a line start is
// only read at depth 0.
func (e frameEnds) End(kw, name int, grouped bool, end int) int {
	nodes := e.d.Nodes()
	own := 0
	for i := kw - 1; i >= 0; i-- {
		if in, ok := nodes[i].(*Indent); ok {
			own = e.l.column(renderText(in))
			break
		}
	}
	for i := kw + 1; i < len(nodes); i++ {
		n := nodes[i]
		if in, ok := n.(*Indent); ok {
			if e.l.column(renderText(in)) <= own {
				break
			}
			continue
		}
		if op, ok := n.(*Opener); ok {
			if g := e.ctx.Language().GroupFor(renderText(op)); g != nil && g.Kind == e.l.Transparent {
				if cl := e.ctx.Closer(op); cl != nil {
					i = e.d.IndexOf(cl)
				}
				continue
			}
		}
		if code := strings.TrimRight(renderText(n), " \t\n\r\f"); code != "" {
			end = max(end, e.d.Line(n.Location().Offset()+len(code)-1))
		}
	}
	return end
}

// renderText is a node's text; a leaf's render does not fail.
func renderText(n Node) string {
	s, _ := n.Render()
	return s
}
