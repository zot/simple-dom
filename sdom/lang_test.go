// CRC: crc-BracketLang.md | R59, R62, R64, R66, R121, R72
package sdom

import (
	"fmt"
	"strings"
	"testing"
)

// assertWholeParse checks a language's parse of src exactly: the rendered node
// stream is want, and every group it opens closes, with no closer left unpaired.
// A language test compares the whole stream, so a wrong parse cannot hide behind
// markers that still appear somewhere in it.
func assertWholeParse(t *testing.T, lang *BracketLang, src, want string) {
	t.Helper()
	d, ctx := parse(src, 0, lang)
	if got := stream(d); got != want {
		t.Errorf("%q:\n  got  %s\n  want %s", src, got, want)
	}
	if u, p := len(ctx.Unclosed()), len(ctx.Unpaired()); u != 0 || p != 0 {
		t.Errorf("%q: %d unclosed, %d unpaired, want none", src, u, p)
	}
}

// CRC: crc-BracketLang.md | R59, R62
// Comments and strings as groups, not special cases: the escaped quote does not
// close the string, and nothing inside the raw string is recognized.
func TestLangGo(t *testing.T) {
	assertWholeParse(t, &LangGo, "// c\n/* b */\ns := \"a\\\"b\"\nr := `raw \" { `\n",
		`O"//" T" c" C"\n" O"/*" T" b " C"*/" T"\ns := " O"\"" T"a\\\"b" C"\"" T"\nr := " O"`+"`"+`" T"raw \" { " C"`+"`"+`" T"\n"`)
}

// CRC: crc-BracketLang.md | R72
// Word brackets with separators, which nothing else exercises: then and else
// separate if, do separates while, and neither group borrows the other's.
func TestLangShell(t *testing.T) {
	assertWholeParse(t, &LangShell, "if a; then b; else c; fi\n",
		`O"if" T" a; " S"then" T" b; " S"else" T" c; " C"fi" T"\n"`)
	assertWholeParse(t, &LangShell, "while x; do y; done\n",
		`O"while" T" x; " S"do" T" y; " C"done" T"\n"`)
}

// CRC: crc-BracketLang.md | R363
// A # is a comment only at the start of a word.
func TestShellCommentOpensOnlyAtTheStartOfAWord(t *testing.T) {
	for src, want := range map[string]string{
		"echo a#b; x\n":    `T"echo a#b; x\n"`,
		"echo $# ; x\n":    `T"echo $# ; x\n"`,
		"echo ${#x} ; x\n": `T"echo $" O"{" T"#x" C"}" T" ; x\n"`,
		`"a"#b` + "\n":     `O"\"" T"a" C"\"" T"#b\n"`,
		"x;#c\n":           `T"x;" O"#" T"c" C"\n"`,
		"#!/bin/sh\n":      `O"#" T"!/bin/sh" C"\n"`,
		"echo 1 # c\nx\n":  `T"echo 1 " O"#" T" c" C"\n" T"x\n"`,
	} {
		d, _ := parse(src, 0, &LangShell)
		if got := stream(d); got != want {
			t.Errorf("%q: stream %s, want %s", src, got, want)
		}
	}
}

// CRC: crc-BracketLang.md | R423, R424
// Every announcement shape LangShell reads, and each form's closing line: tabs before
// the delimiter close a <<- body; a tab under <<, or a space under <<-, leaves the line
// in the body.
func TestLangShellsHeredocForms(t *testing.T) {
	for src, want := range map[string]string{
		"cat <<EOF\na\nEOF\n":                  `T"cat " A"<<EOF" O"\n" T"a\n" C"EOF" T"\n"`,
		"cat << 'EOF'\na\nEOF\n":               `T"cat " A"<< 'EOF'" O"\n" T"a\n" C"EOF" T"\n"`,
		"cat <<\"EOF\"\na\nEOF\n":              `T"cat " A"<<\"EOF\"" O"\n" T"a\n" C"EOF" T"\n"`,
		"cat <<\\EOF\na\nEOF\n":                `T"cat " A"<<\\EOF" O"\n" T"a\n" C"EOF" T"\n"`,
		"f() {\n\tcat <<-END\n\ta\n\tEND\n}\n": `T"f" O"(" C")" T" " O"{" T"\n\tcat " A"<<-END" O"\n" T"\ta\n" C"\tEND" T"\n" C"}" T"\n"`,
		"cat <<EOF\n\tEOF\nEOF\n":              `T"cat " A"<<EOF" O"\n" T"\tEOF\n" C"EOF" T"\n"`,
		"cat <<-EOF\n \tEOF\nEOF\n":            `T"cat " A"<<-EOF" O"\n" T" \tEOF\n" C"EOF" T"\n"`,
	} {
		_, ctx := assertHeredoc(t, &LangShell, src, want)
		if len(ctx.Unclosed()) != 0 || len(ctx.Unpaired()) != 0 {
			t.Errorf("%q: %d unclosed, %d unpaired, want none", src, len(ctx.Unclosed()), len(ctx.Unpaired()))
		}
	}
}

