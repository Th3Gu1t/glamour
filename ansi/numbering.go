package ansi

import (
	"fmt"
	"strconv"
	"strings"

	gast "charm.land/glamour/v2/ast"
)

// number returns the number n of a list item, written as numbering says.
func number(n uint, numbering gast.Numbering) string {
	switch numbering {
	case gast.NumberingDecimalLeadingZero:
		return fmt.Sprintf("%02d", n)
	case gast.NumberingLowerAlpha:
		return alphabetic(n, "abcdefghijklmnopqrstuvwxyz")
	case gast.NumberingUpperAlpha:
		return alphabetic(n, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	case gast.NumberingLowerGreek:
		return alphabetic(n, "αβγδεζηθικλμνξοπρστυφχψω")
	case gast.NumberingLowerRoman:
		return strings.ToLower(roman(n))
	case gast.NumberingUpperRoman:
		return roman(n)
	case gast.NumberingDecimal:
	}
	return strconv.FormatUint(uint64(n), 10)
}

// alphabetic writes n with the letters of an alphabet, as spreadsheets name
// their columns: a, b, …, z, aa, ab and so on.
func alphabetic(n uint, alphabet string) string {
	letters := []rune(alphabet)
	if n == 0 {
		return "0"
	}
	var s []rune
	base := uint(len(letters))
	for n > 0 {
		n--
		s = append([]rune{letters[n%base]}, s...)
		n /= base
	}
	return string(s)
}

// roman writes n in roman numerals, or in digits if it has none.
func roman(n uint) string {
	if n == 0 || n >= 4000 {
		return strconv.FormatUint(uint64(n), 10)
	}
	numerals := []struct {
		value  uint
		symbol string
	}{
		{1000, "M"},
		{900, "CM"},
		{500, "D"},
		{400, "CD"},
		{100, "C"},
		{90, "XC"},
		{50, "L"},
		{40, "XL"},
		{10, "X"},
		{9, "IX"},
		{5, "V"},
		{4, "IV"},
		{1, "I"},
	}
	var b strings.Builder
	for _, r := range numerals {
		for n >= r.value {
			b.WriteString(r.symbol)
			n -= r.value
		}
	}
	return b.String()
}
