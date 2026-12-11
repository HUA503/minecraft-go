package world

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// ErrWorldAlreadyOpen means another independent process already owns the
// world's session.lock file.
var ErrWorldAlreadyOpen = errors.New("world is already open in another process")

var errWorldLockBusy = errors.New("world session lock is held")

type worldLockRef struct {
	key  string
	file *os.File
	refs int
}

var worldLockRegistry = struct {
	sync.Mutex
	byPath map[string]*worldLockRef
}{byPath: make(map[string]*worldLockRef)}

func acquireWorldLock(worldDir string, shared *worldLockRef) (*worldLockRef, error) {
	absolute, err := filepath.Abs(worldDir)
	if err != nil {
		return nil, fmt.Errorf("resolve world directory for session lock: %w", err)
	}
	if err := os.MkdirAll(absolute, 0755); err != nil {
		return nil, fmt.Errorf("create world directory for session lock: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = resolved
	}
	key := filepath.Clean(absolute)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}

	worldLockRegistry.Lock()
	defer worldLockRegistry.Unlock()
	if shared != nil {
		if shared.key != key || worldLockRegistry.byPath[key] != shared || shared.refs < 1 {
			return nil, fmt.Errorf("cannot share an inactive or unrelated world session lock")
		}
		shared.refs++
		return shared, nil
	}
	if _, exists := worldLockRegistry.byPath[key]; exists {
		return nil, fmt.Errorf("%w: %s", ErrWorldAlreadyOpen, absolute)
	}

	lockPath := filepath.Join(absolute, "session.lock")
	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("open world session lock %q: %w", lockPath, err)
	}
	if err := lockWorldFile(file); err != nil {
		_ = file.Close()
		if errors.Is(err, errWorldLockBusy) {
			return nil, fmt.Errorf("%w: %s", ErrWorldAlreadyOpen, absolute)
		}
		return nil, fmt.Errorf("lock world session file %q: %w", lockPath, err)
	}

	// Java Edition writes UTF-8 U+2603 (SNOWMAN) before locking this file.
	// Keeping the same payload lets Java and this client recognize the same
	// on-disk session-lock convention.
	if err := writeMinecraftSessionLockMarker(file); err != nil {
		_ = unlockWorldFile(file)
		_ = file.Close()
		return nil, fmt.Errorf("write world session lock marker %q: %w", lockPath, err)
	}
	ref := &worldLockRef{key: key, file: file, refs: 1}
	worldLockRegistry.byPath[key] = ref
	return ref, nil
}

func releaseWorldLock(ref *worldLockRef) error {
	if ref == nil {
		return nil
	}
	worldLockRegistry.Lock()
	defer worldLockRegistry.Unlock()
	if worldLockRegistry.byPath[ref.key] != ref || ref.refs < 1 {
		return fmt.Errorf("world session lock reference is not registered")
	}
	ref.refs--
	if ref.refs > 0 {
		return nil
	}
	delete(worldLockRegistry.byPath, ref.key)
	unlockErr := unlockWorldFile(ref.file)
	closeErr := ref.file.Close()
	return errors.Join(unlockErr, closeErr)
}

func writeMinecraftSessionLockMarker(file *os.File) error {
	if err := file.Truncate(0); err != nil {
		return err
	}
	if _, err := file.WriteAt([]byte{0xE2, 0x98, 0x83}, 0); err != nil {
		return err
	}
	return file.Sync()
}
