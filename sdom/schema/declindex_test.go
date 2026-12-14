// CRC: crc-DeclIndex.md | Seq: seq-index.md#1 | R428-454
package schema

import (
	"errors"
	"testing"

	"github.com/zot/simple-dom/sdom"
)

// span is one expected declaration: its name, lines and owner.
type span struct {
	name       string
	start, end int
	owner      string
}

// index is IndexDeclarations, failing the test on an error.
func index(t *testing.T, l sdom.DeclLang, src string) []sdom.Decl {
	t.Helper()
	ds, err := sdom.IndexDeclarations(l, src)
	if err != nil {
		t.Fatalf("IndexDeclarations: %v", err)
	}
	return ds
}

// named is every declaration called name, in index order.
func named(ds []sdom.Decl, name string) []sdom.Decl {
	var out []sdom.Decl
	for _, d := range ds {
		if d.Name == name {
			out = append(out, d)
		}
	}
	return out
}

// expect checks each span names exactly one declaration with those lines and owner.
func expect(t *testing.T, label string, ds []sdom.Decl, want []span) {
	t.Helper()
	for _, w := range want {
		got := named(ds, w.name)
		if len(got) != 1 {
			t.Errorf("%s: %s answered %d times, want 1", label, w.name, len(got))
			continue
		}
		if g := got[0]; g.Start != w.start || g.End != w.end || g.Owner != w.owner {
			t.Errorf("%s: %s is %d-%d owner %q, want %d-%d owner %q", label, w.name, g.Start, g.End, g.Owner, w.start, w.end, w.owner)
		}
	}
}

const goShapes = "package p\n" + // 1
	"\n" + // 2
	"var (\n" + // 3
	"\tA = 1\n" + // 4
	"\tB = 2\n" + // 5
	")\n" + // 6
	"\n" + // 7
	"// Doc for Multi.\n" + // 8
	"func Multi(\n" + // 9
	"\ta int,\n" + // 10
	") (int, error) {\n" + // 11
	"\tif a > 0 {\n" + // 12
	"\t\treturn a, nil\n" + // 13
	"\t}\n" + // 14
	"\treturn 0, nil\n" + // 15
	"}\n" + // 16
	"\n" + // 17
	"func (s *Set[T]) Add(v T) {}\n" + // 18
	"\n" + // 19
	"func One() {}\n" // 20

// R428, R430, R431, R442 — test-DeclIndex.md: a Go declaration's lines over the shapes that matter.
func TestDeclIndexGoShapes(t *testing.T) {
	ds := index(t, GoDecls, goShapes)
	expect(t, "go", ds, []span{{"A", 4, 4, ""}, {"B", 5, 5, ""}, {"Multi", 9, 16, ""}, {"Add", 18, 18, "Set"}, {"One", 20, 20, ""}})
	var order []string
	for _, d := range ds {
		order = append(order, d.Name)
	}
	if got, want := len(order), 5; got != want || order[0] != "A" || order[4] != "One" {
		t.Errorf("order = %v, want A B Multi Add One", order)
	}
}

// R438 — test-DeclIndex.md: no comment is in a range.
func TestDeclIndexNoCommentInRange(t *testing.T) {
	src := "package p\n" + // 1
		"\n" + // 2
		"// Foo does.\n" + // 3
		"func Foo() {\n" + // 4
		"\treturn\n" + // 5
		"}\n" + // 6
		"\n" + // 7
		"// Bar does.\n" + // 8
		"func Bar() {}\n" // 9
	expect(t, "go", index(t, GoDecls, src), []span{{"Foo", 4, 6, ""}, {"Bar", 9, 9, ""}})
}

// R431 — test-DeclIndex.md: the last declaration ends at its close.
func TestDeclIndexLastEndsAtClose(t *testing.T) {
	src := "package p\n" + // 1
		"\n" + // 2
		"func A() {\n" + // 3
		"\treturn\n" + // 4
		"}\n" + // 5
		"\n" + // 6
		"\n" // 7
	expect(t, "go", index(t, GoDecls, src), []span{{"A", 3, 5, ""}})
}

// stretchy is Go's table with Go's pass, whose ends answer below the floor for f and above it
// for g: a language overriding only Ends.
type stretchy struct{ *sdom.BracketLang }

func (stretchy) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error { return Go(d, ctx) }
func (stretchy) Ends(d *sdom.Doc, _ *sdom.BracketContext, _ string) sdom.DeclEnds {
	return stretchyEnds{d}
}

type stretchyEnds struct{ d *sdom.Doc }

func (stretchyEnds) Owner(kw, name int) string { return "" }
func (e stretchyEnds) End(kw, name int, grouped bool, floor int) int {
	if renderText(e.d.Nodes()[name]) == "f" {
		return floor - 1
	}
	return floor + 2
}

