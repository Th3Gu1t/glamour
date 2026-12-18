// Package ast defines document nodes that glamour renders on top of
// goldmark's.
//
// Markdown has no syntax for them: they are meant for documents parsed by
// other means, from other markup languages, and rendered with
// [glamour.TermRenderer.RenderNode].
package ast

import (
	gast "github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
)

// KindBlockTitle is the kind of a [BlockTitle] node.
var KindBlockTitle = gast.NewNodeKind("BlockTitle")

// A BlockTitle is the title of the block that follows it, such as a table, a
// code block, an image or an example. Its children are inline nodes.
type BlockTitle struct {
	gast.BaseBlock
}

// Kind implements [gast.Node.Kind].
func (n *BlockTitle) Kind() gast.NodeKind { return KindBlockTitle }

// Dump implements [gast.Node.Dump].
func (n *BlockTitle) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewBlockTitle returns a new [BlockTitle] node.
func NewBlockTitle() *BlockTitle { return &BlockTitle{} }

// KindSidebar is the kind of a [Sidebar] node.
var KindSidebar = gast.NewNodeKind("Sidebar")

// A Sidebar holds content aside from the main flow of the document. Its
// children are blocks.
type Sidebar struct {
	gast.BaseBlock
}

// Kind implements [gast.Node.Kind].
func (n *Sidebar) Kind() gast.NodeKind { return KindSidebar }

// Dump implements [gast.Node.Dump].
func (n *Sidebar) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewSidebar returns a new [Sidebar] node.
func NewSidebar() *Sidebar { return &Sidebar{} }

// KindExample is the kind of an [Example] node.
var KindExample = gast.NewNodeKind("Example")

// An Example holds an example, set apart from the text around it. Its
// children are blocks.
type Example struct {
	gast.BaseBlock
}

// Kind implements [gast.Node.Kind].
func (n *Example) Kind() gast.NodeKind { return KindExample }

// Dump implements [gast.Node.Dump].
func (n *Example) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewExample returns a new [Example] node.
func NewExample() *Example { return &Example{} }

// KindAttribution is the kind of an [Attribution] node.
var KindAttribution = gast.NewNodeKind("Attribution")

// An Attribution names the author and the source of a quote. It is the last
// child of a [gast.Blockquote], and its children are inline nodes.
type Attribution struct {
	gast.BaseBlock
}

// Kind implements [gast.Node.Kind].
func (n *Attribution) Kind() gast.NodeKind { return KindAttribution }

// Dump implements [gast.Node.Dump].
func (n *Attribution) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewAttribution returns a new [Attribution] node.
func NewAttribution() *Attribution { return &Attribution{} }

// KindHighlight is the kind of a [Highlight] node.
var KindHighlight = gast.NewNodeKind("Highlight")

// A Highlight is text marked for reference, as with a highlighter pen. Its
// children are inline nodes.
type Highlight struct {
	gast.BaseInline
}

// Kind implements [gast.Node.Kind].
func (n *Highlight) Kind() gast.NodeKind { return KindHighlight }

// Dump implements [gast.Node.Dump].
func (n *Highlight) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewHighlight returns a new [Highlight] node.
func NewHighlight() *Highlight { return &Highlight{} }

// KindSuperscript is the kind of a [Superscript] node.
var KindSuperscript = gast.NewNodeKind("Superscript")

// A Superscript is text set above the baseline, such as an exponent. Its
// children are inline nodes.
type Superscript struct {
	gast.BaseInline
}

// Kind implements [gast.Node.Kind].
func (n *Superscript) Kind() gast.NodeKind { return KindSuperscript }

// Dump implements [gast.Node.Dump].
func (n *Superscript) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewSuperscript returns a new [Superscript] node.
func NewSuperscript() *Superscript { return &Superscript{} }

// KindSubscript is the kind of a [Subscript] node.
var KindSubscript = gast.NewNodeKind("Subscript")

// A Subscript is text set below the baseline, such as the index of a chemical
// formula. Its children are inline nodes.
type Subscript struct {
	gast.BaseInline
}

// Kind implements [gast.Node.Kind].
func (n *Subscript) Kind() gast.NodeKind { return KindSubscript }

// Dump implements [gast.Node.Dump].
func (n *Subscript) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewSubscript returns a new [Subscript] node.
func NewSubscript() *Subscript { return &Subscript{} }

// KindKeyboard is the kind of a [Keyboard] node.
var KindKeyboard = gast.NewNodeKind("Keyboard")

// A Keyboard is a key, or a combination of keys, to press, such as "Ctrl+C".
type Keyboard struct {
	gast.BaseInline

	// Keys are the keys to press together.
	Keys []string
}

// Kind implements [gast.Node.Kind].
func (n *Keyboard) Kind() gast.NodeKind { return KindKeyboard }

// Dump implements [gast.Node.Dump].
func (n *Keyboard) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, nil, nil)
}

