package sdom

import (
	"slices"
	"testing"
)

// CRC: crc-List.md | R199, R200, R202
func TestListItemsDeriveAndTheLiteralIsPreserved(t *testing.T) {
	cases := map[string][]string{
		"a,b":                        {"a", "b"},
		" a ,  b ":                   {"a", "b"},
		"crc-Store.md, crc-Index.md": {"crc-Store.md", "crc-Index.md"},
	}
	for src, want := range cases {
		l, rest, ok := ParseList(src, Synthetic(0))
		if !ok || rest != "" {
			t.Fatalf("%q: ok=%v rest=%q", src, ok, rest)
		}
		if got := l.Items(); !slices.Equal(got, want) {
			t.Errorf("%q: items %q, want %q", src, got, want)
		}
		if r, _ := l.Render(); r != src {
			t.Errorf("%q rendered %q", src, r)
		}
		if len(l.Kids()) != 1 {
			t.Errorf("%q: %d children, want 1", src, len(l.Kids()))
		}
	}
	if _, rest, _ := ParseList("a, b | rest", Synthetic(0)); rest != "| rest" {
		t.Errorf("remainder %q, want %q", rest, "| rest")
	}
}

// CRC: crc-List.md | Seq: seq-anchor.md#3 | R201, R203
func TestSetItemsRewritesCanonicallyAndRefuses(t *testing.T) {
	l, _, _ := ParseList(" a ,  b ", Source(0, 8))
	if err := l.SetItems([]string{"x", "y", "z"}); err != nil {
		t.Fatal(err)
	}
	if r, _ := l.Render(); r != "x, y, z" || !l.Location().Altered() {
		t.Fatalf("after set: %q altered=%v", r, l.Location().Altered())
	}
	for _, bad := range [][]string{{"a,b", "c"}, {"p q"}} {
		if err := l.SetItems(bad); err == nil {
			t.Errorf("%q: accepted, and Items reads %q", bad, l.Items())
		}
	}
	if r, _ := l.Render(); r != "x, y, z" {
		t.Errorf("a refused write changed the literal to %q", r)
	}
}

// CRC: crc-RequirementList.md | R204, R206
func TestRequirementRangesExpand(t *testing.T) {
	l, rest, ok := ParseRequirementList("R4, R5-7, R10-R12, R9-R8", Synthetic(0))
	if !ok || rest != "" {
		t.Fatalf("ok=%v rest=%q", ok, rest)
	}
	if got, want := l.Items(), []int{4, 5, 6, 7, 10, 11, 12, 8}; !slices.Equal(got, want) {
		t.Errorf("items %v, want %v", got, want)
	}
	p, _, _ := ParseList("R5-7", Synthetic(0))
	if got := p.Items(); !slices.Equal(got, []string{"R5-7"}) {
		t.Errorf("the plain parser read %q; a range is not its business", got)
	}
}

// CRC: crc-RequirementList.md | R205
func TestRequirementSetItemsCondenses(t *testing.T) {
	l, _, _ := ParseRequirementList("R1", Synthetic(0))
	l.SetItems([]int{12, 7, 8, 9, 4, 4, 10, 11})
	if r, _ := l.Render(); r != "R4, R7-12" {
		t.Errorf("got %q, want %q", r, "R4, R7-12")
	}
	l.SetItems([]int{7, 8})
	if r, _ := l.Render(); r != "R7, R8" {
		t.Errorf("got %q, want %q", r, "R7, R8")
	}
}

// CRC: crc-RequirementList.md | R364
func TestRequirementRanges(t *testing.T) {
	for _, c := range []struct {
		lit  string
		want [][2]int
	}{
		{"R5, R6, R7, R9-R8", [][2]int{{5, 8}}},
		{"R10, R4, R4", [][2]int{{4, 4}, {10, 10}}},
		{"R1-3, R5, R6", [][2]int{{1, 3}, {5, 6}}},
	} {
		l, _, _ := ParseRequirementList(c.lit, Synthetic(0))
		if got := l.Ranges(); !slices.Equal(got, c.want) {
			t.Errorf("%q: ranges %v, want %v", c.lit, got, c.want)
		}
	}
}

// CRC: crc-RequirementList.md | R365
func TestRequirementContains(t *testing.T) {
	l, _, _ := ParseRequirementList("R2, R5-7", Synthetic(0))
	for n, want := range map[int]bool{1: false, 2: true, 3: false, 4: false, 5: true, 6: true, 7: true, 8: false} {
		if got := l.Contains(n); got != want {
			t.Errorf("Contains(%d) = %v, want %v", n, got, want)
		}
	}
}

// CRC: crc-RequirementList.md | R366
func TestRequirementSetItemsEmpty(t *testing.T) {
	l, _, _ := ParseRequirementList("R1", Synthetic(0))
	l.SetItems(nil)
	if r, _ := l.Render(); r != "" {
		t.Errorf("got %q, want the empty literal", r)
	}
	if len(l.Items()) != 0 || len(l.Ranges()) != 0 {
		t.Errorf("items %v, ranges %v, want both empty", l.Items(), l.Ranges())
	}
	if _, _, ok := ParseRequirementList("", Synthetic(0)); ok {
		t.Error("the empty literal parsed; the grammar needs an item")
	}
}
