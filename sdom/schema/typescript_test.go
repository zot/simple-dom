package schema

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zot/simple-dom/sdom"
)

func checkTS(t *testing.T, name, src, want string) {
	t.Helper()
	check(t, name, src, &sdom.LangTypeScript, TypeScript, want)
}

// tsTopLevel parses src, runs the pass, and counts the declarations each name has at
// bracket depth 0 under a keyword — what an Inject site resolves against.
func tsTopLevel(t *testing.T, src string) (map[string]int, *sdom.Doc, *sdom.BracketContext) {
	t.Helper()
	d, ctx := parse(src, 0, &sdom.LangTypeScript)
	if err := TypeScript(d, ctx); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got, _ := d.Render(); got != src {
		t.Fatalf("the pass changed bytes")
	}
	counts := map[string]int{}
	for _, n := range d.Nodes() {
		ty, ok := n.(*sdom.DeclarationType)
		if !ok || ctx.Enclosing(ty) != nil {
			continue
		}
		if kw, _ := ty.Render(); kw == "" {
			continue
		}
		names, err := ctx.DeclarationNames(ty)
		if err != nil {
			t.Fatalf("DeclarationNames: %v", err)
		}
		for _, nm := range names {
			v, _ := nm.Render()
			counts[v]++
		}
	}
	return counts, d, ctx
}

// CRC: crc-TypeScriptSchema.md | R375, R376
//
// The request this pass exists for: mini-spec resolves each of ark's TypeScript inject sites
// to the one declaration of that name. appearance.ts is the one that needs the table's regex
// literal — `/^rgba?\(` on its line 11 left a paren open to the end of the file.
func TestArkInjectSitesAreEachFoundOnce(t *testing.T) {
	for file, name := range map[string]string{
		"mode-menu.ts":       "rememberBefore",
		"link-batch.ts":      "createLinkBatcher",
		"filter-polarity.ts": "setGroupPolarity",
		"appearance.ts":      "appearanceForColor",
	} {
		b, err := os.ReadFile(filepath.Join("testdata", "ark", file))
		if err != nil {
			t.Fatal(err)
		}
		counts, _, _ := tsTopLevel(t, string(b))
		if counts[name] != 1 {
			t.Errorf("%s: %s declared %d times at top level, want 1", file, name, counts[name])
		}
	}
}

// CRC: crc-TypeScriptSchema.md | R376, R379, R386
func TestTypeScriptTopLevelShapes(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"function a() {}\n", "function[a] "},
		{"export function b() {}\n", "function[b] "},
		{"export default function c() {}\n", "function[c] "},
		{"async function d() {}\n", "function[d] "},
		{"export default async function e() {}\n", "function[e] "},
		{"function* g() {}\n", "function[g] "},
		{"class H {}\n", "class[H] "},
		{"export class I {}\n", "class[I] "},
		{"export abstract class J {}\n", "class[J] "},
		{"export const k = (x) => x;\n", "const[k] "},
		{"let l = 1, m = 2;\n", "let[l m] "},
		{"var n\n", "var[n] "},
		{"interface O {}\n", "interface[O] "},
		{"export type P = 1;\n", "type[P] "},
		{"enum Q {}\n", "enum[Q] "},
		{"const enum R {}\n", "const enum[R] "},
		{"declare namespace S {}\n", "namespace[S] "},
		{"export default function () {}\n", ""},
		{"export default class {}\n", ""},
		{"class extends Base {}\n", ""},
		{"const [r, g] = x;\n", ""},
		{"const { y } = x;\n", ""},
	} {
		checkTS(t, tc.src, tc.src, tc.want)
	}
}

// CRC: crc-TypeScriptSchema.md | R377
func TestAContextualKeywordTakesItsNameOnItsOwnLine(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"let\nx = 1;\n", "let[x] "},
		{"function\n/* c */ f() {}\n", "function[f] "},
		{"const $el = 1;\n", "const[$el] "},
		{"type\nFoo = 1;\n", ""},
		{"interface\nBar {}\n", ""},
		{"namespace\nBaz {}\n", ""},
	} {
		checkTS(t, tc.src, tc.src, tc.want)
	}
}

// CRC: crc-TypeScriptSchema.md | R378
func TestABlockEndsAStatement(t *testing.T) {
	checkTS(t, "functions", "function a() {} function b() {}\n", "function[a] function[b] ")
	checkTS(t, "classes", "class A {} class B {}\n", "class[A] class[B] ")
}

// CRC: crc-TypeScriptSchema.md | R133, R134, R145
func TestTypeScriptCommentsNeitherHideNorDeclare(t *testing.T) {
	checkTS(t, "comments",
		"// CRC: crc-X.md | R1\nexport function f() {}\n/* c */ function g() {}\n// function h() {}\n/** doc */\nexport class K {}\n",
		"function[f] function[g] class[K] ")
}

const widget = `export class Widget extends Base<{ a: 1 }> implements Shape {
  constructor(x: number) { super(); }
  get size() { return 1; }
  set size(v) {}
  static async *gen() {}
  #secret() {}
  maybe?(): void;
  typed<T>(t: T): T { return t; }
  over(a: string): void;
  over(a: number): void;
  over(a: any) {}
  abstract draw(): void;
  get() { return 0; }
  // a comment
  commented() {}
  spaced /* c */ (y) {}
}
function after() {}
`

