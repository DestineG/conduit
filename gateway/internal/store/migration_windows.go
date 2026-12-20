package store

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

func protectBackup(path string) error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

func unsafeDirectory(info os.FileInfo) bool {
	return !info.IsDir() || info.Sys().(*syscall.Win32FileAttributeData).FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func directoryIdentity(f *os.File) (string, error) {
	var x windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &x); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x:%x:%x:%x", x.VolumeSerialNumber, x.FileIndexHigh, x.FileIndexLow, x.CreationTime.Nanoseconds()), nil
}
