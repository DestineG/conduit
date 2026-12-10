package codex

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"

	"github.com/conduit-dev/conduit/gateway/internal/proc"
)

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string {
	return fmt.Sprintf("json-rpc error %d: %s", e.Code, e.Message)
}

type rpcEnvelope struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type NotificationHandler func(method string, params json.RawMessage)
type ServerRequestHandler func(id json.RawMessage, method string, params json.RawMessage)

type RPCClient struct {
	stdin  io.WriteCloser
	stdout io.Reader
	cmd     *exec.Cmd
	cleanup func()

	writeMu sync.Mutex
	nextID  atomic.Uint64

	pendingMu sync.Mutex
	pending   map[string]chan rpcEnvelope

	onNotification  NotificationHandler
	onServerRequest ServerRequestHandler

	done      chan struct{}
	closeOnce sync.Once
}

func NewRPCClientFromStreams(stdin io.WriteCloser, stdout io.Reader, onNotif NotificationHandler, onReq ServerRequestHandler) *RPCClient {
	c := &RPCClient{
		stdin:           stdin,
		stdout:          stdout,
		pending:         make(map[string]chan rpcEnvelope),
		onNotification:  onNotif,
		onServerRequest: onReq,
		done:            make(chan struct{}),
	}
	go c.readLoop()
	return c
}

func StartStdioAppServer(binary, codexHome string, onNotif NotificationHandler, onReq ServerRequestHandler) (*RPCClient, error) {
	cmd := exec.Command(binary, "app-server", "--listen", "stdio://")
	if codexHome != "" {
		cmd.Env = append(os.Environ(), "CODEX_HOME="+codexHome)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, err
	}
	proc.ConfigureChild(cmd)
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, err
	}
	cleanup := proc.AttachKillOnClose(cmd)
	c := NewRPCClientFromStreams(stdin, stdout, onNotif, onReq)
	c.cmd = cmd
	c.cleanup = cleanup
	go func() {
		_ = cmd.Wait()
		c.Close()
	}()
	return c, nil
}

func (c *RPCClient) Done() <-chan struct{} {
	return c.done
}

func (c *RPCClient) Close() error {
	c.closeOnce.Do(func() {
		close(c.done)
		if c.stdin != nil {
			_ = c.stdin.Close()
		}
		if c.cleanup != nil {
			c.cleanup()
		}
	})
	return nil
}

func (c *RPCClient) writeJSON(v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	select {
	case <-c.done:
		return errors.New("codex rpc client closed")
	default:
	}
	_, err = c.stdin.Write(raw)
	return err
}

func (c *RPCClient) Call(ctx context.Context, method string, params any, resultOut any) error {
	idNum := c.nextID.Add(1)
	idKey := fmt.Sprintf("%d", idNum)
	idRaw := json.RawMessage(idKey)

	ch := make(chan rpcEnvelope, 1)
	c.pendingMu.Lock()
	c.pending[idKey] = ch
	c.pendingMu.Unlock()

	defer func() {
		c.pendingMu.Lock()
		delete(c.pending, idKey)
		c.pendingMu.Unlock()
	}()

	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      idNum,
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	if err := c.writeJSON(req); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return errors.New("codex app-server closed before response")
	case env := <-ch:
		if env.Error != nil {
			return env.Error
		}
		if resultOut != nil && len(bytes.TrimSpace(env.Result)) > 0 && !bytes.Equal(bytes.TrimSpace(env.Result), []byte("null")) {
			if err := json.Unmarshal(env.Result, resultOut); err != nil {
				return fmt.Errorf("decode %s result: %w", method, err)
			}
		}
		_ = idRaw
		return nil
	}
}

func (c *RPCClient) Notify(method string, params any) error {
	msg := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
	}
	if params != nil {
		msg["params"] = params
	}
	return c.writeJSON(msg)
}

func (c *RPCClient) Respond(id json.RawMessage, result any, rpcErr *RPCError) error {
	resp := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
	}
	if rpcErr != nil {
		resp["error"] = rpcErr
	} else {
		resp["result"] = result
	}
	return c.writeJSON(resp)
}

func (c *RPCClient) readLoop() {
	defer c.Close()

	br := bufio.NewReaderSize(c.stdout, 64*1024)
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 {
				var env rpcEnvelope
				if uErr := json.Unmarshal(trimmed, &env); uErr == nil {
					hasID := len(bytes.TrimSpace(env.ID)) > 0 && !bytes.Equal(bytes.TrimSpace(env.ID), []byte("null"))
					switch {
					case env.Method != "" && hasID:
						// Server -> Client request (e.g. approval request).
						if c.onServerRequest != nil {
							go c.onServerRequest(env.ID, env.Method, env.Params)
						}
					case env.Method != "":
						// Server -> Client notification.
						if c.onNotification != nil {
							c.onNotification(env.Method, env.Params)
						}
					case hasID:
						// Response to our outbound request.
						idKey := string(bytes.TrimSpace(env.ID))
						c.pendingMu.Lock()
						ch, ok := c.pending[idKey]
						c.pendingMu.Unlock()
						if ok {
							select {
							case ch <- env:
							default:
							}
						}
					}
				}
			}
		}
		if err != nil {
			return
		}
	}
}
