package codex

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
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
	proc   *procx.Process
	stdin  io.WriteCloser
	stdout io.Reader

	writeSem chan struct{}
	nextID   atomic.Uint64

	pendingMu sync.Mutex
	pending   map[string]chan rpcEnvelope

	onNotification   NotificationHandler
	onServerRequest  ServerRequestHandler
	onUnexpectedExit func(error)
	exitMu           sync.Mutex
	closedByCaller   atomic.Bool
	exitOnce         sync.Once

	done      chan struct{}
	closeOnce sync.Once
}

func (c *RPCClient) SetOnUnexpectedExit(fn func(error)) {
	c.exitMu.Lock()
	c.onUnexpectedExit = fn
	c.exitMu.Unlock()
}

func NewRPCClientFromStreams(stdin io.WriteCloser, stdout io.Reader, onNotif NotificationHandler, onReq ServerRequestHandler) *RPCClient {
	return newRPCClient(stdin, stdout, nil, onNotif, onReq)
}

func newRPCClient(stdin io.WriteCloser, stdout io.Reader, proc *procx.Process, onNotif NotificationHandler, onReq ServerRequestHandler) *RPCClient {
	c := &RPCClient{
		writeSem:        make(chan struct{}, 1),
		proc:            proc,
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

// StartStdioAppServer launches `codex app-server --listen stdio://` via procx
// with neutral working directory (~/.conduit/run/codex) and the resolved standard desktop home.
func StartStdioAppServer(ctx context.Context, binary, codexHome string, onNotif NotificationHandler, onReq ServerRequestHandler) (*RPCClient, error) {
	var env []string
	for _, v := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(v), "CODEX_HOME=") {
			env = append(env, v)
		}
	}
	if codexHome != "" {
		env = append(env, "CODEX_HOME="+codexHome)
	}

	p, err := procx.StartPipes(ctx, procx.Spec{
		Path:    binary,
		Args:    []string{"app-server", "--listen", "stdio://"},
		AgentID: "codex",
		Env:     env, ReplaceEnv: true,
	})
	if err != nil {
		return nil, err
	}
	// Drain stderr in background so child never blocks on stderr pipe.
	go func() {
		_, _ = io.Copy(io.Discard, p.Stderr())
	}()

	c := newRPCClient(p.Stdin(), p.Stdout(), p, onNotif, onReq)
	go func() {
		waitErr := p.Wait()
		_ = c.closeInternal()
		if !c.closedByCaller.Load() {
			c.notifyUnexpectedExit(waitErr)
		}
	}()
	return c, nil
}

func (c *RPCClient) Done() <-chan struct{} { return c.done }

func (c *RPCClient) Close() error {
	c.closedByCaller.Store(true)
	return c.closeInternal()
}

func (c *RPCClient) closeInternal() error {
	c.closeOnce.Do(func() {
		close(c.done)
		if c.proc != nil {
			c.proc.Kill()
		} else if c.stdin != nil {
			_ = c.stdin.Close()
		}
	})
	return nil
}

func (c *RPCClient) writeJSON(v any) error { return c.writeContext(context.Background(), v, nil, nil) }
func (c *RPCClient) writeContext(ctx context.Context, v any, beforeWrite func() error, wrote *bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	select {
	case c.writeSem <- struct{}{}:
		defer func() { <-c.writeSem }()
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return model.NewError(model.ErrorCodeAgentUnavailable, "Codex disconnected")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-c.done:
		return model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	default:
	}
	// A writer can become available after the deadline but before the
	// context timer runs. Never start that overdue write.
	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	if beforeWrite != nil {
		if err := beforeWrite(); err != nil {
			return err
		}
	}
	// Only the owner can retire a stalled pipe. A cancelled waiter must
	// never interrupt another caller's write.
	stop := context.AfterFunc(ctx, func() {
		_ = c.closeInternal()
		if !c.closedByCaller.Load() {
			c.notifyUnexpectedExit(ctx.Err())
		}
	})
	if err := ctx.Err(); err != nil {
		stop()
		return err
	}
	n, err := c.stdin.Write(raw)
	if wrote != nil {
		*wrote = n > 0
	}
	if err == nil && n != len(raw) {
		err = io.ErrShortWrite
	}
	if !stop() {
		return ctx.Err()
	}
	if err != nil {
		select {
		case <-c.done:
			return model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
		default:
		}
	}
	return err
}

func (c *RPCClient) Call(ctx context.Context, method string, params any, resultOut any) (err error) {
	if !VerifiedRPCMethods[method] {
		return model.NewError(model.ErrorCodeUnsupported, fmt.Sprintf("unverified Codex RPC method %q", method))
	}
	// Only turn/start can deliver this dispatch. A peer rejection is
	// conclusive even when the request reached stdin.
	var wrote bool
	if method == "turn/start" {
		defer func() {
			if _, rejected := err.(*RPCError); err != nil && !rejected {
				err = turnTransportError(err, wrote)
			}
		}()
	}
	idNum := c.nextID.Add(1)
	idKey := fmt.Sprintf("%d", idNum)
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
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.writeContext(ctx, req, nil, &wrote); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return model.NewError(model.ErrorCodeAgentUnavailable, "Codex 已断开")
	case resp := <-ch:
		if resp.Error != nil {
			return resp.Error
		}
		if resultOut != nil && len(resp.Result) > 0 {
			if err := json.Unmarshal(resp.Result, resultOut); err != nil {
				return fmt.Errorf("decode %s result: %w", method, err)
			}
		}
		return nil
	}
}

func (c *RPCClient) Notify(method string, params any) error {
	req := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	return c.writeJSON(req)
}

func (c *RPCClient) Respond(ctx context.Context, id json.RawMessage, result any, rpcErr *RPCError, beforeWrite func() error) error {
	resp := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
	}
	if rpcErr != nil {
		resp["error"] = rpcErr
	} else {
		resp["result"] = result
	}
	return c.writeContext(ctx, resp, beforeWrite, nil)
}

func (c *RPCClient) notifyUnexpectedExit(err error) {
	c.exitOnce.Do(func() {
		c.exitMu.Lock()
		fn := c.onUnexpectedExit
		c.exitMu.Unlock()
		if fn != nil {
			fn(err)
		}
	})
}

func (c *RPCClient) readLoop() {
	var readErr error
	defer func() {
		_ = c.closeInternal()
		if !c.closedByCaller.Load() {
			c.notifyUnexpectedExit(readErr)
		}
	}()
	reader := bufio.NewReaderSize(c.stdout, 256*1024)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 && trimmed[0] == '{' {
				var env rpcEnvelope
				if uErr := json.Unmarshal(trimmed, &env); uErr == nil {
					c.dispatch(env)
				}
			}
		}
		if err != nil {
			readErr = err
			return
		}
	}
}

func (c *RPCClient) dispatch(env rpcEnvelope) {
	hasID := len(bytes.TrimSpace(env.ID)) > 0 && string(bytes.TrimSpace(env.ID)) != "null"
	if env.Method != "" {
		if hasID {
			if c.onServerRequest != nil {
				// Publish approvals and input requests in wire order so a following
				// turn/completed cannot overtake them. Replies arrive separately.
				c.onServerRequest(env.ID, env.Method, env.Params)
			}
			return
		}
		if c.onNotification != nil {
			c.onNotification(env.Method, env.Params)
		}
		return
	}
	if hasID {
		idKey := string(bytes.Trim(bytes.TrimSpace(env.ID), `"`))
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
