package schema

import (
	"reflect"
	"testing"

	"github.com/zot/simple-dom/sdom"
)

// shippedTables is every table the module ships: sdom's, Python's, and the markdown base.
func shippedTables() []*sdom.BracketLang {
	return []*sdom.BracketLang{
		&sdom.LangGo, &sdom.LangShell, &sdom.LangPascal, &sdom.LangJavaScript, &sdom.LangTypeScript,
		&sdom.LangLua, &sdom.LangPython.BracketLang, &LangMarkdown.BracketLang,
	}
}

// CRC: crc-BracketLang.md | R121
//
// The tables are chosen to cover the mechanism; this is the assertion that keeps
// that true as they change. A field live in no table is dead code. It lives here
// rather than in sdom because the markdown base's table is the only user of the
// flanking, run and demotion fields, and sdom cannot import this package.
//
// The fields are read by reflection, so a field added to BracketGroup is covered the
// day it is added: CloseRegex went a day with no shipped table using it, and nothing
// said so. AllowedInner's three modes are checked by name, since nil is a mode.
func TestEveryFieldOfBracketGroupIsLiveSomewhere(t *testing.T) {
	seen := map[string]bool{}
	for _, lang := range shippedTables() {
		for _, g := range lang.Brackets {
			v := reflect.ValueOf(g)
			for i := range v.NumField() {
				if !v.Field(i).IsZero() {
					seen[v.Type().Field(i).Name] = true
				}
			}
			switch {
			case g.AllowedInner == nil:
				seen["AllowedInner(nil)"] = true
			case len(g.AllowedInner) == 0:
				seen["AllowedInner(empty)"] = true
			default:
				seen["AllowedInner(named)"] = true
			}
		}
	}
	want := []string{"AllowedInner(nil)", "AllowedInner(empty)", "AllowedInner(named)"}
	for f := range reflect.TypeFor[sdom.BracketGroup]().Fields() {
		want = append(want, f.Name)
	}
	for _, field := range want {
		if !seen[field] {
			t.Errorf("%s is exercised by no shipped table, so it is dead code", field)
		}
	}
}

// CRC: crc-BracketLang.md | R427
//
// R121's assertion for the heredoc forms. It is a test of its own rather than more
// fields in the one above: four of Heredoc's names are BracketGroup's too, so a group's
// Kind would hide a form's.
func TestEveryFieldOfHeredocIsLiveSomewhere(t *testing.T) {
	seen := map[string]bool{}
	for _, lang := range shippedTables() {
		for _, h := range lang.Heredocs {
			v := reflect.ValueOf(h)
			for i := range v.NumField() {
				if !v.Field(i).IsZero() {
					seen[v.Type().Field(i).Name] = true
				}
			}
		}
	}
	for f := range reflect.TypeFor[sdom.Heredoc]().Fields() {
		if !seen[f.Name] {
			t.Errorf("Heredoc.%s is exercised by no shipped table, so it is dead code", f.Name)
		}
	}
}
