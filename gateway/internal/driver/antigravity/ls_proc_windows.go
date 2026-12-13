//go:build windows

package antigravity

import (
	"encoding/binary"
	"net"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	th32csSnapProcess              = 0x00000002
	processQueryLimitedInformation = 0x1000
	afInet                         = 2
	afInet6                        = 23
	tcpTableOwnerPidListener       = 3
	errInsufficientBuffer          = 122
)

type processEntry32W struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW           = modKernel32.NewProc("Process32NextW")

	modIphlpapi              = syscall.NewLazyDLL("iphlpapi.dll")
	procGetExtendedTcpTable  = modIphlpapi.NewProc("GetExtendedTcpTable")
)

// QueryLSProcessStartTimeMsForAddr returns the Unix epoch millisecond start time of the process
// listening on lsAddr's TCP port (via Win32 iphlpapi.dll GetExtendedTcpTable, IPv4/IPv6, zero subprocesses).
// Falls back to QueryLSProcessStartTimeMs() if port lookup fails (#563).
func QueryLSProcessStartTimeMsForAddr(lsAddr string) int64 {
	if port := parsePortFromAddr(lsAddr); port > 0 {
		if pid := findListenerPIDByPort(port); pid > 0 {
			if ts := queryProcessCreationMs(pid); ts > 0 {
				return ts
			}
		}
	}
	return QueryLSProcessStartTimeMs()
}

func parsePortFromAddr(addr string) uint16 {
	s := strings.TrimSpace(addr)
	if s == "" {
		return 0
	}
	if idx := strings.Index(s, "://"); idx >= 0 {
		s = s[idx+3:]
	}
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		s = s[:idx]
	}
	_, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return 0
	}
	p, err := strconv.Atoi(portStr)
	if err != nil || p <= 0 || p > 65535 {
		return 0
	}
	return uint16(p)
}

func ntohsPort(raw uint32) uint16 {
	v := uint16(raw & 0xFFFF)
	return (v >> 8) | (v << 8)
}

func findListenerPIDByPort(targetPort uint16) uint32 {
	if pid := findListenerPIDByPortFamily(targetPort, afInet); pid > 0 {
		return pid
	}
	return findListenerPIDByPortFamily(targetPort, afInet6)
}

func findListenerPIDByPortFamily(targetPort uint16, family uint32) uint32 {
	var size uint32
	ret, _, _ := procGetExtendedTcpTable.Call(
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(family),
		uintptr(tcpTableOwnerPidListener),
		0,
	)
	if ret != errInsufficientBuffer || size < 4 {
		return 0
	}
	// Add headroom to avoid race if new TCP listeners open between size query and table fetch (#566 P1-2).
	size += 1024
	buf := make([]byte, size)
	ret, _, _ = procGetExtendedTcpTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(family),
		uintptr(tcpTableOwnerPidListener),
		0,
	)
	if ret != 0 || size < 4 || len(buf) < 4 {
		return 0
	}
	numEntries := binary.LittleEndian.Uint32(buf[0:4])
	if numEntries == 0 {
		return 0
	}
	// Parse fixed-layout MIB_TCPROW_OWNER_PID / MIB_TCP6ROW_OWNER_PID via encoding/binary
	// to avoid any unaligned unsafe.Pointer cast under -d=checkptr=2 (#566 P1-2).
	if family == afInet {
		const (
			rowSize   = 24 // State(4) + LocalAddr(4) + LocalPort(4) + RemoteAddr(4) + RemotePort(4) + OwningPid(4)
			portOff   = 8
			owningOff = 20
		)
		for i := uint32(0); i < numEntries; i++ {
			off := 4 + int(i)*rowSize
			if off+rowSize > len(buf) {
				break
			}
			localPort := binary.LittleEndian.Uint32(buf[off+portOff : off+portOff+4])
			owningPID := binary.LittleEndian.Uint32(buf[off+owningOff : off+owningOff+4])
			if ntohsPort(localPort) == targetPort && owningPID > 0 {
				return owningPID
			}
		}
		return 0
	}
	const (
		rowSize6   = 56 // LocalAddr(16) + LocalScopeId(4) + LocalPort(4) + RemoteAddr(16) + RemoteScopeId(4) + RemotePort(4) + State(4) + OwningPid(4)
		portOff6   = 20
		owningOff6 = 52
	)
	for i := uint32(0); i < numEntries; i++ {
		off := 4 + int(i)*rowSize6
		if off+rowSize6 > len(buf) {
			break
		}
		localPort := binary.LittleEndian.Uint32(buf[off+portOff6 : off+portOff6+4])
		owningPID := binary.LittleEndian.Uint32(buf[off+owningOff6 : off+owningOff6+4])
		if ntohsPort(localPort) == targetPort && owningPID > 0 {
			return owningPID
		}
	}
	return 0
}

// QueryLSProcessStartTimeMs returns the Unix epoch millisecond start time of the oldest
// running Antigravity language_server*.exe process using native Win32 APIs (zero subprocesses).
// Returns 0 if no matching process is found or access is denied.
func QueryLSProcessStartTimeMs() int64 {
	snap, _, _ := procCreateToolhelp32Snapshot.Call(uintptr(th32csSnapProcess), 0)
	if snap == 0 || snap == uintptr(syscall.InvalidHandle) {
		return 0
	}
	defer syscall.CloseHandle(syscall.Handle(snap))

	var entry processEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	ret, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return 0
	}

	var oldestMs int64
	for {
		name := strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))
		if strings.HasPrefix(name, "language_server") && strings.HasSuffix(name, ".exe") {
			if ts := queryProcessCreationMs(entry.ProcessID); ts > 0 && (oldestMs == 0 || ts < oldestMs) {
				oldestMs = ts
			}
		}
		entry.Size = uint32(unsafe.Sizeof(entry))
		ret, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if ret == 0 {
			break
		}
	}
	return oldestMs
}

func queryProcessCreationMs(pid uint32) int64 {
	h, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil || h == 0 {
		return 0
	}
	defer syscall.CloseHandle(h)

	var creation, exit, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(h, &creation, &exit, &kernel, &user); err != nil {
		return 0
	}
	ns := creation.Nanoseconds()
	if ns <= 0 {
		return 0
	}
	return ns / 1_000_000
}
