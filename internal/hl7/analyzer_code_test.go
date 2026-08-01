package hl7

import "testing"

func TestAnalyzerCode(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Glu-G", "Glu-G"},
		{"6690-2^WBC^LN", "WBC"},
		{"10002^PCT^99MRC", "PCT"},
		{"751-8^NEU#^LN", "NEU#"},
		{"17100-1^Neu#\\T\\^99MRC", "Neu#&"},
		{"30341-2^ESR^LN", "ESR"},
		{"17116^ESR-Corr.^99MRC", "ESR-Corr."},
		{"  718-7^HGB^LN  ", "HGB"},
		{"", ""},
	}
	for _, c := range cases {
		if got := AnalyzerCode(c.in); got != c.want {
			t.Errorf("AnalyzerCode(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
