// CRC: crc-DeclSchema.md | R129, R130
package schema

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zot/simple-dom/sdom"
)

// parse drives a bracket parser over src and hands back the document with its
// context — and driving sdom from OUTSIDE it is what keeps its export surface
// honest, which is why the schemas live in their own package.
func parse(src string, base int, lang *sdom.BracketLang) (*sdom.Doc, *sdom.BracketContext) {
	bp := sdom.NewBracketParser(lang)
	return sdom.Parse(src, base, bp), bp.Context()
}

type pass func(*sdom.Doc, *sdom.BracketContext) error

// decls runs a schema and reports what it found as "kw[name name] ", so a test
// asserts on the whole outcome rather than on a count.
func decls(t *testing.T, src string, lang *sdom.BracketLang, p pass) string {
	t.Helper()
	d, ctx := parse(src, 0, lang)
	return passDecls(t, d, ctx, src, p)
}

// passDecls is decls over a document the caller parsed, for a parser decls does not drive.
func passDecls(t *testing.T, d *sdom.Doc, ctx *sdom.BracketContext, src string, p pass) string {
	t.Helper()
	if err := p(d, ctx); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got, _ := d.Render(); got != src {
		t.Fatalf("the pass changed bytes:\n got %q\nwant %q", got, src)
	}
	var b strings.Builder
	for _, n := range d.Nodes() {
		ty, ok := n.(*sdom.DeclarationType)
		if !ok {
			continue
		}
		kw, _ := ty.Render()
		names, err := ctx.DeclarationNames(ty)
		if err != nil {
			t.Fatalf("DeclarationNames: %v", err)
		}
		b.WriteString(kw + "[")
		for i, nm := range names {
			if i > 0 {
				b.WriteString(" ")
			}
			v, _ := nm.Render()
			b.WriteString(v)
		}
		b.WriteString("] ")
	}
	return b.String()
}

func check(t *testing.T, name, src string, lang *sdom.BracketLang, p pass, want string) {
	t.Helper()
	if got := decls(t, src, lang, p); got != want {
		t.Errorf("%s\n  src  %q\n  got  %q\n  want %q", name, src, got, want)
	}
}

// CRC: crc-DeclSchema.md | Seq: seq-declare.md#1.2.2 | R134, R145
//
// A declaration under a comment is the NORM, not an edge: the comment's closing
// newline is a Closer, so the declaration begins a text node with no separator in
// front of it. 183 of sdom's own declarations sit in exactly that position.
func TestDeclarationUnderACommentIsFound(t *testing.T) {
	check(t, "under a line comment",
		"// CRC: crc-Doc.md | R1\nfunc Index(k string) int {\n}\n",
		&sdom.LangGo, Go, "func[Index] ")
}

// CRC: crc-DeclSchema.md | Seq: seq-declare.md#1.2.2 | R145
//
// The backward skip in its other position: a comment BEFORE the keyword, whose
// closer would otherwise be read as the preceding content.
func TestCommentBeforeTheKeywordDoesNotHideIt(t *testing.T) {
	check(t, "comment first", "/* c */ func Foo() {\n}\n", &sdom.LangGo, Go, "func[Foo] ")
}

// CRC: crc-DeclSchema.md | Seq: seq-declare.md#1.4 | R145, R147
//
// The skip runs before EVERY decision. A single-comment fixture would pass with a
// skip-once implementation, which is why both inputs are here — the second
// interleaves comments with whitespace nodes across a newline.
func TestCommentsAnywhereInASignature(t *testing.T) {
	check(t, "method with comments",
		"func /* a */ (s *S) /* b */ Index /* c */ (x int) {\n}\n",
		&sdom.LangGo, Go, "func[Index] ")
	check(t, "comments and whitespace across a line",
		"func /* a */  /* b */   \n/* c */ foo /* d */ (x) {\n}\n",
		&sdom.LangGo, Go, "func[foo] ")
}

// CRC: crc-DeclSchema.md | Seq: seq-declare.md#1.4.3 | R149
//
// Skipped whitespace may contain a separator, so the walk crosses it — here the
// half that lives INSIDE one text node, where the name shares a node with the gap
// before it. The two inputs are paired deliberately: the Go form is legal and vets
// clean, the Lua form runs and returns a value, so a rule stopping at a separator is
// wrong for both at once.
func TestASeparatorInsideTheNameNodeIsCrossed(t *testing.T) {
	check(t, "go across a newline", "func\nfoo(x int) {\n}\n", &sdom.LangGo, Go, "func[foo] ")
	check(t, "lua across blank lines",
		"function\n\nfoo\n (x)\nreturn x\nend\n", &sdom.LangLua, Lua, "[foo] ")
}

