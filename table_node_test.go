package glamour

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/exp/golden"
	"github.com/yuin/goldmark/ast"
	astext "github.com/yuin/goldmark/extension/ast"

	gast "charm.land/glamour/v2/ast"
	"charm.land/glamour/v2/styles"
)

// testTable returns a table of rows, the first being its header, whose cells
// span as spans says, keyed by row and column.
func testTable(b *docBuilder, rows [][]string, spans map[[2]int][2]int) *astext.Table {
	aligns := make([]astext.Alignment, len(rows[0]))
	t := astext.NewTable()
	t.Alignments = aligns
	for i, row := range rows {
		r := astext.NewTableRow(aligns)
		for j, text := range row {
			cell := astext.NewTableCell()
			if text != "" {
				cell.AppendChild(cell, b.text(text))
			}
			if s, ok := spans[[2]int{i, j}]; ok {
				gast.SetCellSpan(cell, s[0], s[1])
			}
			if strings.HasPrefix(text, "+") {
				// A cell aligned on its own.
				gast.SetCellAlignment(cell, astext.AlignRight)
			}
			r.AppendChild(r, cell)
		}
		if i == 0 {
			t.AppendChild(t, astext.NewTableHeader(r))
		} else {
			t.AppendChild(t, r)
		}
	}
	return t
}

func TestRenderTables(t *testing.T) {
	rows := [][]string{
		{"Name", "Contact", ""},
		{"Kini", "kini@example.com", "+1 555 0100"},
		{"Ann", "ann@example.com", "+1 555 0199999"},
		{"Eli", "Spans two columns", ""},
		{"Iris", "Spans two rows", "iris@example.com"},
		{"Bea", "", "bea@example.com"},
	}
	spans := map[[2]int][2]int{{0, 1}: {1, 2}, {3, 1}: {1, 2}, {4, 1}: {2, 1}}

	for _, style := range []string{styles.NoTTYStyle, styles.DarkStyle} {
		t.Run(style, func(t *testing.T) {
			b := &docBuilder{}
			doc := ast.NewDocument()

			// Spans in a table rendered like a Markdown table.
			doc.AppendChild(doc, testTable(b, rows, spans))
			for _, borders := range []struct {
				frame gast.Frame
				grid  gast.Grid
			}{
				{gast.FrameAll, gast.GridAll},
				{gast.FrameEnds, gast.GridRows},
				{gast.FrameNone, gast.GridNone},
			} {
				table := testTable(b, rows, spans)
				gast.SetTableBorders(table, borders.frame, borders.grid)
				doc.AppendChild(doc, table)
			}

			r, err := NewTermRenderer(WithStandardStyle(style), WithWordWrap(60))
			if err != nil {
				t.Fatal(err)
			}
			out, err := r.RenderNode(doc, b.source)
			if err != nil {
				t.Fatal(err)
			}
			golden.RequireEqual(t, []byte(out))
		})
	}
}
