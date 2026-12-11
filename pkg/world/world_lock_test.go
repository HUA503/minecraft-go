package world

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const worldLockHelperDirectoryEnv = "MINECRAFT_GO_WORLD_LOCK_HELPER_DIR"
const worldLockHelperExpectBusyEnv = "MINECRAFT_GO_WORLD_LOCK_HELPER_EXPECT_BUSY"

func TestWorldSessionLockPreventsIndependentProcessAndReleasesOnClose(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("open world: %v", err)
	}
	t.Cleanup(func() { _ = manager.Close() })

	if _, err := NewSaveManager(dir); !errors.Is(err, ErrWorldAlreadyOpen) {
		t.Fatalf("second in-process open error = %v, want ErrWorldAlreadyOpen", err)
	}
	assertWorldLockChildResult(t, dir, true)
	if err := manager.Close(); err != nil {
		t.Fatalf("close world: %v", err)
	}
	lockBytes, err := os.ReadFile(filepath.Join(dir, "session.lock"))
	if err != nil {
		t.Fatalf("read released session.lock: %v", err)
	}
	if string(lockBytes) != "☃" {
		t.Fatalf("session.lock marker = %x, want UTF-8 snowman", lockBytes)
	}
	assertWorldLockChildResult(t, dir, false)

	reopened, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("reopen after release: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened world: %v", err)
	}
}

func TestWorldDimensionManagersShareSessionLockReference(t *testing.T) {
	dir := t.TempDir()
	overworld, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("open overworld: %v", err)
	}
	nether, err := overworld.GetDimensionStorage(1)
	if err != nil {
		t.Fatalf("open nether storage: %v", err)
	}
	if err := overworld.Close(); err != nil {
		t.Fatalf("close overworld: %v", err)
	}
	if _, err := NewSaveManager(dir); !errors.Is(err, ErrWorldAlreadyOpen) {
		t.Fatalf("world unlocked while nether manager remained open: %v", err)
	}
	if err := nether.Close(); err != nil {
		t.Fatalf("close nether storage: %v", err)
	}
	manager, err := NewSaveManager(dir)
	if err != nil {
		t.Fatalf("open world after all dimensions closed: %v", err)
	}
	_ = manager.Close()
}

func TestWorldLockProcessHelper(t *testing.T) {
	dir := os.Getenv(worldLockHelperDirectoryEnv)
	if dir == "" {
		return
	}
	manager, err := NewSaveManager(dir)
	expectBusy := os.Getenv(worldLockHelperExpectBusyEnv) == "1"
	if expectBusy {
		if !errors.Is(err, ErrWorldAlreadyOpen) {
			t.Fatalf("child open error = %v, want ErrWorldAlreadyOpen", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("child expected to open unlocked world: %v", err)
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("child close: %v", err)
	}
}

func assertWorldLockChildResult(t *testing.T, dir string, expectBusy bool) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestWorldLockProcessHelper$")
	cmd.Env = append(os.Environ(), worldLockHelperDirectoryEnv+"="+dir)
	if expectBusy {
		cmd.Env = append(cmd.Env, worldLockHelperExpectBusyEnv+"=1")
	} else {
		cmd.Env = append(cmd.Env, worldLockHelperExpectBusyEnv+"=0")
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("world lock child (expectBusy=%t) failed: %v\n%s", expectBusy, err, output)
	}
}
