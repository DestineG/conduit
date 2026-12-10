package transport

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

// ClientIdentity holds a client device's Ed25519 identity.
type ClientIdentity struct {
	DeviceID   string
	DeviceName string
	Platform   string
	Priv       ed25519.PrivateKey
	Pub        ed25519.PublicKey
}

func NewClientIdentity(name, platform string) (*ClientIdentity, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &ClientIdentity{
		DeviceID:   store.DeriveID(pub),
		DeviceName: name,
		Platform:   platform,
		Priv:       priv,
		Pub:        pub,
	}, nil
}

// Client is an authenticated, E2EE WebSocket client for Conduit Gateway.
type Client struct {
	ws       *websocket.Conn
	cipher   *CipherSession
	hostInfo *conduitv1.HostInfo

	writeMu sync.Mutex
	closed  atomic.Bool

	pendingMu sync.Mutex
	pending   map[string][]chan *conduitv1.CommandResult

	events    chan *conduitv1.WireEnvelope
	done      chan struct{}
	closeOnce sync.Once
}

func (c *Client) HostInfo() *conduitv1.HostInfo { return c.hostInfo }
func (c *Client) Events() <-chan *conduitv1.WireEnvelope {
	return c.events
}

func (c *Client) Close() error {
	c.closed.Store(true)
	c.closeOnce.Do(func() {
		close(c.done)
	})
	return c.ws.Close()
}

// Pair dials the gateway from a conduit://pair?v=1&data=... URI, completes PairRequest/PairResponse,
// verifies the host's Ed25519 signature, and returns an active E2EE Client.
func Pair(ctx context.Context, identity *ClientIdentity, pairingURI string) (*Client, *conduitv1.PairingTicket, error) {
	ticket, err := DecodePairingURI(pairingURI)
	if err != nil {
		return nil, nil, err
	}
	if len(ticket.Endpoints) == 0 {
		return nil, nil, errors.New("pairing ticket has no endpoints")
	}
	wsURL := ticket.Endpoints[0].Url

	ws, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("dial %s: %w", wsURL, err)
	}

	clientX25519, err := GenerateX25519Key()
	if err != nil {
		_ = ws.Close()
		return nil, nil, err
	}
	clientX25519Pub := clientX25519.PublicKey().Bytes()

	clientTranscript := BuildPairClientTranscript(
		ticket.HostId,
		identity.DeviceID,
		identity.Pub,
		clientX25519Pub,
	)
	proofHMAC := ComputePairingProofHMAC(ticket.PairingSecret, clientTranscript)
	clientSig := ed25519.Sign(identity.Priv, clientTranscript)

	reqEnv := &conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_PairRequest{
			PairRequest: &conduitv1.PairRequest{
				DeviceId:                 identity.DeviceID,
				DeviceName:               identity.DeviceName,
				Platform:                 identity.Platform,
				DeviceEd25519Pub:         identity.Pub,
				ClientX25519EphemeralPub: clientX25519Pub,
				PairingProofHmac:         proofHMAC,
				ClientSignature:          clientSig,
			},
		},
	}
	rawReq, err := proto.Marshal(reqEnv)
	if err != nil {
		_ = ws.Close()
		return nil, nil, err
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, rawReq); err != nil {
		_ = ws.Close()
		return nil, nil, err
	}

	_, rawResp, err := ws.ReadMessage()
	if err != nil {
		_ = ws.Close()
		return nil, nil, err
	}
	var respEnv conduitv1.WireEnvelope
	if err := proto.Unmarshal(rawResp, &respEnv); err != nil {
		_ = ws.Close()
		return nil, nil, err
	}
	pr := respEnv.GetPairResponse()
	if pr == nil {
		_ = ws.Close()
		return nil, nil, errors.New("expected PairResponse")
	}
	if !pr.Accepted {
		_ = ws.Close()
		msg := "rejected"
		if pr.Error != nil {
			msg = pr.Error.Message
		}
		return nil, nil, fmt.Errorf("pairing rejected: %s", msg)
	}

	serverTranscript := BuildPairServerTranscript(clientTranscript, pr.ServerX25519EphemeralPub)
	if !VerifyEd25519(ticket.HostEd25519Pub, serverTranscript, pr.ServerSignature) {
		_ = ws.Close()
		return nil, nil, errors.New("invalid server signature in PairResponse")
	}

	shared, err := ComputeX25519Shared(clientX25519, pr.ServerX25519EphemeralPub)
	if err != nil {
		_ = ws.Close()
		return nil, nil, err
	}
	c2sKey, s2cKey, err := DeriveSessionKeys(shared, serverTranscript)
	if err != nil {
		_ = ws.Close()
		return nil, nil, err
	}
	cs, err := NewCipherSession(ticket.HostId, identity.DeviceID, c2sKey, s2cKey)
	if err != nil {
		_ = ws.Close()
		return nil, nil, err
	}

	cl := newClient(ws, cs, pr.HostInfo)
	go cl.readLoop()
	return cl, ticket, nil
}

