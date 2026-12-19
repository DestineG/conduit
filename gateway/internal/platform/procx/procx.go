package procx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
)

// Spec defines a managed child process invocation.
// Dir is REQUIRED (or AgentID must be set so procx resolves ~/.conduit/run/<agent>)
// to guarantee that child processes never inherit the gateway's own cwd.
type Spec struct {
	Path    string
	Args    []string
	Dir     string
	AgentID string
	Env     []string // appended to os.Environ() when InheritEnv is true (default)
	// ReplaceEnv when true uses Env verbatim instead of inheriting os.Environ().
	ReplaceEnv bool
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
}

// Process represents a running managed child process with OS-level tree cleanup.
type Process struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	stderr  io.ReadCloser
	cleanup func()
}

// LookPath resolves a binary name on PATH.
func LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func resolveDir(spec Spec) (string, error) {
	if d := strings.TrimSpace(spec.Dir); d != "" {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return "", fmt.Errorf("procx mkdir dir %q: %w", d, err)
		}
		return d, nil
	}
	if strings.TrimSpace(spec.AgentID) != "" {
		return fsx.NeutralRunDir(spec.AgentID)
	}
	return "", errors.New("procx: Spec.Dir is required (or specify AgentID for neutral run dir)")
}

func buildCmd(ctx context.Context, spec Spec) (*exec.Cmd, error) {
	if strings.TrimSpace(spec.Path) == "" {
		return nil, errors.New("procx: Spec.Path is required")
	}
	dir, err := resolveDir(spec)
	if err != nil {
		return nil, err
	}
	var cmd *exec.Cmd
	if ctx != nil {
		cmd = exec.CommandContext(ctx, spec.Path, spec.Args...)
	} else {
		cmd = exec.Command(spec.Path, spec.Args...)
	}
	cmd.Dir = dir
	if spec.ReplaceEnv {
		cmd.Env = append([]string(nil), spec.Env...)
	} else if len(spec.Env) > 0 {
		cmd.Env = mergeEnv(os.Environ(), spec.Env)
	}
	configureChild(cmd)
	return cmd, nil
}

// mergeEnv overlays overrides onto base (case-insensitive key replacement on Windows).
func mergeEnv(base, overrides []string) []string {
	out := make([]string, 0, len(base)+len(overrides))
	idx := make(map[string]int, len(base))
	for _, kv := range base {
		k, _, ok := strings.Cut(kv, "=")
		if !ok {
			out = append(out, kv)
			continue
		}
		lk := strings.ToUpper(k)
		idx[lk] = len(out)
		out = append(out, kv)
	}
	for _, kv := range overrides {
		k, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		lk := strings.ToUpper(k)
		if pos, exists := idx[lk]; exists {
			out[pos] = kv
		} else {
			idx[lk] = len(out)
			out = append(out, kv)
		}
	}
	return out
}

// StartPipes launches a long-lived child process with piped stdin/stdout/stderr
// and binds it to an OS process tree cleanup handle (Windows Job Object).
func StartPipes(ctx context.Context, spec Spec) (*Process, error) {
	cmd, err := buildCmd(ctx, spec)
	if err != nil {
		return nil, err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("procx stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("procx stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("procx stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("procx start %s: %w", spec.Path, err)
	}
	cleanup := attachKillOnClose(cmd)
	return &Process{
		cmd:     cmd,
		stdin:   stdin,
		stdout:  stdout,
		stderr:  stderr,
		cleanup: cleanup,
	}, nil
}

// StartDetached starts a one-shot helper command (e.g. opening a browser URL) without waiting.
func StartDetached(spec Spec) error {
	cmd, err := buildCmd(nil, spec)
	if err != nil {
		return err
	}
	return cmd.Start()
}

// Run executes a short-lived command and returns combined stdout/stderr.
func Run(ctx context.Context, spec Spec) ([]byte, error) {
	cmd, err := buildCmd(ctx, spec)
	if err != nil {
		return nil, err
	}
	if spec.Stdin != nil {
		cmd.Stdin = spec.Stdin
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("procx run %s: %w", spec.Path, err)
	}
	cleanup := attachKillOnClose(cmd)
	err = cmd.Wait()
	cleanup()
	return buf.Bytes(), err
}

// RunOutput executes a short-lived command and returns stdout and stderr separately.
func RunOutput(ctx context.Context, spec Spec) (stdout, stderr []byte, err error) {
	cmd, err := buildCmd(ctx, spec)
	if err != nil {
		return nil, nil, err
	}
	if spec.Stdin != nil {
		cmd.Stdin = spec.Stdin
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("procx run %s: %w", spec.Path, err)
	}
	cleanup := attachKillOnClose(cmd)
	err = cmd.Wait()
	cleanup()
	return outBuf.Bytes(), errBuf.Bytes(), err
}

func (p *Process) Stdin() io.WriteCloser { return p.stdin }
func (p *Process) Stdout() io.ReadCloser { return p.stdout }
func (p *Process) Stderr() io.ReadCloser { return p.stderr }
func (p *Process) Wait() error           { return p.cmd.Wait() }

func (p *Process) PID() int {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

// Kill terminates the child process tree cleanly.
func (p *Process) Kill() {
	if p == nil {
		return
	}
	// Terminate the reader first. Closing stdin can wait for a blocked Write.
	if p.cleanup != nil {
		p.cleanup()
	}
	if p.stdin != nil {
		_ = p.stdin.Close()
	}
}