// CRC: crc-DeclSchema.md | Seq: seq-declare.md#1.4.3 | R149
//
// The other half of R149: a separator in a whitespace-only node BETWEEN nodes, which
// the forward walk steps over as space. The comments put the newline in a node of its
// own, so nothing inside one node can be what crosses it.
func TestASeparatorBetweenNodesIsCrossed(t *testing.T) {
	check(t, "go across a newline between comments",
		"func /* a */\n\n/* b */ foo() {\n}\n", &sdom.LangGo, Go, "func[foo] ")
}

// CRC: crc-LuaSchema.md | Seq: seq-declare.md#1.3 | R131, R135
//
// Lua announces two ways and one is not text at all: `function` is an Opener, and
// the name it introduces sits inside the group it opened. A Go-shaped fixture would
// miss all of that and still report success on `x = 1`.
func TestLuaAnnouncesTwoWays(t *testing.T) {
	check(t, "local function", "local function f(a) return a end\n", &sdom.LangLua, Lua, "local[f] ")
	check(t, "function as an opener", "function M.f(a) end\n", &sdom.LangLua, Lua, "[M.f] ")
	check(t, "keyword-less assignment", "x = 1\n", &sdom.LangLua, Lua, "[x] ")
}

// CRC: crc-ShellSchema.md | R136
//
// Shell's assignment forbids whitespace around `=`; `NAME = value` is a COMMAND
// INVOCATION. Lua's rule is the lenient one, and the two patterns differ by two
// characters.
func TestShellAssignmentIsStrict(t *testing.T) {
	check(t, "assignment", "NAME=value\n", &sdom.LangShell, Shell, "[NAME] ")
	check(t, "a command is not an assignment", "NAME = value\n", &sdom.LangShell, Shell, "")
	check(t, "a function is recognized structurally",
		"foo() {\n  echo hi\n}\n", &sdom.LangShell, Shell, "[foo] ")
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#1.4.4 | R151
//
// A func's name must reach its paren without crossing a NEWLINE — not abut it.
// Verified against the compiler: the first three are legal Go, the last two are
// not, the final one because Go treats a comment carrying a newline as a newline.
func TestGoFuncNameReachesItsParen(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"abutting", "func foo(x int) {\n}\n", "func[foo] "},
		{"a space between", "func foo (x int) {\n}\n", "func[foo] "},
		{"a comment between", "func bar /* c */ (x int) {\n}\n", "func[bar] "},
		{"a newline between", "func\n\nbaz\n (x int)\n{\n}\n", ""},
		{"a comment carrying a newline", "func qux /*\n*/ (x int) {\n}\n", ""},
		// R369 — generics, each verified against the compiler on 2026-10-30.
		{"generic", "func popFront[T any](q *[]T) T {\n}\n", "func[popFront] "},
		{"generic, two parameters", "func f[K comparable, V any](m map[K]V) {\n}\n", "func[f] "},
		{"generic, spaced", "func b [T any] (x T) {\n}\n", "func[b] "},
		{"generic, list across lines", "func e[\n\tT any,\n](x T) {\n}\n", "func[e] "},
		{"generic, a newline after the list", "func c[T any]\n(x T) {\n}\n", ""},
		{"generic, a newline before the list", "func d\n[T any](x T) {\n}\n", ""},
		{"a method on a generic receiver", "func (b *Box[T]) Get() T {\n}\n", "func[Get] "},
	} {
		check(t, tc.name, tc.src, &sdom.LangGo, Go, tc.want)
	}
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#2.4 | R387, R140
//
// One group, many names — and `B, C = 2, 3` puts two on one line, so a repeated
// capture group would lose C. A one-name-per-line fixture would pass without
// noticing.
func TestGroupedDeclarationYieldsEveryName(t *testing.T) {
	check(t, "const group", "const (\n\tA = 1\n\tB, C = 2, 3\n)\n",
		&sdom.LangGo, Go, "const[A B C] ")
	check(t, "typed names", "var (\n\tD, E int\n)\n", &sdom.LangGo, Go, "var[D E] ")
}

