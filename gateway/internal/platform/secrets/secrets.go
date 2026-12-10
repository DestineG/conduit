package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
)

const encPrefix = "enc:v1:"

// Box encrypts and decrypts sensitive account secrets (such as API keys) using a
// local 256-bit master key stored at ~/.conduit/master.key (0600) with AES-256-GCM.
// Plaintext secrets are NEVER written to SQLite.
type Box struct {
	mu      sync.Mutex
	keyPath string
	aead    cipher.AEAD
}

// NewBox creates a secret box backed by masterKeyPath (defaults to ~/.conduit/master.key).
func NewBox(masterKeyPath string) *Box {
	if strings.TrimSpace(masterKeyPath) == "" {
		masterKeyPath = filepath.Join(fsx.DefaultConduitDir(), "master.key")
	}
	return &Box{keyPath: masterKeyPath}
}

// NewEphemeralBox creates an in-memory secret box for unit tests.
func NewEphemeralBox() (*Box, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

func (b *Box) ensureAEAD() (cipher.AEAD, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.aead != nil {
		return b.aead, nil
	}
	key, err := b.loadOrCreateKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	b.aead = aead
	return b.aead, nil
}

func (b *Box) loadOrCreateKey() ([]byte, error) {
	raw, err := os.ReadFile(b.keyPath)
	if err == nil {
		decoded, decErr := hex.DecodeString(strings.TrimSpace(string(raw)))
		if decErr == nil && len(decoded) == 32 {
			return decoded, nil
		}
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("secrets generate key: %w", err)
	}
	if err := fsx.WriteFileAtomic(b.keyPath, []byte(hex.EncodeToString(key)+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("secrets persist key: %w", err)
	}
	return key, nil
}

// Seal encrypts plaintext and returns an opaque "enc:v1:<base64>" string safe for SQLite storage.
func (b *Box) Seal(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	aead, err := b.ensureAEAD()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := aead.Seal(nonce, nonce, []byte(plaintext), []byte("conduit-secret-v1"))
	return encPrefix + base64.StdEncoding.EncodeToString(ct), nil
}

// Open decrypts a string previously produced by Seal.
func (b *Box) Open(secretRef string) (string, error) {
	if secretRef == "" {
		return "", nil
	}
	if !strings.HasPrefix(secretRef, encPrefix) {
		return "", errors.New("secrets: unrecognized secret_ref format")
	}
	aead, err := b.ensureAEAD()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secretRef, encPrefix))
	if err != nil {
		return "", fmt.Errorf("secrets decode: %w", err)
	}
	ns := aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("secrets: ciphertext too short")
	}
	pt, err := aead.Open(nil, raw[:ns], raw[ns:], []byte("conduit-secret-v1"))
	if err != nil {
		return "", fmt.Errorf("secrets decrypt: %w", err)
	}
	return string(pt), nil
}
