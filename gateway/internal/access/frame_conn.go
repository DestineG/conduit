package access

import (
	"context"
	"errors"
	"time"

	"github.com/gorilla/websocket"
)

const SubprotocolConfirmV1 = "conduit.confirm.v1"

type ConnSource uint8

const (
	SourceLoopback ConnSource = iota + 1
	SourceLAN
	SourceRelay
)

// FrameConn transports bounded binary messages. Source is assigned by the
// accepting transport. Close must unblock pending reads and writes.
type FrameConn interface {
	ReadFrame(context.Context) ([]byte, error)
	WriteFrame(context.Context, []byte) error
	SetReadLimit(int64)
	Close(code int, reason string) error
	PeerAddr() string
	Source() ConnSource
	Subprotocol() string
}

type wsFrameConn struct {
	*websocket.Conn
	source ConnSource
}

func (w *wsFrameConn) Source() ConnSource { return w.source }
func (w *wsFrameConn) PeerAddr() string   { return w.RemoteAddr().String() }
func (w *wsFrameConn) ReadFrame(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dl, _ := ctx.Deadline()
	w.SetReadDeadline(dl)
	kind, p, err := w.ReadMessage()
	if err == nil && kind != websocket.BinaryMessage {
		return nil, errors.New("expected binary frame")
	}
	return p, err
}

func (w *wsFrameConn) WriteFrame(ctx context.Context, p []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dl, _ := ctx.Deadline()
	w.SetWriteDeadline(dl)
	return w.WriteMessage(websocket.BinaryMessage, p)
}

func (w *wsFrameConn) Close(code int, reason string) error {
	_ = w.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
	return w.ForceClose()
}

func (w *wsFrameConn) ForceClose() error { return w.Conn.Close() }
