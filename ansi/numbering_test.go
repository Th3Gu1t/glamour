package ansi

import (
	"testing"

	gast "charm.land/glamour/v2/ast"
)

func TestNumber(t *testing.T) {
	tests := []struct {
		n         uint
		numbering gast.Numbering
		want      string
	}{
		{3, gast.NumberingDecimal, "3"},
		{3, "", "3"},
		{3, gast.NumberingDecimalLeadingZero, "03"},
		{12, gast.NumberingDecimalLeadingZero, "12"},
		{1, gast.NumberingLowerAlpha, "a"},
		{26, gast.NumberingLowerAlpha, "z"},
		{27, gast.NumberingLowerAlpha, "aa"},
		{28, gast.NumberingUpperAlpha, "AB"},
		{4, gast.NumberingLowerRoman, "iv"},
		{1994, gast.NumberingUpperRoman, "MCMXCIV"},
		{4000, gast.NumberingUpperRoman, "4000"},
		{3, gast.NumberingLowerGreek, "γ"},
	}
	for _, tt := range tests {
		if got := number(tt.n, tt.numbering); got != tt.want {
			t.Errorf("number(%d, %q) = %q, want %q", tt.n, tt.numbering, got, tt.want)
		}
	}
}
