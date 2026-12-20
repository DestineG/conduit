package access

import (
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sync"

	conduitwirev1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/wire/v1"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
	"google.golang.org/protobuf/proto"
)

const (
	ProtocolVersion    uint32 = 3
	MinClientVersion          = "3.7.0"
	DefaultHeartbeatMs uint32 = 15000
	MaxClockSkewMs     int64  = 300000 // 5 minutes
	HKDFInfoC2S               = "conduit-v1-c2s"
	HKDFInfoS2C               = "conduit-v1-s2c"
)

var (
	ErrInvalidCounter    = errors.New("access: non-monotonic frame counter")
	ErrInvalidKeyEpoch   = errors.New("access: unexpected key epoch")
	ErrDecryptFailed     = errors.New("access: aead decrypt failed")
	ErrInvalidPairingURI = errors.New("access: invalid pairing uri")
)

func appendLP(dst, b []byte) []byte {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(b)))
	dst = append(dst, lenBuf[:]...)
	return append(dst, b...)
}

func appendU32BE(dst []byte, v uint32) []byte {
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], v)
	return append(dst, buf[:]...)
}

func appendU64BE(dst []byte, v uint64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], v)
	return append(dst, buf[:]...)
}

func appendI64BE(dst []byte, v int64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(v))
	return append(dst, buf[:]...)
}

func BuildPairClientTranscript(hostID, deviceID string, deviceEd25519Pub, clientX25519Pub []byte) []byte {
	out := make([]byte, 0, 15+4+len(hostID)+4+len(deviceID)+len(deviceEd25519Pub)+len(clientX25519Pub))
	out = append(out, "conduit-pair-v1"...)
	out = appendLP(out, []byte(hostID))
	out = appendLP(out, []byte(deviceID))
	out = append(out, deviceEd25519Pub...)
	out = append(out, clientX25519Pub...)
	return out
}

func BuildPairServerTranscript(pairClientTranscript, serverX25519Pub []byte) []byte {
	out := make([]byte, 0, 19+len(pairClientTranscript)+len(serverX25519Pub))
	out = append(out, "conduit-pair-v1-srv"...)
	out = append(out, pairClientTranscript...)
	out = append(out, serverX25519Pub...)
	return out
}

func ComputePairingProofHMAC(pairingSecret, pairClientTranscript []byte) []byte {
	mac := hmac.New(sha256.New, pairingSecret)
	mac.Write(pairClientTranscript)
	return mac.Sum(nil)
}

func VerifyPairingProofHMAC(pairingSecret, pairClientTranscript, proof []byte) bool {
	expected := ComputePairingProofHMAC(pairingSecret, pairClientTranscript)
	return hmac.Equal(expected, proof)
}

func BuildHelloClientTranscript(
	hostID, deviceID string,
	protocolVersion uint32,
	cipherSuite conduitwirev1.CipherSuite,
	clientX25519Pub, clientNonce []byte,
	tsMs int64,
) []byte {
	out := make([]byte, 0, 16+4+len(hostID)+4+len(deviceID)+4+4+len(clientX25519Pub)+len(clientNonce)+8)
	out = append(out, "conduit-hello-v1"...)
	out = appendLP(out, []byte(hostID))
	out = appendLP(out, []byte(deviceID))
	out = appendU32BE(out, protocolVersion)
	out = appendU32BE(out, uint32(cipherSuite))
	out = append(out, clientX25519Pub...)
	out = append(out, clientNonce...)
	out = appendI64BE(out, tsMs)
	return out
}

func BuildHelloServerTranscript(helloClientTranscript, serverX25519Pub, serverNonce []byte) []byte {
	out := make([]byte, 0, 20+len(helloClientTranscript)+len(serverX25519Pub)+len(serverNonce))
	out = append(out, "conduit-hello-v1-srv"...)
	out = append(out, helloClientTranscript...)
	out = append(out, serverX25519Pub...)
	out = append(out, serverNonce...)
	return out
}

func GenerateX25519Key() (*ecdh.PrivateKey, error) {
	return ecdh.X25519().GenerateKey(rand.Reader)
}

func ComputeX25519Shared(priv *ecdh.PrivateKey, peerPubBytes []byte) ([]byte, error) {
	peerPub, err := ecdh.X25519().NewPublicKey(peerPubBytes)
	if err != nil {
		return nil, fmt.Errorf("invalid peer x25519 pubkey: %w", err)
	}
	return priv.ECDH(peerPub)
}

func DeriveSessionKeys(sharedSecret, serverTranscript []byte) (c2sKey, s2cKey []byte, err error) {
	salt := sha256.Sum256(serverTranscript)
	c2sKey = make([]byte, chacha20poly1305.KeySize)
	s2cKey = make([]byte, chacha20poly1305.KeySize)
	if _, err := io.ReadFull(hkdf.New(sha256.New, sharedSecret, salt[:], []byte(HKDFInfoC2S)), c2sKey); err != nil {
		return nil, nil, fmt.Errorf("hkdf c2s: %w", err)
	}
	if _, err := io.ReadFull(hkdf.New(sha256.New, sharedSecret, salt[:], []byte(HKDFInfoS2C)), s2cKey); err != nil {
		return nil, nil, fmt.Errorf("hkdf s2c: %w", err)
	}
	return c2sKey, s2cKey, nil
}

