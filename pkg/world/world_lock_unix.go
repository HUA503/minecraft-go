//go:build unix

package world

import (
	"errors"
	"io"
	"os"
	"syscall"
)

func lockWorldFile(file *os.File) error {
	lock := syscall.Flock_t{
		Type:   syscall.F_WRLCK,
		Whence: int16(io.SeekStart),
		Start:  0,
		Len:    0, // through end of file, matching Java FileChannel.tryLock().
	}
	if err := syscall.FcntlFlock(file.Fd(), syscall.F_SETLK, &lock); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return errWorldLockBusy
		}
		return err
	}
	return nil
}

func unlockWorldFile(file *os.File) error {
	lock := syscall.Flock_t{
		Type:   syscall.F_UNLCK,
		Whence: int16(io.SeekStart),
		Start:  0,
		Len:    0,
	}
	return syscall.FcntlFlock(file.Fd(), syscall.F_SETLK, &lock)
}
