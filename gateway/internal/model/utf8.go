package model

import "unicode/utf8"

// TruncateUTF8 limits s to maxBytes without splitting a rune. It reports
// whether bytes were removed. Strings that already fit are returned unchanged.
func TruncateUTF8(s string, maxBytes int) (string, bool) {
	if maxBytes <= 0 {
		return "", len(s) > 0
	}
	if len(s) <= maxBytes {
		return s, false
	}

	// Check only the last rune. Drop one byte at a time on a malformed
	// suffix so a stray continuation byte cannot cost a complete rune.
	end := maxBytes
	for end > 0 {
		start := end - 1
		for start > 0 && end-start < utf8.UTFMax && !utf8.RuneStart(s[start]) {
			start--
		}
		if utf8.ValidString(s[start:end]) {
			break
		}
		end--
	}
	return s[:end], true
}