// R432, R448 — test-DeclIndex.md: a language extends the floor and never shortens it.
func TestDeclIndexNeverShortens(t *testing.T) {
	src := "func f() {}\n" + // 1
		"\n" + // 2
		"func g() {}\n" + // 3
		"\n" + // 4
		"\n" // 5
	expect(t, "stretchy", index(t, stretchy{&sdom.LangGo}, src), []span{{"f", 1, 1, ""}, {"g", 3, 5, ""}})
}

// R445, R446 — test-DeclIndex.md: a table with no declaration sites indexes nothing, without error.
func TestDeclIndexBaseIsEmpty(t *testing.T) {
	for _, c := range []struct {
		label string
		l     sdom.DeclLang
		src   string
	}{
		{"bare Go table", &sdom.LangGo, goShapes},
		{"markdown", &LangMarkdown, "# Title\n\n- item\n  more\n\n```go\nfunc X() {}\n```\n"},
	} {
		ds, err := sdom.IndexDeclarations(c.l, c.src)
		if err != nil || len(ds) != 0 {
			t.Errorf("%s: got %d declarations, err %v; want none and no error", c.label, len(ds), err)
		}
	}
}

// refusing is Go's table whose pass fails.
type refusing struct{ *sdom.BracketLang }

var errRefused = errors.New("refused")

func (refusing) Mark(*sdom.Doc, *sdom.BracketContext) error { return errRefused }

// staling is Go's table whose pass marks, then changes the document's structure.
type staling struct{ *sdom.BracketLang }

func (staling) Mark(d *sdom.Doc, ctx *sdom.BracketContext) error {
	if err := Go(d, ctx); err != nil {
		return err
	}
	for _, n := range d.Nodes() {
		if tx, ok := n.(*sdom.Text); ok {
			if s := renderText(tx); len(s) > 1 {
				return d.Mutate(func() error { _, _, e := d.Split(tx, 1); return e })
			}
		}
	}
	return nil
}

// R451 — test-DeclIndex.md: a refusal is an error, not an empty index.
func TestDeclIndexRefusalIsAnError(t *testing.T) {
	if ds, err := sdom.IndexDeclarations(refusing{&sdom.LangGo}, goShapes); !errors.Is(err, errRefused) || ds != nil {
		t.Errorf("refused pass: got %d declarations, err %v; want none and the pass's error", len(ds), err)
	}
	if ds, err := sdom.IndexDeclarations(staling{&sdom.LangGo}, goShapes); !errors.Is(err, sdom.ErrDeclarationsStale) || ds != nil {
		t.Errorf("stale context: got %d declarations, err %v; want none and ErrDeclarationsStale", len(ds), err)
	}
}

// R434, R445 — test-DeclIndex.md: a Python declaration ends at its frame.
func TestDeclIndexPythonFrame(t *testing.T) {
	py := "import os\n" + // 1
		"\n" + // 2
		"\n" + // 3
		"def foo(a,\n" + // 4
		"        b):\n" + // 5
		"    x = 1\n" + // 6
		"    s = \"\"\"\n" + // 7
		"doc at col 0\n" + // 8
		"\"\"\"\n" + // 9
		"    return x\n" + // 10
		"\n" + // 11
		"\n" + // 12
		"# trailing\n" + // 13
		"class K:\n" + // 14
		"    def m(self):\n" + // 15
		"        pass\n" + // 16
		"\n" + // 17
		"    def n(self):\n" + // 18
		"        return 2\n" + // 19
		"\n" + // 20
		"Y = 3\n" // 21
	expect(t, "python", index(t, PythonDecls, py), []span{{"foo", 4, 10, ""}, {"K", 14, 19, ""}, {"m", 15, 16, ""}, {"n", 18, 19, ""}})
}

// R433 — test-DeclIndex.md: a Lua body opened before the name is in the range.
func TestDeclIndexLuaBody(t *testing.T) {
	lua := "local M = {}\n" + // 1
		"\n" + // 2
		"local function g()\n" + // 3
		"  return 3\n" + // 4
		"end\n" + // 5
		"\n" + // 6
		"M.h = function()\n" + // 7
		"  return 4\n" + // 8
		"end\n" + // 9
		"return M\n" // 10
	expect(t, "lua", index(t, LuaDecls, lua), []span{{"g", 3, 5, ""}, {"M.h", 7, 9, ""}, {"M", 1, 1, ""}})
}

