package transport

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const (
	DefaultWSPort    = 18420
	crockfordCharset = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
)

var (
	ErrUnsupportedShortCodeIP = errors.New("IPv4 address is not in a supported private/CGNAT range")
	ErrInvalidShortCode       = errors.New("invalid Conduit short code format")
	ErrShortCodeChecksum      = errors.New("short code checksum mismatch")
)

// FormatShortFingerprint returns an 8-character uppercase grouped fingerprint (e.g. "A1B2-C3D4").
func FormatShortFingerprint(pub []byte) string {
	fp := strings.ToUpper(ComputeFingerprint(pub))
	if len(fp) < 8 {
		return fp
	}
	return fp[:4] + "-" + fp[4:8]
}

// ComputeShortCodeCRC4 computes the 4-bit CRC (poly=0x03, MSB-first, 4 trailing zero bits)
// over the high 46 bits of a 50-bit Conduit short code payload.
func ComputeShortCodeCRC4(payload46 uint64) uint64 {
	var crc uint64
	for i := 45; i >= 0; i-- {
		bit := (payload46 >> uint(i)) & 1
		crc = (crc << 1) | bit
		if (crc & 0x10) != 0 {
			crc ^= 0x13
		}
	}
	for i := 0; i < 4; i++ {
		crc <<= 1
		if (crc & 0x10) != 0 {
			crc ^= 0x13
		}
	}
	return crc & 0x0F
}

// EncodeShortCode encodes a private/CGNAT IPv4 address, port, and 6-digit PIN into a
// 10-character Crockford Base32 short code ("XXXXX-XXXXX", or "XXXXX-XXXXX:port" if port != 18420).
func EncodeShortCode(ipStr string, port int, pinStr string) (string, error) {
	ip := net.ParseIP(strings.TrimSpace(ipStr)).To4()
	if ip == nil {
		return "", ErrUnsupportedShortCodeIP
	}

	var prefix uint64
	var hostBits uint64
	switch {
	case ip[0] == 192 && ip[1] == 168:
		prefix = 0
		hostBits = (uint64(ip[2]) << 8) | uint64(ip[3])
	case ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31:
		prefix = 1
		hostBits = (uint64(ip[1]-16) << 16) | (uint64(ip[2]) << 8) | uint64(ip[3])
	case ip[0] == 10:
		prefix = 2
		hostBits = (uint64(ip[1]) << 16) | (uint64(ip[2]) << 8) | uint64(ip[3])
	case ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127:
		prefix = 3
		hostBits = (uint64(ip[1]-64) << 16) | (uint64(ip[2]) << 8) | uint64(ip[3])
	default:
		return "", ErrUnsupportedShortCodeIP
	}

	cleanPIN := strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(pinStr))
	if len(cleanPIN) != 6 {
		return "", fmt.Errorf("PIN must be 6 digits")
	}
	pinVal, err := strconv.ParseUint(cleanPIN, 10, 64)
	if err != nil || pinVal > 999999 {
		return "", fmt.Errorf("invalid PIN %q", pinStr)
	}

	payload46 := (prefix << 44) | ((hostBits & 0xFFFFFF) << 20) | (pinVal & 0xFFFFF)
	crc4 := ComputeShortCodeCRC4(payload46)
	val50 := (payload46 << 4) | crc4

	var buf [10]byte
	for i := 0; i < 10; i++ {
		shift := uint((9 - i) * 5)
		buf[i] = crockfordCharset[(val50>>shift)&0x1F]
	}
	formatted := string(buf[:5]) + "-" + string(buf[5:])
	if port > 0 && port != DefaultWSPort {
		formatted += fmt.Sprintf(":%d", port)
	}
	return formatted, nil
}

// DecodeShortCode decodes a 10-character Crockford Base32 short code (with optional ":port")
// back into IPv4 string, port, and 6-digit zero-padded PIN.
func DecodeShortCode(raw string) (ipStr string, port int, pinStr string, err error) {
	s := strings.TrimSpace(raw)
	port = DefaultWSPort
	if idx := strings.LastIndexByte(s, ':'); idx >= 0 {
		pStr := strings.TrimSpace(s[idx+1:])
		s = s[:idx]
		p, pErr := strconv.Atoi(pStr)
		if pErr != nil || p <= 0 || p > 65535 {
			return "", 0, "", ErrInvalidShortCode
		}
		port = p
	}

	// Normalize Crockford Base32: uppercase, strip '-' and spaces, O->0, I/L->1.
	var norm strings.Builder
	norm.Grow(10)
	for _, r := range strings.ToUpper(s) {
		switch r {
		case '-', ' ', '\t', '\r', '\n':
			continue
		case 'O':
			norm.WriteByte('0')
		case 'I', 'L':
			norm.WriteByte('1')
		default:
			norm.WriteRune(r)
		}
	}
	clean := norm.String()
	if len(clean) != 10 {
		return "", 0, "", ErrInvalidShortCode
	}

	var val50 uint64
	for i := 0; i < 10; i++ {
		idx := strings.IndexByte(crockfordCharset, clean[i])
		if idx < 0 {
			return "", 0, "", ErrInvalidShortCode
		}
		val50 = (val50 << 5) | uint64(idx)
	}

	payload46 := val50 >> 4
	gotCRC := val50 & 0x0F
	if ComputeShortCodeCRC4(payload46) != gotCRC {
		return "", 0, "", ErrShortCodeChecksum
	}

	prefix := (payload46 >> 44) & 0x03
	hostBits := (payload46 >> 20) & 0xFFFFFF
	pinVal := payload46 & 0xFFFFF
	if pinVal > 999999 {
		return "", 0, "", ErrInvalidShortCode
	}

	var ip net.IP
	switch prefix {
	case 0:
		ip = net.IPv4(192, 168, byte((hostBits>>8)&0xFF), byte(hostBits&0xFF))
	case 1:
		ip = net.IPv4(172, byte(16+((hostBits>>16)&0x0F)), byte((hostBits>>8)&0xFF), byte(hostBits&0xFF))
	case 2:
		ip = net.IPv4(10, byte((hostBits>>16)&0xFF), byte((hostBits>>8)&0xFF), byte(hostBits&0xFF))
	case 3:
		ip = net.IPv4(100, byte(64+((hostBits>>16)&0x3F)), byte((hostBits>>8)&0xFF), byte(hostBits&0xFF))
	}
	return ip.String(), port, fmt.Sprintf("%06d", pinVal), nil
}

// IsAllowedPrivateOrLoopbackIP returns true if ip is loopback, RFC1918 private, or CGNAT 100.64.0.0/10.
func IsAllowedPrivateOrLoopbackIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	switch {
	case v4[0] == 10:
		return true
	case v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31:
		return true
	case v4[0] == 192 && v4[1] == 168:
		return true
	case v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127:
		return true
	default:
		return false
	}
}
