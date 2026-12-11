//go:build windows

package world

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	lockFileFailImmediately = 0x00000001
	lockFileExclusiveLock   = 0x00000002
	lockFileRange           = ^uint32(0)
)

var (
	lockFileEx   = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	unlockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("UnlockFileEx")
)

func lockWorldFile(file *os.File) error {
	var overlapped syscall.Overlapped
	ok, _, callErr := lockFileEx.Call(
		file.Fd(),
		uintptr(lockFileFailImmediately|lockFileExclusiveLock),
		0,
		uintptr(lockFileRange),
		uintptr(lockFileRange),
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if ok != 0 {
		return nil
	}
	if callErr == syscall.Errno(33) { // ERROR_LOCK_VIOLATION
		return errWorldLockBusy
	}
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return syscall.EINVAL
}

func unlockWorldFile(file *os.File) error {
	var overlapped syscall.Overlapped
	ok, _, callErr := unlockFileEx.Call(
		file.Fd(),
		0,
		uintptr(lockFileRange),
		uintptr(lockFileRange),
		uintptr(unsafe.Pointer(&overlapped)),
	)
	if ok != 0 {
		return nil
	}
	if callErr != syscall.Errno(0) {
		return callErr
	}
	return syscall.EINVAL
}