// R435, R436, R437 — test-DeclIndex.md: a TypeScript statement runs to its own end.
func TestDeclIndexTypeScriptStatements(t *testing.T) {
	ts := "export type Mode =\n" + // 1
		"  | \"a\"\n" + // 2
		"  | \"b\";\n" + // 3
		"\n" + // 4
		"export const pick = flag\n" + // 5
		"  ? 1\n" + // 6
		"  : 2\n" + // 7
		"\n" + // 8
		"export const wrap = (a: number) =>\n" + // 9
		"  a + 1\n" + // 10
		"\n" + // 11
		"export type Patch = Partial<\n" + // 12
		"  Pick<T, \"a\">\n" + // 13
		"> & {\n" + // 14
		"  extra: number\n" + // 15
		"};\n" + // 16
		"const a = 1,\n" + // 17
		"  b = 2\n" + // 18
		"const z = 1 // note\n" + // 19
		"const w = z\n" + // 20
		"  .toString()\n" + // 21
		"// about next\n" + // 22
		"export function f() {\n" + // 23
		"  return 1\n" + // 24
		"}\n" + // 25
		"export class C {\n" + // 26
		"  run(x: number): void {\n" + // 27
		"    console.log(x)\n" + // 28
		"  }\n" + // 29
		"}\n" // 30
	want := []span{{"Mode", 1, 3, ""}, {"pick", 5, 7, ""}, {"wrap", 9, 10, ""}, {"Patch", 12, 16, ""},
		{"a", 17, 17, ""}, {"b", 18, 18, ""}, {"z", 19, 19, ""}, {"w", 20, 21, ""}, {"f", 23, 25, ""},
		{"C", 26, 30, ""}, {"run", 27, 29, ""}}
	expect(t, "typescript", index(t, TypeScriptDecls, ts), want)
	expect(t, "javascript", index(t, JavaScriptDecls, ts), want)
}

const page = "<!doctype html>\n" + // 1
	"<!-- <script>const ghost = 1</script> -->\n" + // 2
	"<script type=\"module\">\n" + // 3
	"const views = {\n" + // 4
	"  ready: \"next: run it\",\n" + // 5
	"}\n" + // 6
	"function show(v) {\n" + // 7
	"  return views[v]\n" + // 8
	"}\n" + // 9
	"</script>\n" + // 10
	"<p>don't { leave</p>\n" + // 11
	"<script>\n" + // 12
	"const again = 2\n" + // 13
	"const views = 3\n" + // 14
	"</script>\n" + // 15
	"<script src=\"x.js\"></script>\n" + // 16
	"<script>\n" + // 17
	"function broken() {\n" + // 18
	"</script>\n" + // 19
	"<script>\n" + // 20
	"function after() {\n" + // 21
	"  return 1\n" + // 22
	"}\n" + // 23
	"</script>\n" // 24

// R439, R441, R454 — test-DeclIndex.md: a page is indexed one script block at a time.
func TestDeclIndexPageBlocks(t *testing.T) {
	ds := index(t, HTMLDecls, page)
	expect(t, "page", ds, []span{{"show", 7, 9, ""}, {"again", 13, 13, ""}, {"broken", 18, 18, ""}, {"after", 21, 23, ""}})
	if g := named(ds, "ghost"); len(g) != 0 {
		t.Errorf("page: ghost answered %d times, want 0 — a <script> in a comment is no block", len(g))
	}
}

// R440 — test-DeclIndex.md: every block's declarations are kept, in page order.
func TestDeclIndexPageOrder(t *testing.T) {
	ds := index(t, HTMLDecls, page)
	v := named(ds, "views")
	if len(v) != 2 || v[0].Start != 4 || v[0].End != 6 || v[1].Start != 14 {
		t.Errorf("page: views = %+v, want 4-6 then 14", v)
	}
	for _, n := range []string{"again", "broken", "after"} {
		if len(named(ds, n)) != 1 {
			t.Errorf("page: %s answered %d times, want 1", n, len(named(ds, n)))
		}
	}
}

// CRC: crc-TypeScriptSchema.md | R470
// TSXDecls reads a component's JSX children as text, so a `/*` among them opens nothing
// and the declarations after the component are found; the TypeScript table, without JSX,
// reads it as a comment to the end of input.
func TestTSXDeclsReadsAComponentsChildrenAsText(t *testing.T) {
	src := "export function Card(p: Props) {\n" + // 1
		"  return <p className=\"card\">\n" + // 2
		"    Don't miss /* the note\n" + // 3
		"  </p>\n" + // 4
		"}\n" + // 5
		"export const n = 1\n" // 6
	expect(t, "tsx", index(t, TSXDecls, src), []span{{"Card", 1, 5, ""}, {"n", 6, 6, ""}})
	if got := named(index(t, TypeScriptDecls, src), "n"); len(got) != 0 {
		t.Errorf("typescript found n %v; the source no longer tells the tables apart", got)
	}
}
