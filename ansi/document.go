package ansi

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/yuin/goldmark/ast"

	gast "charm.land/glamour/v2/ast"
)

// newDocumentElement returns the element of the nodes of package
// [charm.land/glamour/v2/ast], or false if node is none of them.
func (tr *ANSIRenderer) newDocumentElement(node ast.Node, source []byte) (Element, bool) {
	ctx := tr.context
	styles := ctx.options.Styles

	switch node.Kind() {
	case gast.KindBlockTitle:
		return Element{
			Renderer: &ParagraphElement{
				First: isFirstBlock(node),
				Style: &styles.BlockTitle,
			},
			Finisher: &ParagraphElement{},
		}, true

	case gast.KindAttribution:
		return Element{
			Renderer: &ParagraphElement{
				First: isFirstBlock(node),
				Style: &styles.Attribution,
			},
			Finisher: &ParagraphElement{},
		}, true

	case gast.KindSidebar, gast.KindExample:
		style := styles.Sidebar
		if node.Kind() == gast.KindExample {
			style = styles.Example
		}
		e := &BlockElement{
			Block:  &bytes.Buffer{},
			Style:  cascadeStyle(ctx.blockStack.Current().Style, style, false),
			Margin: true,
		}
		return Element{
			Entering: "\n",
			Renderer: e,
			Finisher: e,
		}, true

	case gast.KindHighlight:
		return Element{
			Renderer: &InlineElement{
				Children: tr.childRenderers(node, source),
				Style:    styles.Highlight,
			},
		}, true

	case gast.KindSuperscript, gast.KindSubscript:
		style, script := styles.Superscript, superscripts
		if node.Kind() == gast.KindSubscript {
			style, script = styles.Subscript, subscripts
		}
		text := inlineText(node, source)
		if s, ok := toScript(text, script); ok {
			// The text has a Unicode form: it needs no format.
			style.Format = ""
			text = s
		}
		return Element{
			Renderer: &BaseElement{
				Token: text,
				Style: style,
			},
		}, true

	case gast.KindKeyboard:
		return Element{
			Renderer: &KeyboardElement{
				Keys: node.(*gast.Keyboard).Keys,
			},
		}, true
	}

	return Element{}, false
}

// isFirstBlock reports whether node is the first block of its parent, or
// follows its title: neither is separated from what precedes it.
func isFirstBlock(node ast.Node) bool {
	prev := node.PreviousSibling()
	return prev == nil || prev.Kind() == gast.KindBlockTitle
}

// childRenderers returns the renderers of the children of node.
func (tr *ANSIRenderer) childRenderers(node ast.Node, source []byte) []ElementRenderer {
	var children []ElementRenderer
	for n := node.FirstChild(); n != nil; n = n.NextSibling() {
		children = append(children, tr.NewElement(n, source).Renderer)
	}
	return children
}

// inlineText returns the text of the inline node and of its descendants.
func inlineText(node ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Text:
			b.Write(n.Segment.Value(source))
		case *ast.String:
			b.Write(n.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// An InlineElement renders inline children with a style, like an
// [EmphasisElement].
type InlineElement struct {
	Children []ElementRenderer
	Style    StylePrimitive
}

// Render renders an InlineElement.
func (e *InlineElement) Render(w io.Writer, ctx RenderContext) error {
	return e.doRender(w, ctx, e.Style)
}

// StyleOverrideRender renders an InlineElement with a given style.
func (e *InlineElement) StyleOverrideRender(w io.Writer, ctx RenderContext, style StylePrimitive) error {
	return e.doRender(w, ctx, cascadeStylePrimitives(e.Style, style))
}

func (e *InlineElement) doRender(w io.Writer, ctx RenderContext, style StylePrimitive) error {
	for _, child := range e.Children {
		if r, ok := child.(StyleOverriderElementRenderer); ok {
			if err := r.StyleOverrideRender(w, ctx, style); err != nil {
				return fmt.Errorf("glamour: error rendering with style: %w", err)
			}
			continue
		}
		// A child that takes no style, such as a code span, keeps its own.
		if err := child.Render(w, ctx); err != nil {
			return fmt.Errorf("glamour: error rendering: %w", err)
		}
	}
	return nil
}

// A KeyboardElement renders keys to press together, each in the kbd style,
// joined with "+".
type KeyboardElement struct {
	Keys []string
}

// Render renders a KeyboardElement.
func (e *KeyboardElement) Render(w io.Writer, ctx RenderContext) error {
	for i, key := range e.Keys {
		if i > 0 {
			if _, err := renderText(w, ctx.blockStack.Current().Style.StylePrimitive, "+"); err != nil {
				return err
			}
		}
		el := &BaseElement{Token: key, Style: ctx.options.Styles.Keyboard}
		if err := el.Render(w, ctx); err != nil {
			return err
		}
	}
	return nil
}

var (
	superscripts = map[rune]rune{
		'0': '⁰', '1': '¹', '2': '²', '3': '³', '4': '⁴', '5': '⁵', '6': '⁶',
		'7': '⁷', '8': '⁸', '9': '⁹', '+': '⁺', '-': '⁻', '=': '⁼', '(': '⁽',
		')': '⁾', 'a': 'ᵃ', 'b': 'ᵇ', 'c': 'ᶜ', 'd': 'ᵈ', 'e': 'ᵉ', 'f': 'ᶠ',
		'g': 'ᵍ', 'h': 'ʰ', 'i': 'ⁱ', 'j': 'ʲ', 'k': 'ᵏ', 'l': 'ˡ', 'm': 'ᵐ',
		'n': 'ⁿ', 'o': 'ᵒ', 'p': 'ᵖ', 'r': 'ʳ', 's': 'ˢ', 't': 'ᵗ', 'u': 'ᵘ',
		'v': 'ᵛ', 'w': 'ʷ', 'x': 'ˣ', 'y': 'ʸ', 'z': 'ᶻ',
	}
	subscripts = map[rune]rune{
		'0': '₀', '1': '₁', '2': '₂', '3': '₃', '4': '₄', '5': '₅', '6': '₆',
		'7': '₇', '8': '₈', '9': '₉', '+': '₊', '-': '₋', '=': '₌', '(': '₍',
		')': '₎', 'a': 'ₐ', 'e': 'ₑ', 'h': 'ₕ', 'i': 'ᵢ', 'j': 'ⱼ', 'k': 'ₖ',
		'l': 'ₗ', 'm': 'ₘ', 'n': 'ₙ', 'o': 'ₒ', 'p': 'ₚ', 'r': 'ᵣ', 's': 'ₛ',
		't': 'ₜ', 'u': 'ᵤ', 'v': 'ᵥ', 'x': 'ₓ',
	}
)

// toScript returns s written with the characters of script, or false if one
// of its characters has none.
func toScript(s string, script map[rune]rune) (string, bool) {
	if s == "" {
		return "", false
	}
	var b strings.Builder
	for _, r := range s {
		c, ok := script[r]
		if !ok {
			return "", false
		}
		b.WriteRune(c)
	}
	return b.String(), true
}
