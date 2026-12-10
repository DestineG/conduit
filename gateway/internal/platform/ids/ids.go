package ids

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
)

// NewUUID returns a random UUID v4 string.
func NewUUID() string {
	return uuid.NewString()
}

// NewPrefixed returns "<prefix>_<short_random_hex>".
func NewPrefixed(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b[:]))
}

// NewEpoch returns a new opaque host epoch identifier.
func NewEpoch() string {
	return NewPrefixed("ep")
}

// DeriveKeyID computes lowercase_hex(SHA256(pub)[0:16]) (32 ASCII chars),
// matching Conduit's wire.v1 host_id and device_id derivation.
func DeriveKeyID(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:16])
}

// HashString returns lowercase_hex(SHA256(s)[0:12]) for deterministic IDs.
func HashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:12])
}

// RandomBytes returns n cryptographically random bytes.
func RandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}
