package schema

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#1 | R137, R376
//
// tsDeclRe announces a top-level TypeScript declaration: modifiers on the keyword's line,
// then the keyword. Go's shape, with the separator consumed and a \b tail for the same
// RE2 reasons. `const enum` is one keyword and is tried before `const`.
var tsDeclRe = regexp.MustCompile(`(?:^|[\n;])[ \t]*(?:(?:export|default|async|declare|abstract)[ \t]+)*` +
	`(?P<kw>const[ \t]+enum|function|class|interface|type|enum|namespace|const|let|var)\b`)

// CRC: crc-TypeScriptSchema.md | R381
//
// tsMemberTailRe finds a method's name where it must sit: ending a text node, before the
// parameters' `(` opener. An optional `?` or `!` and type parameters may follow the name.
var tsMemberTailRe = regexp.MustCompile(`(#?[\pL_$][\pL\pN_$]*)[ \t]*[?!]?[ \t]*(?:<[^\n]*>)?[ \t]*$`)

// tsMemberPrefixRe is what may stand between a member start and a method's name: modifiers
// only, each followed by more of the member, and a generator's `*`.
var tsMemberPrefixRe = regexp.MustCompile(`^[ \t\r]*(?:(?:public|private|protected|static|readonly|abstract|override|async|declare|accessor|get|set)[ \t]+|\*[ \t]*)*$`)

// tsIdentRe is a JavaScript identifier: `$` is a name character.
var tsIdentRe = regexp.MustCompile(`^[\pL_$][\pL\pN_$]*`)

// TypeScriptLang is the TypeScript schema, over `LangTypeScript`, which is `LangJavaScript`
// without JSX.
var TypeScriptLang = Lang{Bracket: &sdom.LangTypeScript}

// tsSeps separate statements in text; tsStmtSeps also count a `}` closer before one, since
// a block ends a statement (R378). A member start inside a class body also follows the
// body's own `{`.
const (
	tsSeps       = "\n;"
	tsStmtSeps   = "\n;}"
	tsMemberSeps = "\n;{}"
)

// tsSameLineKeywords take their name only on their own line: TypeScript reads `type` ⏎
// `Foo` as two expression statements (R377).
var tsSameLineKeywords = map[string]bool{"type": true, "interface": true, "namespace": true}

// tsHit is one declaration: a keyword and its name, or a method's name alone (kwNode nil),
// and the later names of a binding list.
type tsHit struct {
	abs                int
	kwNode             sdom.Node
	kwStart, kwEnd     int
	nameNode           sdom.Node
	nameStart, nameEnd int
	more               []tsName
}

// tsName is a name found in a node, at [start,end) of its text.
type tsName struct {
	node       sdom.Node
	start, end int
}