// CRC: crc-Declaration.md | Seq: seq-declare.md#2.3 | R148
//
// A name is sliced out of the MIDDLE of its node. Re-typing the node whole renders
// identically and is wrong, so only an assertion about the node's own bytes sees it.
func TestANameIsSlicedOutOfTheMiddle(t *testing.T) {
	src := "func /* a */ foo /* b */ (x) {\n}\n"
	d, ctx := parse(src, 0, &sdom.LangGo)
	if err := Go(d, ctx); err != nil {
		t.Fatalf("pass: %v", err)
	}
	for _, n := range d.Nodes() {
		if nm, ok := n.(*sdom.DeclarationName); ok {
			if got, _ := nm.Render(); got != "foo" {
				t.Fatalf("name renders %q, want %q — whitespace came with it", got, "foo")
			}
			return
		}
	}
	t.Fatal("no DeclarationName produced")
}

// CRC: crc-Declaration.md | Seq: seq-declare.md#2.6 | R124
//
// The additive property over the real corpus: a pass only splits and re-types, so
// no byte moves and no marker stops being recognized. Both halves are asserted
// because they fail independently — dropping whitespace changes bytes while leaving
// marker counts equal.
//
// The COUNT is checked against an independent derivation rather than against a
// number, in the same spirit as the bracket index's cross-check. Go files are
// gofmt'd, so a top-level declaration is exactly a keyword at column 0; that is a
// different route to the same answer, and it is what makes a silent under-count
// visible. Measured 2026-08-31: an earlier version of this test asserted only
// "more than zero" and passed while finding 16 of 225.
func TestADeclarationPassIsAdditive(t *testing.T) {
	files, _ := filepath.Glob("../*.go")
	if len(files) == 0 {
		t.Skip("no corpus")
	}
	topLevel := regexp.MustCompile(`(?m)^(func|var|type|const)\b`)
	total, expected := 0, 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		src := string(b)
		plain, _ := parse(src, 0, &sdom.LangGo)
		d, ctx := parse(src, 0, &sdom.LangGo)
		if err := Go(d, ctx); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if got, _ := d.Render(); got != src {
			t.Errorf("%s: the pass changed bytes", f)
		}
		if a, b := markers(plain), markers(d); a != b {
			t.Errorf("%s: marker counts changed, %v -> %v", f, a, b)
		}
		found := 0
		for _, n := range d.Nodes() {
			if _, ok := n.(*sdom.DeclarationType); ok {
				found++
			}
		}
		want := len(topLevel.FindAllString(src, -1))
		if found != want {
			t.Errorf("%s: found %d declarations, column-0 keywords say %d", f, found, want)
		}
		total, expected = total+found, expected+want
	}
	t.Logf("%d declarations over %d files (independent count: %d)", total, len(files), expected)
}

func markers(d *sdom.Doc) [3]int {
	var c [3]int
	for _, n := range d.Nodes() {
		switch n.(type) {
		case *sdom.Opener:
			c[0]++
		case *sdom.Closer:
			c[1]++
		case *sdom.Separator:
			c[2]++
		}
	}
	return c
}

