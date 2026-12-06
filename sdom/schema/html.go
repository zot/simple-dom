// CRC: crc-HTMLDecls.md | Seq: seq-index.md#2 | R439, R440, R441
package schema

import (
	"strings"

	"github.com/zot/simple-dom/sdom"
)

// CRC: crc-HTMLDecls.md, crc-DeclSchema.md | Seq: seq-index.md#2 | R439, R453
// HTMLDecls reads a page through its inline scripts: TypeScript's reading with one override,
// embedding rather than a flag.
var HTMLDecls sdom.DeclLang = htmlDecls{tsDecls{&sdom.LangTypeScript}}

type htmlDecls struct{ tsDecls }

// CRC: crc-HTMLDecls.md | Seq: seq-index.md#2.1, seq-index.md#2.2, seq-index.md#2.3 | R439, R440, R441
//
// Sources is the page once per inline `<script>` block, with every byte outside that block's
// body blanked and newlines kept, so each parses where it stands, its lines are the page's, and
// an unclosed brace stays in its own block. The page is read with sdom.LangHTML, so a `<script`
// inside a comment or a stylesheet is not a block.
func (htmlDecls) Sources(page string) []string {
	bp := sdom.NewBracketParser(&sdom.LangHTML)
	d := sdom.Parse(page, 0, bp)
	ctx := bp.Context()
	var bodies []string
	for _, n := range d.Nodes() {
		op, ok := n.(*sdom.Opener)
		if !ok || renderText(op) != "<script" {
			continue
		}
		cl := ctx.Closer(op)
		if cl == nil {
			continue
		}
		tag := op.Location().Offset() + len("<script")
		end := cl.Location().Offset()
		gt := strings.IndexByte(page[tag:end], '>')
		if gt < 0 {
			continue
		}
		bodies = append(bodies, blankOutside(page, tag+gt+1, end))
	}
	return bodies
}

// blankOutside is src with every byte outside [from, to) a space, except a newline.
func blankOutside(src string, from, to int) string {
	b := []byte(src)
	for i, c := range b {
		if (i < from || i >= to) && c != '\n' {
			b[i] = ' '
		}
	}
	return string(b)
}