// CRC: crc-BracketLang.md | R425
// A here-string is not an announcement: both forms refuse a < before the <<, so the
// line after one is code and its quoted word is still a string.
func TestAHereStringAnnouncesNothing(t *testing.T) {
	for src, want := range map[string]string{
		"cat <<<\"x\"\nx\n": `T"cat <<<" O"\"" T"x" C"\"" T"\nx\n"`,
		"cat <<<x\nx\n":     `T"cat <<<x\nx\n"`,
	} {
		assertHeredoc(t, &LangShell, src, want)
	}
}

// CRC: crc-BracketLang.md | R59
// The other word-bracket shape, nested, and a language whose "{" is a comment: its
// interior is literal, and (* is matched before the bare ( that writeln's call uses.
func TestLangPascal(t *testing.T) {
	assertWholeParse(t, &LangPascal, "begin begin { c } writeln('s'); (* o *) end end",
		`O"begin" T" " O"begin" T" " O"{" T" c " C"}" T" writeln" O"(" O"'" T"s" C"'" C")" T"; " O"(*" T" o " C"*)" T" " C"end" T" " C"end"`)
}

// CRC: crc-BracketLang.md | R64, R66
// The only table exercising both mode fields together, to full depth.
func TestLangJavaScript(t *testing.T) {
	assertStream(t, &LangJavaScript, "`a ${b + `c ${d}`} e`",
		"O\"`\" T\"a \" O\"${\" T\"b + \" O\"`\" T\"c \" O\"${\" T\"d\" C\"}\" C\"`\" C\"}\" T\" e\" C\"`\"")
	top, _ := parse("${x}", 0, &LangJavaScript)
	if strings.Contains(stream(top), `O"${"`) {
		t.Errorf("${ must not be an interpolation opener at top level:\n  %s", stream(top))
	}
}

// CRC: crc-BracketLang.md | R207, R208, R209
//
// The agreement between how a language WRITES a comment and how it recognizes
// one, guarded here rather than at runtime.
func TestEveryCommentStyleConstructsItsOwnKind(t *testing.T) {
	langs := shippedLangs()
	langs["lua"], langs["python"] = &LangLua, &LangPython.BracketLang
	for name, lang := range langs {
		cs := lang.Comment
		if cs.Prefix == "" {
			t.Logf("%s: no comment style", name)
			continue
		}
		d, ctx := parse(cs.Prefix+"x"+cs.Suffix, 0, lang)
		open, ok := d.Nodes()[0].(*Opener)
		if !ok {
			t.Errorf("%s: the constructed comment does not open with a marker", name)
			continue
		}
		s, _ := open.Render()
		if g := lang.GroupFor(s); g == nil || g.Kind != cs.Kind {
			t.Errorf("%s: opener %q parses as kind %v, want %q", name, s, g, cs.Kind)
		}
		if got := ctx.InnerText(open); strings.TrimSpace(got) != "x" {
			t.Errorf("%s: interior %q", name, got)
		}
		if cl := ctx.Closer(open); cl == nil {
			t.Errorf("%s: the constructed comment never closes", name)
		} else if c, _ := cl.Render(); !strings.HasSuffix(cs.Suffix, c) {
			t.Errorf("%s: closer %q is not the tail of Suffix %q", name, c, cs.Suffix)
		}
	}
}

// CRC: crc-BracketLang.md | R296
// Every shipped table constructs; the construction check panics for a table that
// cannot, and this is what keeps a consumer from ever seeing it.
func TestEveryShippedTableConstructs(t *testing.T) {
	langs := shippedLangs()
	langs["typescript"], langs["lua"], langs["tsx"] = &LangTypeScript, &LangLua, &LangTSX
	langs["python"] = &LangPython.BracketLang
	for name, lang := range langs {
		if r := recovered(func() { NewBracketParser(lang) }); r != nil {
			t.Errorf("%s: %v", name, r)
		}
	}
}

