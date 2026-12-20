//go:build !windows

package store

import (
	"fmt"
	"os"
	"syscall"
)

func protectBackup(path string) error       { return os.Chmod(path, 0600) }
func unsafeDirectory(info os.FileInfo) bool { return !info.IsDir() || info.Mode()&os.ModeSymlink != 0 }
func directoryIdentity(f *os.File) (string, error) {
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	st := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%x:%x", st.Dev, st.Ino), nil
}
