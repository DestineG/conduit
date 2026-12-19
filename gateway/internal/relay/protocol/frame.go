package protocol

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type Frame struct {
	V          int      `json:"v"`
	Type       string   `json:"type"`
	Nonce      string   `json:"nonce,omitempty"`
	TS         int64    `json:"ts_ms,omitempty"`
	Exp        int64    `json:"exp_ms,omitempty"`
	Domain     string   `json:"domain,omitempty"`
	Path       string   `json:"path,omitempty"`
	HostID     string   `json:"host_id,omitempty"`
	Rev        int64    `json:"rev,omitempty"`
	Devices    []Device `json:"allowed_devices,omitzero"`
	Signature  string   `json:"signature,omitempty"`
	Generation string   `json:"generation,omitempty"`
	DeviceID   string   `json:"device_id,omitempty"`
	RouteID    string   `json:"route_id,omitempty"`
	ConnID     string   `json:"conn_id,omitempty"`
	Code       string   `json:"code,omitempty"`
}

var fields = map[string]string{
	"challenge":    "nonce ts_ms exp_ms domain path",
	"host_auth":    "host_id rev allowed_devices signature",
	"host_auth_ok": "generation rev",
	"client_auth":  "route_id device_id signature",
	"open_data":    "generation rev conn_id route_id device_id nonce ts_ms exp_ms",
	"data_auth":    "host_id generation conn_id signature",
	"sync_devices": "generation rev allowed_devices signature",
	"kick_device":  "generation rev device_id signature",
	"devices_ack":  "generation rev",
	"ready":        "conn_id",
	"error":        "code",
}

var ErrInvalid = errors.New("invalid relay frame")

// Inspect exact (case-sensitive) names before encoding/json can merge keys.
func object(raw []byte, names string) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	required := map[string]bool{}
	for _, k := range strings.Fields(names) {
		required[k] = true
	}
	for d.More() {
		k, err := d.Token()
		if err != nil || !required[k.(string)] {
			return false
		}
		delete(required, k.(string))
		var val json.RawMessage
		if d.Decode(&val) != nil || string(val) == "null" {
			return false
		}
		if k == "allowed_devices" {
			var entries []json.RawMessage
			if json.Unmarshal(val, &entries) != nil || len(entries) > MaxDevicesPerHost {
				return false
			}
			for _, entry := range entries {
				if !object(entry, "device_id ed25519_pub route_id") {
					return false
				}
			}
		}
	}
	return len(required) == 0
}

func validHex(s string, n int) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == n && s == strings.ToLower(s)
}

func positive(n int64) bool { return n > 0 && n < 1<<53 }
func (m Frame) valid(k string) bool {
	switch k {
	case "domain":
		return ValidDomain(m.Domain)
	case "path":
		return m.Path == PathHost || m.Path == PathClient
	case "nonce":
		return Decode(m.Nonce, 32) != nil
	case "generation":
		return Decode(m.Generation, 32) != nil
	case "conn_id":
		return Decode(m.ConnID, 16) != nil
	case "signature":
		return Decode(m.Signature, 64) != nil
	case "ts_ms", "exp_ms":
		return positive(m.TS) && positive(m.Exp) && m.Exp > m.TS
	case "rev":
		return positive(m.Rev) && (m.Type != "host_auth" || m.Rev == 1)
	case "host_id":
		return validHex(m.HostID, 32)
	case "device_id":
		return validHex(m.DeviceID, 32)
	case "route_id":
		return validHex(m.RouteID, 64)
	case "code":
		return m.Code == "denied" || m.Code == "protocol" || m.Code == "busy" || m.Code == "timeout"
	case "allowed_devices":
		prev := ""
		for _, d := range m.Devices {
			pub := Decode(d.Pub, 32)
			if pub == nil || d.DeviceID != ID(pub) || d.DeviceID <= prev || !validHex(d.RouteID, 64) {
				return false
			}
			prev = d.DeviceID
		}
		return m.Devices != nil
	}
	return false
}

func Parse(raw []byte) (Frame, error) {
	var m Frame
	if len(raw) > MaxControlBytes || json.Unmarshal(raw, &m) != nil || m.V != 1 {
		return Frame{}, ErrInvalid
	}
	schema, ok := fields[m.Type]
	if !ok || !object(raw, "v type "+schema) {
		return Frame{}, ErrInvalid
	}
	for _, k := range strings.Fields(schema) {
		if !m.valid(k) {
			return Frame{}, ErrInvalid
		}
	}
	return m, nil
}

func Read(c *websocket.Conn) (Frame, error) {
	kind, b, err := c.ReadMessage()
	if err != nil {
		return Frame{}, err
	}
	if kind != websocket.TextMessage {
		return Frame{}, ErrInvalid
	}
	return Parse(b)
}

func Write(c *websocket.Conn, m Frame) error {
	c.SetWriteDeadline(time.Now().Add(DefaultWriteTimeout))
	return c.WriteJSON(m)
}

func Liveness(c *websocket.Conn) {
	refresh := func(string) error { return c.SetReadDeadline(time.Now().Add(DefaultPongTimeout)) }
	_ = refresh("")
	c.SetPongHandler(refresh)
}

func Ping(c *websocket.Conn) error {
	return c.WriteControl(websocket.PingMessage, nil, time.Now().Add(DefaultWriteTimeout))
}