func BuildFrameNonce(keyEpoch uint32, counter uint64) []byte {
	var nonce [12]byte
	binary.BigEndian.PutUint32(nonce[0:4], keyEpoch)
	binary.BigEndian.PutUint64(nonce[4:12], counter)
	return nonce[:]
}

func BuildFrameAAD(hostID, deviceID string, keyEpoch uint32, counter uint64) []byte {
	out := make([]byte, 0, 16+4+len(hostID)+4+len(deviceID)+4+8)
	out = append(out, "conduit-frame-v1"...)
	out = appendLP(out, []byte(hostID))
	out = appendLP(out, []byte(deviceID))
	out = appendU32BE(out, keyEpoch)
	out = appendU64BE(out, counter)
	return out
}

type CipherSession struct {
	hostID   string
	deviceID string
	keyEpoch uint32

	sendMu      sync.Mutex
	sendAEAD    cipher.AEAD
	sendCounter uint64

	recvMu      sync.Mutex
	recvAEAD    cipher.AEAD
	recvCounter uint64
}

func NewCipherSession(hostID, deviceID string, sendKey, recvKey []byte) (*CipherSession, error) {
	sAEAD, err := chacha20poly1305.New(sendKey)
	if err != nil {
		return nil, fmt.Errorf("init send aead: %w", err)
	}
	rAEAD, err := chacha20poly1305.New(recvKey)
	if err != nil {
		return nil, fmt.Errorf("init recv aead: %w", err)
	}
	return &CipherSession{
		hostID:   hostID,
		deviceID: deviceID,
		keyEpoch: 1,
		sendAEAD: sAEAD,
		recvAEAD: rAEAD,
	}, nil
}

func (c *CipherSession) Seal(plaintext []byte) (*conduitwirev1.EncryptedFrame, error) {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	c.sendCounter++
	counter := c.sendCounter
	nonce := BuildFrameNonce(c.keyEpoch, counter)
	aad := BuildFrameAAD(c.hostID, c.deviceID, c.keyEpoch, counter)
	ciphertext := c.sendAEAD.Seal(nil, nonce, plaintext, aad)
	return &conduitwirev1.EncryptedFrame{
		KeyEpoch:   c.keyEpoch,
		Counter:    counter,
		Ciphertext: ciphertext,
	}, nil
}

func (c *CipherSession) Open(frame *conduitwirev1.EncryptedFrame) ([]byte, error) {
	c.recvMu.Lock()
	defer c.recvMu.Unlock()
	if frame == nil {
		return nil, ErrDecryptFailed
	}
	if frame.KeyEpoch != c.keyEpoch {
		return nil, fmt.Errorf("%w: got %d want %d", ErrInvalidKeyEpoch, frame.KeyEpoch, c.keyEpoch)
	}
	if frame.Counter == 0 || frame.Counter != c.recvCounter+1 {
		return nil, fmt.Errorf("%w: got %d last %d", ErrInvalidCounter, frame.Counter, c.recvCounter)
	}
	nonce := BuildFrameNonce(frame.KeyEpoch, frame.Counter)
	aad := BuildFrameAAD(c.hostID, c.deviceID, frame.KeyEpoch, frame.Counter)
	plaintext, err := c.recvAEAD.Open(nil, nonce, frame.Ciphertext, aad)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecryptFailed, err)
	}
	c.recvCounter = frame.Counter
	return plaintext, nil
}

// EncodePairingURI encodes a PairingTicket as conduit://pair?v=1&data=<base64url> (#363 #3).
func EncodePairingURI(ticket *conduitwirev1.PairingTicket) (string, error) {
	if ticket == nil {
		return "", ErrInvalidPairingURI
	}
	if ticket.Version == 0 {
		ticket.Version = 2
	}
	raw, err := proto.Marshal(ticket)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(raw)
	return "conduit://pair?v=1&data=" + enc, nil
}

func DecodePairingURI(rawURI string) (*conduitwirev1.PairingTicket, error) {
	u, err := url.Parse(rawURI)
	if err != nil || u.Scheme != "conduit" || u.Host != "pair" {
		return nil, ErrInvalidPairingURI
	}
	data := u.Query().Get("data")
	if data == "" {
		return nil, ErrInvalidPairingURI
	}
	raw, err := base64.RawURLEncoding.DecodeString(data)
	if err != nil {
		return nil, ErrInvalidPairingURI
	}
	var ticket conduitwirev1.PairingTicket
	if err := proto.Unmarshal(raw, &ticket); err != nil {
		return nil, ErrInvalidPairingURI
	}
	return &ticket, nil
}
