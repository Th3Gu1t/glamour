package ansi

import "strings"

// hardLineBreak marks a hard line break (two trailing spaces or a backslash
// at the end of a line) in the text of a block while it is being rendered.
//
// Soft line breaks are written as newlines, which paragraphs turn into spaces
// when they reflow their text. A hard line break must survive that, so it is
// written as this marker instead, and turned into a newline once the block's
// text has been reflowed. It is the Unicode line separator, which stands for
// the same thing.
const hardLineBreak = " "

// resolveHardLineBreaks turns the hard line break markers of s into newlines.
func resolveHardLineBreaks(s string) string {
	if !strings.Contains(s, hardLineBreak) {
		return s
	}
	return strings.ReplaceAll(s, hardLineBreak, "\n")
}
