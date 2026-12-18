package ansi

import "testing"

func TestFootnoteStyle(t *testing.T) {
	tests := []struct {
		name   string
		style  StylePrimitive
		format string
	}{
		{"bare", StylePrimitive{}, footnoteFormat},
		{"format", StylePrimitive{Format: "^{{.text}}"}, "^{{.text}}"},
		{"prefix", StylePrimitive{Prefix: "^"}, ""},
		{"suffix", StylePrimitive{Suffix: ")"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := footnoteStyle(tt.style).Format; got != tt.format {
				t.Errorf("expected format %q, got %q", tt.format, got)
			}
		})
	}
}
