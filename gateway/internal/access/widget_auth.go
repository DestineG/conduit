package access

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"

	"golang.org/x/crypto/hkdf"
)

const widgetHKDFInfo = "conduit-widget-v1"

// DeriveWidgetSecret deterministically derives the 32-byte per-device read-only widget secret
// using HKDF-SHA256(ikm=hostPriv, salt=deviceID||0x00||devicePub, info="conduit-widget-v1").
// Zero DB schema migration; revoking the device immediately invalidates access.
func DeriveWidgetSecret(hostPriv ed25519.PrivateKey, deviceID string, devicePub ed25519.PublicKey) ([]byte, error) {
	if len(hostPriv) == 0 || deviceID == "" || len(devicePub) == 0 {
		return nil, errors.New("invalid inputs for widget secret derivation")
	}
	salt := make([]byte, 0, len(deviceID)+1+len(devicePub))
	salt = append(salt, []byte(deviceID)...)
	salt = append(salt, 0x00)
	salt = append(salt, []byte(devicePub)...)

	r := hkdf.New(sha256.New, []byte(hostPriv), salt, []byte(widgetHKDFInfo))
	secret := make([]byte, 32)
	if _, err := io.ReadFull(r, secret); err != nil {
		return nil, err
	}
	return secret, nil
}

// ComputeWidgetHMAC computes the 64-char lowercase hex HMAC-SHA256 signature over:
// "<deviceID>|<tsStr>|<afterDigest>|<waitMsStr>".
func ComputeWidgetHMAC(secret []byte, deviceID, tsStr, afterDigest, waitMsStr string) string {
	mac := hmac.New(sha256.New, secret)
	msg := deviceID + "|" + tsStr + "|" + afterDigest + "|" + waitMsStr
	_, _ = mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyWidgetHMAC performs constant-time verification of X-Conduit-Sig.
func VerifyWidgetHMAC(secret []byte, deviceID, tsStr, afterDigest, waitMsStr, sigHex string) bool {
	if len(secret) != 32 || len(sigHex) != 64 {
		return false
	}
	got, err := hex.DecodeString(sigHex)
	if err != nil || len(got) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	msg := deviceID + "|" + tsStr + "|" + afterDigest + "|" + waitMsStr
	_, _ = mac.Write([]byte(msg))
	expected := mac.Sum(nil)
	return hmac.Equal(got, expected)
}

// WidgetEncryptedEnvelope is the AES-256-GCM JSON envelope returned when X-Conduit-Accept-Enc: aes-256-gcm is sent.
type WidgetEncryptedEnvelope struct {
	Enc   string `json:"enc"`
	Nonce string `json:"nonce"`
	CT    string `json:"ct"`
}

// EncryptWidgetGCM encrypts plaintext with standard AES-256-GCM (random 12B nonce, 128-bit tag appended to ct).
// Directly decryptable by Android Cipher.getInstance("AES/GCM/NoPadding").
func EncryptWidgetGCM(secret, plaintext []byte) (*WidgetEncryptedEnvelope, error) {
	if len(secret) != 32 {
		return nil, errors.New("widget secret must be 32 bytes")
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ct := gcm.Seal(nil, nonce, plaintext, nil)
	return &WidgetEncryptedEnvelope{
		Enc:   "aes-256-gcm",
		Nonce: base64.StdEncoding.EncodeToString(nonce),
		CT:    base64.StdEncoding.EncodeToString(ct),
	}, nil
}

// DecryptWidgetGCM decrypts a WidgetEncryptedEnvelope produced by EncryptWidgetGCM.
func DecryptWidgetGCM(secret []byte, env *WidgetEncryptedEnvelope) ([]byte, error) {
	if len(secret) != 32 || env == nil || env.Enc != "aes-256-gcm" {
		return nil, errors.New("invalid widget encrypted envelope")
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return nil, err
	}
	ct, err := base64.StdEncoding.DecodeString(env.CT)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != gcm.NonceSize() {
		return nil, errors.New("invalid nonce size")
	}
	return gcm.Open(nil, nonce, ct, nil)
}
