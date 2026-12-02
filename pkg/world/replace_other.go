//go:build !windows && !unix

package world

import "os"

func createPreparedRegionJournal(path string, record []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	writeErr := writeAtFull(file, record, 0)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func replaceFile(src, dst string) error {
	return os.Rename(src, dst)
}

func syncDirectory(string) error { return nil }

func syncDirectoryTree(string, string) error { return nil }