// Reconnect dials a previously paired gateway using ClientHello/ServerHello with full E2EE.
func Reconnect(ctx context.Context, identity *ClientIdentity, wsURL, hostID string, hostEd25519Pub []byte) (*Client, error) {
	ws, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", wsURL, err)
	}

	clientX25519, err := GenerateX25519Key()
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	clientX25519Pub := clientX25519.PublicKey().Bytes()
	clientNonce, err := RandomBytes(24)
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	tsMs := time.Now().UnixMilli()
	suite := conduitv1.CipherSuite_CIPHER_SUITE_X25519_CHACHA20_POLY1305

	clientTranscript := BuildHelloClientTranscript(
		hostID,
		identity.DeviceID,
		ProtocolVersion,
		suite,
		clientX25519Pub,
		clientNonce,
		tsMs,
	)
	clientSig := ed25519.Sign(identity.Priv, clientTranscript)

	helloEnv := &conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_ClientHello{
			ClientHello: &conduitv1.ClientHello{
				ProtocolVersion:          ProtocolVersion,
				DeviceId:                 identity.DeviceID,
				ClientVersion:            "mockcli/0.1.0",
				PreferredEncoding:        conduitv1.WireEncoding_WIRE_ENCODING_PROTO_BINARY,
				CipherSuite:              suite,
				ClientX25519EphemeralPub: clientX25519Pub,
				ClientNonce:              clientNonce,
				TsMs:                     tsMs,
				ClientSignature:          clientSig,
			},
		},
	}
	rawHello, err := proto.Marshal(helloEnv)
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	if err := ws.WriteMessage(websocket.BinaryMessage, rawHello); err != nil {
		_ = ws.Close()
		return nil, err
	}

	_, rawResp, err := ws.ReadMessage()
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	var respEnv conduitv1.WireEnvelope
	if err := proto.Unmarshal(rawResp, &respEnv); err != nil {
		_ = ws.Close()
		return nil, err
	}
	sh := respEnv.GetServerHello()
	if sh == nil {
		_ = ws.Close()
		return nil, errors.New("expected ServerHello")
	}
	if !sh.Accepted {
		_ = ws.Close()
		msg := "rejected"
		if sh.Error != nil {
			msg = sh.Error.Message
		}
		return nil, fmt.Errorf("hello rejected: %s", msg)
	}

	serverTranscript := BuildHelloServerTranscript(clientTranscript, sh.ServerX25519EphemeralPub, sh.ServerNonce)
	if !VerifyEd25519(hostEd25519Pub, serverTranscript, sh.ServerSignature) {
		_ = ws.Close()
		return nil, errors.New("invalid server signature in ServerHello")
	}

	shared, err := ComputeX25519Shared(clientX25519, sh.ServerX25519EphemeralPub)
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	c2sKey, s2cKey, err := DeriveSessionKeys(shared, serverTranscript)
	if err != nil {
		_ = ws.Close()
		return nil, err
	}
	cs, err := NewCipherSession(hostID, identity.DeviceID, c2sKey, s2cKey)
	if err != nil {
		_ = ws.Close()
		return nil, err
	}

	cl := newClient(ws, cs, sh.HostInfo)
	go cl.readLoop()
	return cl, nil
}