// tsListKeywords announce a binding list (R386).
var tsListKeywords = map[string]bool{"const": true, "let": true, "var": true}

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#2 | R122, R124, R125, R126, R127, R128, R370, R382
//
// TypeScript runs the TypeScript declaration pass over an already-parsed document.
//
// Every hit is found first, top-level declarations and methods together, and all are carved
// in one mutation window, right to left in offset order, as Go's pass explains. A method has
// no keyword, so its DeclarationType is zero-length at its name, Shell's shape (R382).
func TypeScript(d *sdom.Doc, ctx *sdom.BracketContext) error {
	hits := tsHits(d, ctx)
	links := map[*sdom.DeclarationType][]*sdom.DeclarationName{}
	split := splits{}
	err := d.Mutate(func() error {
		for i := len(hits) - 1; i >= 0; i-- {
			hit := hits[i]
			if hit.kwNode == nil {
				kw, rest, err := carveFrom(d, split, hit.nameNode, hit.nameStart, hit.nameStart, sdom.NewDeclarationType)
				if err != nil {
					return err
				}
				// rest is new to this carve, so no earlier hit can name it: plain carve.
				nm, _, err := carve(d, rest, 0, hit.nameEnd-hit.nameStart, sdom.NewDeclarationName)
				if err != nil {
					return err
				}
				links[kw] = []*sdom.DeclarationName{nm}
				continue
			}
			// R386 — a list's later names lie after its keyword and first name, so right to
			// left they are carved first, and linked after the first in source order.
			names := make([]*sdom.DeclarationName, 1+len(hit.more))
			for j := len(hit.more) - 1; j >= 0; j-- {
				m := hit.more[j]
				nm, _, err := carveFrom(d, split, m.node, m.start, m.end, sdom.NewDeclarationName)
				if err != nil {
					return err
				}
				names[1+j] = nm
			}
			kw, rest, err := carveFrom(d, split, hit.kwNode, hit.kwStart, hit.kwEnd, sdom.NewDeclarationType)
			if err != nil {
				return err
			}
			target, ns, ne := hit.nameNode, hit.nameStart, hit.nameEnd
			if hit.nameNode == hit.kwNode {
				target, ns, ne = rest, ns-hit.kwEnd, ne-hit.kwEnd
			}
			nm, _, err := carveFrom(d, split, target, ns, ne, sdom.NewDeclarationName)
			if err != nil {
				return err
			}
			names[0] = nm
			links[kw] = names
		}
		return nil
	})
	if err != nil {
		return err
	}
	ctx.SetDeclarations(links)
	return nil
}

