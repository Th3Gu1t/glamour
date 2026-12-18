package glamour

import (
	"testing"

	"github.com/charmbracelet/x/exp/golden"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"charm.land/glamour/v2/ansi"
	gast "charm.land/glamour/v2/ast"
	"charm.land/glamour/v2/styles"
)

// docBuilder builds a document as a parser for another markup language
// would: its text lives in a source of its own.
type docBuilder struct {
	source []byte
}

// text returns a text node holding s.
func (b *docBuilder) text(s string) *ast.Text {
	start := len(b.source)
	b.source = append(b.source, s...)
	return ast.NewTextSegment(text.NewSegment(start, len(b.source)))
}

// block returns node, holding children.
func block(node ast.Node, children ...ast.Node) ast.Node {
	for _, c := range children {
		node.AppendChild(node, c)
	}
	return node
}

func (b *docBuilder) paragraph(lines ...string) ast.Node {
	p := ast.NewParagraph()
	for i, line := range lines {
		t := b.text(line)
		if i < len(lines)-1 {
			t.SetHardLineBreak(true)
		}
		p.AppendChild(p, t)
	}
	return p
}

func testDocument() (ast.Node, []byte) {
	b := &docBuilder{}

	alert := ast.NewBlockquote()
	ansi.SetAlertKind(alert, ansi.AlertWarning)
	block(alert, b.paragraph("Glamour renders alerts of documents parsed elsewhere."))

	verse := block(ast.NewBlockquote(),
		b.paragraph("The fog comes", "on little cat feet."),
		block(gast.NewAttribution(), b.text("Carl Sandburg, Fog")),
	)

	code := ast.NewFencedCodeBlock(nil)
	start := len(b.source)
	b.source = append(b.source, "fmt.Println(\"Hello\")\n"...)
	code.Lines().Append(text.NewSegment(start, len(b.source)))

	doc := block(ast.NewDocument(),
		block(ast.NewParagraph(),
			b.text("Inline nodes: "),
			block(gast.NewHighlight(), b.text("highlighted")),
			b.text(", E = mc"),
			block(gast.NewSuperscript(), b.text("2")),
			b.text(", H"),
			block(gast.NewSubscript(), b.text("2")),
			b.text("O, x"),
			block(gast.NewSuperscript(), b.text("y+z")),
			b.text("? x"),
			block(gast.NewSuperscript(), b.text("ABC")),
			b.text(", and "),
			gast.NewKeyboard("Ctrl", "C"),
			b.text("."),
		),
		block(gast.NewBlockTitle(), b.text("A titled code block")),
		code,
		alert,
		verse,
		block(gast.NewSidebar(),
			block(gast.NewBlockTitle(), b.text("A sidebar")),
			b.paragraph("Content aside from the main flow of the document."),
		),
		romanList(b),
		block(gast.NewExample(),
			block(gast.NewBlockTitle(), b.text("Example 1. An example")),
			b.paragraph("An example, set apart from the text around it."),
		),
	)
	return doc, b.source
}

// romanList returns an ordered list numbered with roman numerals, from 3.
func romanList(b *docBuilder) ast.Node {
	list := ast.NewList('.')
	list.Start = 3
	list.IsTight = true
	gast.SetNumbering(list, gast.NumberingLowerRoman)
	for _, s := range []string{"Third", "Fourth"} {
		item := ast.NewListItem(2)
		item.AppendChild(item, block(ast.NewTextBlock(), b.text(s)))
		list.AppendChild(list, item)
	}
	return list
}

func TestRenderNode(t *testing.T) {
	for _, style := range []string{styles.NoTTYStyle, styles.DarkStyle} {
		t.Run(style, func(t *testing.T) {
			r, err := NewTermRenderer(
				WithStandardStyle(style),
				WithWordWrap(60),
			)
			if err != nil {
				t.Fatal(err)
			}

			doc, source := testDocument()
			out, err := r.RenderNode(doc, source)
			if err != nil {
				t.Fatal(err)
			}
			golden.RequireEqual(t, []byte(out))
		})
	}
}
