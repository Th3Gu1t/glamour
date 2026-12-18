package ansi

import "testing"

func TestToScript(t *testing.T) {
	tests := []struct {
		in, sup, sub string
	}{
		{"2", "²", "₂"},
		{"n+1", "ⁿ⁺¹", "ₙ₊₁"},
		{"th", "ᵗʰ", "ₜₕ"},
		{"ABC", "", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		sup, ok := toScript(tt.in, superscripts)
		if sup != tt.sup || ok != (tt.sup != "") {
			t.Errorf("superscript of %q: expected %q, got %q (%v)", tt.in, tt.sup, sup, ok)
		}
		sub, ok := toScript(tt.in, subscripts)
		if sub != tt.sub || ok != (tt.sub != "") {
			t.Errorf("subscript of %q: expected %q, got %q (%v)", tt.in, tt.sub, sub, ok)
		}
	}
}
