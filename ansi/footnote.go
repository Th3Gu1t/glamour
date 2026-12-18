package ansi

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"
	astext "github.com/yuin/goldmark/extension/ast"
)

// footnoteFormat is the format of a footnote's number, used where the style
// gives none.
const footnoteFormat = "[{{.text}}]"

// footnoteStyle returns style, falling back to footnoteFormat for the
// footnote number when the style leaves it bare.
func footnoteStyle(style StylePrimitive) StylePrimitive {
	if style.Format == "" && style.Prefix == "" && style.Suffix == "" {
		style.Format = footnoteFormat
	}
	return style
}

// newFootnoteLinkElement returns the element of a reference to a footnote,
// its number.
func newFootnoteLinkElement(ctx RenderContext, n *astext.FootnoteLink) Element {
	return Element{
		Renderer: &BaseElement{
			Token: strconv.Itoa(n.Index),
			Style: footnoteStyle(ctx.options.Styles.FootnoteLink),
		},
	}
}

// A FootnoteElement renders a footnote in the list at the end of the
// document: its number, followed by its text, whose following lines are
// indented to start below the text's first character.
type FootnoteElement struct {
	Index int
}

func newFootnoteElement(n *astext.Footnote) Element {
	e := &FootnoteElement{Index: n.Index}
	exiting := ""
	if n.NextSibling() != nil {
		exiting = "\n"
	}
	return Element{
		Exiting:  exiting,
		Renderer: e,
		Finisher: e,
	}
}

// Render renders a FootnoteElement.
func (e *FootnoteElement) Render(_ io.Writer, ctx RenderContext) error {
	bs := ctx.blockStack
	bs.Push(BlockElement{
		Block: &bytes.Buffer{},
		Style: bs.Current().Style,
	})
	return nil
}

// Finish finishes rendering a FootnoteElement.
func (e *FootnoteElement) Finish(w io.Writer, ctx RenderContext) error {
	bs := ctx.blockStack
	defer bs.Pop()

	var number bytes.Buffer
	el := &BaseElement{
		Token: strconv.Itoa(e.Index),
		Style: footnoteStyle(ctx.options.Styles.Footnote),
	}
	if err := el.Render(&number, ctx); err != nil {
		return err
	}
	_, _ = renderText(&number, bs.Current().Style.StylePrimitive, " ")
	indent := xansi.StringWidth(number.String())

	text := strings.TrimSpace(bs.Current().Block.String())
	if !ctx.options.PreserveNewLines {
		text = strings.ReplaceAll(text, "\n", " ")
	}
	text = resolveHardLineBreaks(text)
	text = lipgloss.Wrap(text, max(int(bs.Width(ctx))-indent, 1), "")

	pad := styleText(bs.Current().Style.StylePrimitive, strings.Repeat(" ", indent))
	text = strings.ReplaceAll(text, "\n", "\n"+pad)

	mw := NewMarginWriter(ctx, w, bs.Current().Style)
	if _, err := io.WriteString(mw, number.String()+text); err != nil {
		return fmt.Errorf("glamour: error writing to writer: %w", err)
	}
	if err := mw.Close(); err != nil {
		return fmt.Errorf("glamour: error closing margin writer: %w", err)
	}
	return nil
}