// CRC: crc-TypeScriptSchema.md | R385
//
// JavaScript runs the TypeScript pass. JavaScript's declarations are TypeScript's without
// the types, and the words TypeScript adds declare nothing in JavaScript.
func JavaScript(d *sdom.Doc, ctx *sdom.BracketContext) error { return TypeScript(d, ctx) }

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#1 | R131, R134, R376, R378, R379, R381
//
// tsHits finds every declaration in one scan over the unsplit document, in offset order:
// keywords at a statement start in top-level text, then, for each class found, the methods
// directly in its body. Methods lie inside a group, so they are found from their class
// rather than by the top-level scan, and the sort puts them back in place.
func tsHits(d *sdom.Doc, ctx *sdom.BracketContext) []*tsHit {
	kwi := tsDeclRe.SubexpIndex("kw")
	var hits []*tsHit
	for _, n := range d.Nodes() {
		t, ok := n.(*sdom.Text)
		if !ok || ctx.Enclosing(n) != nil {
			continue
		}
		body, _ := t.Render()
		for _, m := range tsDeclRe.FindAllStringSubmatchIndex(body, -1) {
			ks, ke := m[2*kwi], m[2*kwi+1]
			if usedCaret(body, m[0], tsSeps) &&
				!TypeScriptLang.precededBySeparator(d, ctx, n, tsStmtSeps) {
				continue
			}
			keyword := body[ks:ke]
			nn, ns, ne := tsNameAfter(d, ctx, n, ke, keyword)
			if nn == nil {
				continue
			}
			hit := &tsHit{abs: n.Location().Offset() + ks, kwNode: n, kwStart: ks, kwEnd: ke,
				nameNode: nn, nameStart: ns, nameEnd: ne}
			if tsListKeywords[keyword] {
				hit.more = tsListAfter(d, ctx, nn, ne)
			}
			hits = append(hits, hit)
			if keyword == "class" {
				if b := tsBody(d, ctx, nn, ne); b != nil {
					hits = append(hits, tsMemberHits(d, ctx, b)...)
				}
			}
		}
	}
	slices.SortFunc(hits, func(a, b *tsHit) int { return cmp.Compare(a.abs, b.abs) })
	return hits
}

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#1.4 | R132, R147, R149, R377, R379, R386
//
// tsNameAfter walks forward from a keyword to the name it announces, crossing whitespace,
// newlines and comments, and a generator's `*`. The name must head the text it is met in:
// an opener first — a destructuring pattern, an anonymous function's parameters — or any
// other text means the keyword declares nothing. `type`, `interface` and `namespace` take a
// name only in their own node and only across spaces and tabs (R377); a class is never
// named by its heritage clause (R379).
func tsNameAfter(d *sdom.Doc, ctx *sdom.BracketContext, kwNode sdom.Node, after int, keyword string) (sdom.Node, int, int) {
	sameLine := tsSameLineKeywords[keyword]
	star := keyword == "function"
	n, at := kwNode, after
	for n != nil {
		body, _ := n.Render()
		rest := body[at:]
		lead := len(rest) - len(strings.TrimLeftFunc(rest, unicode.IsSpace))
		if sameLine && strings.ContainsAny(rest[:lead], "\n\r") {
			return nil, 0, 0
		}
		if lead == len(rest) {
			if sameLine {
				return nil, 0, 0
			}
			next := TypeScriptLang.skipForward(d, ctx, d.Next(n))
			if _, ok := next.(*sdom.Text); !ok {
				return nil, 0, 0
			}
			n, at = next, 0
			continue
		}
		if star && rest[lead] == '*' {
			star = false
			at += lead + 1
			continue
		}
		m := tsIdentRe.FindStringIndex(rest[lead:])
		if m == nil {
			return nil, 0, 0
		}
		name := rest[lead : lead+m[1]]
		if keyword == "class" && (name == "extends" || name == "implements") {
			return nil, 0, 0
		}
		return n, at + lead, at + lead + m[1]
	}
	return nil, 0, 0
}

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#1.5 | R386
//
// tsListAfter reads a binding list on from its first name, which ends at `at` in n, and
// returns its later names. Every group — strings, templates, regex literals and comments
// among them — is skipped whole. A comma outside them introduces a binding when a name heads
// what follows it and that name ends a binding (`tsEndsBinding`); otherwise the read goes on,
// which is how `Map<string, number>` passes. The list ends at `;`, at a `}` or a closer, or at
// a line's end unless the next line opens with `,`.
func tsListAfter(d *sdom.Doc, ctx *sdom.BracketContext, n sdom.Node, at int) []tsName {
	var names []tsName
	for n != nil {
		if o, ok := n.(*sdom.Opener); ok {
			c := ctx.Closer(o)
			if c == nil {
				return names
			}
			n, at = d.Next(c), 0
			continue
		}
		if _, ok := n.(*sdom.Text); !ok {
			return names
		}
		body, _ := n.Render()
		i := strings.IndexAny(body[at:], ",;}\n")
		if i < 0 {
			n, at = d.Next(n), 0
			continue
		}
		i += at
		switch body[i] {
		case ',':
			if nn, ns, ne := tsNameAfter(d, ctx, n, i+1, "let"); nn != nil && tsEndsBinding(d, nn, ne) {
				names = append(names, tsName{nn, ns, ne})
				n, at = nn, ne
				continue
			}
			at = i + 1
		case '\n':
			rest := strings.TrimLeft(body[i:], " \t\r\n")
			if !strings.HasPrefix(rest, ",") {
				return names
			}
			at = len(body) - len(rest)
		default:
			return names
		}
	}
	return names
}

// R386
//
// tsEndsBinding reports whether the name ending at `end` in n ends a binding: past spaces and
// tabs, `=`, `:`, `,`, `;`, `!` or a line's end follows it, or a comment, or the document
// ends. A type argument is followed by `>`, `[` or `<`, and a call's name by `(`.
func tsEndsBinding(d *sdom.Doc, n sdom.Node, end int) bool {
	body, _ := n.Render()
	if rest := strings.TrimLeft(body[end:], " \t"); rest != "" {
		return strings.ContainsRune("=:,;!\n\r", rune(rest[0]))
	}
	next := d.Next(n)
	return next == nil || TypeScriptLang.isComment(next)
}

