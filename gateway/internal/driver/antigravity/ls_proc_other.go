//go:build !windows

package antigravity

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/platform/procx"
)

func QueryLSProcessStartTimeMs() int64 { return QueryLSProcessStartTimeMsForAddr("") }

func QueryLSProcessStartTimeMsForAddr(addr string) int64 {
	if _, tail, ok := strings.Cut(addr, "://"); ok {
		addr = tail
	}
	addr, _, _ = strings.Cut(addr, "/")
	_, port, _ := net.SplitHostPort(addr)
	p, _ := strconv.ParseUint(port, 10, 16)
	switch runtime.GOOS {
	case "linux":
		return linuxStart(p)
	case "darwin":
		return darwinStart(p)
	}
	return 0
}

func linuxStart(port uint64) int64 {
	stat, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0
	}
	var boot int64
	for _, line := range strings.Split(string(stat), "\n") {
		if strings.HasPrefix(line, "btime ") {
			boot, _ = strconv.ParseInt(strings.TrimSpace(line[6:]), 10, 64)
			break
		}
	}
	if boot <= 0 {
		return 0
	}
	sockets := map[string]bool{}
	if port != 0 {
		for _, table := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
			data, _ := os.ReadFile(table)
			for _, line := range strings.Split(string(data), "\n") {
				f := strings.Fields(line)
				if len(f) > 9 && f[3] == "0A" && strings.HasSuffix(f[1], fmt.Sprintf(":%04X", port)) {
					sockets["socket:["+f[9]+"]"] = true
				}
			}
		}
		if len(sockets) == 0 {
			return 0
		}
	}
	var oldest int64
	paths, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		s := string(raw)
		end := strings.LastIndexByte(s, ')')
		if end < 0 {
			continue
		}
		if port == 0 && !strings.Contains(s[:end], "(language_server") {
			continue
		}
		fields := strings.Fields(s[end+1:])
		if len(fields) < 20 || fields[0] == "Z" || fields[0] == "X" {
			continue
		}
		// Linux exports field 22 in USER_HZ units (100 per second on amd64/arm64).
		ticks, err := strconv.ParseInt(fields[19], 10, 64)
		if err != nil || ticks <= 0 {
			continue
		}
		if port != 0 {
			fds, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "fd", "*"))
			match := false
			for _, fd := range fds {
				link, _ := os.Readlink(fd)
				if sockets[link] {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}
		start := boot*1000 + ticks*10
		if oldest == 0 || start < oldest {
			oldest = start
		}
	}
	return oldest
}

func darwinStart(port uint64) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	args := []string{"-ax", "-o", "lstart=,comm="}
	if port != 0 {
		out, err := procx.Run(ctx, procx.Spec{Path: "/usr/sbin/lsof", Args: []string{"-nP", "-t", fmt.Sprintf("-iTCP:%d", port), "-sTCP:LISTEN"}, Dir: "/"})
		ids := strings.Fields(string(out))
		if err != nil || len(ids) != 1 {
			return 0
		}
		if _, err := strconv.ParseUint(ids[0], 10, 32); err != nil {
			return 0
		}
		args = []string{"-p", ids[0], "-o", "lstart=,comm="}
	}
	out, err := procx.Run(ctx, procx.Spec{Path: "/bin/ps", Args: args, Env: []string{"LC_ALL=C"}, Dir: "/"})
	if err != nil {
		return 0
	}
	var oldest int64
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 || port == 0 && !strings.HasPrefix(filepath.Base(strings.Join(fields[5:], " ")), "language_server") {
			continue
		}
		start, err := time.ParseInLocation("Mon Jan 2 15:04:05 2006", strings.Join(fields[:5], " "), time.Local)
		if err == nil && (oldest == 0 || start.UnixMilli() < oldest) {
			oldest = start.UnixMilli()
		}
	}
	return oldest
}
