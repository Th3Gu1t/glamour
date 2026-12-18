package ansi

import (
	"bytes"
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	astext "github.com/yuin/goldmark/extension/ast"

	gast "charm.land/glamour/v2/ast"
)

// A TableElement is used to render tables.
type TableElement struct {
	lipgloss *table.Table
	table    *astext.Table
	header   []string
	row      []string
	source   []byte

	tableImages []tableLink
	tableLinks  []tableLink

	// rows counts the rows added to the table, and spans are those of its
	// cells spanning several rows or columns.
	rows  int
	spans []cellSpan
	// aligns are the alignments of cells aligned on their own.
	aligns map[[2]int]astext.Alignment
}

// cellSpan is a cell spanning several rows or columns.
type cellSpan struct {
	row, col, rows, cols int
}

// A TableRowElement is used to render a single row in a table.
type TableRowElement struct{}

// A TableHeadElement is used to render a table's head element.
type TableHeadElement struct{}

// A TableCellElement is used to render a single cell in a row.
type TableCellElement struct {
	Children []ElementRenderer
	Head     bool
	// Rows and Cols are the number of rows and columns the cell spans; 0
	// stands for 1.
	Rows, Cols int
	// Alignment is the cell's own alignment, if it is aligned on its own
	// rather than as its column.
	Alignment *astext.Alignment
}

// Render renders a TableElement.
func (e *TableElement) Render(w io.Writer, ctx RenderContext) error {
	bs := ctx.blockStack

	var indentation uint
	var margin uint
	rules := ctx.options.Styles.Table
	if rules.Indent != nil {
		indentation = *rules.Indent
	}
	if rules.Margin != nil {
		margin = *rules.Margin
	}

	iw := NewIndentWriter(w, int(indentation+margin), func(_ io.Writer) {
		_, _ = renderText(w, bs.Current().Style.StylePrimitive, " ")
	})
	defer iw.Close() //nolint:errcheck

	style := bs.With(rules.StylePrimitive)

	_, _ = renderText(iw, bs.Current().Style.StylePrimitive, rules.BlockPrefix)
	_, _ = renderText(iw, style, rules.Prefix)
	width := int(ctx.blockStack.Width(ctx))

	wrap := true
	if ctx.options.TableWrap != nil {
		wrap = *ctx.options.TableWrap
	}
	ctx.table.lipgloss = table.New().Width(width).Wrap(wrap)
	ctx.table.rows = 0
	ctx.table.spans = nil
	ctx.table.aligns = nil

	if err := e.collectLinksAndImages(ctx); err != nil {
		return err
	}

	return nil
}

func (e *TableElement) setStyles(ctx RenderContext) {
	docRules := ctx.options.Styles.Document
	if docRules.BackgroundColor != nil {
		baseStyle := lipgloss.NewStyle().Background(lipgloss.Color(*docRules.BackgroundColor))
		ctx.table.lipgloss.BaseStyle(baseStyle)
	}

	ctx.table.lipgloss = ctx.table.lipgloss.StyleFunc(func(row, col int) lipgloss.Style {
		st := lipgloss.NewStyle().Inline(false)
		// Default Styles
		st = st.Margin(0, 1)

		// Override with custom styles
		if m := ctx.options.Styles.Table.Margin; m != nil {
			st = st.Padding(0, int(*m))
		}
		align := e.table.Alignments[col]
		if a, ok := ctx.table.aligns[[2]int{row, col}]; ok {
			align = a
		}
		switch align {
		case astext.AlignLeft:
			st = st.Align(lipgloss.Left).PaddingRight(0)
		case astext.AlignCenter:
			st = st.Align(lipgloss.Center)
		case astext.AlignRight:
			st = st.Align(lipgloss.Right).PaddingLeft(0)
		case astext.AlignNone:
			// do nothing
		}

		return st
	})
}