func newClient(ws *websocket.Conn, cs *CipherSession, hostInfo *conduitv1.HostInfo) *Client {
	return &Client{
		ws:       ws,
		cipher:   cs,
		hostInfo: hostInfo,
		pending:  make(map[string][]chan *conduitv1.CommandResult),
		events:   make(chan *conduitv1.WireEnvelope, 1024),
		done:     make(chan struct{}),
	}
}

func (c *Client) Send(env *conduitv1.WireEnvelope) error {
	if env.V == 0 {
		env.V = ProtocolVersion
	}
	plain, err := proto.Marshal(env)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed.Load() {
		return errors.New("client closed")
	}
	frame, err := c.cipher.Seal(plain)
	if err != nil {
		return err
	}
	outer, err := proto.Marshal(&conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_EncryptedFrame{
			EncryptedFrame: frame,
		},
	})
	if err != nil {
		return err
	}
	return c.ws.WriteMessage(websocket.BinaryMessage, outer)
}

func (c *Client) SendCommand(ctx context.Context, cmd *conduitv1.Command) (*conduitv1.CommandResult, error) {
	if cmd.CmdId == "" {
		cmd.CmdId = uuid.NewString()
	}
	if cmd.SentAtMs == 0 {
		cmd.SentAtMs = time.Now().UnixMilli()
	}

	ch := make(chan *conduitv1.CommandResult, 1)
	c.pendingMu.Lock()
	c.pending[cmd.CmdId] = append(c.pending[cmd.CmdId], ch)
	c.pendingMu.Unlock()

	defer func() {
		c.pendingMu.Lock()
		waiters := c.pending[cmd.CmdId]
		for i, w := range waiters {
			if w == ch {
				waiters = append(waiters[:i], waiters[i+1:]...)
				break
			}
		}
		if len(waiters) == 0 {
			delete(c.pending, cmd.CmdId)
		} else {
			c.pending[cmd.CmdId] = waiters
		}
		c.pendingMu.Unlock()
	}()

	err := c.Send(&conduitv1.WireEnvelope{
		V: ProtocolVersion,
		Message: &conduitv1.WireEnvelope_Command{
			Command: cmd,
		},
	})
	if err != nil {
		return nil, err
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.done:
		return nil, errors.New("connection closed while waiting for command result")
	case res := <-ch:
		return res, nil
	}
}

func (c *Client) readLoop() {
	defer func() {
		c.closeOnce.Do(func() {
			close(c.done)
		})
		close(c.events)
	}()

	for {
		_, raw, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		var outer conduitv1.WireEnvelope
		if err := proto.Unmarshal(raw, &outer); err != nil {
			return
		}
		ef := outer.GetEncryptedFrame()
		if ef == nil {
			return
		}
		plain, err := c.cipher.Open(ef)
		if err != nil {
			return
		}
		var inner conduitv1.WireEnvelope
		if err := proto.Unmarshal(plain, &inner); err != nil {
			return
		}

		switch m := inner.Message.(type) {
		case *conduitv1.WireEnvelope_Ping:
			_ = c.Send(&conduitv1.WireEnvelope{
				V: ProtocolVersion,
				Message: &conduitv1.WireEnvelope_Pong{
					Pong: &conduitv1.Pong{
						Nonce: m.Ping.Nonce,
						TsMs:  time.Now().UnixMilli(),
					},
				},
			})
		case *conduitv1.WireEnvelope_Pong:
			// ignore
		case *conduitv1.WireEnvelope_CommandResult:
			c.pendingMu.Lock()
			waiters := c.pending[m.CommandResult.CmdId]
			var ch chan *conduitv1.CommandResult
			if len(waiters) > 0 {
				ch = waiters[0]
				if len(waiters) == 1 {
					delete(c.pending, m.CommandResult.CmdId)
				} else {
					c.pending[m.CommandResult.CmdId] = waiters[1:]
				}
			}
			c.pendingMu.Unlock()
			if ch != nil {
				select {
				case ch <- m.CommandResult:
				default:
				}
			}
		default:
			select {
			case c.events <- &inner:
			case <-c.done:
				return
			}
		}
	}
}