// NewKeyboard returns a new [Keyboard] node for the given keys.
func NewKeyboard(keys ...string) *Keyboard { return &Keyboard{Keys: keys} }

// Numbering is the numbering of the items of an ordered list.
type Numbering string

// The numberings of ordered lists, those of CSS's list-style-type.
const (
	// NumberingDecimal numbers items 1, 2, 3. It is the default.
	NumberingDecimal Numbering = "decimal"
	// NumberingDecimalLeadingZero numbers items 01, 02, 03.
	NumberingDecimalLeadingZero Numbering = "decimal-leading-zero"
	// NumberingLowerAlpha numbers items a, b, c.
	NumberingLowerAlpha Numbering = "lower-alpha"
	// NumberingUpperAlpha numbers items A, B, C.
	NumberingUpperAlpha Numbering = "upper-alpha"
	// NumberingLowerRoman numbers items i, ii, iii.
	NumberingLowerRoman Numbering = "lower-roman"
	// NumberingUpperRoman numbers items I, II, III.
	NumberingUpperRoman Numbering = "upper-roman"
	// NumberingLowerGreek numbers items α, β, γ.
	NumberingLowerGreek Numbering = "lower-greek"
)

// numberingAttribute holds the numbering of an ordered list.
const numberingAttribute = "glamour-numbering"

// SetNumbering sets the numbering of the items of an ordered list.
func SetNumbering(list *gast.List, n Numbering) {
	list.SetAttributeString(numberingAttribute, n)
}

// NumberingOf returns the numbering of the items of an ordered list.
func NumberingOf(list gast.Node) Numbering {
	if v, ok := list.AttributeString(numberingAttribute); ok {
		if n, ok := v.(Numbering); ok {
			return n
		}
	}
	return NumberingDecimal
}

// spanAttribute holds the rows and columns a table cell spans.
const spanAttribute = "glamour-span"

// cellSpan is the number of rows and columns a table cell spans.
type cellSpan struct{ rows, cols int }

// SetCellSpan makes a table cell span rows rows and cols columns, like
// rowspan and colspan in HTML. The cells it covers stay in the table, empty:
// they keep the table's rows and columns aligned, and are not rendered.
func SetCellSpan(cell *extast.TableCell, rows, cols int) {
	cell.SetAttributeString(spanAttribute, cellSpan{rows: max(rows, 1), cols: max(cols, 1)})
}

// CellSpan returns the number of rows and columns a table cell spans.
func CellSpan(cell gast.Node) (rows, cols int) {
	if v, ok := cell.AttributeString(spanAttribute); ok {
		if s, ok := v.(cellSpan); ok {
			return s.rows, s.cols
		}
	}
	return 1, 1
}

// alignAttribute holds the alignment of a table cell aligned on its own.
const alignAttribute = "glamour-align"

// SetCellAlignment aligns a table cell on its own, rather than as its
// column.
func SetCellAlignment(cell *extast.TableCell, align extast.Alignment) {
	cell.SetAttributeString(alignAttribute, align)
}

// CellAlignment returns the alignment of a table cell aligned on its own,
// and false if it is aligned as its column.
func CellAlignment(cell gast.Node) (extast.Alignment, bool) {
	if v, ok := cell.AttributeString(alignAttribute); ok {
		if a, ok := v.(extast.Alignment); ok {
			return a, true
		}
	}
	return extast.AlignNone, false
}

// Frame is the border around a table.
type Frame string

// The borders around a table.
const (
	// FrameAll draws a border on every side.
	FrameAll Frame = "all"
	// FrameEnds draws a border at the top and at the bottom.
	FrameEnds Frame = "ends"
	// FrameSides draws a border on the left and on the right.
	FrameSides Frame = "sides"
	// FrameNone draws no border around the table.
	FrameNone Frame = "none"
)

// Grid is the border between the cells of a table.
type Grid string

// The borders between the cells of a table.
const (
	// GridAll draws a border between rows and between columns.
	GridAll Grid = "all"
	// GridRows draws a border between rows.
	GridRows Grid = "rows"
	// GridCols draws a border between columns.
	GridCols Grid = "cols"
	// GridNone draws no border between cells, but the one below the
	// header.
	GridNone Grid = "none"
)

// bordersAttribute holds the borders of a table.
const bordersAttribute = "glamour-borders"

type tableBorders struct {
	frame Frame
	grid  Grid
}

// SetTableBorders sets the borders of a table: around it, and between its
// cells. Without them, a table is rendered like a Markdown table, with
// borders between columns and below the header only.
func SetTableBorders(table *extast.Table, frame Frame, grid Grid) {
	table.SetAttributeString(bordersAttribute, tableBorders{frame: frame, grid: grid})
}

// TableBorders returns the borders of a table, and false if they are not
// set.
func TableBorders(table gast.Node) (Frame, Grid, bool) {
	if v, ok := table.AttributeString(bordersAttribute); ok {
		if b, ok := v.(tableBorders); ok {
			return b.frame, b.grid, true
		}
	}
	return "", "", false
}