// CRC: crc-BracketContext.md | Seq: seq-declare.md#2.5 | R197, R198
//
// DeclarationNames returns the document's OWN nodes — pointer-identical to what a
// consumer skims from the array — and still refuses once the document changes.
func TestDeclarationNamesAreTheDocumentsOwnNodes(t *testing.T) {
	d, ctx := parse("func Foo() {}\nvar Bar = 1\n", 0, &sdom.LangGo)
	if err := Go(d, ctx); err != nil {
		t.Fatalf("pass: %v", err)
	}
	skimmed := map[*sdom.DeclarationName]bool{}
	var types []*sdom.DeclarationType
	for _, n := range d.Nodes() {
		switch m := n.(type) {
		case *sdom.DeclarationName:
			skimmed[m] = true
		case *sdom.DeclarationType:
			types = append(types, m)
		}
	}
	if len(types) != 2 || len(skimmed) != 2 {
		t.Fatalf("got %d types and %d names, want 2 and 2", len(types), len(skimmed))
	}
	for _, ty := range types {
		names, err := ctx.DeclarationNames(ty)
		if err != nil {
			t.Fatalf("DeclarationNames: %v", err)
		}
		for _, nm := range names {
			if !skimmed[nm] {
				s, _ := nm.Render()
				t.Errorf("%q is not the node in the document", s)
			}
		}
	}
	var text *sdom.Text
	for _, n := range d.Nodes() {
		if tx, ok := n.(*sdom.Text); ok {
			text = tx
			break
		}
	}
	if err := d.Mutate(func() error { _, _, e := d.Split(text, 1); return e }); err != nil {
		t.Fatalf("Mutate: %v", err)
	}
	if _, err := ctx.DeclarationNames(types[0]); !errors.Is(err, sdom.ErrDeclarationsStale) {
		t.Errorf("after a structural change: err = %v, want ErrDeclarationsStale", err)
	}
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#2.6 | R367, R368
//
// The whole pass is one mutation window, so the generation moves once however many
// declarations it carves — and carving right to left still finds every name where a carve
// split a node an earlier hit names: two declarations in one text node, and a name node that
// also holds the next declaration's keyword.
func TestGoCarvesEveryDeclarationInOneWindow(t *testing.T) {
	src := "var a int; var b int\n" +
		"type /* c */ A int; type B int\n" +
		"const (\n\tX = 1\n\tY, Z = 2, 3\n)\n" +
		"func (r *R) M() {}\n" +
		"func f() {}; func g() {}\n"
	check(t, "shared nodes", src, &sdom.LangGo, Go,
		"var[a] var[b] type[A] type[B] const[X Y Z] func[M] func[f] func[g] ")
	d, ctx := parse(src, 0, &sdom.LangGo)
	before := d.Generation()
	if err := Go(d, ctx); err != nil {
		t.Fatal(err)
	}
	if moved := d.Generation() - before; moved != 1 {
		t.Errorf("eight declarations moved the generation %d times, want 1 — one window for the pass", moved)
	}
}

// CRC: crc-DeclSchema.md | Seq: seq-declare.md#2.7 | R370, R371
//
// Python, Lua and Shell are one window per pass too, each over a fixture whose carves split
// nodes other hits name. Shell's has assignments before a function name in ONE text node, which
// its scan meets name-first: carved in scan order, the function's offsets would point into the
// right of a split, not the left. Lua's has a function body laid out on its own lines, which the
// per-window pass reported as declarations once retyping the opener had dissolved its group.
func TestEveryPassIsOneWindow(t *testing.T) {
	for _, tc := range []struct {
		name, src, want string
		parse           func(string) (*sdom.Doc, *sdom.BracketContext)
		p               pass
	}{
		{"python", "def a(): pass\ndef b(): pass\nclass C:\n    def m(self): pass\n", "def[a] def[b] class[C] def[m] ",
			func(src string) (*sdom.Doc, *sdom.BracketContext) {
				ip := sdom.NewIndentParser(&sdom.LangPython)
				return sdom.Parse(src, 0, ip), ip.Brackets().Context()
			}, Python},
		{"lua", "local a = 1; local b = 2\nfunction A:m()\n    self.x = 1\n    local v = 2\nend\nc = 3\n", "local[a] local[b] [A:m] [c] ",
			func(src string) (*sdom.Doc, *sdom.BracketContext) { return parse(src, 0, &sdom.LangLua) }, Lua},
		{"shell", "A=1\nB=2\nfoo() { :; }\nC=3\n", "[A] [B] [foo] [C] ",
			func(src string) (*sdom.Doc, *sdom.BracketContext) { return parse(src, 0, &sdom.LangShell) }, Shell},
		{"typescript", "let a = 1; let b = 2\nclass C { m() {} n() {} }\nconst d = 3\n", "let[a] let[b] class[C] [m] [n] const[d] ",
			func(src string) (*sdom.Doc, *sdom.BracketContext) { return parse(src, 0, &sdom.LangTypeScript) }, TypeScript},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, ctx := tc.parse(tc.src)
			before := d.Generation()
			if got := passDecls(t, d, ctx, tc.src, tc.p); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if moved := d.Generation() - before; moved != 1 {
				t.Errorf("the pass moved the generation %d times, want 1 — one window for the pass", moved)
			}
		})
	}
}

// CRC: crc-GoSchema.md | Seq: seq-declare.md#2.4 | R387
//
// A member's value may hold a group of its own — a call's parens, a string's quotes, a struct's
// braces — and the members after it are still named (mini-spec's gap O64: `B`, `S2` and `T2`
// went unnamed). Text resuming mid-line after a nested group names nothing: `F func(int) int`
// leaves ` int` after its parens, which the list pattern reads as the list `in` when a match at
// that node's start is allowed.
func TestAGroupedDeclarationNamesMembersPastANestedGroup(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"a call", "var (\n\tA = f(1)\n\tB = 2\n)\n", "var[A B] "},
		{"a string", "const (\n\tS1 = \"\\n;\"\n\tS2 = \"x\"\n)\n", "const[S1 S2] "},
		{"a struct", "type (\n\tT1 struct{ x int }\n\tT2 int\n)\n", "type[T1 T2] "},
		{"mid-line after a group", "type (\n\tF func(int) int\n\tG string\n)\n", "type[F G] "},
		{"after a line comment", "var (\n\t// c\n\tA = 1\n)\n", "var[A] "},
	} {
		check(t, tc.name, tc.src, &sdom.LangGo, Go, tc.want)
	}
}

