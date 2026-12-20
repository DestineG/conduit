package sources

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

func link(i os.FileInfo) bool {
	return i.Mode()&os.ModeSymlink != 0 || i.Sys().(*syscall.Win32FileAttributeData).FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func network(p string) bool {
	v, e := windows.UTF16PtrFromString(filepath.VolumeName(p) + "\\")
	return e != nil || windows.GetDriveType(v) == windows.DRIVE_REMOTE
}

func identity(f *os.File) (string, error) {
	var b windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &b) != nil || b.NumberOfLinks != 1 {
		return "", ErrUnsafe
	}
	return fmt.Sprintf("%x:%x:%x", b.VolumeSerialNumber, b.FileIndexHigh, b.FileIndexLow), nil
}
