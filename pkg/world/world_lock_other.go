//go:build !windows && !unix

package world

import "os"

// This fallback keeps unsupported targets buildable; supported desktop and
// server targets use the operating system's process-level file lock.
func lockWorldFile(*os.File) error   { return nil }
func unlockWorldFile(*os.File) error { return nil }