// CRC: crc-BracketLang.md | R361
// Lua's long strings and block comments at every level: a closer of another level
// inside is content, and a keyword inside closes nothing. The first three are the
// probes that found level 1 unread (2026-09-25).
func TestLuaLongBracketsAtEveryLevel(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"a level-1 string holds a level-0 closer", "x = [=[ a ]] b ]=] y", "[=[]=] | |"},
		{"a level-0 string holds a level-1 closer", "x = [[ a ]=] b ]] y", "[[]] | |"},
		{"a level-1 comment holds a level-0 closer", "--[=[ a ]] b ]=] y", "--[=[]=] | |"},
		{"end inside a level-1 comment closes nothing", "function f()\n--[=[\nend\n]=]\nend", "functionend () --[=[]=] | |"},
		{"end inside a level-1 string closes nothing", "if x then s = [=[ end ]] ]=] end", "ifend [=[]=] | |"},
		{"index brackets are not long strings", "t[1] = t[ [[k]] ]", "[] [] [[]] | |"},
	}
	for _, c := range cases {
		d, ctx := parse(c.src, 0, &LangLua)
		if got := pairing(d, ctx); got != c.want {
			t.Errorf("%s: %q pairs as %q, want %q", c.name, c.src, got, c.want)
		}
		if r, _ := d.Render(); r != c.src {
			t.Errorf("%s: render %q, want the source", c.name, r)
		}
	}
}

// CRC: crc-BracketLang.md | R459
// A regex literal's brackets, quotes and slashes are content, and division still divides.
func TestAJavaScriptRegexLiteralIsARawGroup(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"const RGB = /^rgba?\\(\\s*(\\d+)/i;\nfunction f(x) { return x; }\n",
			`T"const RGB = " O"/" T"^rgba?\\(\\s*(\\d+)" C"/" T"i;\nfunction f" O"(" T"x" C")" T" " O"{" T" return x; " C"}" T"\n"`},
		{"const u = /https:\\/\\//;\nlet y = (1);\n",
			`T"const u = " O"/" T"https:\\/\\/" C"/" T";\nlet y = " O"(" T"1" C")" T";\n"`},
		{"const c = /[/]/;\n",
			`T"const c = " O"/" O"[" T"/" C"]" C"/" T";\n"`},
		{"ok = s.filter(x => /'/.test(x));\n",
			`T"ok = s.filter" O"(" T"x => " O"/" T"'" C"/" T".test" O"(" T"x" C")" C")" T";\n"`},
		{"a = (b + c) / 255 / 2;\n",
			`T"a = " O"(" T"b + c" C")" T" / 255 / 2;\n"`},
		{"if (a) { x = b ? /c : d }\ny()\n",
			`T"if " O"(" T"a" C")" T" " O"{" T" x = b ? /c : d " C"}" T"\ny" O"(" C")" T"\n"`},
	} {
		d, ctx := parse(tc.src, 0, &LangJavaScript)
		if got := stream(d); got != tc.want {
			t.Errorf("%q:\n  got  %s\n  want %s", tc.src, got, tc.want)
		}
		if u := ctx.Unclosed(); len(u) > 0 {
			t.Errorf("%q: %d groups left open", tc.src, len(u))
		}
	}
}

// jsCase is a source, the table that reads it, its stream, its demotions as `D"m"+off`,
// and its unclosed and unpaired counts.
type jsCase struct {
	lang *BracketLang
	src  string
	want string
}

func checkJS(t *testing.T, cases []jsCase) {
	t.Helper()
	for _, c := range cases {
		d, ctx := parse(c.src, 0, c.lang)
		var b strings.Builder
		b.WriteString(stream(d))
		for _, x := range ctx.Demoted() {
			fmt.Fprintf(&b, " D%q+%d", x.Marker, x.Offset)
		}
		fmt.Fprintf(&b, " | unclosed %d unpaired %d", len(ctx.Unclosed()), len(ctx.Unpaired()))
		if got := b.String(); got != c.want {
			t.Errorf("%q:\n  got  %s\n  want %s", c.src, got, c.want)
		}
	}
}

