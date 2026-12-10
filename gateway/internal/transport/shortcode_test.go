package transport

import (
	"errors"
	"net"
	"strings"
	"testing"
)

func TestShortCodeRoundTripAllPrivateRangesAndVector(t *testing.T) {
	cases := []struct {
		ip   string
		port int
		pin  string
	}{
		{"172.27.0.80", 18420, "482915"},
		{"192.168.1.42", 18420, "000123"},
		{"10.255.0.1", 18429, "999999"},
		{"100.64.12.34", 18420, "123456"},
		{"100.127.255.254", 19000, "042007"},
	}

	for _, tc := range cases {
		code, err := EncodeShortCode(tc.ip, tc.port, tc.pin)
		if err != nil {
			t.Fatalf("EncodeShortCode(%s, %d, %s): %v", tc.ip, tc.port, tc.pin, err)
		}
		if tc.ip == "172.27.0.80" && tc.port == 18420 && tc.pin == "482915" {
			t.Logf("SHORTCODE_VECTOR (172.27.0.80, 18420, 482915) => %s", code)
		}

		// Verify Crockford normalization (lowercase, spaces, O->0, I/L->1) on the code portion.
		codePart, portPart, hasPort := strings.Cut(code, ":")
		noisy := strings.ToLower(strings.ReplaceAll(codePart, "-", " "))
		noisy = strings.ReplaceAll(noisy, "0", "o")
		noisy = strings.ReplaceAll(noisy, "1", "l")
		if hasPort {
			noisy += ":" + portPart
		}

		gotIP, gotPort, gotPIN, err := DecodeShortCode(noisy)
		if err != nil {
			t.Fatalf("DecodeShortCode(%q from %q): %v", noisy, code, err)
		}
		if gotIP != tc.ip || gotPort != tc.port || gotPIN != tc.pin {
			t.Fatalf("roundtrip mismatch: got (%s, %d, %s), want (%s, %d, %s)",
				gotIP, gotPort, gotPIN, tc.ip, tc.port, tc.pin)
		}
	}

	// Public IP must be rejected.
	if _, err := EncodeShortCode("8.8.8.8", 18420, "123456"); !errors.Is(err, ErrUnsupportedShortCodeIP) {
		t.Fatalf("expected ErrUnsupportedShortCodeIP for 8.8.8.8, got %v", err)
	}
}

func TestShortCodeCRCDetectsSingleCharTypo(t *testing.T) {
	code, err := EncodeShortCode("172.27.0.80", 18420, "482915")
	if err != nil {
		t.Fatal(err)
	}
	// Flip first character to another valid Crockford symbol.
	flipped := "0" + code[1:]
	if code[0] == '0' {
		flipped = "1" + code[1:]
	}
	if _, _, _, err := DecodeShortCode(flipped); !errors.Is(err, ErrShortCodeChecksum) {
		t.Fatalf("expected ErrShortCodeChecksum for typo %q (orig %q), got %v", flipped, code, err)
	}
}

func TestIsAllowedPrivateOrLoopbackIP(t *testing.T) {
	allow := []string{"127.0.0.1", "::1", "10.0.0.5", "172.27.95.19", "192.168.1.5", "100.64.0.1", "100.100.1.2"}
	for _, s := range allow {
		if !IsAllowedPrivateOrLoopbackIP(net.ParseIP(s)) {
			t.Fatalf("expected %s to be allowed", s)
		}
	}
	deny := []string{"8.8.8.8", "1.1.1.1", "172.32.0.1", "100.63.255.255", "100.128.0.1"}
	for _, s := range deny {
		if IsAllowedPrivateOrLoopbackIP(net.ParseIP(s)) {
			t.Fatalf("expected %s to be denied", s)
		}
	}
}