// CRC: crc-LuaSchema.md | R388
//
// A `function` statement keeps its opener, paired with its `end`, so the group around its name
// spans the body. Re-typing the opener as the keyword orphaned the `end`, and a consumer
// bounding the declaration by that group read the signature line alone (mini-spec's gap O63).
func TestALuaFunctionKeepsItsGroup(t *testing.T) {
	for _, src := range []string{
		"function M.f(a)\n  local x = a\n  return x\nend\n",
		"function plain(d)\n  return d\nend\n",
	} {
		d, ctx := parse(src, 0, &sdom.LangLua)
		if err := Lua(d, ctx); err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if got, _ := d.Render(); got != src {
			t.Fatalf("%q: the pass changed bytes", src)
		}
		var name *sdom.DeclarationName
		for _, n := range d.Nodes() {
			if nm, ok := n.(*sdom.DeclarationName); ok {
				name = nm
			}
		}
		if name == nil {
			t.Fatalf("%q: no name declared", src)
		}
		o := ctx.Enclosing(name)
		if o == nil {
			t.Errorf("%q: the name has no enclosing group, so the body is not the function's", src)
			continue
		}
		c := ctx.Closer(o)
		if c == nil {
			t.Errorf("%q: the function's opener has no closer", src)
			continue
		}
		if s, _ := c.Render(); s != "end" || c.Location().Offset() != strings.LastIndex(src, "end") {
			t.Errorf("%q: the group closes at %q, offset %d; want the final end", src, s, c.Location().Offset())
		}
	}
}

// CRC: crc-ShellSchema.md | R389
//
// Bash's keyword form names its function with no parens; a site naming it read unresolvable
// (mini-spec's gap O63). `function f() {` is the paren form and is named once, and `function`
// not at a statement start declares nothing.
func TestShellsFunctionKeywordForm(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"brace on the line", "function bar {\n  echo bar\n}\n", "[bar] "},
		{"brace on the next line", "function bar\n{\n  echo bar\n}\n", "[bar] "},
		{"after a statement", "x=1; function bar {\n  echo\n}\n", "[x] [bar] "},
		{"with parens", "function qux() {\n  echo\n}\n", "[qux] "},
		{"not at a statement start", "echo function bar {\n}\n", ""},
		{"after a group, mid-line", "echo \"x\" function bar {\n}\n", ""},
	} {
		check(t, tc.name, tc.src, &sdom.LangShell, Shell, tc.want)
	}
}

// CRC: crc-ShellSchema.md, crc-BracketLang.md | R478
//
// A quote inside a command substitution opens a string there, and does not close the one
// around it: read as string text, `"$(echo "it's")"` paired inside out, so its apostrophe
// stood in code and opened a string that ran to the end of the file, hiding every
// declaration after it.
func TestAQuoteInsideACommandSubstitutionHidesNoDeclaration(t *testing.T) {
	check(t, "a function after the substitution", "x=\"$(echo \"it's\")\"\nfoo() { :; }\n",
		&sdom.LangShell, Shell, "[x] [foo] ")
}

// CRC: crc-ShellSchema.md, crc-BracketLang.md | R426
// Carve Item 2's four-function script: a body is raw, so an apostrophe or a # in it
// changes nothing after it. Without heredocs the apostrophe in one's body hid two and
// three and swallowed the comment between them.
func TestAHeredocBodyHidesWhatItHoldsFromTheShellSchema(t *testing.T) {
	src := "one() {\n  cat <<EOF\nit's $x\nEOF\n}\n# CRC: crc-Shell.md\n" +
		"two() {\n  echo two\n}\n" +
		"three() {\n\tcat <<-'END'\n\tisn't # not a comment\n\tEND\n}\n" +
		"four() {\n  echo $((1<<2)) <<<\"y\"\n}\n"
	check(t, "four functions", src, &sdom.LangShell, Shell, "[one] [two] [three] [four] ")
	d, ctx := parse(src, 0, &sdom.LangShell)
	if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
		t.Errorf("%d unclosed, %d unpaired, want none", len(ctx.Unclosed()), len(ctx.Unpaired()))
	}
	var comments []string
	nodes := d.Nodes()
	for i, n := range nodes {
		if o, ok := n.(*sdom.Opener); ok {
			if s, _ := o.Render(); s == "#" {
				body, _ := nodes[i+1].Render()
				comments = append(comments, body)
			}
		}
	}
	if len(comments) != 1 || comments[0] != " CRC: crc-Shell.md" {
		t.Errorf("comments %q, want the CRC line alone", comments)
	}
}
