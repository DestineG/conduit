//go:build windows

package antigravity

import (
	"strings"
	"syscall"
	"unsafe"
)

const (
	th32csSnapProcess              = 0x00000002
	processQueryLimitedInformation = 0x1000
)

type processEntry32W struct {
	Size              uint32
	Usage             uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	Threads           uint32
	ParentProcessID   uint32
	PriClassBase      int32
	Flags             uint32
	ExeFile           [260]uint16
}

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW           = modKernel32.NewProc("Process32NextW")
)

// QueryLSProcessStartTimeMs returns the Unix epoch millisecond start time of the most recently
// started Antigravity language_server*.exe process using native Win32 APIs (zero subprocesses).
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