// CRC: crc-BracketLang.md | R459
// A slash opens a regex after punctuation or a keyword that ends an operand's absence,
// read as a whole token, and divides after a name, a member or a number.
func TestAJavaScriptRegexOpensAfterAKeyword(t *testing.T) {
	js := &LangJavaScript
	checkJS(t, []jsCase{
		{js, "return /don't/i", `T"return " O"/" T"don't" C"/" T"i" | unclosed 0 unpaired 0`},
		{js, "typeof /x/", `T"typeof " O"/" T"x" C"/" | unclosed 0 unpaired 0`},
		{js, "xreturn / 2 / 3", `T"xreturn / 2 / 3" | unclosed 0 unpaired 0`},
		{js, "a.b / 3 / c", `T"a.b / 3 / c" | unclosed 0 unpaired 0`},
		{js, "inner / 2 / 3", `T"inner / 2 / 3" | unclosed 0 unpaired 0`},
	})
}

// CRC: crc-BracketLang.md | R460
// A quote that does not close on its line gives the rest of the line back; an escaped
// newline continues a string, and a template literal crosses lines.
func TestAJavaScriptQuoteIsLineBound(t *testing.T) {
	js := &LangJavaScript
	checkJS(t, []jsCase{
		{js, "x = it's (1)\nf(x)", `T"x = it's " O"(" T"1" C")" T"\nf" O"(" T"x" C")" D"'"+6 | unclosed 0 unpaired 0`},
		{js, "x = it's (1)\nf('y')", `T"x = it's " O"(" T"1" C")" T"\nf" O"(" O"'" T"y" C"'" C")" D"'"+6 | unclosed 0 unpaired 0`},
		{js, "x = \"un (1)\n(2)", `T"x = \"un " O"(" T"1" C")" T"\n" O"(" T"2" C")" D"\""+4 | unclosed 0 unpaired 0`},
		{js, "x = 'a\\\nb' (c)", `T"x = " O"'" T"a\\\nb" C"'" T" " O"(" T"c" C")" | unclosed 0 unpaired 0`},
		{js, "x = `a\nb`", "T\"x = \" O\"`\" T\"a\\nb\" C\"`\" | unclosed 0 unpaired 0"},
	})
}

// CRC: crc-BracketLang.md | R468
// JSX: an element opens where an operand starts, pairs or self-closes, reads attribute
// values and spreads in its head and any text among its children, with braces and child
// elements its only hatches; a `<` that starts no operand, or no tag, is text.
func TestJavaScriptReadsJSX(t *testing.T) {
	js := &LangJavaScript
	checkJS(t, []jsCase{
		{js, "x(<A/>)y", `T"x" O"(" O"<A" C"/>" C")" T"y" | unclosed 0 unpaired 0`},
		{js, "<p>Let's go</p>", `O"<p" S">" T"Let's go" C"</p>" | unclosed 0 unpaired 0`},
		{js, `<A b="1" c={f()} d/>`, `O"<A" T" " O"b=\"" T"1" C"\"" T" " O"c={" T"f" O"(" C")" C"}" T" d" C"/>" | unclosed 0 unpaired 0`},
		{js, "x = <>frag</>", `T"x = " O"<" S">" T"frag" C"</>" | unclosed 0 unpaired 0`},
		{js, "f(<a {...p} x='y'>{n && <b>don't</b>}</a>)",
			`T"f" O"(" O"<a" T" " O"{" T"...p" C"}" T" " O"x='" T"y" C"'" S">" O"{" T"n && " O"<b" S">" T"don't" C"</b>" C"}" C"</a>" C")" | unclosed 0 unpaired 0`},
		{js, "x = <p>/* no */</p>", `T"x = " O"<p" S">" T"/* no */" C"</p>" | unclosed 0 unpaired 0`},
		{js, "x = <p>{a /> b}</p>", `T"x = " O"<p" S">" O"{" T"a /> b" C"}" C"</p>" | unclosed 0 unpaired 0`},
		{js, "x = <T,>(y) => y", `T"x = <T,>" O"(" T"y" C")" T" => y" | unclosed 0 unpaired 0`},
		{js, "a < b && c << 2", `T"a < b && c << 2" | unclosed 0 unpaired 0`},
	})
}

