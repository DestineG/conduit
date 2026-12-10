package transport

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type CryptoTestVector struct {
	Description string `json:"description"`
	Identities  struct {
		HostEd25519SeedHex   string `json:"host_ed25519_seed_hex"`
		HostEd25519PubHex    string `json:"host_ed25519_pub_hex"`
		HostID               string `json:"host_id"`
		DeviceEd25519SeedHex string `json:"device_ed25519_seed_hex"`
		DeviceEd25519PubHex  string `json:"device_ed25519_pub_hex"`
		DeviceID             string `json:"device_id"`
	} `json:"identities"`
	EphemeralKeys struct {
		ClientX25519PrivHex string `json:"client_x25519_priv_hex"`
		ClientX25519PubHex  string `json:"client_x25519_pub_hex"`
		ServerX25519PrivHex string `json:"server_x25519_priv_hex"`
		ServerX25519PubHex  string `json:"server_x25519_pub_hex"`
		X25519SharedHex     string `json:"x25519_shared_hex"`
	} `json:"ephemeral_keys"`
	PairHandshake struct {
		PairingSecretHex        string `json:"pairing_secret_hex"`
		PairClientTranscriptHex string `json:"pair_client_transcript_hex"`
		PairingProofHMACHex     string `json:"pairing_proof_hmac_hex"`
		ClientSignatureHex      string `json:"client_signature_hex"`
		PairServerTranscriptHex string `json:"pair_server_transcript_hex"`
		ServerSignatureHex      string `json:"server_signature_hex"`
		SaltSHA256Hex           string `json:"salt_sha256_hex"`
		C2SKeyHex               string `json:"c2s_key_hex"`
		S2CKeyHex               string `json:"s2c_key_hex"`
	} `json:"pair_handshake"`
	HelloHandshake struct {
		ProtocolVersion          uint32 `json:"protocol_version"`
		CipherSuite              uint32 `json:"cipher_suite"`
		ClientNonceHex           string `json:"client_nonce_hex"`
		ServerNonceHex           string `json:"server_nonce_hex"`
		TsMs                     int64  `json:"ts_ms"`
		HelloClientTranscriptHex string `json:"hello_client_transcript_hex"`
		ClientSignatureHex       string `json:"client_signature_hex"`
		HelloServerTranscriptHex string `json:"hello_server_transcript_hex"`
		ServerSignatureHex       string `json:"server_signature_hex"`
		SaltSHA256Hex            string `json:"salt_sha256_hex"`
		C2SKeyHex                string `json:"c2s_key_hex"`
		S2CKeyHex                string `json:"s2c_key_hex"`
	} `json:"hello_handshake"`
	EncryptedFrame struct {
		KeyEpoch      uint32 `json:"key_epoch"`
		Counter       uint64 `json:"counter"`
		NonceHex      string `json:"nonce_hex"`
		AADHex        string `json:"aad_hex"`
		PlaintextUTF8 string `json:"plaintext_utf8"`
		PlaintextHex  string `json:"plaintext_hex"`
		C2SCipherHex  string `json:"c2s_ciphertext_hex"`
		S2CCipherHex  string `json:"s2c_ciphertext_hex"`
	} `json:"encrypted_frame"`
}

func repeatByte(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b + byte(i)
	}
	return out
}