func (e *TableElement) setBorders(ctx RenderContext) {
	rules := ctx.options.Styles.Table
	border := lipgloss.NormalBorder()
	frame, grid, framed := gast.TableBorders(e.table)

	if rules.RowSeparator != nil && rules.ColumnSeparator != nil {
		center := *rules.ColumnSeparator
		if rules.CenterSeparator != nil {
			center = *rules.CenterSeparator
		}
		border = lipgloss.Border{
			Top:    *rules.RowSeparator,
			Bottom: *rules.RowSeparator,
			Left:   *rules.ColumnSeparator,
			Right:  *rules.ColumnSeparator,
			Middle: center,
		}
		if framed {
			// The corners and the other junctions of a framed table.
			border.TopLeft, border.TopRight = center, center
			border.BottomLeft, border.BottomRight = center, center
			border.MiddleLeft, border.MiddleRight = center, center
			border.MiddleTop, border.MiddleBottom = center, center
		}
	}
	ctx.table.lipgloss.Border(border)
	if !framed {
		// Like a Markdown table.
		ctx.table.lipgloss.BorderTop(false)
		ctx.table.lipgloss.BorderLeft(false)
		ctx.table.lipgloss.BorderRight(false)
		ctx.table.lipgloss.BorderBottom(false)
		return
	}
	ends := frame == gast.FrameAll || frame == gast.FrameEnds
	sides := frame == gast.FrameAll || frame == gast.FrameSides
	ctx.table.lipgloss.BorderTop(ends)
	ctx.table.lipgloss.BorderBottom(ends)
	ctx.table.lipgloss.BorderLeft(sides)
	ctx.table.lipgloss.BorderRight(sides)
	ctx.table.lipgloss.BorderColumn(grid == gast.GridAll || grid == gast.GridCols)
	ctx.table.lipgloss.BorderRow(grid == gast.GridAll || grid == gast.GridRows)
}

// Finish finishes rendering a TableElement.
func (e *TableElement) Finish(_ io.Writer, ctx RenderContext) error {
	defer func() {
		ctx.table.lipgloss = nil
		ctx.table.tableImages = nil
		ctx.table.tableLinks = nil
	}()

	rules := ctx.options.Styles.Table

	e.setStyles(ctx)
	e.setBorders(ctx)
	for _, s := range ctx.table.spans {
		ctx.table.lipgloss.Span(s.row, s.col, s.rows, s.cols)
	}

	ow := ctx.blockStack.Current().Block
	if _, err := ow.WriteString(ctx.table.lipgloss.String()); err != nil {
		return fmt.Errorf("glamour: error writing to buffer: %w", err)
	}

	_, _ = renderText(ow, ctx.blockStack.With(rules.StylePrimitive), rules.Suffix)
	_, _ = renderText(ow, ctx.blockStack.Current().Style.StylePrimitive, rules.BlockSuffix)

	e.printTableLinks(ctx)

	ctx.table.lipgloss = nil
	return nil
}

// Finish finishes rendering a TableRowElement.
func (e *TableRowElement) Finish(_ io.Writer, ctx RenderContext) error {
	if ctx.table.lipgloss == nil {
		return nil
	}

	ctx.table.lipgloss.Row(ctx.table.row...)
	ctx.table.row = []string{}
	ctx.table.rows++
	return nil
}

// Finish finishes rendering a TableHeadElement.
func (e *TableHeadElement) Finish(_ io.Writer, ctx RenderContext) error {
	if ctx.table.lipgloss == nil {
		return nil
	}

	ctx.table.lipgloss.Headers(ctx.table.header...)
	ctx.table.header = []string{}
	return nil
}

// Render renders a TableCellElement.
func (e *TableCellElement) Render(_ io.Writer, ctx RenderContext) error {
	var b bytes.Buffer
	style := ctx.options.Styles.Table.StylePrimitive
	for _, child := range e.Children {
		if r, ok := child.(StyleOverriderElementRenderer); ok {
			if err := r.StyleOverrideRender(&b, ctx, style); err != nil {
				return fmt.Errorf("glamour: error rendering with style: %w", err)
			}
		} else {
			var bb bytes.Buffer
			if err := child.Render(&bb, ctx); err != nil {
				return fmt.Errorf("glamour: error rendering: %w", err)
			}
			el := &BaseElement{
				Token: bb.String(),
				Style: style,
			}
			if err := el.Render(&b, ctx); err != nil {
				return err
			}
		}
	}

	cell := resolveHardLineBreaks(b.String())
	if e.Alignment != nil {
		pos := [2]int{ctx.table.rows, len(ctx.table.row)}
		if e.Head {
			pos = [2]int{table.HeaderRow, len(ctx.table.header)}
		}
		if ctx.table.aligns == nil {
			ctx.table.aligns = map[[2]int]astext.Alignment{}
		}
		ctx.table.aligns[pos] = *e.Alignment
	}
	if e.Rows > 1 || e.Cols > 1 {
		span := cellSpan{row: ctx.table.rows, col: len(ctx.table.row), rows: max(e.Rows, 1), cols: max(e.Cols, 1)}
		if e.Head {
			span.row, span.col = table.HeaderRow, len(ctx.table.header)
		}
		ctx.table.spans = append(ctx.table.spans, span)
	}
	if e.Head {
		ctx.table.header = append(ctx.table.header, cell)
	} else {
		ctx.table.row = append(ctx.table.row, cell)
	}

	return nil
}