// CRC: crc-BracketLang.md | R469
// TypeScript reads no JSX, so a cast or a generic stays text; TSX reads it as JavaScript
// does, and only the JSX tables carry the element groups.
func TestTypeScriptHasNoJSXAndTSXDoes(t *testing.T) {
	checkJS(t, []jsCase{
		{&LangTypeScript, "<Foo>bar;", `T"<Foo>bar;" | unclosed 0 unpaired 0`},
		{&LangTypeScript, "x = <p>it's</p>", `T"x = <p>it's</p>" D"'"+9 | unclosed 0 unpaired 0`},
		{&LangTSX, "x = <p>it's</p>", `T"x = " O"<p" S">" T"it's" C"</p>" | unclosed 0 unpaired 0`},
	})
	for name, c := range map[string]struct {
		lang *BracketLang
		want bool
	}{"javascript": {&LangJavaScript, true}, "typescript": {&LangTypeScript, false}, "tsx": {&LangTSX, true}} {
		if got := c.lang.GroupFor("ELEMENT") != nil; got != c.want {
			t.Errorf("%s: carries ELEMENT %v, want %v", name, got, c.want)
		}
	}
}

// everyShippedLang is every table this package exports, Python's through its IndentLang.
func everyShippedLang() map[string]*BracketLang {
	return map[string]*BracketLang{
		"go": &LangGo, "shell": &LangShell, "pascal": &LangPascal, "js": &LangJavaScript,
		"ts": &LangTypeScript, "tsx": &LangTSX, "html": &LangHTML, "lua": &LangLua,
		"python": &LangPython.BracketLang,
	}
}

// kindOf is the label a layer above reads from a marker it holds: the Kind of the group
// its bytes resolve to through GroupFor.
func kindOf(lang *BracketLang, n Node) string {
	s, _ := n.Render()
	if g := lang.GroupFor(s); g != nil {
		return g.Kind
	}
	return ""
}

// findText is the first Text in d whose bytes are text, or nil.
func findText(d *Doc, text string) *Text {
	for _, n := range d.Nodes() {
		if tx, ok := n.(*Text); ok && renderText(tx) == text {
			return tx
		}
	}
	return nil
}

// CRC: crc-BracketLang.md | R472, R473
// Every literal form a shipped table reads is labelled: a string "string", a regex
// "regex", and a code bracket nothing. Each source is parsed, so the label is read from
// the opener the parse emitted, as a consumer reads it.
func TestEveryShippedStringFormIsLabelled(t *testing.T) {
	type form struct{ src, opener, kind string }
	quotes := []form{{`"x"`, `"`, "string"}, {`'x'`, `'`, "string"}}
	js := append([]form{{"`x`", "`", "string"}, {`a = /x/`, `/`, "regex"}, {`(x)`, `(`, ""}}, quotes...)
	jsx := append([]form{{`a = <a b="x"/>`, `b="`, "string"}, {`a = <a b='x'/>`, `b='`, "string"}}, js...)
	cases := map[string][]form{
		"go":     append([]form{{"`x`", "`", "string"}, {`(x)`, `(`, ""}}, quotes...),
		"shell":  append([]form{{`(x)`, `(`, ""}}, quotes...),
		"pascal": {{`'x'`, `'`, "string"}, {`(x)`, `(`, ""}},
		"js":     jsx,
		"tsx":    jsx,
		"ts":     js,
		"html": {{`<script>"x"</script>`, `"`, "string"}, {`<script>'x'</script>`, `'`, "string"},
			{"<script>`x`</script>", "`", "string"}, {`<script>(x)</script>`, `(`, ""}},
		"lua": append([]form{{`[==[x]==]`, `[==[`, "string"}, {`[[x]]`, `[[`, "string"}, {`(x)`, `(`, ""}}, quotes...),
		"python": append([]form{{`f"x"`, `f"`, "string"}, {`f'x'`, `f'`, "string"},
			{`f"""x"""`, `f"""`, "string"}, {`f'''x'''`, `f'''`, "string"},
			{`"""x"""`, `"""`, "string"}, {`'''x'''`, `'''`, "string"}, {`(x)`, `(`, ""}}, quotes...),
	}
	langs := everyShippedLang()
	for name, lang := range langs {
		if len(cases[name]) == 0 {
			t.Errorf("%s: no forms listed", name)
		}
		for _, c := range cases[name] {
			d, _ := parse(c.src, 0, lang)
			var open *Opener
			for _, n := range d.Nodes() {
				if o, ok := n.(*Opener); ok && renderText(o) == c.opener {
					open = o
					break
				}
			}
			if open == nil {
				t.Errorf("%s: %q opens no %q: %s", name, c.src, c.opener, stream(d))
				continue
			}
			if got := kindOf(lang, open); got != c.kind {
				t.Errorf("%s: %q opener %q has kind %q, want %q", name, c.src, c.opener, got, c.kind)
			}
		}
	}
	// R473: the class shares its bytes with the code bracket, so its label is read from
	// the table.
	for _, name := range []string{"js", "ts", "tsx"} {
		if g := langs[name].groupFor(jsRegexClass); g == nil || g.Kind != "regex" {
			t.Errorf("%s: the regex character class is %v, want kind regex", name, g)
		}
	}
}