// CRC: crc-TypeScriptSchema.md | R381, R382, R383
func TestTheMethodsOfATopLevelClass(t *testing.T) {
	checkTS(t, "widget", widget,
		"class[Widget] [constructor] [size] [size] [gen] [#secret] [maybe] [typed] [over] [over] [over] [draw] [get] [commented] [spaced] function[after] ")
	d, ctx := parse(widget, 0, &sdom.LangTypeScript)
	if err := TypeScript(d, ctx); err != nil {
		t.Fatal(err)
	}
	for _, n := range d.Nodes() {
		nm, ok := n.(*sdom.DeclarationName)
		if !ok {
			continue
		}
		v, _ := nm.Render()
		got := ""
		if c := ClassOf(d, ctx, nm); c != nil {
			got, _ = c.Render()
		}
		want := "Widget"
		if v == "Widget" || v == "after" {
			want = ""
		}
		if got != want {
			t.Errorf("ClassOf(%s) = %q, want %q", v, got, want)
		}
	}
}

// CRC: crc-TypeScriptSchema.md | R384
func TestWhatIsNotAMethod(t *testing.T) {
	checkTS(t, "members", `class C {
  x = 1;
  handle = () => {};
  cb: (a: number) => void;
  items: Array<string> = make(3);
  [key: string]: unknown;
  [Symbol.iterator]() {}
  "quoted"() {}
  static { init(); }
  @dec() decorated() {}
}
function outer() {
  class Inner { m() {} }
  const o = { lit() {} };
}
`, "class[C] function[outer] ")
}

// CRC: crc-TypeScriptSchema.md | Seq: seq-declare.md#1.5 | R386
//
// A binding list declares every plain name, and a type's arguments — which sit in text beside
// the list's commas, since `<` is no group — declare nothing: `number`, `B` and `string` are each
// followed by `>` or `[`, not by what ends a binding.
func TestABindingListDeclaresEveryName(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"var a1 = 1, a2 = 2\n", "var[a1 a2] "},
		{"let b1 = 1, b2 = 2\n", "let[b1 b2] "},
		{"const c1 = 1, c2 = 2\n", "const[c1 c2] "},
		{"export const d1 = 1, d2 = 2\n", "const[d1 d2] "},
		{"const e1 = [1], e2 = 2\n", "const[e1 e2] "},
		{"const f1 = 1,\n  f2 = 2\n", "const[f1 f2] "},
		{"let g1 = 1\n  , g2 = 2\n", "let[g1 g2] "},
		{"let h1, h2;\n", "let[h1 h2] "},
		{"let i1 = 1, // why\n  i2 = 2\n", "let[i1 i2] "},
		{"let j1 = \"a, b = c\", j2 = 2\n", "let[j1 j2] "},
		{"const k1 = 1, { k2 } = o, k3 = 3\n", "const[k1 k3] "},
		{"const m: Map<string, number> = new Map()\n", "const[m] "},
		{"const n = f<A, B>(x)\n", "const[n] "},
		{"const p: Record<Mode, string[]> = {}\n", "const[p] "},
		{"const q = 1\nfoo(r, s)\n", "const[q] "},
		{"const t = 1; u, v = 2\n", "const[t] "},
	} {
		checkTS(t, tc.src, tc.src, tc.want)
	}
}

// CRC: crc-TypeScriptSchema.md | R385
func TestJavaScriptRunsTheSamePass(t *testing.T) {
	check(t, "js", "export function f() {}\nclass C { m() {} }\n", &sdom.LangJavaScript, JavaScript,
		"function[f] class[C] [m] ")
}

// CRC: crc-TypeScriptSchema.md | R124, R375, R376
//
// A census over ark's hand-written TypeScript rather than a sample: no group left open, no
// byte changed, and the top-level count checked against an independent derivation — ark's
// sources are formatted, so a top-level declaration is a keyword at column 0 after its
// modifiers. Skipped where ark is not checked out.
func TestTypeScriptOverArkAgainstAnIndependentCount(t *testing.T) {
	root := filepath.Join(os.Getenv("HOME"), "work", "ark")
	if _, err := os.Stat(root); err != nil {
		t.Skip("no ark checkout")
	}
	col0 := regexp.MustCompile(`(?m)^(?:(?:export|default|async|declare|abstract)[ \t]+)*` +
		`(?:const[ \t]+enum|function|class|interface|type|enum|namespace|const|let|var)[ \t]*\*?[ \t]*[\pL_$]`)
	files, total := 0, 0
	filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			switch e.Name() {
			case "node_modules", "dist", "worktrees", "html", ".git":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".d.ts") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return nil
		}
		src := string(b)
		counts, d, ctx := tsTopLevel(t, src)
		if u := ctx.Unclosed(); len(u) > 0 {
			o := u[0]
			t.Errorf("%s: %d groups left open, the first at line %d", p, len(u), d.Line(o.Location().Offset()))
		}
		found := 0
		for _, c := range counts {
			found += c
		}
		if want := len(col0.FindAllString(src, -1)); found != want {
			t.Errorf("%s: found %d top-level declarations, column-0 keywords say %d", p, found, want)
		}
		files, total = files+1, total+found
		return nil
	})
	t.Logf("%d top-level declarations over %d files", total, files)
}
