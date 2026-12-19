package model

import (
	"strings"
	"testing"
)

func TestTruncateUTF8(t *testing.T) {
	cjk := strings.Repeat("中", 682) // 2046 bytes
	for _, tc := range []struct {
		name, input string
		limit       int
		want        string
		truncated   bool
	}{
		{"empty", "", 0, "", false},
		{"negative", "abc", -1, "", true},
		{"zero", "中", 0, "", true},
		{"fits", "abc", 4, "abc", false},
		{"exact", "abc", 3, "abc", false},
		{"ascii", "abc", 2, "ab", true},
		{"cjk exact", cjk + "字", 2046, cjk, true},
		{"cjk partial", cjk + "字", 2048, cjk, true},
		{"emoji partial", "a😀b", 4, "a", true},
		{"emoji exact", "a😀b", 5, "a😀", true},
		{"first rune too large", "😀", 1, "", true},
		{"invalid suffix", "中\xff\xe2\x82", 5, "中", true},
		{"stray continuation", "😀\x80x", 5, "😀", true},
		{"invalid fits", "a\xff", 2, "a\xff", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, truncated := TruncateUTF8(tc.input, tc.limit)
			if got != tc.want || truncated != tc.truncated {
				t.Fatalf("got (%q, %t), want (%q, %t)", got, truncated, tc.want, tc.truncated)
			}
		})
	}
}