func TestCryptoVectorsAndAEAD(t *testing.T) {
	hostSeed := repeatByte(0x10, ed25519.SeedSize)
	hostPriv := ed25519.NewKeyFromSeed(hostSeed)
	hostPub := hostPriv.Public().(ed25519.PublicKey)
	hostID := store.DeriveID(hostPub)

	devSeed := repeatByte(0x40, ed25519.SeedSize)
	devPriv := ed25519.NewKeyFromSeed(devSeed)
	devPub := devPriv.Public().(ed25519.PublicKey)
	devID := store.DeriveID(devPub)

	clientXPrivBytes := repeatByte(0x70, 32)
	clientXPriv, err := ecdh.X25519().NewPrivateKey(clientXPrivBytes)
	if err != nil {
		t.Fatalf("client x25519: %v", err)
	}
	clientXPub := clientXPriv.PublicKey().Bytes()

	serverXPrivBytes := repeatByte(0xA0, 32)
	serverXPriv, err := ecdh.X25519().NewPrivateKey(serverXPrivBytes)
	if err != nil {
		t.Fatalf("server x25519: %v", err)
	}
	serverXPub := serverXPriv.PublicKey().Bytes()

	sharedC, err := ComputeX25519Shared(clientXPriv, serverXPub)
	if err != nil {
		t.Fatalf("sharedC: %v", err)
	}
	sharedS, err := ComputeX25519Shared(serverXPriv, clientXPub)
	if err != nil {
		t.Fatalf("sharedS: %v", err)
	}
	if !bytes.Equal(sharedC, sharedS) {
		t.Fatalf("x25519 shared mismatch")
	}

	// Pair Handshake Vector
	pairingSecret := repeatByte(0x01, 32)
	pairClientTr := BuildPairClientTranscript(hostID, devID, devPub, clientXPub)
	pairHMAC := ComputePairingProofHMAC(pairingSecret, pairClientTr)
	if !VerifyPairingProofHMAC(pairingSecret, pairClientTr, pairHMAC) {
		t.Fatalf("hmac verify failed")
	}
	pairClientSig := ed25519.Sign(devPriv, pairClientTr)
	if !VerifyEd25519(devPub, pairClientTr, pairClientSig) {
		t.Fatalf("pair client sig verify failed")
	}
	pairServerTr := BuildPairServerTranscript(pairClientTr, serverXPub)
	pairServerSig := ed25519.Sign(hostPriv, pairServerTr)
	if !VerifyEd25519(hostPub, pairServerTr, pairServerSig) {
		t.Fatalf("pair server sig verify failed")
	}
	pairSalt := sha256.Sum256(pairServerTr)
	pairC2S, pairS2C, err := DeriveSessionKeys(sharedC, pairServerTr)
	if err != nil {
		t.Fatalf("pair derive keys: %v", err)
	}

	// Hello Handshake Vector
	clientNonce := repeatByte(0xC0, 24)
	serverNonce := repeatByte(0xE0, 24)
	tsMs := int64(1760000000000)
	suite := conduitv1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305

	helloClientTr := BuildHelloClientTranscript(hostID, devID, ProtocolVersion, suite, clientXPub, clientNonce, tsMs)
	helloClientSig := ed25519.Sign(devPriv, helloClientTr)
	helloServerTr := BuildHelloServerTranscript(helloClientTr, serverXPub, serverNonce)
	helloServerSig := ed25519.Sign(hostPriv, helloServerTr)
	helloSalt := sha256.Sum256(helloServerTr)
	helloC2S, helloS2C, err := DeriveSessionKeys(sharedC, helloServerTr)
	if err != nil {
		t.Fatalf("hello derive keys: %v", err)
	}

	// AEAD Frame Vector (using pair keys, key_epoch=1, counter=1)
	clientCS, err := NewCipherSession(hostID, devID, pairC2S, pairS2C)
	if err != nil {
		t.Fatalf("client cipher session: %v", err)
	}
	serverCS, err := NewCipherSession(hostID, devID, pairS2C, pairC2S)
	if err != nil {
		t.Fatalf("server cipher session: %v", err)
	}

	plaintext := []byte("conduit-v1-interop-test-payload")
	c2sFrame, err := clientCS.Seal(plaintext)
	if err != nil {
		t.Fatalf("client seal: %v", err)
	}
	openedByServer, err := serverCS.Open(c2sFrame)
	if err != nil {
		t.Fatalf("server open: %v", err)
	}
	if !bytes.Equal(openedByServer, plaintext) {
		t.Fatalf("c2s roundtrip mismatch")
	}

	// Replay of same counter MUST fail.
	if _, err := serverCS.Open(c2sFrame); !errors.Is(err, ErrInvalidCounter) {
		t.Fatalf("expected ErrInvalidCounter on replay, got %v", err)
	}

	// Tampered ciphertext MUST fail.
	tampered := &conduitv1.EncryptedFrame{
		KeyEpoch:   1,
		Counter:    2,
		Ciphertext: append([]byte(nil), c2sFrame.Ciphertext...),
	}
	tampered.Ciphertext[0] ^= 0xFF
	if _, err := serverCS.Open(tampered); !errors.Is(err, ErrDecryptFailed) {
		t.Fatalf("expected ErrDecryptFailed on tampered frame, got %v", err)
	}

	s2cFrame, err := serverCS.Seal(plaintext)
	if err != nil {
		t.Fatalf("server seal: %v", err)
	}
	openedByClient, err := clientCS.Open(s2cFrame)
	if err != nil {
		t.Fatalf("client open: %v", err)
	}
	if !bytes.Equal(openedByClient, plaintext) {
		t.Fatalf("s2c roundtrip mismatch")
	}

	// Write deterministic cross-platform test vector to docs/crypto-test-vector.json for mobile-dev.
	var vec CryptoTestVector
	vec.Description = "Conduit L1 v1 byte-level cryptographic test vector for Go <-> Flutter/Dart interoperability (RFC 8439 ChaCha20-Poly1305 + X25519 + HKDF-SHA256 + Ed25519)"
	vec.Identities.HostEd25519SeedHex = hex.EncodeToString(hostSeed)
	vec.Identities.HostEd25519PubHex = hex.EncodeToString(hostPub)
	vec.Identities.HostID = hostID
	vec.Identities.DeviceEd25519SeedHex = hex.EncodeToString(devSeed)
	vec.Identities.DeviceEd25519PubHex = hex.EncodeToString(devPub)
	vec.Identities.DeviceID = devID

	vec.EphemeralKeys.ClientX25519PrivHex = hex.EncodeToString(clientXPriv.Bytes())
	vec.EphemeralKeys.ClientX25519PubHex = hex.EncodeToString(clientXPub)
	vec.EphemeralKeys.ServerX25519PrivHex = hex.EncodeToString(serverXPriv.Bytes())
	vec.EphemeralKeys.ServerX25519PubHex = hex.EncodeToString(serverXPub)
	vec.EphemeralKeys.X25519SharedHex = hex.EncodeToString(sharedC)

	vec.PairHandshake.PairingSecretHex = hex.EncodeToString(pairingSecret)
	vec.PairHandshake.PairClientTranscriptHex = hex.EncodeToString(pairClientTr)
	vec.PairHandshake.PairingProofHMACHex = hex.EncodeToString(pairHMAC)
	vec.PairHandshake.ClientSignatureHex = hex.EncodeToString(pairClientSig)
	vec.PairHandshake.PairServerTranscriptHex = hex.EncodeToString(pairServerTr)
	vec.PairHandshake.ServerSignatureHex = hex.EncodeToString(pairServerSig)
	vec.PairHandshake.SaltSHA256Hex = hex.EncodeToString(pairSalt[:])
	vec.PairHandshake.C2SKeyHex = hex.EncodeToString(pairC2S)
	vec.PairHandshake.S2CKeyHex = hex.EncodeToString(pairS2C)

	vec.HelloHandshake.ProtocolVersion = ProtocolVersion
	vec.HelloHandshake.CipherSuite = uint32(suite)
	vec.HelloHandshake.ClientNonceHex = hex.EncodeToString(clientNonce)
	vec.HelloHandshake.ServerNonceHex = hex.EncodeToString(serverNonce)
	vec.HelloHandshake.TsMs = tsMs
	vec.HelloHandshake.HelloClientTranscriptHex = hex.EncodeToString(helloClientTr)
	vec.HelloHandshake.ClientSignatureHex = hex.EncodeToString(helloClientSig)
	vec.HelloHandshake.HelloServerTranscriptHex = hex.EncodeToString(helloServerTr)
	vec.HelloHandshake.ServerSignatureHex = hex.EncodeToString(helloServerSig)
	vec.HelloHandshake.SaltSHA256Hex = hex.EncodeToString(helloSalt[:])
	vec.HelloHandshake.C2SKeyHex = hex.EncodeToString(helloC2S)
	vec.HelloHandshake.S2CKeyHex = hex.EncodeToString(helloS2C)

	vec.EncryptedFrame.KeyEpoch = 1
	vec.EncryptedFrame.Counter = 1
	vec.EncryptedFrame.NonceHex = hex.EncodeToString(BuildFrameNonce(1, 1))
	vec.EncryptedFrame.AADHex = hex.EncodeToString(BuildFrameAAD(hostID, devID, 1, 1))
	vec.EncryptedFrame.PlaintextUTF8 = string(plaintext)
	vec.EncryptedFrame.PlaintextHex = hex.EncodeToString(plaintext)
	vec.EncryptedFrame.C2SCipherHex = hex.EncodeToString(c2sFrame.Ciphertext)
	vec.EncryptedFrame.S2CCipherHex = hex.EncodeToString(s2cFrame.Ciphertext)

	rawJSON, err := json.MarshalIndent(vec, "", "  ")
	if err != nil {
		t.Fatalf("marshal vector: %v", err)
	}
	vecPath := filepath.Join("..", "..", "..", "docs", "crypto-test-vector.json")
	if err := os.WriteFile(vecPath, append(rawJSON, '\n'), 0o644); err != nil {
		t.Fatalf("write crypto-test-vector.json: %v", err)
	}
}

func TestPairingURIRoundTrip(t *testing.T) {
	ticket := &conduitv1.PairingTicket{
		Version:         1,
		HostId:          "0123456789abcdef0123456789abcdef",
		HostDisplayName: "dev-workstation",
		HostEd25519Pub:  repeatByte(0x22, 32),
		PairingSecret:   repeatByte(0x33, 32),
		ExpiresAtMs:     1760000120000,
		Endpoints: []*conduitv1.HostEndpoint{
			{
				Kind:     conduitv1.EndpointKind_ENDPOINT_KIND_LOOPBACK,
				Url:      "ws://127.0.0.1:18420/ws",
				Priority: 10,
			},
		},
	}
	uri, err := EncodePairingURI(ticket)
	if err != nil {
		t.Fatalf("encode uri: %v", err)
	}
	decoded, err := DecodePairingURI(uri)
	if err != nil {
		t.Fatalf("decode uri: %v", err)
	}
	if decoded.HostId != ticket.HostId || decoded.HostDisplayName != ticket.HostDisplayName || len(decoded.Endpoints) != 1 {
		t.Fatalf("decoded mismatch: %+v", decoded)
	}
}
