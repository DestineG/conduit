//go:build windows

package antigravity

import (
	"net"
	"os"
	"testing"
)

func TestQueryLSProcessStartTimeMsForAddrRealTCPListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	defer ln.Close()

	want := queryProcessCreationMs(uint32(os.Getpid()))
	if want <= 0 {
		t.Fatalf("expected positive current process creation ms, got %d", want)
	}
	got := QueryLSProcessStartTimeMsForAddr(ln.Addr().String())
	if got != want {
		t.Fatalf("QueryLSProcessStartTimeMsForAddr(%q) = %d, want %d (current pid=%d)", ln.Addr().String(), got, want, os.Getpid())
	}
}