// CRC: crc-TypeScriptSchema.md | R381
//
// tsBody finds a class's body: the first `{` opener after its name that does not open a
// type literal in the heritage clause. Every other group met on the way — type arguments'
// parens, a mixin call — is jumped whole. A `{` is a type literal when the byte before it,
// past spaces, is one that cannot end a heritage clause: `<`, `,`, `:`, `&`, `|` or `=`.
// A `;` in the text between — the name's own node after it included — means the class has
// no body here: `declare class X;` must not take the next class's.
func tsBody(d *sdom.Doc, ctx *sdom.BracketContext, name sdom.Node, nameEnd int) *sdom.Opener {
	src := d.Source()
	if s, _ := name.Render(); strings.Contains(s[nameEnd:], ";") {
		return nil
	}
	for n := TypeScriptLang.skipForward(d, ctx, d.Next(name)); n != nil; n = TypeScriptLang.skipForward(d, ctx, d.Next(n)) {
		switch x := n.(type) {
		case *sdom.Text:
			if s, _ := x.Render(); strings.Contains(s, ";") {
				return nil
			}
		case *sdom.Opener:
			s, _ := x.Render()
			if s == "{" {
				before := strings.TrimRightFunc(src[:x.Location().Offset()], unicode.IsSpace)
				if before == "" || !strings.ContainsRune("<,:&|=", rune(before[len(before)-1])) {
					return x
				}
			}
			c := ctx.Closer(x)
			if c == nil {
				return nil
			}
			n = c
		default:
			return nil
		}
	}
	return nil
}

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#1 | R381, R384
//
// tsMemberHits finds the methods directly in a class body. A method is told by what follows
// its name: the parameters' `(`, past comments and whitespace. So its name ends a text node,
// and the bytes back to the member start — the body's `{`, a separator, or a `}` closing
// the previous member's body — must be modifiers only. That prefix check is what keeps
// `items = make(3)`, `@dec()` and a property's arrow function from reading as methods.
func tsMemberHits(d *sdom.Doc, ctx *sdom.BracketContext, body *sdom.Opener) []*tsHit {
	var hits []*tsHit
	for n := d.Next(body); n != nil; n = d.Next(n) {
		if c, ok := n.(*sdom.Closer); ok && ctx.Opener(c) == body {
			break
		}
		t, ok := n.(*sdom.Text)
		if !ok || ctx.Enclosing(n) != body {
			continue
		}
		s, _ := t.Render()
		m := tsMemberTailRe.FindStringSubmatchIndex(s)
		if m == nil {
			continue
		}
		ns, ne := m[2], m[3]
		start := strings.LastIndexAny(s[:ns], tsSeps) + 1
		if !tsMemberPrefixRe.MatchString(s[start:ns]) {
			continue
		}
		if start == 0 && !TypeScriptLang.precededBySeparator(d, ctx, n, tsMemberSeps) {
			continue
		}
		o, ok := TypeScriptLang.skipForward(d, ctx, d.Next(n)).(*sdom.Opener)
		if !ok {
			continue
		}
		if p, _ := o.Render(); p != "(" {
			continue
		}
		hits = append(hits, &tsHit{abs: n.Location().Offset() + ns, nameNode: n, nameStart: ns, nameEnd: ne})
	}
	return hits
}

// CRC: crc-TypeScriptSchema.md | R383
//
// ClassOf returns the DeclarationName of the class a method belongs to, and nil for any
// other name. A name this pass carves inside a group is a method, directly in a top-level
// class's body, so the first name before that body is the class's: the heritage clause
// between holds none, and tsBody refused a class whose clause held a `;`. A name at top level
// has no enclosing group, and answers nil. The spelling `Class.method` is the consumer's: the
// schema carves source, and a slice of source cannot say it.
//
// There is deliberately no check that the name found was announced by `class`. One was
// written, and breaking it left every test green, because no output of this pass can reach
// it — unreachable code is noise to a reader, the lesson gap O15 records.
func ClassOf(d *sdom.Doc, ctx *sdom.BracketContext, name *sdom.DeclarationName) *sdom.DeclarationName {
	body := ctx.Enclosing(name)
	if body == nil {
		return nil
	}
	for n := d.Prev(body); n != nil; n = d.Prev(n) {
		if c, ok := n.(*sdom.DeclarationName); ok {
			return c
		}
	}
	return nil
}
