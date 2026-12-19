package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/driver"
)

func runHookShim(args []string) error {
	return forwardHook(args, os.Stdin, os.Stdout)
}

func forwardHook(args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("hook-shim", flag.ContinueOnError)
	adapter := fs.String("adapter", "antigravity", "target adapter")
	event := fs.String("event", "", "hook event name")
	timeout := fs.Duration("timeout", 1500*time.Millisecond, "request timeout (default 85s for PreToolUse)")
	cfg, err := adminRuntime(fs, args)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if *event == "PreToolUse" {
		explicit := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "timeout" {
				explicit = true
			}
		})
		if !explicit {
			*timeout = 85 * time.Second
		}
	}
	wait := max(100*time.Millisecond, min(*timeout, 10*time.Minute))
	target := cfg.Hooks[*adapter]
	if target.URL == "" && *adapter == "antigravity" {
		target = hookEndpointConfig{URL: cfg.HookURL, Token: cfg.HookToken}
	}
	if target.URL == "" {
		return nil
	}
	u, err := url.Parse(target.URL)
	if err != nil || u.Scheme != "http" || u.User != nil || !access.IsLoopbackAddr(u.Host) {
		return errors.New("hook URL must use HTTP on loopback")
	}
	body, err := io.ReadAll(io.LimitReader(in, access.MaxHookPayloadBytes+1))
	if err != nil {
		return err
	}
	if len(body) > access.MaxHookPayloadBytes {
		return fmt.Errorf("hook payload exceeds %d bytes", access.MaxHookPayloadBytes)
	}
	req, err := http.NewRequest(http.MethodPost, target.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Conduit-Hook-Token", target.Token)
	req.Header.Set(driver.HookEventHeader, *event)
	req.Header.Set(driver.HookDeadlineHeader, strconv.FormatInt(time.Now().Add(wait).UnixMilli(), 10))
	client := http.Client{
		Timeout:       wait,
		CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("hook redirects are disabled") },
	}
	resp, err := client.Do(req)
	if err != nil {
		// Hooks should remain usable while the local gateway is offline.
		if errors.Is(err, context.DeadlineExceeded) || isConnRefused(err) {
			return nil
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("hook request failed (HTTP %d)", resp.StatusCode)
	}
	_, err = io.Copy(out, io.LimitReader(resp.Body, 1<<20))
	return err
}
