// Package protocol defines the Relay v1 control messages and signed transcripts.
package protocol

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"strconv"
	"strings"
)

const (
	PathHost   = "/relay/host"
	PathClient = "/relay/client"
	PathData   = "/relay/data"
)

func ValidDomain(s string) bool {
	if len(s) > 253 {
		return false
	}
	for _, label := range strings.Split(s, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

func Encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
func Decode(s string, n int) []byte {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(b) != n || Encode(b) != s {
		return nil
	}
	return b
}

func Random(n int) string  { b := make([]byte, n); rand.Read(b); return Encode(b) }
func ID(pub []byte) string { sum := sha256.Sum256(pub); return hex.EncodeToString(sum[:16]) }
func transcript(typ, domain, path string, args ...string) []byte {
	var b []byte
	for _, s := range append([]string{"conduit-relay-v1", typ, domain, path}, args...) {
		b = binary.BigEndian.AppendUint32(b, uint32(len(s)))
		b = append(b, s...)
	}
	return b
}

func Route(domain, host, device string) string {
	sum := sha256.Sum256(transcript("route", domain, PathClient, host, device))
	return hex.EncodeToString(sum[:])
}

type Device struct {
	DeviceID string `json:"device_id"`
	Pub      string `json:"ed25519_pub"`
	RouteID  string `json:"route_id"`
}

func NewDevice(domain, host string, pub ed25519.PublicKey) Device {
	id := ID(pub)
	return Device{id, Encode(pub), Route(domain, host, id)}
}

func ValidDevices(domain, host string, list []Device) bool {
	if list == nil || len(list) > MaxDevicesPerHost {
		return false
	}
	prev := ""
	for _, d := range list {
		key := Decode(d.Pub, 32)
		if key == nil || d.DeviceID <= prev || NewDevice(domain, host, key) != d {
			return false
		}
		prev = d.DeviceID
	}
	return true
}

func decimal(n int64) string { return strconv.FormatInt(n, 10) }

// Transcript uses challenge for host/client authentication and open_data for
// data authentication. Updates bind directly to the control generation.
func (m Frame) Transcript(domain, host string, c Frame) []byte {
	rev := decimal(m.Rev)
	t, e := decimal(c.TS), decimal(c.Exp)
	var args []string
	switch m.Type {
	case "client_auth":
		return transcript(m.Type, domain, PathClient, host, m.RouteID, m.DeviceID, c.Nonce, t, e)
	case "data_auth":
		return transcript(m.Type, domain, PathData, host, m.Generation, decimal(c.Rev), m.ConnID, c.RouteID, c.DeviceID, c.Nonce, t, e)
	case "kick_device":
		return transcript(m.Type, domain, PathHost, host, m.Generation, rev, m.DeviceID)
	case "host_auth":
		args = []string{host, c.Nonce, t, e, rev}
	case "sync_devices":
		args = []string{host, m.Generation, rev}
	default:
		return nil
	}
	args = append(args, strconv.Itoa(len(m.Devices)))
	for _, d := range m.Devices {
		args = append(args, d.DeviceID, d.Pub, d.RouteID)
	}
	return transcript(m.Type, domain, PathHost, args...)
}

func (m *Frame) Sign(key ed25519.PrivateKey, domain, host string, c Frame) {
	m.Signature = Encode(ed25519.Sign(key, m.Transcript(domain, host, c)))
}

func (m Frame) Verify(key ed25519.PublicKey, domain, host string, c Frame) bool {
	b := m.Transcript(domain, host, c)
	return b != nil && len(key) == 32 && ed25519.Verify(key, b, Decode(m.Signature, 64))
}
