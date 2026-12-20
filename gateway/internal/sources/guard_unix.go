//go:build !windows

package sources

import (
	"fmt"
	"os"
	"syscall"
)

func link(i os.FileInfo) bool { return i.Mode()&os.ModeSymlink != 0 }
func network(p string) bool   { return false }
func identity(f *os.File) (string, error) {
	i, e := f.Stat()
	if e != nil {
		return "", ErrUnsafe
	}
	s := i.Sys().(*syscall.Stat_t)
	if s.Nlink != 1 {
		return "", ErrUnsafe
	}
	return fmt.Sprintf("%x:%x", s.Dev, s.Ino), nil
}