// enclosedText names a text, the opener of its innermost enclosing group, and that
// group's Kind as GroupOf resolves it.
type enclosedText struct{ text, opener, kind string }

// assertEnclosed parses src under lang and checks each wanted text's innermost enclosing
// opener and the kind of its group.
func assertEnclosed(t *testing.T, lang *BracketLang, src string, wants []enclosedText) {
	t.Helper()
	d, ctx := parse(src, 0, lang)
	for _, w := range wants {
		tx := findText(d, w.text)
		if tx == nil {
			t.Errorf("%q: no text %q: %s", src, w.text, stream(d))
			continue
		}
		enc := ctx.Enclosing(tx)
		if enc == nil {
			t.Errorf("%q: text %q has no enclosing group: %s", src, w.text, stream(d))
			continue
		}
		if got := renderText(enc); got != w.opener {
			t.Errorf("%q: text %q is enclosed by %q, want %q", src, w.text, got, w.opener)
		}
		if g := ctx.GroupOf(enc); g == nil || g.Kind != w.kind {
			t.Errorf("%q: text %q is in group %v, want kind %q", src, w.text, g, w.kind)
		}
	}
}

// CRC: crc-BracketLang.md | R474
// A text is classified by its innermost enclosing group: an interpolation inside a
// string carries no label, so what it holds is code, and a string inside that is a
// string again. The group is read through GroupOf, which resolves an opener with what
// encloses it: a regex's class opens on the code bracket's bytes and is still the class.
func TestInterpolationInsideAStringIsCode(t *testing.T) {
	type want = enclosedText
	cases := []struct {
		lang  *BracketLang
		src   string
		wants []want
	}{
		{&LangJavaScript, "x = `a${b(\"c\")}d`", []want{{"a", "`", "string"}, {"b", "${", ""}, {"c", `"`, "string"}, {"d", "`", "string"}}},
		{&LangHTML, "<script>x = `a${b}d`</script>", []want{{"a", "`", "string"}, {"b", "${", ""}}},
		{&LangPython.BracketLang, `f"a{b}c"`, []want{{"a", `f"`, "string"}, {"b", "{", ""}, {"c", `f"`, "string"}}},
		{&LangJavaScript, `x = <a b={c}/>`, []want{{"c", "b={", ""}}},
		{&LangJavaScript, `x = /[a-z]/`, []want{{"a-z", "[", "regex"}}},
		{&LangJavaScript, `x = [a]`, []want{{"a", "[", ""}}},
		{&LangJavaScript, `x = ([b])`, []want{{"b", "[", ""}}},
	}
	for _, c := range cases {
		assertEnclosed(t, c.lang, c.src, c.wants)
	}
}

// CRC: crc-BracketLang.md | R478
// A command substitution inside a shell double-quoted string is code, and a string inside
// it a string again: arithmetic, nesting and a substitution inside ${...} included.
func TestShellCommandSubstitutionInsideDoubleQuotesIsCode(t *testing.T) {
	type want = enclosedText
	cases := []struct {
		src   string
		wants []want
	}{
		{`echo "a $(foo "c") b"`, []want{{"a ", `"`, "string"}, {"foo ", "$(", ""}, {"c", `"`, "string"}, {" b", `"`, "string"}}},
		{`echo "$((1+2))"`, []want{{"1+2", "(", ""}}},
		{`echo "${x:-$(foo)}"`, []want{{"${x:-", `"`, "string"}, {"foo", "$(", ""}, {"}", `"`, "string"}}},
	}
	for _, c := range cases {
		assertEnclosed(t, &LangShell, c.src, c.wants)
	}
}

// CRC: crc-BracketLang.md | R478, R479
// $( is the one hatch in a shell double-quoted string: a backquoted command, ${...} and
// an escaped \$( are string text, and outside a string $( opens no group of its own.
func TestShellDoubleQuotesAdmitOnlyDollarParen(t *testing.T) {
	assertWholeParse(t, &LangShell, "\"a `foo` b\"", "O\"\\\"\" T\"a `foo` b\" C\"\\\"\"")
	assertWholeParse(t, &LangShell, `"${x}"`, `O"\"" T"${x}" C"\""`)
	assertWholeParse(t, &LangShell, `"\$(foo)"`, `O"\"" T"\\$(foo)" C"\""`)
	assertWholeParse(t, &LangShell, `x=$(foo)`, `T"x=$" O"(" T"foo" C")"`)
}

// CRC: crc-BracketContext.md | R476, R477
// GroupOf answers the group that read a marker, where GroupFor has only the bytes: the
// closer says which of two forms an element is, a closer and a separator answer their
// opener's group, and a text or a heredoc body's opener answers none.
func TestGroupOfResolvesAMarkerWithWhatEnclosesIt(t *testing.T) {
	first := func(d *Doc, want func(Node) bool) Node {
		for _, n := range d.Nodes() {
			if want(n) {
				return n
			}
		}
		t.Fatalf("no such node: %s", stream(d))
		return nil
	}
	isOpener := func(n Node) bool { _, ok := n.(*Opener); return ok }

	// The bytes alone name the code bracket; in a regex the table admits only the class.
	d, ctx := parse(`x = /[a-z]/`, 0, &LangJavaScript)
	class := ctx.Enclosing(findText(d, "a-z"))
	if g := LangJavaScript.GroupFor("["); g == nil || g.Kind != "" {
		t.Errorf("GroupFor resolves the bytes to %v, want the code bracket", g)
	}
	if g := ctx.GroupOf(class); g == nil || g.Kind != "regex" {
		t.Errorf("the class resolves to %v, want the regex class", g)
	}
	if g := ctx.GroupOf(ctx.Closer(class)); g == nil || g.Kind != "regex" {
		t.Errorf("the class's closer resolves to %v, want the regex class", g)
	}
	if g := ctx.GroupOf(findText(d, "a-z")); g != nil {
		t.Errorf("a text resolves to %v, want no group", g)
	}

	// Two forms open on an element's tag, and the closer says which read it.
	for src, closer := range map[string]string{`x = <a b="c"/>`: "/>", `x = <a>t</a>`: ""} {
		d, ctx := parse(src, 0, &LangJavaScript)
		if g := ctx.GroupOf(first(d, isOpener)); g == nil || g.Name != "ELEMENT" || g.Close != closer {
			t.Errorf("%q: the element resolves to %v, want the form closing on %q", src, g, closer)
		}
	}

	// A separator answers its opener's group, and a heredoc body's opener none.
	d, ctx = parse("if a; then b; fi\n", 0, &LangShell)
	sep := first(d, func(n Node) bool { _, ok := n.(*Separator); return ok })
	if g := ctx.GroupOf(sep); g == nil || g.Close != "fi" {
		t.Errorf("the separator resolves to %v, want the if group", g)
	}
	d, ctx = parse("cat <<EOF\nx\nEOF\n", 0, &LangShell)
	if g := ctx.GroupOf(first(d, isOpener)); g != nil {
		t.Errorf("a heredoc body's opener resolves to %v, want no group", g)
	}
}

// CRC: crc-BracketLang.md | R475
// No literal form ships unlabelled: every parse-restricted group in every shipped table
// carries a Kind. HTML's <style is the one exception, a stylesheet and no literal, and
// it must still be there to be excepted.
func TestEveryRestrictedShippedGroupCarriesAKind(t *testing.T) {
	excepted := 0
	for name, lang := range everyShippedLang() {
		for i := range lang.Brackets {
			g := &lang.Brackets[i]
			if !g.Restricted() || g.Kind != "" {
				continue
			}
			if name == "html" && g.named("<style") {
				excepted++
				continue
			}
			t.Errorf("%s: restricted group %d (%v %s %s) carries no Kind", name, i, g.Open, g.OpenRegex, g.Name)
		}
	}
	if excepted != 1 {
		t.Errorf("the <style exception matched %d groups, want 1", excepted)
	}
}
